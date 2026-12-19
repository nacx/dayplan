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
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// AC-17: changing a hub's port to another free port makes it listen there (not on the old one)
// with the same certificate, advertise it, put it in new links, and a paired Mac that finds it
// through mDNS keeps syncing (and remembers the new address).
func TestAC17_ChangeThePort(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	b := harness.NewMac(t, bus, harness.Now)
	joinHub(t, a, b)
	waitStatus(t, b, "B syncs", synced)
	// A LAN address for the links shown from now on (B's pairing holds only the loopback one).
	a.Network().Set(addrs(t, "192.168.1.20"), "", "Studio Mac")
	old, fp := a.HubPort(), status(t, a).GetHub().GetFingerprint()

	p := freePort(t)
	s := setPort(t, a, p)
	if hub := s.GetHub(); int(hub.GetPort()) != p || !hub.GetServing() || hub.GetListenError() != "" {
		t.Errorf("after SetHubPort(%d): hub %v, want serving on it", p, hub)
	}
	if !refused(old) {
		t.Errorf("the hub still accepts connections on the old port %d", old)
	}
	if _, got := servedCertificate(t, p); got != fp {
		t.Errorf("the new port serves fingerprint %s, want %s", got, fp)
	}
	if svcs := bus.Services(); len(svcs) != 1 || svcs[0].Port != p {
		t.Errorf("advertised %v, want the hub on port %d", svcs, p)
	}
	res, _ := pairingLink(t, a)
	if lan := fmt.Sprintf("192.168.1.20:%d", p); !slices.Contains(res.GetAddresses(), lan) || slices.Contains(res.GetAddresses(), fmt.Sprintf("192.168.1.20:%d", old)) {
		t.Errorf("new link addresses %q, want %s and not the old port", res.GetAddresses(), lan)
	}

	add(t, a.Desktop, "after the port change")
	waitTitles(t, b.Desktop, "B finds the hub on its new port and syncs", "after the port change")
	add(t, b.Desktop, "from B after the port change")
	waitTitles(t, a.Desktop, "the hub's own replica syncs on the new port", "from B after the port change")
	if got := syncState(t, b.Desktop).Progress.LastURL; got != hubURL(p) {
		t.Errorf("B's last working URL is %q, want %q", got, hubURL(p))
	}

	t.Run("the same port again changes nothing", func(t *testing.T) {
		before := status(t, a).GetHub()
		after := setPort(t, a, p).GetHub()
		if after.GetPort() != before.GetPort() || after.GetServing() != before.GetServing() || after.GetFingerprint() != before.GetFingerprint() {
			t.Errorf("hub %v after setting the same port, want %v", after, before)
		}
	})
}

// AC-18: when another process holds the hub port, becoming the hub (or a launch) reports the
// listen error with attention, the app otherwise works, and changing the port to a free one
// recovers.
func TestAC18_PortUnavailable(t *testing.T) {
	bus := syncfake.NewBus()
	m := harness.NewMac(t, bus, harness.Now)
	occupy(t, m.HubPort())

	res, err := m.SyncControl().BecomeHub(context.Background(), connect.NewRequest(&dayplanv1.BecomeHubRequest{}))
	if err != nil {
		t.Fatalf("BecomeHub with the port taken: %v", err)
	}
	s := res.Msg.GetStatus()
	if hub := s.GetHub(); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_HUB || hub.GetServing() || hub.GetListenError() == "" || int(hub.GetPort()) != m.HubPort() {
		t.Errorf("BecomeHub with the port taken: role %v, hub %v; want the hub, not serving, with a listen error on %d", s.GetRole(), hub, m.HubPort())
	}
	if !s.GetAttention() {
		t.Error("a hub that can't listen doesn't draw attention")
	}
	add(t, m.Desktop, "still works")
	if !slices.Contains(titles(t, m.Desktop), "still works") {
		t.Error("the planner doesn't work while the hub can't listen")
	}

	p := freePort(t)
	s = setPort(t, m, p)
	if hub := s.GetHub(); !hub.GetServing() || hub.GetListenError() != "" || int(hub.GetPort()) != p {
		t.Errorf("after moving to a free port: hub %v, want serving on %d", hub, p)
	}
	waitStatus(t, m, "the hub syncs and attention clears", func(s *dayplanv1.SyncStatus) bool {
		return synced(s) && !s.GetAttention()
	})

	t.Run("at launch", func(t *testing.T) {
		busy := freePort(t)
		occupy(t, busy)
		if hub := setPort(t, m, busy).GetHub(); hub.GetServing() || hub.GetListenError() == "" || int(hub.GetPort()) != busy {
			t.Errorf("SetHubPort to a busy port: hub %v, want it saved, not serving, with a listen error", hub)
		}
		m.Restart(t)
		s := status(t, m)
		if hub := s.GetHub(); hub.GetServing() || hub.GetListenError() == "" || int(hub.GetPort()) != busy || !s.GetAttention() {
			t.Errorf("launching with the port taken: hub %v, attention %v; want a listen error on %d with attention", hub, s.GetAttention(), busy)
		}
		free := freePort(t)
		if hub := setPort(t, m, free).GetHub(); !hub.GetServing() || hub.GetListenError() != "" {
			t.Errorf("after moving to a free port: hub %v, want serving", hub)
		}
	})
}

