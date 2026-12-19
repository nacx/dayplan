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

package machubpairing_test

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// AC-10: Mac B with sync off joins hub A with a pairing link from A: B shows joined, stores A's
// sync key, both Macs' tasks merge, and A's device list shows B. A link pasted with surrounding
// white space and line breaks joins too.
func TestAC10_JoinWithAPairingLink(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	add(t, a.Desktop, "from A")
	b := harness.NewMac(t, bus, harness.Now)
	add(t, b.Desktop, "from B")

	res, _ := pairingLink(t, a)
	s := join(t, b, res.GetLink())
	if !s.GetHasKey() {
		t.Error("B says it has no key after joining with a pairing link")
	}
	if !bytes.Equal(syncKey(t, b.Desktop), syncKey(t, a.Desktop)) {
		t.Error("B doesn't store A's sync key")
	}
	waitTitles(t, b.Desktop, "B has both Macs' tasks", "from A", "from B")
	waitTitles(t, a.Desktop, "A has both Macs' tasks", "from A", "from B")
	if id := syncState(t, b.Desktop).Pairing.DeviceID; !slices.Contains(deviceIDs(listDevices(t, a, 0)), id) {
		t.Errorf("A's devices %v don't list B (%s)", deviceIDs(listDevices(t, a, 0)), id)
	}
	waitStatus(t, b, "B syncs", synced)

	t.Run("white space around the link", func(t *testing.T) {
		c := harness.NewMac(t, bus, harness.Now)
		res, _ := pairingLink(t, a)
		join(t, c, "\n  "+res.GetLink()+" \r\n\t")
	})
}

// AC-11: a Mac with sync off joins a fresh standalone dayplan-sync with the setup link it
// printed: the Mac is the worker's first device, holds a newly created sync key, and shows a
// pairing link for that worker.
func TestAC11_JoinWithASetupLink(t *testing.T) {
	port := freePort(t)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	env, dir := isolated(t), t.TempDir()
	srv := startCLI(t, env, port, "--data", dir, "--address", addr)
	text := srv.wait(t, srv.stdout, setupLink)[0]

	m := harness.NewMac(t, syncfake.NewBus(), harness.Now)
	add(t, m.Desktop, "mine")
	if s := join(t, m, text); !s.GetHasKey() {
		t.Error("the Mac says it has no key after joining with a setup link")
	}
	key := syncKey(t, m.Desktop)
	id := syncState(t, m.Desktop).Pairing.DeviceID

	out, errOut, exit := runCLI(t, env, "devices", "--data", dir)
	if exit != 0 {
		t.Fatalf("dayplan-sync devices exited %d\nstdout:\n%s\nstderr:\n%s", exit, out, errOut)
	}
	if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) != 1 || !strings.HasPrefix(lines[0], id+"\t") {
		t.Errorf("dayplan-sync devices:\n%s\nwant only the Mac (%s)", out, id)
	}

	res, l := pairingLink(t, m)
	if l.Kind != synclink.KindPair || l.Fingerprint != srv.Fingerprint || !bytes.Equal(l.Key, key) {
		t.Errorf("the Mac's link: kind %v, fingerprint %s, key held %v; want a pairing link for %s with the new key", l.Kind, l.Fingerprint, bytes.Equal(l.Key, key), srv.Fingerprint)
	}
	if !slices.Contains(l.URLs(core.DefaultHubPort), "https://"+addr) {
		t.Errorf("the Mac's link addresses %q lack the worker's %s", res.GetAddresses(), addr)
	}
	harness.SyncPair(t, harness.SyncClient("https://"+addr, srv.Fingerprint, ""), l.Code, "phone")
	waitStatus(t, m, "the Mac syncs with the standalone worker", synced)
}

