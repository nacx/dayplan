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
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
)

// fakePairings is an in-memory Pairings.
type fakePairings struct {
	st      core.SyncState
	pending int
	paired  []core.Pairing
}

func (f *fakePairings) PendingWrites(context.Context) (int, error)        { return f.pending, nil }
func (f *fakePairings) SyncState(context.Context) (core.SyncState, error) { return f.st, nil }

func (f *fakePairings) Pair(_ context.Context, p core.Pairing) error {
	f.paired = append(f.paired, p)
	f.st = core.SyncState{Paired: true, Pairing: p}
	return nil
}

func (f *fakePairings) Unpair(context.Context) error {
	f.st = core.SyncState{}
	return nil
}

// run runs a command on f and returns its exit code, stdout and stderr.
func run(f *fakePairings, stdin string, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	env := Env{
		Open:     func(context.Context) (Pairings, func() error, error) { return f, func() error { return nil }, nil },
		Stdin:    strings.NewReader(stdin),
		Stdout:   &out,
		Stderr:   &errOut,
		Hostname: func() (string, error) { return "host", nil },
		Now:      time.Now,
	}
	code := RunCommand(context.Background(), args, env)
	return code, out.String(), errOut.String()
}

func TestRunCommandUsage(t *testing.T) {
	fp := strings.Repeat("ab", 32)
	tests := []struct {
		name string
		args []string
		code int
		in   string // a substring of stderr
	}{
		{"no command", nil, 2, "dayplan sync pair"},
		{"unknown command", []string{"sync"}, 2, "dayplan sync status"},
		{"help", []string{"-h"}, 0, ""},
		{"pair help", []string{"pair", "-h"}, 0, "--fingerprint HEX"},
		{"pair without URL", []string{"pair", "--fingerprint", fp, "--code", "x"}, 2, "--url is required"},
		{"pair without fingerprint", []string{"pair", "--url", "https://w", "--code", "x"}, 2, "--fingerprint is required"},
		{"pair with a short fingerprint", []string{"pair", "--url", "https://w", "--fingerprint", "abcd", "--code", "x"}, 2, "64 hex digits"},
		{"pair with an argument", []string{"pair", "--url", "https://w", "--fingerprint", fp, "extra"}, 2, `unexpected argument "extra"`},
		{"pair with an unknown flag", []string{"pair", "--bogus"}, 2, "bogus"},
		{"status with an argument", []string{"status", "x"}, 2, "unexpected argument"},
		{"unpair help", []string{"unpair", "-h"}, 0, "Forgets the pairing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakePairings{}
			code, _, stderr := run(f, "", tt.args...)
			if code != tt.code || !strings.Contains(stderr, tt.in) {
				t.Errorf("exit %d, stderr %q; want exit %d and %q", code, stderr, tt.code, tt.in)
			}
			if len(f.paired) > 0 {
				t.Errorf("a usage error stored a pairing: %+v", f.paired)
			}
		})
	}
}

// Invalid names and codes are refused before anything is sent (no URL is dialled).
func TestPairValidatesRequest(t *testing.T) {
	fp := strings.Repeat("ab", 32)
	tests := []struct {
		name string
		args []string
		in   string
		want string
	}{
		{"empty code from stdin", nil, "\n", "invalid code"},
		{"long code", []string{"--code", strings.Repeat("A", 65)}, "", "invalid code"},
		{"control character in name", []string{"--code", "abc", "--name", "a\tb"}, "", "invalid device name"},
		{"long name", []string{"--code", "abc", "--name", strings.Repeat("n", 65)}, "", "invalid device name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A URL nobody can reach: validation must fail before it is tried.
			args := append([]string{"pair", "--url", "https://invalid.invalid", "--fingerprint", fp}, tt.args...)
			code, _, stderr := run(&fakePairings{}, tt.in, args...)
			if code != 1 || !strings.Contains(stderr, tt.want) || strings.Contains(stderr, "unreachable") {
				t.Errorf("exit %d, stderr %q; want exit 1 with %q", code, stderr, tt.want)
			}
		})
	}
}

func TestDeviceName(t *testing.T) {
	tests := []struct {
		host string
		err  error
		want string
	}{
		{"mac.local", nil, "mac.local"},
		{"  padded\t", nil, "padded"},
		{"a\x00b\x1fc", nil, "abc"},
		{strings.Repeat("é", 70), nil, strings.Repeat("é", 64)},
		{"", nil, "localhost"},
		{"x", errors.New("no host"), "localhost"},
	}
	for _, tt := range tests {
		got := deviceName(func() (string, error) { return tt.host, tt.err })
		if got != tt.want {
			t.Errorf("deviceName(%q, %v) = %q, want %q", tt.host, tt.err, got, tt.want)
		}
	}
}