// AC-19: a port outside 1024-65535, an unparseable address or an 11th address is refused with
// INVALID_ARGUMENT and nothing changes; hub settings on a Mac that isn't the hub are refused.
func TestAC19_InvalidSettingsRefusedInPlace(t *testing.T) {
	m := newHub(t, syncfake.NewBus())
	before := status(t, m).GetHub()
	unchanged := func(t *testing.T, what string) {
		t.Helper()
		got := status(t, m).GetHub()
		if got.GetPort() != before.GetPort() || !slices.Equal(got.GetManualAddresses(), before.GetManualAddresses()) || got.GetServing() != before.GetServing() {
			t.Errorf("%s changed the hub to %v, want %v", what, got, before)
		}
	}

	for _, port := range []int32{0, -1, 80, 1023, 65536} {
		_, err := m.SyncControl().SetHubPort(context.Background(), connect.NewRequest(&dayplanv1.SetHubPortRequest{Port: port}))
		harness.WantCode(t, fmt.Sprintf("SetHubPort(%d)", port), err, connect.CodeInvalidArgument)
		unchanged(t, fmt.Sprintf("SetHubPort(%d)", port))
	}

	eleven := make([]string, 11)
	for i := range eleven {
		eleven[i] = fmt.Sprintf("host%d.example.com", i)
	}
	for _, tc := range []struct {
		name  string
		addrs []string
	}{
		{"an http URL", []string{"http://plain.example.com"}},
		{"a URL with user info", []string{"https://user@host.example.com"}},
		{"a URL with a query", []string{"https://host.example.com/?q=1"}},
		{"a port above 65535", []string{"host.example.com:99999"}},
		{"port 0", []string{"host.example.com:0"}},
		{"a space", []string{"two words"}},
		{"a control character", []string{"bad\x01host"}},
		{"an empty address", []string{""}},
		{"a duplicate", []string{"a.example.com", "a.example.com"}},
		{"an 11th address", eleven},
	} {
		_, err := m.SyncControl().SetHubAddresses(context.Background(), connect.NewRequest(&dayplanv1.SetHubAddressesRequest{Addresses: tc.addrs}))
		harness.WantCode(t, "SetHubAddresses with "+tc.name, err, connect.CodeInvalidArgument)
		unchanged(t, "SetHubAddresses with "+tc.name)
	}

	ten := append(eleven[:9:9], m.LoopbackAddress())
	if got := setAddresses(t, m, ten...).GetHub().GetManualAddresses(); !slices.Equal(got, ten) {
		t.Errorf("ten valid addresses: manual addresses %q, want %q", got, ten)
	}
	valid := []string{"studio.tail1234.ts.net", "home.example.com:8443", "https://sync.example.com", "https://sync.example.com:9443", "192.168.1.5"}
	if got := setAddresses(t, m, valid...).GetHub().GetManualAddresses(); !slices.Equal(got, valid) {
		t.Errorf("valid addresses: manual addresses %q, want %q", got, valid)
	}

	t.Run("not the hub", func(t *testing.T) {
		off := harness.NewMac(t, syncfake.NewBus(), harness.Now)
		ctx := context.Background()
		_, err := off.SyncControl().SetHubPort(ctx, connect.NewRequest(&dayplanv1.SetHubPortRequest{Port: 9000}))
		harness.WantCode(t, "SetHubPort while off", err, connect.CodeFailedPrecondition)
		_, err = off.SyncControl().SetHubAddresses(ctx, connect.NewRequest(&dayplanv1.SetHubAddressesRequest{Addresses: []string{"a.example.com"}}))
		harness.WantCode(t, "SetHubAddresses while off", err, connect.CodeFailedPrecondition)
		_, err = off.SyncControl().StopHub(ctx, connect.NewRequest(&dayplanv1.StopHubRequest{}))
		harness.WantCode(t, "StopHub while off", err, connect.CodeFailedPrecondition)
		_, err = off.SyncControl().StartHub(ctx, connect.NewRequest(&dayplanv1.StartHubRequest{}))
		harness.WantCode(t, "StartHub while off", err, connect.CodeFailedPrecondition)
		_, err = off.SyncControl().CreatePairingLink(ctx, connect.NewRequest(&dayplanv1.CreatePairingLinkRequest{}))
		harness.WantCode(t, "CreatePairingLink while off", err, connect.CodeFailedPrecondition)
	})
}