// AC-12: joining with (a) text that isn't a supported dayplan link, (b) an expired or used code,
// (c) a link whose addresses don't answer or whose certificate doesn't match fails with
// INVALID_ARGUMENT, PERMISSION_DENIED and UNAVAILABLE respectively, and the role stays off; a code
// that never reached the worker still joins afterwards. Joining while not off is refused.
func TestAC12_JoinErrors(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	b := harness.NewMac(t, bus, harness.Now)
	wantOff := func(t *testing.T, what string) {
		t.Helper()
		if s := status(t, b); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_OFF {
			t.Errorf("%s: role %v, want off", what, s.GetRole())
		}
		if syncState(t, b.Desktop).Paired {
			t.Errorf("%s: B stores a pairing", what)
		}
	}
	wantRefused := func(t *testing.T, what, text string, code connect.Code) {
		t.Helper()
		_, err := joinWith(b, text)
		harness.WantCode(t, what, err, code)
		wantOff(t, what)
	}

	t.Run("not a dayplan link", func(t *testing.T) {
		valid, _ := pairingLink(t, a)
		link := valid.GetLink()
		for _, tc := range []struct{ name, text string }{
			{"empty", ""},
			{"plain text", "hello there"},
			{"a web URL", "https://example.com/pair?v=1"},
			{"another scheme", strings.Replace(link, "dayplan://", "dayplan-x://", 1)},
			{"an unknown kind", strings.Replace(link, "dayplan://pair?", "dayplan://invite?", 1)},
			{"an unknown version", regexp.MustCompile(`([?&])v=1(&|$)`).ReplaceAllString(link, "${1}v=2${2}")},
			{"no version", regexp.MustCompile(`([?&])v=1(&|$)`).ReplaceAllString(link, "${1}${2}")},
			{"no code", regexp.MustCompile(`([?&])c=[^&]*`).ReplaceAllString(link, "${1}")},
			{"no fingerprint", regexp.MustCompile(`([?&])f=[^&]*`).ReplaceAllString(link, "${1}")},
			{"no address", regexp.MustCompile(`([?&])a=[^&]*`).ReplaceAllString(link, "${1}")},
			{"cut short", link[:len(link)/2]},
			{"two links", link + " " + link},
			{"too long", link + "&a=" + strings.Repeat("x", synclink.MaxLen)},
		} {
			if tc.text == link {
				t.Fatalf("fixture: %s didn't change the link %q", tc.name, link)
			}
			wantRefused(t, tc.name, tc.text, connect.CodeInvalidArgument)
		}
	})

	t.Run("used or expired code", func(t *testing.T) {
		used, _ := pairingLink(t, a)
		join(t, harness.NewMac(t, bus, harness.Now), used.GetLink())
		wantRefused(t, "a link already used by another Mac", used.GetLink(), connect.CodePermissionDenied)

		expired, _ := pairingLink(t, a)
		a.Clock.Set(harness.Now.Add(10*time.Minute + time.Second))
		defer a.Clock.Set(harness.Now)
		wantRefused(t, "a link whose code expired", expired.GetLink(), connect.CodePermissionDenied)
	})

	t.Run("unreachable or wrong certificate", func(t *testing.T) {
		res, l := pairingLink(t, a)
		l.Fingerprint = harness.NewSyncStack(t).Worker().Fingerprint()
		other, err := l.Encode()
		if err != nil {
			t.Fatalf("fixture: Encode: %v", err)
		}
		wantRefused(t, "a link whose certificate doesn't match", other, connect.CodeUnavailable)

		stopped, _ := pairingLink(t, a)
		stopHub(t, a)
		wantRefused(t, "a link whose addresses don't answer", stopped.GetLink(), connect.CodeUnavailable)
		startHub(t, a)

		join(t, harness.NewMac(t, bus, harness.Now), res.GetLink())
		join(t, b, stopped.GetLink())
	})

	t.Run("not off", func(t *testing.T) {
		res, _ := pairingLink(t, a)
		_, err := joinWith(b, res.GetLink())
		harness.WantCode(t, "JoinWorker on a joined Mac", err, connect.CodeFailedPrecondition)
		res, _ = pairingLink(t, a)
		_, err = joinWith(a, res.GetLink())
		harness.WantCode(t, "JoinWorker on the hub", err, connect.CodeFailedPrecondition)
		if s := status(t, a); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_HUB {
			t.Errorf("the hub's role is %v after a refused join, want hub", s.GetRole())
		}
	})
}

// AC-13: a hub advertising on the LAN is listed by name (with its worker ID) to another Mac with
// sync off that opens Join; a browsing failure is reported, and a stopped hub disappears.
func TestAC13_DiscoveredHubsListedAsAHint(t *testing.T) {
	bus := syncfake.NewBus()
	a := harness.NewMac(t, bus, harness.Now)
	a.Network().Set(nil, "Studio-Mac", "Studio Mac")
	becomeHub(t, a)
	b := harness.NewMac(t, bus, harness.Now)

	w, _ := watchWorkers(t, b)
	listed := func(m *dayplanv1.WatchDiscoveredWorkersResponse) bool {
		return slices.ContainsFunc(m.GetWorkers(), func(w *dayplanv1.DiscoveredWorker) bool { return w.GetName() == "Studio Mac" })
	}
	msg := w.until(t, soon, "the hub is listed as found", listed)
	services := bus.Services()
	if len(services) != 1 {
		t.Fatalf("%d services advertised, want the hub's", len(services))
	}
	id := services[0].TXT[synchub.TXTWorkerID]
	if id == "" || len(msg.GetWorkers()) != 1 || msg.GetWorkers()[0].GetWorkerId() != id {
		t.Errorf("found %v, want Studio Mac with worker ID %q", msg.GetWorkers(), id)
	}
	if msg.GetDiscoveryError() != "" {
		t.Errorf("discovery error %q while browsing works", msg.GetDiscoveryError())
	}

	bus.FailBrowse(errors.New("local network access denied"))
	w.until(t, soon, "a browsing failure is reported", func(m *dayplanv1.WatchDiscoveredWorkersResponse) bool {
		return m.GetDiscoveryError() != ""
	})
	bus.FailBrowse(nil)
	w.until(t, soon, "browsing recovers", func(m *dayplanv1.WatchDiscoveredWorkersResponse) bool {
		return m.GetDiscoveryError() == "" && listed(m)
	})

	stopHub(t, a)
	w.until(t, soon, "a stopped hub is no longer listed", func(m *dayplanv1.WatchDiscoveredWorkersResponse) bool {
		return len(m.GetWorkers()) == 0
	})
}
