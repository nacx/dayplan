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

package androidsync_test

import (
	"bytes"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// AC-3: a phone with local tasks (one collapsed) that pairs with a worker holding other tasks
// pushes its tasks to a second replica and receives that replica's, within 10 s.
func TestAC3_PairingPushesThePhonesData(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	desktop := harness.NewDesktop(t, harness.Now)
	desktop.Pair(t, st, setupCode(t, st))
	remote := harness.Add(t, desktop.Stack.Client(), me, "From the desktop", today())
	desktop.Start()
	t.Cleanup(desktop.Stop)

	c := open(t)
	parent := add(t, c, "Phone parent", nil)
	child := addSub(t, c, "Phone child", parent.GetId())
	setCollapsed(t, c, parent.GetId(), true)
	other := add(t, c, "Phone task", nil)

	join(t, c, pairingLink(t, st))
	c.StartSync()
	t.Cleanup(c.StopSync)

	eventually(t, 10*time.Second, "the second replica sees the phone's tasks", func() bool {
		s := harness.SnapshotRange(t, desktop.Stack.Client(), today(), today(), 0)
		p, ch, o := s.Find(parent.GetId()), s.Find(child.GetId()), s.Find(other.GetId())
		return p != nil && p.GetCollapsed() && ch != nil && ch.GetParentId() == parent.GetId() && o != nil
	})
	eventually(t, 10*time.Second, "the phone sees the second replica's task", func() bool {
		return find(on(t, c, today()), remote.GetId()) != nil
	})
}

// AC-8 (Go part): ParseLink describes a pasted or tapped pairing link (surrounding whitespace
// ignored) by its kind and the addresses the client will try, in the link's order, without its
// code or sync key; anything else, or a link over 4096 bytes, is not a dayplan link.
func TestAC8_ParseLinkShowsTheLinksAddresses(t *testing.T) {
	t.Parallel()
	key := []byte(strings.Repeat("k", synclink.KeyLen))
	fp := strings.Repeat("ab", 32)
	codeOf := func(b byte) string {
		return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(bytes.Repeat([]byte{b}, 16))
	}
	pairCode, setupOnlyCode := codeOf(1), codeOf(2)
	addrs := []string{"192.168.1.20:7443", "studio.local:7443", "100.101.102.103:7443"}
	pair, err := synclink.Link{Kind: synclink.KindPair, Addresses: addrs, Fingerprint: fp, Code: pairCode, Key: key}.Encode()
	if err != nil {
		t.Fatalf("fixture: encode the pairing link: %v", err)
	}
	setup, err := synclink.Link{Kind: synclink.KindSetup, Addresses: addrs[:1], Fingerprint: fp, Code: setupOnlyCode}.Encode()
	if err != nil {
		t.Fatalf("fixture: encode the setup link: %v", err)
	}

	t.Run("pairing link", func(t *testing.T) {
		info, err := bridge.ParseLink("  \n" + pair + "\t \n")
		if err != nil {
			t.Fatalf("ParseLink(pairing link): %v", err)
		}
		if info.Kind != "pair" {
			t.Errorf("kind %q, want %q", info.Kind, "pair")
		}
		lines := strings.Split(strings.TrimSpace(info.Addresses), "\n")
		if len(lines) != len(addrs) {
			t.Fatalf("addresses %q, want %d lines for %q", info.Addresses, len(addrs), addrs)
		}
		for i, a := range addrs {
			if !strings.Contains(lines[i], a) {
				t.Errorf("address line %d is %q, want it to name %s (the link's order)", i, lines[i], a)
			}
		}
		shown := fmt.Sprintf("%+v", *info)
		for name, secret := range map[string]string{
			"code": pairCode, "key (raw)": string(key), "key (hex)": hex.EncodeToString(key),
			"key (base64url)": base64.RawURLEncoding.EncodeToString(key), "key (base64)": base64.StdEncoding.EncodeToString(key),
		} {
			if strings.Contains(shown, secret) {
				t.Errorf("the link info %s carries the link's %s", shown, name)
			}
		}
	})

	t.Run("setup link", func(t *testing.T) {
		info, err := bridge.ParseLink(setup)
		if err != nil {
			t.Fatalf("ParseLink(setup link): %v", err)
		}
		if info.Kind != "setup" || !strings.Contains(info.Addresses, addrs[0]) {
			t.Errorf("setup link info %+v, want kind setup naming %s", *info, addrs[0])
		}
	})

	t.Run("not a link", func(t *testing.T) {
		for name, text := range map[string]string{
			"web URL":     "https://example.com/pair?code=ABC",
			"plain text":  "hello",
			"empty":       "  ",
			"over 4096 B": pair + "&x=" + strings.Repeat("a", synclink.MaxLen),
		} {
			info, err := bridge.ParseLink(text)
			wantErr(t, "ParseLink("+name+")", err, bridge.ErrNotALinkMessage)
			if info != nil {
				t.Errorf("ParseLink(%s) returned %+v with the error", name, *info)
			}
		}
	})
}

// AC-10: a standalone worker's setup link pasted (with whitespace) on an unpaired phone with
// local tasks pairs it as the worker's first device, holding a sync key, and the tasks reach the
// worker within 10 s.
func TestAC10_SetupLinkMakesThePhoneTheFirstDevice(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	if ds, err := st.Worker().Devices(t.Context()); err != nil || len(ds) != 0 {
		t.Fatalf("fixture: the worker has devices %v (%v), want none", ds, err)
	}
	c := open(t)
	local := add(t, c, "Before pairing", nil)
	text := setupLink(t, st)
	if info, err := bridge.ParseLink(text); err != nil || info.Kind != "setup" {
		t.Errorf("ParseLink(setup link) = %+v, %v; want kind setup", info, err)
	}

	s := join(t, c, " \n"+text+"\n ")
	if s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_JOINED || !s.GetHasKey() {
		t.Errorf("after joining with the setup link: role %v, has key %v; want joined holding a key", s.GetRole(), s.GetHasKey())
	}
	c.StartSync()
	t.Cleanup(c.StopSync)

	ds, err := st.Worker().Devices(t.Context())
	if err != nil || len(ds) != 1 || ds[0].Name != deviceName {
		t.Errorf("the worker's devices are %v (%v), want only %q", ds, err, deviceName)
	}
	_, observer := st.Register(t, "observer")
	eventually(t, 10*time.Second, "the phone's task reaches the worker", func() bool {
		return pullsEntity(t, st, observer, local.GetId())
	})
	if !syncStatus(t, c).GetHasKey() {
		t.Error("the phone doesn't hold a sync key")
	}
}

// AC-11 (Go part): JoinWorker refuses (a) text that isn't a dayplan link (or is over 4096 bytes)
// with INVALID_ARGUMENT, (b) a used code with PERMISSION_DENIED, (c) a link whose addresses don't
// answer and (d) a link whose fingerprint doesn't match the worker with UNAVAILABLE; the phone
// stays unpaired after each.
func TestAC11_JoinFailuresCarryTheirCodes(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	desktop := harness.NewDesktop(t, harness.Now)
	desktop.Pair(t, st, setupCode(t, st))

	used := pairingLink(t, st)
	join(t, open(t), used) // another phone takes the code

	closed, err := syncfake.FreePort()
	if err != nil {
		t.Fatal(err)
	}
	other := harness.NewSyncStack(t)

	for _, tc := range []struct {
		name, text, code string
	}{
		{"(a) not a dayplan link", "https://example.com/pair", "invalid_argument"},
		{"(a) over 4096 bytes", pairingLink(t, st) + "&x=" + strings.Repeat("a", synclink.MaxLen), "invalid_argument"},
		{"(b) code already used", used, "permission_denied"},
		{"(c) addresses unreachable", linkTo(t, synclink.KindPair, st.Worker().Fingerprint(), pairingCode(t, st), fmt.Sprintf("127.0.0.1:%d", closed)), "unavailable"},
		{"(d) fingerprint mismatch", linkTo(t, synclink.KindPair, other.Worker().Fingerprint(), pairingCode(t, st), st.Proxy().Addr()), "unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := open(t)
			if got := connectCode(t, "JoinWorker", joinRaw(t, c, tc.text)); got != tc.code {
				t.Errorf("JoinWorker: code %q, want %q", got, tc.code)
			}
			if s := syncStatus(t, c); s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNPAIRED {
				t.Errorf("after the failed join the sync state is %v, want unpaired", s.GetState())
			}
		})
	}
}
