// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package syncclient

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"buf.build/go/protovalidate"
	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/core"
)

// Pairings is what the commands need from the replica's storage; *sqlite.Store satisfies it.
type Pairings interface {
	PendingWrites(ctx context.Context) (int, error)
	SyncState(ctx context.Context) (core.SyncState, error)
	Pair(ctx context.Context, p core.Pairing) error
	Unpair(ctx context.Context) error
}

// Env is what the commands need from the process; main and tests fill it.
type Env struct {
	// Open opens the app's database and returns it with its close function.
	Open     func(ctx context.Context) (Pairings, func() error, error)
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	Hostname func() (string, error)
	Now      func() time.Time
}

// pairTimeout bounds a Pair call to one worker URL.
const pairTimeout = 30 * time.Second

// maxDeviceName is the longest device name the worker accepts, in characters.
const maxDeviceName = 64

// usage is each command's synopsis for -h.
var usage = map[string]string{
	"": `  dayplan sync pair --url URL [--url URL…] --fingerprint HEX [--code CODE] [--name NAME]
                                  pair this desktop with a sync worker
  dayplan sync status             show the pairing and when this desktop last synced
  dayplan sync unpair             forget the pairing (local data stays)

Run "dayplan sync <command> -h" for a command's flags.
`,
	"pair": `  dayplan sync pair --url URL [--url URL…] --fingerprint HEX [--code CODE] [--name NAME]

Pairs this desktop with a sync worker, using a setup or pairing code, and syncs it while
dayplan runs. The worker's certificate must have the given SHA-256 fingerprint. Without
--code the code is read from standard input. --name defaults to the host name.
`,
	"status": "  dayplan sync status\n\nShows the pairing and the last sync of this desktop.\n",
	"unpair": "  dayplan sync unpair\n\nForgets the pairing. Tasks and pending changes stay on this desktop.\n",
}

// usageErr is a usage error (exit code 2).
type usageErr struct{ msg string }

func (e usageErr) Error() string { return e.msg }

// RunCommand runs a `dayplan sync` subcommand (pair, status or unpair; args follow "sync") and
// returns the exit code: 0 on success or -h, 1 on failure, 2 on a usage error.
func RunCommand(ctx context.Context, args []string, env Env) int {
	cmd := ""
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "pair":
		err = runPair(ctx, args, env)
	case "status":
		err = runSimple(ctx, cmd, args, env, runStatus)
	case "unpair":
		err = runSimple(ctx, cmd, args, env, runUnpair)
	case "-h", "-help", "--help":
		_, _ = io.WriteString(env.Stdout, usage[""])
		return 0
	default:
		_, _ = io.WriteString(env.Stderr, usage[""])
		return 2
	}
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.As(err, new(usageErr)):
		_, _ = fmt.Fprintf(env.Stderr, "dayplan sync %s: %v\n%s", cmd, err, usage[cmd])
		return 2
	default:
		_, _ = fmt.Fprintf(env.Stderr, "dayplan sync %s: %s\n", cmd, message(err))
		return 1
	}
}

// message is the user-facing text of a command failure.
func message(err error) string {
	switch {
	case errors.Is(err, ErrFingerprint):
		return "certificate fingerprint mismatch"
	case errors.Is(err, ErrCodeRefused):
		return "pairing code refused"
	case errors.Is(err, core.ErrHub):
		return "this Mac is the sync hub; reset sync in the app first"
	}
	return err.Error()
}

// usageError returns a usage error.
func usageError(format string, args ...any) error {
	return usageErr{fmt.Sprintf(format, args...)}
}

