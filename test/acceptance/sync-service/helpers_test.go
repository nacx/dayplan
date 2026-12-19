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

package syncservice_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the generic sync ones (SyncStack.Register, SyncRecord, SyncPush,
// SyncPull, SyncPullAll, SyncPair, SyncWatch, SyncRecv, LogBuffer, …) are in the harness.

var (
	// root is the repository's module root.
	root string
	// bin is the dayplan-sync binary built for this run.
	bin string
)

// TestMain builds cmd/dayplan-sync once into a temporary directory for the standalone ACs.
func TestMain(m *testing.M) { os.Exit(runTests(m)) }

func runTests(m *testing.M) int {
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil || strings.TrimSpace(string(out)) == "" {
		fmt.Fprintf(os.Stderr, "finding the module root: %v\n", err)
		return 1
	}
	root = filepath.Dir(strings.TrimSpace(string(out)))
	dir, err := os.MkdirTemp("", "dayplan-sync-bin-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()
	bin = filepath.Join(dir, "dayplan-sync")
	build := exec.Command("go", "build", "-o", bin, "./cmd/dayplan-sync")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "building dayplan-sync: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

// wall is the wall time (Unix ms) records are stamped around.
var wall = harness.Now.UnixMilli()

// relay returns a worker with one locally registered device and a client with its token.
func relay(t *testing.T, opts ...syncworker.Option) (*harness.SyncStack, syncv1connect.SyncServiceClient) {
	t.Helper()
	st := harness.NewSyncStack(t, opts...)
	_, token := st.Register(t, "laptop")
	return st, st.Client(token)
}

// rec is a plaintext schema-1 record of a task register.
func rec(id, group string, wall int64, counter uint32, replica, value string) *syncv1.Record {
	return harness.SyncRecord("task", id, group, harness.SyncStamp(wall, counter, replica), []byte(value))
}

// register is a record's register.
type register struct{ entity, id, group string }

func registerOf(r *syncv1.Record) register {
	return register{r.GetEntity(), r.GetEntityId(), r.GetGroup()}
}

// stampOf is a record's stamp in the replicas' order.
func stampOf(r *syncv1.Record) domain.Stamp {
	s := r.GetStamp()
	return domain.Stamp{Wall: s.GetWallMs(), Counter: s.GetCounter(), Replica: s.GetReplica()}
}

// withSeq returns a copy of r with seq set.
func withSeq(r *syncv1.Record, seq uint64) *syncv1.Record {
	c := proto.CloneOf(r)
	c.Seq = seq
	return c
}

// wantRecords checks that got holds want in order, every field equal except seq.
func wantRecords(t testing.TB, what string, got, want []*syncv1.Record) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d records, want %d", what, len(got), len(want))
	}
	for i := range want {
		if !proto.Equal(withSeq(got[i], 0), withSeq(want[i], 0)) {
			t.Errorf("%s: record %d = %s, want %s", what, i, show(got[i]), show(want[i]))
		}
	}
}

// wantSameState checks that two pulls returned the same records with the same seqs.
func wantSameState(t testing.TB, what string, got, want []*syncv1.Record) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d records, want %d", what, len(got), len(want))
	}
	for i := range want {
		if !proto.Equal(got[i], want[i]) {
			t.Errorf("%s: record %d = %s, want %s", what, i, show(got[i]), show(want[i]))
		}
	}
}

// show prints a record for a failure message, with its value cut short.
func show(r *syncv1.Record) string {
	c := proto.CloneOf(r)
	if len(c.Value) > 32 {
		c.Value = append(c.Value[:32:32], "…"...)
	}
	return prototext.MarshalOptions{}.Format(c)
}

// wantIncreasing checks that records come in strictly increasing seq order, above after.
func wantIncreasing(t testing.TB, what string, rs []*syncv1.Record, after uint64) {
	t.Helper()
	for i, r := range rs {
		if r.GetSeq() <= after {
			t.Fatalf("%s: record %d has seq %d, not above %d", what, i, r.GetSeq(), after)
		}
		after = r.GetSeq()
	}
}