func TestStatusOutput(t *testing.T) {
	success := time.Date(2026, 12, 19, 10, 0, 0, 0, time.Local)
	paired := core.Pairing{DeviceID: "dev-1", Token: "secret-token", Fingerprint: strings.Repeat("ab", 32), URLs: []string{"https://a", "https://b"}}
	tests := []struct {
		name string
		st   core.SyncState
		want []string
	}{
		{"unpaired", core.SyncState{}, []string{"paired: no\n"}},
		{"never synced", core.SyncState{Paired: true, Pairing: paired}, []string{
			"paired: yes", "state: syncing", "worker: https://a, https://b", "device: dev-1",
			"fingerprint: " + paired.Fingerprint, "last sync: never", "last error: none", "pending: 4", "cursor: 0", "skipped: 0",
		}},
		{"offline", core.SyncState{Paired: true, Pairing: paired, Progress: core.SyncProgress{
			Cursor: 9, LastSuccess: success, LastError: "worker unreachable", LastErrorAt: success.Add(time.Minute), Skipped: 2,
		}}, []string{"state: offline (retrying)", "last sync: " + success.Format(time.RFC3339), "last error: worker unreachable (" + success.Add(time.Minute).Format(time.RFC3339) + ")", "cursor: 9", "skipped: 2"}},
		{"recovered", core.SyncState{Paired: true, Pairing: paired, Progress: core.SyncProgress{
			LastSuccess: success.Add(time.Hour), LastError: "old", LastErrorAt: success,
		}}, []string{"state: syncing"}},
		{"unauthorized", core.SyncState{Paired: true, Pairing: paired, Progress: core.SyncProgress{Unauthorized: true}}, []string{"state: not authorized"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out, _ := run(&fakePairings{st: tt.st, pending: 4}, "", "status")
			if code != 0 {
				t.Fatalf("exit %d", code)
			}
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("status output lacks %q:\n%s", w, out)
				}
			}
			if strings.Contains(out, "secret-token") {
				t.Errorf("status printed the token:\n%s", out)
			}
		})
	}
}

func TestUnpairOutput(t *testing.T) {
	f := &fakePairings{st: core.SyncState{Paired: true, Pairing: core.Pairing{URLs: []string{"https://a"}}}}
	if code, out, _ := run(f, "", "unpair"); code != 0 || !strings.Contains(out, "unpaired from https://a") || f.st.Paired {
		t.Errorf("unpair: exit %d, %q, still paired %v", code, out, f.st.Paired)
	}
	if code, out, _ := run(f, "", "unpair"); code != 0 || !strings.Contains(out, "not paired") {
		t.Errorf("unpair while unpaired: exit %d, %q", code, out)
	}
}

// A worker URL that isn't https is a usage error: nothing is dialled (a listener at that address
// receives no connection) and nothing is stored.
func TestPairRefusesNonHTTPSURLs(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	var accepted atomic.Int32
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			accepted.Add(1)
			_ = c.Close()
		}
	}()
	fp := strings.Repeat("ab", 32)
	addr := ln.Addr().String()
	for _, u := range []string{"http://" + addr, addr, "https://user:pw@" + addr, "https://" + addr + "?x=1", "https://" + addr + "#f", "https://"} {
		f := &fakePairings{}
		code, _, stderr := run(f, "", "pair", "--url", u, "--fingerprint", fp, "--code", "abc")
		if code != 2 || !strings.Contains(stderr, "-url") || !strings.Contains(stderr, "https://") {
			t.Errorf("pair --url %q: exit %d, stderr %q; want a usage error naming the flag", u, code, stderr)
		}
		if len(f.paired) > 0 {
			t.Errorf("pair --url %q stored a pairing", u)
		}
	}
	time.Sleep(20 * time.Millisecond)
	if n := accepted.Load(); n != 0 {
		t.Errorf("the listener accepted %d connections, want none", n)
	}
}

func TestMessageNamesTheHub(t *testing.T) {
	err := fmt.Errorf("pair: %w", core.ErrHub)
	if got := message(err); got != "this Mac is the sync hub; reset sync in the app first" {
		t.Fatalf("message = %q", got)
	}
}

func TestDeviceNameFallback(t *testing.T) {
	for in, want := range map[string]string{"Studio Mac": "Studio Mac", "  \x07 ": "This Mac", "": "This Mac", "a\nb": "ab", "bad\xffname": "badname"} {
		if got := DeviceName(in, "This Mac"); got != want {
			t.Errorf("DeviceName(%q) = %q, want %q", in, got, want)
		}
	}
}