// flags returns a command's flag set, printing its usage to stderr.
func flags(cmd string, env Env) *flag.FlagSet {
	fs := flag.NewFlagSet("dayplan sync "+cmd, flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	fs.Usage = func() { _, _ = io.WriteString(env.Stderr, usage[cmd]) }
	return fs
}

// runSimple parses a command that takes no flags or arguments and runs it on the database.
func runSimple(ctx context.Context, cmd string, args []string, env Env, run func(context.Context, Pairings, Env) error) error {
	fs := flags(cmd, env)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError("%v", err)
	}
	if fs.NArg() > 0 {
		return usageError("unexpected argument %q", fs.Arg(0))
	}
	store, closeDB, err := env.Open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = closeDB() }()
	return run(ctx, store, env)
}

// urlList is a repeatable --url flag.
type urlList []string

func (u *urlList) String() string { return strings.Join(*u, ",") }

func (u *urlList) Set(v string) error {
	v = strings.TrimRight(strings.TrimSpace(v), "/")
	if err := core.CheckWorkerURL(v); err != nil {
		return err
	}
	*u = append(*u, v)
	return nil
}

func runPair(ctx context.Context, args []string, env Env) error {
	fs := flags("pair", env)
	var urls urlList
	fs.Var(&urls, "url", "the worker's URL (repeatable; tried in order)")
	fingerprint := fs.String("fingerprint", "", "the worker certificate's SHA-256 fingerprint, hex")
	code := fs.String("code", "", "the setup or pairing code (read from standard input when omitted)")
	name := fs.String("name", "", "this device's name on the worker (default: the host name)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError("%v", err)
	}
	switch {
	case fs.NArg() > 0:
		return usageError("unexpected argument %q", fs.Arg(0))
	case len(urls) == 0:
		return usageError("--url is required")
	case *fingerprint == "":
		return usageError("--fingerprint is required")
	}
	fp := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(*fingerprint), ":", ""))
	if b, err := hex.DecodeString(fp); err != nil || len(b) != 32 {
		return usageError("--fingerprint must be 64 hex digits (a SHA-256)")
	}
	if *code == "" {
		line, err := bufio.NewReader(env.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read the code: %w", err)
		}
		*code = strings.TrimSpace(line)
	}
	if *name == "" {
		*name = deviceName(env.Hostname)
	}
	req := PairRequest{URLs: urls, Fingerprint: fp, Code: *code, Name: *name}
	if err := checkPairRequest(req.request()); err != nil {
		return err
	}
	store, closeDB, err := env.Open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = closeDB() }()
	url, p, err := pairWith(ctx, store, req)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(env.Stdout, "paired as %s with %s\n", p.DeviceID, url)
	return nil
}

// checkPairRequest validates req with the API's own rules before anything is sent, naming the
// field that fails.
func checkPairRequest(req *syncv1.PairRequest) error {
	err := protovalidate.Validate(req)
	var verr *protovalidate.ValidationError
	if !errors.As(err, &verr) {
		return err
	}
	for _, v := range verr.Violations {
		switch protovalidate.FieldPathString(v.Proto.GetField()) {
		case "device_name":
			return errors.New("invalid device name: 1 to 64 characters, no control characters")
		case "code":
			return errors.New("invalid code")
		}
	}
	return err
}

// deviceName is the default device name: the host name as DeviceName cleans it, "localhost"
// when nothing is left.
func deviceName(hostname func() (string, error)) string {
	h, err := hostname()
	if err != nil {
		h = ""
	}
	return DeviceName(h, "localhost")
}

// DeviceName makes name a device name the worker accepts: no control characters or invalid
// UTF-8, trimmed, at most 64 characters; fallback when nothing is left.
func DeviceName(name, fallback string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, name))
	if n := []rune(name); len(n) > maxDeviceName {
		name = strings.TrimSpace(string(n[:maxDeviceName]))
	}
	if name == "" {
		return fallback
	}
	return name
}