// byRegister indexes records by register, failing on a register returned twice.
func byRegister(t testing.TB, what string, rs []*syncv1.Record) map[register]*syncv1.Record {
	t.Helper()
	m := make(map[register]*syncv1.Record, len(rs))
	for _, r := range rs {
		k := registerOf(r)
		if _, dup := m[k]; dup {
			t.Errorf("%s: register %v returned twice", what, k)
		}
		m[k] = r
	}
	return m
}

// authClient is a pinned client for st that sends header as its Authorization header verbatim
// (none when empty), for malformed credentials.
func authClient(st *harness.SyncStack, header string) syncv1connect.SyncServiceClient {
	var opts []connect.ClientOption
	if header != "" {
		opts = append(opts, connect.WithInterceptors(authHeader(header)))
	}
	return syncv1connect.NewSyncServiceClient(harness.PinnedHTTPClient(st.Worker().Fingerprint()), st.URL(), opts...)
}

type authHeader string

func (h authHeader) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		req.Header().Set("Authorization", string(h))
		return next(ctx, req)
	}
}

func (h authHeader) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		conn := next(ctx, spec)
		conn.RequestHeader().Set("Authorization", string(h))
		return conn
	}
}

func (h authHeader) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}

// wantUnauthenticated checks that every call c can make with its credentials fails
// UNAUTHENTICATED and returns nothing, with valid and invalid request bodies.
func wantUnauthenticated(t *testing.T, c syncv1connect.SyncServiceClient) {
	t.Helper()
	ctx := context.Background()
	unary := []struct {
		name string
		call func() (any, error)
	}{
		{"Push", func() (any, error) {
			return c.Push(ctx, connect.NewRequest(&syncv1.PushRequest{Records: []*syncv1.Record{rec("t1", "title", wall, 0, "replica-a", "v")}}))
		}},
		{"Push with no records", func() (any, error) {
			return c.Push(ctx, connect.NewRequest(&syncv1.PushRequest{}))
		}},
		{"Push with an invalid record", func() (any, error) {
			return c.Push(ctx, connect.NewRequest(&syncv1.PushRequest{Records: []*syncv1.Record{rec("", "", 0, 0, "", "v")}}))
		}},
		{"Pull", func() (any, error) {
			return c.Pull(ctx, connect.NewRequest(&syncv1.PullRequest{}))
		}},
		{"Pull with a negative page size", func() (any, error) {
			return c.Pull(ctx, connect.NewRequest(&syncv1.PullRequest{PageSize: -1}))
		}},
		{"CreatePairingCode", func() (any, error) {
			return c.CreatePairingCode(ctx, connect.NewRequest(&syncv1.CreatePairingCodeRequest{}))
		}},
	}
	for _, u := range unary {
		res, err := u.call()
		harness.WantCode(t, u.name, err, connect.CodeUnauthenticated)
		if err == nil && res != nil {
			t.Errorf("%s: returned %v", u.name, res)
		}
	}
	wctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	s, err := c.Watch(wctx, connect.NewRequest(&syncv1.WatchRequest{}))
	if err != nil {
		harness.WantCode(t, "Watch", err, connect.CodeUnauthenticated)
		return
	}
	defer func() { _ = s.Close() }()
	if s.Receive() {
		t.Errorf("Watch: received %v, want no message", s.Msg())
	}
	harness.WantCode(t, "Watch", s.Err(), connect.CodeUnauthenticated)
}

// wantRefused checks that Pair with code fails PERMISSION_DENIED and returns its message.
func wantRefused(t testing.TB, what string, c syncv1connect.SyncServiceClient, code string) string {
	t.Helper()
	res, err := c.Pair(context.Background(), connect.NewRequest(&syncv1.PairRequest{Code: code, DeviceName: "intruder"}))
	if err == nil {
		t.Fatalf("%s: paired device %s, want PERMISSION_DENIED", what, res.Msg.GetDeviceId())
	}
	harness.WantCode(t, what, err, connect.CodePermissionDenied)
	var cerr *connect.Error
	if errors.As(err, &cerr) {
		return cerr.Message()
	}
	return err.Error()
}

// unknownCode returns a well-formed pairing code no worker issued.
func unknownCode(t testing.TB) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

