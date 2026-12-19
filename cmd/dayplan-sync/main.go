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

// Command dayplan-sync is the standalone sync worker (docs/adr/0030-sync-transport-and-pairing.md,
// docs/adr/0034-sync-worker.md): it serves the dayplan.sync.v1.SyncService over TLS for a home
// server or the cloud, and manages its devices from the command line:
//
//	dayplan-sync [--listen :7443] [--data DIR] [--debug]  serve the worker
//	dayplan-sync devices [--data DIR]                     list the paired devices
//	dayplan-sync revoke [--data DIR] <id>                 revoke a device
//	dayplan-sync setup-code [--data DIR]                  issue a new setup code while unregistered
//	dayplan-sync fingerprint [--data DIR]                 print the certificate fingerprint
//
// DIR defaults to $XDG_DATA_HOME/dayplan-sync, or ~/.local/share/dayplan-sync.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/nacx/dayplan/internal/syncworker"
)

// DefaultListen is the address the worker listens on when --listen is not given.
const DefaultListen = ":7443"

// usage is each command's synopsis for --help; serving lists every command.
var usage = map[string]string{
	"": `  dayplan-sync [--listen ADDR] [--data DIR] [--debug]  serve the sync worker
  dayplan-sync devices [--data DIR]                    list the paired devices
  dayplan-sync revoke [--data DIR] <id>                revoke a device (IDs from devices)
  dayplan-sync setup-code [--data DIR]                 issue a new setup code while no device is paired
  dayplan-sync fingerprint [--data DIR]                print the certificate fingerprint devices pin

Run "dayplan-sync <command> --help" for a command's flags.
`,
	"devices":     "  dayplan-sync devices [--data DIR]\n\nLists the paired devices: ID, name and pairing time, tab-separated.\n",
	"revoke":      "  dayplan-sync revoke [--data DIR] <id>\n\nRevokes a device; its token stops working at once (see devices for IDs).\n",
	"setup-code":  "  dayplan-sync setup-code [--data DIR]\n\nIssues a new setup code, replacing any earlier one, while no device is paired.\n",
	"fingerprint": "  dayplan-sync fingerprint [--data DIR]\n\nPrints the SHA-256 fingerprint of the worker's certificate.\n",
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	stop()
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
	default:
		_, _ = fmt.Fprintln(os.Stderr, "dayplan-sync:", err)
		os.Exit(1)
	}
}