// pair calls Pair on each URL in turn and returns the URL that answered. It moves to the next
// URL only when the request was never written (a code is single use); a fingerprint mismatch
// stops at once. Pair carries no bearer token.
func pair(ctx context.Context, urls []string, fp string, req *syncv1.PairRequest) (string, *syncv1.PairResponse, error) {
	var last error
	for _, u := range urls {
		res, written, err := pairOnce(ctx, u, fp, req)
		if err == nil {
			return u, res, nil
		}
		var cerr *connect.Error
		switch {
		case errors.Is(err, ErrFingerprint):
			return "", nil, ErrFingerprint
		case errors.As(err, &cerr) && cerr.Code() == connect.CodePermissionDenied:
			return "", nil, ErrCodeRefused
		case errors.As(err, &cerr) && cerr.Code() == connect.CodeInvalidArgument:
			return "", nil, fmt.Errorf("the worker refused the request: %s", cerr.Message())
		case written:
			return "", nil, fmt.Errorf("%w: %v (the code may have been used; create a new one)", ErrUnreachable, cause(err))
		}
		last = err
	}
	return "", nil, fmt.Errorf("%w: %v", ErrUnreachable, cause(last))
}

// pairOnce calls Pair on one URL and reports whether the request was written.
func pairOnce(ctx context.Context, url, fp string, req *syncv1.PairRequest) (*syncv1.PairResponse, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, pairTimeout)
	defer cancel()
	var written atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteHeaders: func() { written.Store(true) },
	})
	c := syncv1connect.NewSyncServiceClient(PinnedHTTPClient(fp), url)
	res, err := c.Pair(ctx, connect.NewRequest(req))
	if err != nil {
		return nil, written.Load(), err
	}
	return res.Msg, true, nil
}

// cause is a transport error without Connect's code prefix, for messages.
func cause(err error) string {
	var (
		opErr  *net.OpError
		tlsErr tls.RecordHeaderError
	)
	switch {
	case errors.As(err, &opErr):
		return opErr.Error()
	case errors.As(err, &tlsErr):
		return "not a TLS server"
	}
	var cerr *connect.Error
	if errors.As(err, &cerr) {
		return cerr.Message()
	}
	return err.Error()
}

func runStatus(ctx context.Context, store Pairings, env Env) error {
	st, err := store.SyncState(ctx)
	if err != nil {
		return err
	}
	w := env.Stdout
	if !st.Paired {
		_, _ = fmt.Fprintln(w, "paired: no")
		return nil
	}
	pending, err := store.PendingWrites(ctx)
	if err != nil {
		return err
	}
	p, pr := st.Pairing, st.Progress
	lastError := "none"
	if pr.LastError != "" {
		lastError = fmt.Sprintf("%s (%s)", pr.LastError, when(pr.LastErrorAt))
	}
	_, _ = fmt.Fprintf(w, "paired: yes\nstate: %s\nworker: %s\ndevice: %s\nfingerprint: %s\nlast sync: %s\nlast error: %s\npending: %d\ncursor: %d\nskipped: %d\n",
		persistedState(pr), strings.Join(p.URLs, ", "), p.DeviceID, p.Fingerprint, when(pr.LastSuccess), lastError,
		pending, pr.Cursor, pr.Skipped)
	return nil
}

// persistedState names the state the stored progress implies (stateOf, as Status reports it),
// for a reader without the client.
func persistedState(p core.SyncProgress) string {
	switch stateOf(p) {
	case StateUnauthorized:
		return "not authorized"
	case StateOffline:
		return "offline (retrying)"
	}
	return "syncing"
}

// when renders a status time: RFC 3339 in local time, "never" for zero.
func when(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	return t.Local().Format(time.RFC3339)
}

func runUnpair(ctx context.Context, store Pairings, env Env) error {
	st, err := store.SyncState(ctx)
	if err != nil {
		return err
	}
	if err := store.Unpair(ctx); err != nil {
		return err
	}
	if st.Paired {
		_, _ = fmt.Fprintf(env.Stdout, "unpaired from %s; tasks and pending changes stay on this desktop\n", strings.Join(st.Pairing.URLs, ", "))
	} else {
		_, _ = fmt.Fprintln(env.Stdout, "not paired")
	}
	return nil
}