// unknownToken returns a well-formed device token no worker issued.
func unknownToken(t testing.TB) string {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// forms returns the forms a secret (a token or a code) could be stored or logged in: the string
// as given, upper and lower case, without hyphens and spaces, and the raw, base32, base64,
// base64url and hex encodings of the bytes it encodes.
func forms(secret string) []string {
	plain := strings.NewReplacer("-", "", " ", "").Replace(secret)
	strs := []string{secret, plain, strings.ToUpper(plain), strings.ToLower(plain)}
	var raws [][]byte
	for _, enc := range []*base64.Encoding{base64.RawURLEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.StdEncoding} {
		if b, err := enc.DecodeString(plain); err == nil {
			raws = append(raws, b)
		}
	}
	for _, enc := range []*base32.Encoding{base32.StdEncoding.WithPadding(base32.NoPadding), base32.StdEncoding} {
		if b, err := enc.DecodeString(strings.ToUpper(plain)); err == nil {
			raws = append(raws, b)
		}
	}
	for _, s := range strs {
		raws = append(raws, []byte(s))
	}
	for _, b := range raws {
		b32 := base32.StdEncoding.EncodeToString(b)
		strs = append(strs, string(b), b32, strings.TrimRight(b32, "="), strings.ToLower(strings.TrimRight(b32, "=")),
			base64.StdEncoding.EncodeToString(b), base64.RawStdEncoding.EncodeToString(b),
			base64.URLEncoding.EncodeToString(b), base64.RawURLEncoding.EncodeToString(b),
			hex.EncodeToString(b), strings.ToUpper(hex.EncodeToString(b)))
	}
	slices.Sort(strs)
	return slices.Compact(strs)
}

// wantNoSecrets checks that text holds none of the secrets (by name) in any of their forms.
func wantNoSecrets(t testing.TB, what, text string, secrets map[string]string) {
	t.Helper()
	for name, secret := range secrets {
		for _, f := range forms(secret) {
			if len(f) >= 8 && strings.Contains(text, f) {
				t.Errorf("%s holds the %s (as %q)", what, name, f)
				break
			}
		}
	}
}

// dataFiles returns the content of every regular file under dir, by path.
func dataFiles(t testing.TB, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[path] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("fixture: no files in %s", dir)
	}
	return files
}

// cliWait bounds every wait on the dayplan-sync subprocess.
const cliWait = 30 * time.Second

// cliEnv is the environment for dayplan-sync subprocesses: this process's, with HOME and
// XDG_DATA_HOME replaced (an empty xdg unsets it), so no run touches the real home.
func cliEnv(home, xdg string) []string {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "XDG_DATA_HOME=")
	})
	env = append(env, "HOME="+home)
	if xdg != "" {
		env = append(env, "XDG_DATA_HOME="+xdg)
	}
	return env
}

// isolated is cliEnv with fresh temporary HOME and XDG_DATA_HOME.
func isolated(t *testing.T) []string { return cliEnv(t.TempDir(), t.TempDir()) }

// runCLI runs a dayplan-sync subcommand to completion and returns its output and exit code.
func runCLI(t *testing.T, env []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), cliWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = env
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		code = exit.ExitCode()
	default:
		t.Fatalf("dayplan-sync %v: %v", args, err)
	}
	return out.String(), errOut.String(), code
}

// output collects a subprocess stream and signals every write.
type output struct {
	mu      sync.Mutex
	buf     strings.Builder
	changed chan struct{}
}

func newOutput() *output { return &output{changed: make(chan struct{})} }

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.buf.Write(p)
	close(o.changed)
	o.changed = make(chan struct{})
	return len(p), nil
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.String()
}

func (o *output) match(re *regexp.Regexp) ([]string, chan struct{}) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return re.FindStringSubmatch(o.buf.String()), o.changed
}

// cliServer is a running `dayplan-sync` serve process.
type cliServer struct {
	cmd            *exec.Cmd
	stdout, stderr *output
	done           chan struct{}
	// Addr, Data and Fingerprint are read from its start-up log line.
	Addr, Data, Fingerprint string
	StartLine               string
}

