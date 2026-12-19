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
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

// DefaultListen is the address the worker listens on when --listen is not given.
const DefaultListen = ":7443"

var errNotImplemented = errors.New("not implemented")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	stop()
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(os.Stderr, "dayplan-sync:", err)
		}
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
	fs := flag.NewFlagSet("dayplan-sync "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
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

func serve(_ context.Context, _, _ string, _ bool, _, _ io.Writer) error { return errNotImplemented }

func devices(_ context.Context, _ string, _ io.Writer) error { return errNotImplemented }

func revoke(_ context.Context, _, _ string, _ io.Writer) error { return errNotImplemented }

func setupCode(_ context.Context, _ string, _ io.Writer) error { return errNotImplemented }

func fingerprint(_ context.Context, _ string, _ io.Writer) error { return errNotImplemented }
