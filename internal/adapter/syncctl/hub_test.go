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
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
)

func TestBecomeHub(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	s, err := r.c.BecomeHub(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if s.Role != RoleHub || s.Hub == nil || !s.Hub.Serving || s.Hub.Port != 7443 {
		t.Fatalf("status %+v / hub %+v", s, s.Hub)
	}
	p := r.settings.st.Pairing
	if len(p.Key) != core.KeyLen || p.Fingerprint != "ab" || len(p.URLs) != 1 || p.URLs[0] != "https://127.0.0.1:7443" {
		t.Fatalf("stored pairing %+v", p)
	}
	if r.hub.devices[0].Name != "Studio Mac" || r.removes != 1 || r.client.kicks != 1 {
		t.Fatalf("device %+v, removes %d, kicks %d", r.hub.devices, r.removes, r.client.kicks)
	}
	if _, err := r.c.BecomeHub(ctx); !errors.Is(err, ErrRole) {
		t.Fatalf("BecomeHub on a hub = %v, want ErrRole", err)
	}
}

func TestBecomeHubRefusedWhenJoined(t *testing.T) {
	r := newRig()
	r.settings.st = core.SyncState{Paired: true}
	if _, err := r.c.BecomeHub(context.Background()); !errors.Is(err, ErrRole) {
		t.Fatalf("BecomeHub when joined = %v, want ErrRole", err)
	}
	if r.opens != 0 {
		t.Fatal("a refused BecomeHub opened a hub")
	}
}

func TestBecomeHubUndoesAFailedStore(t *testing.T) {
	r := newRig()
	r.settings.fail = errors.New("disk full")
	if _, err := r.c.BecomeHub(context.Background()); err == nil {
		t.Fatal("BecomeHub succeeded past a store failure")
	}
	if !r.hub.closed || r.removes != 2 || r.settings.hub.Enabled {
		t.Fatalf("closed %v, removes %d, hub %+v: the attempt wasn't undone", r.hub.closed, r.removes, r.settings.hub)
	}
}

func TestBecomeHubOnATakenPortStillBecomesTheHub(t *testing.T) {
	r := newRig()
	r.hub.taken[7443] = true
	s, err := r.c.BecomeHub(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.Role != RoleHub || s.Hub.Serving || s.Hub.ListenError != "address already in use" || !s.Attention {
		t.Fatalf("status %+v / hub %+v", s, s.Hub)
	}
}

func TestStartOpensTheHubOnlyWhenConfigured(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	if err := r.c.Start(ctx); err != nil || r.opens != 0 {
		t.Fatalf("Start while off: %v, opens %d", err, r.opens)
	}
	r.settings.hub = core.HubConfig{Enabled: true, Port: 9000, Stopped: true}
	if err := r.c.Start(ctx); err != nil || r.opens != 1 || len(r.hub.started) != 0 {
		t.Fatalf("Start on a stopped hub: %v, opens %d, started %v", err, r.opens, r.hub.started)
	}
	r.settings.hub.Stopped = false
	if err := r.c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.c.Start(ctx); err != nil || len(r.hub.started) != 1 || r.hub.started[0] != 9000 {
		t.Fatalf("Start on a hub: %v, started %v", err, r.hub.started)
	}
}

func TestStatusRoles(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	if s, _ := r.c.Status(ctx); s.Role != RoleOff || s.State != syncclient.StateUnpaired || s.Hub != nil {
		t.Fatalf("off: %+v", s)
	}
	r.client.set(syncclient.Status{State: syncclient.StateSyncing, LastSuccessMs: t0.UnixMilli(), PairedAtMs: t0.UnixMilli(), HasKey: true, Pending: 2})
	s, _ := r.c.Status(ctx)
	if s.Role != RoleJoined || !s.LastSuccess.Equal(t0) || !s.PairedAt.Equal(t0) || s.Pending != 2 || !s.HasKey || s.Attention {
		t.Fatalf("joined: %+v", s)
	}
}

func TestAttention(t *testing.T) {
	ctx := context.Background()
	failing := syncclient.Status{
		State: syncclient.StateOffline, LastSuccessMs: t0.UnixMilli(), PairedAtMs: t0.Add(-time.Hour).UnixMilli(),
		LastError: "worker unreachable: connection refused", LastErrorMs: t0.Add(time.Minute).UnixMilli(),
	}
	tests := []struct {
		name   string
		status syncclient.Status
		now    time.Time
		want   bool
		reason string
	}{
		{"offline for 23 h", failing, t0.Add(23 * time.Hour), false, "Couldn't reach the hub"},
		{"offline for exactly a day", failing, t0.Add(AttentionAfter), false, "Couldn't reach the hub"},
		{"offline for a day and a minute", failing, t0.Add(AttentionAfter + time.Minute), true, "Couldn't reach the hub"},
		{"never synced, paired over a day ago", syncclient.Status{State: syncclient.StateOffline, PairedAtMs: t0.UnixMilli(), LastError: "worker unreachable: x", LastErrorMs: t0.UnixMilli()}, t0.Add(25 * time.Hour), true, "Couldn't reach the hub"},
		{"removed", syncclient.Status{State: syncclient.StateUnauthorized, LastError: "device not authorized"}, t0, true, "This device was removed from sync"},
		{"syncing long ago is fine", syncclient.Status{State: syncclient.StateSyncing, LastSuccessMs: t0.UnixMilli()}, t0.Add(48 * time.Hour), false, ""},
		{"certificate changed", syncclient.Status{State: syncclient.StateOffline, LastSuccessMs: t0.UnixMilli(), LastError: "certificate fingerprint mismatch", LastErrorMs: t0.UnixMilli()}, t0, false, "The hub's certificate changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.client.set(tt.status)
			r.clock.set(tt.now)
			s, err := r.c.Status(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if s.Attention != tt.want || s.LastError != tt.reason {
				t.Fatalf("attention %v (%q), want %v (%q)", s.Attention, s.LastError, tt.want, tt.reason)
			}
			if tt.status.State == syncclient.StateOffline && !s.FailingSince.Equal(time.UnixMilli(tt.status.LastErrorMs)) {
				t.Fatalf("failing since %v", s.FailingSince)
			}
		})
	}
}

func TestHubFailuresDrawAttentionOnlyForTheListener(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	if _, err := r.c.BecomeHub(ctx); err != nil {
		t.Fatal(err)
	}
	// The hub's own replica can't reach a stopped hub: quiet.
	r.settings.hub.Stopped = true
	_ = r.hub.Stop()
	r.client.set(syncclient.Status{State: syncclient.StateOffline, LastSuccessMs: t0.UnixMilli(), LastError: "worker unreachable: x", LastErrorMs: t0.UnixMilli()})
	r.clock.set(t0.Add(72 * time.Hour))
	if s, _ := r.c.Status(ctx); s.Attention || !s.Hub.Stopped || s.Hub.Serving {
		t.Fatalf("stopped hub: %+v / %+v", s, s.Hub)
	}
}

func TestWatchStatusSendsChanges(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := newRig(WithStatusPoll(time.Hour)) // only commands wake it
	ch := r.c.WatchStatus(ctx)
	first := <-ch
	if first.Role != RoleOff {
		t.Fatalf("first status %+v", first)
	}
	if _, err := r.c.BecomeHub(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case s := <-ch:
		if s.Role != RoleHub {
			t.Fatalf("after BecomeHub: %+v", s)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no status after a command")
	}
	cancel()
	for range ch {
	}
}

func TestDeviceName(t *testing.T) {
	for in, want := range map[string]string{"Studio Mac": "Studio Mac", "  \x07 ": "This Mac", "": "This Mac", "a\nb": "ab"} {
		if got := deviceName(in); got != want {
			t.Errorf("deviceName(%q) = %q, want %q", in, got, want)
		}
	}
}
