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

package syncctl

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/synchub"
)

func hubRig(t *testing.T) *rig {
	t.Helper()
	r := newRig()
	if _, err := r.c.BecomeHub(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSetPort(t *testing.T) {
	ctx := context.Background()
	r := hubRig(t)
	if _, err := r.c.SetPort(ctx, 7443); err != nil || len(r.hub.started) != 1 {
		t.Fatalf("the same port: %v, started %v", err, r.hub.started)
	}
	s, err := r.c.SetPort(ctx, 9443)
	if err != nil || s.Hub.Port != 9443 || !s.Hub.Serving || !slices.Equal(r.settings.st.Pairing.URLs, []string{"https://127.0.0.1:9443"}) {
		t.Fatalf("SetPort(9443): %v, %+v, URLs %v", err, s.Hub, r.settings.st.Pairing.URLs)
	}
	r.hub.taken[9444] = true
	s, err = r.c.SetPort(ctx, 9444)
	if err != nil || s.Hub.Port != 9444 || s.Hub.Serving || s.Hub.ListenError == "" || r.settings.hub.Port != 9444 {
		t.Fatalf("a busy port: %v, %+v", err, s.Hub)
	}
	delete(r.hub.taken, 9444)
	if s, _ := r.c.SetPort(ctx, 9444); !s.Hub.Serving {
		t.Fatalf("setting the busy port again once free didn't retry: %+v", s.Hub)
	}
	for _, p := range []int{0, 1023, 65536} {
		if _, err := r.c.SetPort(ctx, p); !errors.Is(err, ErrInvalid) {
			t.Errorf("SetPort(%d) = %v, want ErrInvalid", p, err)
		}
	}
}

func TestHubSettingsNeedAHub(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	for name, call := range map[string]func() error{
		"SetPort":      func() error { _, err := r.c.SetPort(ctx, 9000); return err },
		"SetAddresses": func() error { _, err := r.c.SetAddresses(ctx, nil); return err },
		"StopHub":      func() error { _, err := r.c.StopHub(ctx); return err },
		"StartHub":     func() error { _, err := r.c.StartHub(ctx); return err },
		"Devices":      func() error { _, err := r.c.Devices(ctx); return err },
		"Revoke":       func() error { return r.c.Revoke(ctx, "x") },
	} {
		if err := call(); !errors.Is(err, ErrRole) {
			t.Errorf("%s while off = %v, want ErrRole", name, err)
		}
	}
}

func TestSetAddresses(t *testing.T) {
	ctx := context.Background()
	r := hubRig(t)
	want := []string{"a.example", "https://b.example:8443"}
	if s, err := r.c.SetAddresses(ctx, want); err != nil || !slices.Equal(s.Hub.Addresses, want) {
		t.Fatalf("SetAddresses: %v, %+v", err, s.Hub)
	}
	for _, bad := range [][]string{{"http://x"}, {"a b"}, {"a.example", "a.example"}, slices.Repeat([]string{"h"}, 11)} {
		if _, err := r.c.SetAddresses(ctx, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("SetAddresses(%q) = %v, want ErrInvalid", bad, err)
		}
	}
	if !slices.Equal(r.settings.hub.Addresses, want) {
		t.Fatalf("a refused change was stored: %v", r.settings.hub.Addresses)
	}
}

func TestStopAndStartHub(t *testing.T) {
	ctx := context.Background()
	r := hubRig(t)
	s, err := r.c.StopHub(ctx)
	if err != nil || !s.Hub.Stopped || s.Hub.Serving || !r.settings.hub.Stopped {
		t.Fatalf("StopHub: %v, %+v", err, s.Hub)
	}
	if _, err := r.c.StopHub(ctx); err != nil {
		t.Fatalf("StopHub again: %v", err)
	}
	s, err = r.c.StartHub(ctx)
	if err != nil || s.Hub.Stopped || !s.Hub.Serving {
		t.Fatalf("StartHub: %v, %+v", err, s.Hub)
	}
	n := len(r.hub.started)
	if _, err := r.c.StartHub(ctx); err != nil || len(r.hub.started) != n {
		t.Fatalf("StartHub on a running hub restarted it: %v, %v", err, r.hub.started)
	}
}

func TestReset(t *testing.T) {
	ctx := context.Background()
	r := hubRig(t)
	s, err := r.c.Reset(ctx)
	if err != nil || s.Role != RoleOff || !r.hub.closed || r.removes != 2 || r.settings.hub.Enabled || r.settings.st.Paired {
		t.Fatalf("Reset: %v, %+v, closed %v, removes %d", err, s, r.hub.closed, r.removes)
	}
	if _, err := r.c.Reset(ctx); err != nil || r.removes != 2 {
		t.Fatalf("Reset while off: %v, removes %d", err, r.removes)
	}
}

func TestDevicesAndRevoke(t *testing.T) {
	ctx := context.Background()
	r := hubRig(t)
	me := r.hub.devices[0].ID
	r.hub.devices = append([]synchub.Device{
		{ID: "b", Name: "late", PairedAt: time.Unix(5, 0)},
		{ID: "a", Name: "early", PairedAt: time.Unix(2, 0)},
		{ID: "c", Name: "early too", PairedAt: time.Unix(2, 0)},
	}, r.hub.devices...)
	ds, err := r.c.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, d := range ds {
		ids = append(ids, d.ID)
	}
	if want := []string{me, "a", "c", "b"}; !slices.Equal(ids, want) || !ds[0].ThisDevice || ds[1].ThisDevice {
		t.Fatalf("order %v, want %v", ids, want)
	}
	if err := r.c.Revoke(ctx, me); !errors.Is(err, ErrThisDevice) {
		t.Fatalf("Revoke(this Mac) = %v", err)
	}
	if err := r.c.Revoke(ctx, "nope"); !errors.Is(err, synchub.ErrNotFound) {
		t.Fatalf("Revoke(unknown) = %v", err)
	}
	if err := r.c.Revoke(ctx, "a"); err != nil {
		t.Fatal(err)
	}
}
