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

package harness

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

// The store satisfies the sync client's storage ports, as main wires them (it can't assert this
// itself: the store may not import adapters).
var (
	_ syncclient.Store    = (*sqlite.Store)(nil)
	_ syncclient.Pairings = (*sqlite.Store)(nil)
)

// DesktopHost is the host name the sync commands see in tests (the default device name).
const DesktopHost = "test-desktop"

// Fast client timings for tests; a Desktop's own options override them (e.g. the default
// backoff, syncclient.WithBackoff(syncclient.DefaultBackoffFloor, syncclient.DefaultBackoffCeiling)).
var desktopDefaults = []syncclient.Option{
	syncclient.WithPoll(50 * time.Millisecond),
	syncclient.WithDebounce(20 * time.Millisecond),
	syncclient.WithBackoff(20*time.Millisecond, 500*time.Millisecond),
}

// Desktop is one desktop install with sync: a Replica (own SQLite file, replica ID, settable
// clock) and a real sync client on its core and store, wired as main wires them. The client does
// nothing until Start or SyncOnce; pairing goes through the `dayplan sync` commands (Pair), run
// on a second connection to the same file, as another process would.
type Desktop struct {
	*Replica
	opts    []syncclient.Option
	client  *syncclient.Client
	running bool
	logs    *LogBuffer
}

// NewDesktop returns a desktop whose clock starts at start, with the client options added to the
// fast test defaults.
func NewDesktop(t testing.TB, start time.Time, opts ...syncclient.Option) *Desktop {
	t.Helper()
	return NewDesktopWith(t, start, nil, opts...)
}

// NewDesktopWith is NewDesktop with core options for its replica, e.g.
// core.WithReminderCheck(time.Millisecond) for reminder delivery after a Clock.Set. The
// desktop's core asks its sync client before delivering a late reminder, as the app's does
// (docs/adr/0037-late-reminder-hold.md).
func NewDesktopWith(t testing.TB, start time.Time, coreOpts []core.Option, opts ...syncclient.Option) *Desktop {
	t.Helper()
	d := &Desktop{Replica: NewReplicaWith(t, start, coreOpts...), opts: opts, logs: &LogBuffer{}}
	d.newClient()
	t.Cleanup(func() { d.client.Stop() })
	return d
}

func (d *Desktop) newClient() {
	opts := append([]syncclient.Option{
		syncclient.WithLogger(slog.New(slog.NewTextHandler(d.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))),
		syncclient.WithClock(d.Clock),
	}, desktopDefaults...)
	d.client = syncclient.New(d.Planner(), d.Store(), append(opts, d.opts...)...)
	d.Planner().UseSyncer(d.client)
}

// Client returns the desktop's current sync client (a new one after Restart).
func (d *Desktop) Client() *syncclient.Client { return d.client }

// Start starts continuous syncing.
func (d *Desktop) Start() {
	d.running = true
	d.client.Start()
}

// Stop stops continuous syncing.
func (d *Desktop) Stop() {
	d.running = false
	d.client.Stop()
}

// SyncOnce runs one sync pass.
func (d *Desktop) SyncOnce() error { return d.client.SyncOnce(context.Background()) }

// Status returns the client's status.
func (d *Desktop) Status() syncclient.Status { return d.client.Status() }

// Logs returns everything the desktop's sync client logged.
func (d *Desktop) Logs() string { return d.logs.String() }

// Restart stops the client, relaunches the app on the same file (store, core) and makes a new
// client, started again if it was running: an app quit and reopened.
func (d *Desktop) Restart(t testing.TB) {
	t.Helper()
	running := d.running
	d.client.Stop()
	d.Stack.Restart(t)
	d.newClient()
	if running {
		d.client.Start()
	}
}

// Pair runs `dayplan sync pair --url <stack> --fingerprint <stack's> --code <code>` (plus args)
// against the desktop's database and fails the test unless it exits 0.
func (d *Desktop) Pair(t testing.TB, s *SyncStack, code string, args ...string) CommandResult {
	t.Helper()
	r := RunSync(t, d.Path(), "", append([]string{"pair", "--url", s.URL(), "--fingerprint", s.Worker().Fingerprint(), "--code", code}, args...)...)
	if r.Code != 0 {
		t.Fatalf("dayplan sync pair: exit %d\nstdout: %s\nstderr: %s", r.Code, r.Stdout, r.Stderr)
	}
	return r
}

// CommandResult is the outcome of a `dayplan sync` command.
type CommandResult struct {
	Code           int
	Stdout, Stderr string
}

// RunSync runs `dayplan sync <args>` against the database at path, opened on its own
// connection as the CLI's process would, with stdin as standard input and DesktopHost as the
// host name.
func RunSync(t testing.TB, path, stdin string, args ...string) CommandResult {
	t.Helper()
	var stdout, stderr bytes.Buffer
	env := syncclient.Env{
		Open: func(ctx context.Context) (syncclient.Pairings, func() error, error) {
			s, err := sqlite.Open(ctx, path)
			if err != nil {
				return nil, nil, err
			}
			return s, s.Close, nil
		},
		Stdin:    strings.NewReader(stdin),
		Stdout:   &stdout,
		Stderr:   &stderr,
		Hostname: func() (string, error) { return DesktopHost, nil },
		Now:      time.Now,
	}
	code := syncclient.RunCommand(context.Background(), args, env)
	return CommandResult{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}
}