var (
	startLine = regexp.MustCompile(`(?m)^.*sync worker started.*$`)
	setupLine = regexp.MustCompile(`(?m)^setup code: (\S+)\s*$`)
)

// startCLI starts `dayplan-sync --listen 127.0.0.1:0 args...` and waits for its start-up log
// line, from which it reads the bound address, the data directory and the fingerprint. The
// process is stopped when the test ends.
func startCLI(t *testing.T, env []string, args ...string) *cliServer {
	t.Helper()
	s := &cliServer{stdout: newOutput(), stderr: newOutput(), done: make(chan struct{})}
	s.cmd = exec.Command(bin, append([]string{"--listen", "127.0.0.1:0"}, args...)...)
	s.cmd.Env = env
	s.cmd.Stdout, s.cmd.Stderr = s.stdout, s.stderr
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		_ = s.cmd.Wait()
		close(s.done)
	}()
	t.Cleanup(func() {
		select {
		case <-s.done:
		default:
			_ = s.cmd.Process.Kill()
			<-s.done
		}
	})
	s.StartLine = s.wait(t, s.stderr, startLine)[0]
	s.Addr = logValue(s.StartLine, "addr")
	s.Data = logValue(s.StartLine, "data")
	s.Fingerprint = logValue(s.StartLine, "fingerprint")
	if s.Addr == "" || s.Data == "" || s.Fingerprint == "" {
		t.Fatalf("start-up line lacks addr, data or fingerprint: %s", s.StartLine)
	}
	return s
}

// logValue returns the value of key in a slog text line ("" when absent).
func logValue(line, key string) string {
	m := regexp.MustCompile(`(?:^|\s)` + regexp.QuoteMeta(key) + `=("(?:[^"\\]|\\.)*"|\S+)`).FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	if v, err := strconv.Unquote(m[1]); err == nil {
		return v
	}
	return m[1]
}

// wait waits for re to match o and returns the match; it fails the test when the process ends
// first or after cliWait.
func (s *cliServer) wait(t *testing.T, o *output, re *regexp.Regexp) []string {
	t.Helper()
	deadline := time.After(cliWait)
	for {
		m, changed := o.match(re)
		if m != nil {
			return m
		}
		select {
		case <-changed:
		case <-s.done:
			if m, _ := o.match(re); m != nil {
				return m
			}
			t.Fatalf("dayplan-sync exited before printing %q\nstdout:\n%s\nstderr:\n%s", re, s.stdout, s.stderr)
		case <-deadline:
			t.Fatalf("dayplan-sync didn't print %q within %s\nstdout:\n%s\nstderr:\n%s", re, cliWait, s.stdout, s.stderr)
		}
	}
}

// setupCode waits for the setup code line on stdout and returns the code as printed.
func (s *cliServer) setupCode(t *testing.T) string {
	t.Helper()
	return s.wait(t, s.stdout, setupLine)[1]
}

// stop interrupts the server, waits for it to exit and returns everything it printed.
func (s *cliServer) stop(t *testing.T) (stdout, stderr string) {
	t.Helper()
	_ = s.cmd.Process.Signal(os.Interrupt)
	select {
	case <-s.done:
	case <-time.After(cliWait):
		_ = s.cmd.Process.Kill()
		<-s.done
		t.Errorf("dayplan-sync didn't stop within %s of an interrupt", cliWait)
	}
	return s.stdout.String(), s.stderr.String()
}

// client returns a generated client for the server pinning its printed fingerprint.
func (s *cliServer) client(token string) syncv1connect.SyncServiceClient {
	return harness.SyncClient("https://"+s.Addr, s.Fingerprint, token)
}

// wantSetupCodeFormat checks a printed setup code: base32 in hyphen-separated groups of four.
func wantSetupCodeFormat(t testing.TB, code string) {
	t.Helper()
	if !regexp.MustCompile(`^[A-Z2-7]{4}(-[A-Z2-7]{4})*(-[A-Z2-7]{1,4})?$`).MatchString(code) {
		t.Errorf("setup code %q is not base32 in hyphen-separated groups of four", code)
	}
}
