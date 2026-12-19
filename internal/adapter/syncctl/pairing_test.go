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
	"bytes"
	"context"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synclink"
)

const (
	fp   = "0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c4b5a69788796a5b4c3d2e1f0"
	code = "GEZDGNBVGY3TQOJQGEZDGNBVGY"
)

func encode(t *testing.T, l synclink.Link) string {
	t.Helper()
	s, err := l.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// joining records the pair request and stores a pairing like the real client.
func joining(r *rig) *syncclient.PairRequest {
	var got syncclient.PairRequest
	r.client.pair = func(req syncclient.PairRequest) (core.Pairing, error) {
		got = req
		p := core.Pairing{DeviceID: "d", Token: "t", Fingerprint: req.Fingerprint, URLs: req.URLs, Key: req.Key}
		r.settings.st = core.SyncState{Paired: true, Pairing: p}
		r.client.set(syncclient.Status{State: syncclient.StateSyncing, HasKey: req.Key != nil})
		return p, nil
	}
	return &got
}

func TestJoinWithAPairingLink(t *testing.T) {
	r := newRig()
	got := joining(r)
	key := bytes.Repeat([]byte{3}, core.KeyLen)
	s, err := r.c.Join(context.Background(), encode(t, synclink.Link{Kind: synclink.KindPair, Addresses: []string{"10.0.0.2", "https://h.example"}, Fingerprint: fp, Code: code, Key: key}))
	if err != nil {
		t.Fatal(err)
	}
	if s.Role != RoleJoined || !bytes.Equal(got.Key, key) || got.Code != code || got.Fingerprint != fp || got.Name != "Studio Mac" {
		t.Fatalf("status %+v, request %+v", s, *got)
	}
	if want := []string{"https://10.0.0.2:7443", "https://h.example"}; !slices.Equal(got.URLs, want) {
		t.Fatalf("URLs %v, want %v", got.URLs, want)
	}
	if r.client.kicks != 1 {
		t.Fatalf("%d kicks, want 1", r.client.kicks)
	}
}

func TestJoinWithASetupLinkCreatesAKey(t *testing.T) {
	r := newRig()
	got := joining(r)
	if _, err := r.c.Join(context.Background(), encode(t, synclink.Link{Kind: synclink.KindSetup, Addresses: []string{"10.0.0.2:7443"}, Fingerprint: fp, Code: code})); err != nil {
		t.Fatal(err)
	}
	if len(got.Key) != core.KeyLen || bytes.Equal(got.Key, make([]byte, core.KeyLen)) {
		t.Fatalf("key %x, want a new random key", got.Key)
	}
}

func TestJoinRefusals(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	if _, err := r.c.Join(ctx, "hello"); !errors.Is(err, synclink.ErrInvalid) {
		t.Fatalf("Join(text) = %v, want ErrInvalid", err)
	}
	r.client.pair = func(syncclient.PairRequest) (core.Pairing, error) { return core.Pairing{}, syncclient.ErrCodeRefused }
	link := encode(t, synclink.Link{Kind: synclink.KindPair, Addresses: []string{"h"}, Fingerprint: fp, Code: code})
	if _, err := r.c.Join(ctx, link); !errors.Is(err, syncclient.ErrCodeRefused) {
		t.Fatalf("Join refused = %v", err)
	}
	r.settings.st = core.SyncState{Paired: true}
	if _, err := r.c.Join(ctx, link); !errors.Is(err, ErrRole) {
		t.Fatalf("Join when joined = %v, want ErrRole", err)
	}
}

func TestCreatePairingLinkOnAHub(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	if _, err := r.c.CreatePairingLink(ctx); !errors.Is(err, ErrRole) {
		t.Fatalf("CreatePairingLink while off = %v, want ErrRole", err)
	}
	r.c.network = fakeNet{addrs: []netip.Addr{netip.MustParseAddr("192.168.1.2"), netip.MustParseAddr("100.64.1.1")}, host: "Studio-Mac"}
	if _, err := r.c.BecomeHub(ctx); err != nil {
		t.Fatal(err)
	}
	r.settings.hub.Addresses = []string{"m.example"}
	pl, err := r.c.CreatePairingLink(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"192.168.1.2:7443", "Studio-Mac.local:7443", "m.example:7443", "100.64.1.1:7443"}
	if !slices.Equal(pl.Addresses, want) || !pl.LANAddressFound || !pl.ExpiresAt.Equal(time.Unix(600, 0)) {
		t.Fatalf("link %+v", pl)
	}
	l, err := synclink.Parse(pl.Link)
	if err != nil || !bytes.Equal(l.Key, r.settings.st.Pairing.Key) || l.Code != code {
		t.Fatalf("parsed %+v, %v", l, err)
	}
	_ = r.hub.Stop()
	if _, err := r.c.CreatePairingLink(ctx); !errors.Is(err, ErrNotServing) {
		t.Fatalf("CreatePairingLink on a stopped hub = %v, want ErrNotServing", err)
	}
}

func TestCreatePairingLinkWhenJoined(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	r.settings.st = core.SyncState{Paired: true, Pairing: core.Pairing{Fingerprint: fp, URLs: []string{"https://10.0.0.2:7443"}}}
	r.client.code = func() (string, time.Time, error) { return code, time.Unix(900, 0), nil }
	pl, err := r.c.CreatePairingLink(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := synclink.Parse(pl.Link); l.Key != nil || !slices.Equal(l.Addresses, []string{"https://10.0.0.2:7443"}) || pl.LANAddressFound {
		t.Fatalf("link %+v / %+v", l, pl)
	}
	r.client.code = func() (string, time.Time, error) { return "", time.Time{}, syncclient.ErrUnauthorized }
	if _, err := r.c.CreatePairingLink(ctx); !errors.Is(err, ErrNotServing) {
		t.Fatalf("revoked = %v, want ErrNotServing", err)
	}
	r.settings.st.Progress.Unauthorized = true
	if _, err := r.c.CreatePairingLink(ctx); !errors.Is(err, ErrNotServing) {
		t.Fatalf("stored unauthorized = %v, want ErrNotServing", err)
	}
	r.settings.st.Progress.Unauthorized = false
	r.client.code = func() (string, time.Time, error) { return "", time.Time{}, syncclient.ErrUnreachable }
	if _, err := r.c.CreatePairingLink(ctx); !errors.Is(err, syncclient.ErrUnreachable) || strings.Contains(err.Error(), code) {
		t.Fatalf("unreachable = %v", err)
	}
}

func TestCreatePairingLinkWithNoAddress(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	r.c.network = fakeNet{} // no interface address, no Bonjour host name
	if _, err := r.c.BecomeHub(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.c.CreatePairingLink(ctx); !errors.Is(err, ErrNotServing) || errors.Is(err, synclink.ErrInvalid) {
		t.Fatalf("a link with no address = %v, want ErrNotServing (never invalid input)", err)
	}
}