// AC-20: stopping a hub with a paired Mac stops listening and advertising, the Mac goes quietly
// offline, and the hub stays stopped across a restart; starting it again lets the Mac resume
// syncing with no new pairing.
func TestAC20_StopAndStartTheHub(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	b := harness.NewMac(t, bus, harness.Now)
	joinHub(t, a, b)
	waitStatus(t, b, "B syncs", synced)
	device := syncState(t, b.Desktop).Pairing.DeviceID

	wantStopped := func(t *testing.T, what string, s *dayplanv1.SyncStatus) {
		t.Helper()
		if hub := s.GetHub(); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_HUB || !hub.GetStopped() || hub.GetServing() || hub.GetAdvertising() || hub.GetListenError() != "" {
			t.Errorf("%s: role %v, hub %v; want a stopped hub", what, s.GetRole(), hub)
		}
		if !refused(a.HubPort()) {
			t.Errorf("%s: the hub accepts connections", what)
		}
		if svcs := bus.Services(); len(svcs) != 0 {
			t.Errorf("%s: advertised %v", what, svcs)
		}
	}
	wantStopped(t, "StopHub", stopHub(t, a))
	add(t, a.Desktop, "while stopped")
	s := waitStatus(t, b, "B goes offline", func(s *dayplanv1.SyncStatus) bool {
		return s.GetState() == dayplanv1.SyncState_SYNC_STATE_OFFLINE
	})
	if s.GetAttention() {
		t.Error("B draws attention right after the hub stopped")
	}

	a.Restart(t)
	wantStopped(t, "after a restart", status(t, a))
	wantStopped(t, "StopHub again", stopHub(t, a))

	if hub := startHub(t, a).GetHub(); hub.GetStopped() || !hub.GetServing() || !hub.GetAdvertising() {
		t.Errorf("StartHub: hub %v, want serving and advertising", hub)
	}
	waitTitles(t, b.Desktop, "B resumes syncing", "while stopped")
	waitStatus(t, b, "B syncs again", synced)
	if got := syncState(t, b.Desktop).Pairing.DeviceID; got != device {
		t.Errorf("B is paired as %s, want the same device %s", got, device)
	}
	if hub := startHub(t, a).GetHub(); !hub.GetServing() {
		t.Errorf("StartHub on a running hub: hub %v, want it still serving", hub)
	}
}

// AC-21: resetting sync on a hub (or a joined Mac) with tasks makes the role off, forgets the key
// and pairing (and the hub's data and devices), keeps the tasks, and the Mac can become a hub or
// join again.
func TestAC21_ResetSync(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	add(t, a.Desktop, "kept on A")
	b := harness.NewMac(t, bus, harness.Now)
	add(t, b.Desktop, "kept on B")
	joinHub(t, a, b)
	waitStatus(t, b, "B syncs", synced)
	waitTitles(t, a.Desktop, "A has B's task", "kept on B")
	waitTitles(t, b.Desktop, "B has A's task", "kept on A")
	port := a.HubPort()

	wantReset := func(t *testing.T, what string, m *harness.Mac, s *dayplanv1.SyncStatus, kept ...string) {
		t.Helper()
		if s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_OFF || s.GetHasKey() || s.GetHub() != nil {
			t.Errorf("%s: status %v, want off with no key and no hub", what, s)
		}
		if st := syncState(t, m.Desktop); st.Paired || st.Pairing.Key != nil {
			t.Errorf("%s: the pairing or the key is still stored", what)
		}
		if hubConfig(t, m.Desktop).Enabled {
			t.Errorf("%s: the hub settings are still stored", what)
		}
		for _, title := range kept {
			if !slices.Contains(titles(t, m.Desktop), title) {
				t.Errorf("%s: the task %q is gone", what, title)
			}
		}
	}

	wantReset(t, "ResetSync on the hub", a, resetSync(t, a), "kept on A", "kept on B")
	if _, err := os.Stat(a.HubDir()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the hub's data directory is still there (%v)", err)
	}
	if !refused(port) || len(bus.Services()) != 0 {
		t.Error("the reset hub still listens or advertises")
	}
	a.Restart(t)
	wantReset(t, "after a restart", a, status(t, a), "kept on A")
	wantReset(t, "ResetSync again", a, resetSync(t, a))

	waitStatus(t, b, "B goes offline", func(s *dayplanv1.SyncStatus) bool {
		return s.GetState() == dayplanv1.SyncState_SYNC_STATE_OFFLINE
	})
	wantReset(t, "ResetSync on the joined Mac", b, resetSync(t, b), "kept on A", "kept on B")

	becomeHub(t, a)
	if ds := listDevices(t, a, 0); len(ds) != 1 || !ds[0].GetThisDevice() {
		t.Errorf("the hub made again lists %v, want only this Mac", ds)
	}
	joinHub(t, a, b)
	waitStatus(t, b, "B syncs with the new hub", synced)
	if s := status(t, b); !s.GetHasKey() || strings.TrimSpace(s.GetLastError()) != "" {
		t.Errorf("B after joining again: %v", s)
	}
}
