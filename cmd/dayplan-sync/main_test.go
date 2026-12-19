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

package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/syncworker"
)

func TestDataDir(t *testing.T) {
	tests := []struct {
		name string
		flag string
		env  map[string]string
		want string
		err  bool
	}{
		{name: "flag wins", flag: "/srv/sync", env: map[string]string{"XDG_DATA_HOME": "/x", "HOME": "/h"}, want: "/srv/sync"},
		{name: "XDG_DATA_HOME", env: map[string]string{"XDG_DATA_HOME": "/x", "HOME": "/h"}, want: filepath.Join("/x", "dayplan-sync")},
		{name: "HOME fallback", env: map[string]string{"HOME": "/h"}, want: filepath.Join("/h", ".local", "share", "dayplan-sync")},
		{name: "nothing", err: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dataDir(tt.flag, func(k string) string { return tt.env[k] })
			if (err != nil) != tt.err {
				t.Fatalf("dataDir() error = %v, want error %v", err, tt.err)
			}
			if got != tt.want {
				t.Errorf("dataDir() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGroupCode(t *testing.T) {
	for in, want := range map[string]string{
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ": "ABCD-EFGH-IJKL-MNOP-QRST-UVWX-YZ",
		"ABCD":                       "ABCD",
		"":                           "",
	} {
		if got := groupCode(in); got != want {
			t.Errorf("groupCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSubcommands(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	env := func(string) string { return "" }
	call := func(args ...string) (string, error) {
		var out, errOut bytes.Buffer
		err := run(ctx, args, env, &out, &errOut)
		return out.String(), err
	}

	out, err := call("setup-code", "--data", dir)
	if err != nil || !strings.HasPrefix(out, "setup code: ") {
		t.Fatalf("setup-code = %q, %v", out, err)
	}
	if out, err = call("fingerprint", "--data", dir); err != nil || len(strings.TrimSpace(out)) != 64 {
		t.Fatalf("fingerprint = %q, %v", out, err)
	}
	if _, err := call("revoke", "--data", dir, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, syncworker.ErrNotFound) {
		t.Fatalf("revoke unknown = %v, want ErrNotFound", err)
	}

	w, err := syncworker.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := w.RegisterDevice(ctx, "laptop")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := call("setup-code", "--data", dir); !errors.Is(err, syncworker.ErrRegistered) {
		t.Fatalf("setup-code while registered = %v, want ErrRegistered", err)
	}
	if out, err = call("devices", "--data", dir); err != nil || !strings.HasPrefix(out, d.ID+"\tlaptop\t") {
		t.Fatalf("devices = %q, %v", out, err)
	}
	if out, err = call("revoke", "--data", dir, d.ID); err != nil || !strings.Contains(out, d.ID) {
		t.Fatalf("revoke = %q, %v", out, err)
	}

	for _, args := range [][]string{
		{"revoke", "--data", dir},
		{"devices", "--data", dir, "extra"},
		{"--data", dir, "bogus"},
		{"devices", "--listen", ":1"},
	} {
		if _, err := call(args...); err == nil {
			t.Errorf("run(%q) succeeded, want an error", args)
		}
	}
	if _, err := call("--help"); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("run(--help) = %v, want flag.ErrHelp", err)
	}
	if _, err := call("devices", "--data", filepath.Join(dir, "missing")); err == nil {
		t.Error("devices on a missing data directory succeeded")
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run(context.Background(), []string{"--help"}, func(string) string { return "" }, &out, &errOut)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("run(--help) = %v, want flag.ErrHelp (main exits 0 on it)", err)
	}
	help := errOut.String()
	for _, want := range []string{"dayplan-sync devices", "dayplan-sync revoke [--data DIR] <id>", "dayplan-sync setup-code", "dayplan-sync fingerprint", `(default ":7443")`} {
		if !strings.Contains(help, want) {
			t.Errorf("--help lacks %q:\n%s", want, help)
		}
	}
	if strings.Contains(help, "dayplan-sync :") {
		t.Errorf("--help has a stray space in its header:\n%s", help)
	}
}