// run is main without the process: args excludes the program name; env reads the environment.
func run(ctx context.Context, args []string, env func(string) string, stdout, stderr io.Writer) error {
	cmd := ""
	if len(args) > 0 {
		switch args[0] {
		case "devices", "revoke", "setup-code", "fingerprint":
			cmd, args = args[0], args[1:]
		}
	}
	fs := flag.NewFlagSet(strings.TrimSpace("dayplan-sync "+cmd), flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(fs.Output(), "Usage:\n%s\nFlags:\n", usage[cmd])
		fs.PrintDefaults()
	}
	data := fs.String("data", "", "data directory (default $XDG_DATA_HOME/dayplan-sync or ~/.local/share/dayplan-sync)")
	var listen *string
	var debug *bool
	if cmd == "" {
		listen = fs.String("listen", DefaultListen, "address to listen on")
		debug = fs.Bool("debug", false, "log at debug level")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir, err := dataDir(*data, env)
	if err != nil {
		return err
	}
	switch cmd {
	case "":
		if fs.NArg() > 0 {
			return fmt.Errorf("unknown command %q", fs.Arg(0))
		}
		return serve(ctx, dir, *listen, *debug, stdout, stderr)
	case "revoke":
		if fs.NArg() != 1 {
			return errors.New("usage: dayplan-sync revoke [--data DIR] <id>")
		}
		return revoke(ctx, dir, fs.Arg(0), stdout)
	default:
		if fs.NArg() > 0 {
			return fmt.Errorf("%s takes no arguments", cmd)
		}
	}
	switch cmd {
	case "devices":
		return devices(ctx, dir, stdout)
	case "setup-code":
		return setupCode(ctx, dir, stdout)
	default:
		return fingerprint(ctx, dir, stdout)
	}
}

// dataDir resolves the data directory: the flag, else $XDG_DATA_HOME/dayplan-sync, else
// $HOME/.local/share/dayplan-sync.
func dataDir(flagValue string, env func(string) string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	if x := env("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "dayplan-sync"), nil
	}
	if h := env("HOME"); h != "" {
		return filepath.Join(h, ".local", "share", "dayplan-sync"), nil
	}
	return "", errors.New("no data directory: set --data, XDG_DATA_HOME or HOME")
}

// serve runs the worker on dir until ctx ends: it logs the bound address, the data directory
// and the fingerprint to stderr, and prints the setup code to stdout while no device is
// registered.
func serve(ctx context.Context, dir, listen string, debug bool, stdout, stderr io.Writer) error {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	w, err := syncworker.Open(ctx, dir, syncworker.WithLogger(log))
	if err != nil {
		return err
	}
	defer func() { _ = w.Close() }()
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	mux := http.NewServeMux()
	mux.Handle(w.Handler())
	srv := &http.Server{
		Handler:           mux,
		TLSConfig:         w.TLSConfig(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelDebug),
	}
	log.Info("sync worker started", "addr", ln.Addr().String(), "data", dir, "fingerprint", w.Fingerprint())
	switch code, err := w.SetupCode(ctx); {
	case err == nil:
		_, _ = fmt.Fprintf(stdout, "setup code: %s\n", groupCode(code))
	case !errors.Is(err, syncworker.ErrRegistered):
		return errors.Join(err, ln.Close())
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ServeTLS(ln, "", "") }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return nil
	}
}

// groupCode formats a code for people: groups of four separated by hyphens (Pair ignores them).
func groupCode(code string) string {
	var b strings.Builder
	for i, r := range code {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// openWorker opens the worker on an existing dir for a subcommand, logging nothing: a
// subcommand never creates a data directory (a typo would otherwise make an empty worker).
func openWorker(ctx context.Context, dir string) (*syncworker.Worker, error) {
	if _, err := os.Stat(dir); err != nil { //nolint:gosec // the operator chooses the data directory
		return nil, fmt.Errorf("data directory: %w", err)
	}
	return syncworker.Open(ctx, dir)
}

// devices prints the paired devices: ID, name and pairing time (RFC 3339), tab-separated.
func devices(ctx context.Context, dir string, stdout io.Writer) error {
	w, err := openWorker(ctx, dir)
	if err != nil {
		return err
	}
	defer func() { _ = w.Close() }()
	ds, err := w.Devices(ctx)
	if err != nil {
		return err
	}
	for _, d := range ds {
		if _, err := fmt.Fprintf(stdout, "%s\t%s\t%s\n", d.ID, d.Name, d.PairedAt.UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return nil
}

// revoke revokes the device id.
func revoke(ctx context.Context, dir, id string, stdout io.Writer) error {
	w, err := openWorker(ctx, dir)
	if err != nil {
		return err
	}
	defer func() { _ = w.Close() }()
	if err := w.Revoke(ctx, id); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "revoked %s\n", id)
	return err
}

// setupCode prints a new setup code while no device is registered.
func setupCode(ctx context.Context, dir string, stdout io.Writer) error {
	w, err := openWorker(ctx, dir)
	if err != nil {
		return err
	}
	defer func() { _ = w.Close() }()
	code, err := w.SetupCode(ctx)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "setup code: %s\n", groupCode(code))
	return err
}

// fingerprint prints the worker certificate's fingerprint.
func fingerprint(ctx context.Context, dir string, stdout io.Writer) error {
	w, err := openWorker(ctx, dir)
	if err != nil {
		return err
	}
	defer func() { _ = w.Close() }()
	_, err = fmt.Fprintln(stdout, w.Fingerprint())
	return err
}
