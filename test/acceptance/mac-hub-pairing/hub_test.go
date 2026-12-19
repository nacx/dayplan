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
	"context"
	"os"
	"regexp"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

var hexFingerprint = regexp.MustCompile(`^[0-9a-f]{64}$`)

// AC-1: making a Mac with sync off and some tasks the hub shows the hub role, reaches a synced
// status without further input, listens with a self-signed certificate, and a device that pairs
// with it receives those tasks.
func TestAC1_MakeThisMacTheHub(t *testing.T) {
	if core.DefaultHubPort != 7443 {
		t.Errorf("the default hub port is %d, want 7443", core.DefaultHubPort)
	}
	m := harness.NewMac(t, syncfake.NewBus(), harness.Now)
	add(t, m.Desktop, "hub one")
	add(t, m.Desktop, "hub two")
	if s := status(t, m); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_OFF || s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNPAIRED || s.GetHub() != nil {
		t.Fatalf("fixture: status %v, want off and unpaired with no hub", s)
	}

	res, err := m.SyncControl().BecomeHub(context.Background(), connect.NewRequest(&dayplanv1.BecomeHubRequest{}))
	if err != nil {
		t.Fatalf("BecomeHub: %v", err)
	}
	s := res.Msg.GetStatus()
	if s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_HUB || !s.GetHasKey() {
		t.Errorf("BecomeHub: role %v, has key %v; want the hub with a key", s.GetRole(), s.GetHasKey())
	}
	hub := s.GetHub()
	if int(hub.GetPort()) != m.HubPort() || !hub.GetServing() || hub.GetStopped() || hub.GetListenError() != "" {
		t.Errorf("BecomeHub: hub %v, want serving on port %d", hub, m.HubPort())
	}
	if !hexFingerprint.MatchString(hub.GetFingerprint()) {
		t.Errorf("BecomeHub: fingerprint %q, want lowercase hex SHA-256", hub.GetFingerprint())
	}
	if _, err := os.Stat(m.HubDir()); err != nil {
		t.Errorf("the hub's data directory beside the planner database: %v", err)
	}
	syncKey(t, m.Desktop)

	cert, fp := servedCertificate(t, m.HubPort())
	if fp != hub.GetFingerprint() {
		t.Errorf("the served certificate's fingerprint is %s, want %s", fp, hub.GetFingerprint())
	}
	// Self-signed: issued by itself and signed with its own key (a leaf, not a CA, so
	// CheckSignatureFrom, which requires a CA parent, doesn't apply).
	if !bytes.Equal(cert.RawIssuer, cert.RawSubject) || cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature) != nil {
		t.Errorf("the served certificate is not self-signed (issuer %s, subject %s)", cert.Issuer, cert.Subject)
	}

	waitStatus(t, m, "the hub's status shows a successful sync", synced)

	setAddresses(t, m, m.LoopbackAddress())
	d := harness.NewDesktop(t, harness.Now)
	pairDesktop(t, m, d)
	d.Start()
	waitTitles(t, d, "the paired device receives the hub's tasks", "hub one", "hub two")

	t.Run("a second BecomeHub is refused", func(t *testing.T) {
		_, err := m.SyncControl().BecomeHub(context.Background(), connect.NewRequest(&dayplanv1.BecomeHubRequest{}))
		harness.WantCode(t, "BecomeHub on a hub", err, connect.CodeFailedPrecondition)
	})
}

// AC-2: after the app quits and launches again, the hub serves on the same port with the same
// certificate fingerprint, the same devices and the same sync key, and paired devices keep
// syncing.
func TestAC2_HubSurvivesRestarts(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	b := harness.NewMac(t, bus, harness.Now)
	joinHub(t, a, b)
	before := status(t, a).GetHub()
	devices := deviceIDs(listDevices(t, a, 0))
	key := syncKey(t, a.Desktop)

	a.Restart(t)

	s := waitStatus(t, a, "the hub serves again after a restart", func(s *dayplanv1.SyncStatus) bool {
		return s.GetHub().GetServing()
	})
	if s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_HUB || !s.GetHasKey() {
		t.Errorf("after a restart: role %v, has key %v; want the hub with a key", s.GetRole(), s.GetHasKey())
	}
	if got := s.GetHub(); got.GetPort() != before.GetPort() || got.GetFingerprint() != before.GetFingerprint() {
		t.Errorf("after a restart: port %d, fingerprint %s; want %d, %s", got.GetPort(), got.GetFingerprint(), before.GetPort(), before.GetFingerprint())
	}
	if !slices.Equal(s.GetHub().GetManualAddresses(), before.GetManualAddresses()) {
		t.Errorf("after a restart: manual addresses %q, want %q", s.GetHub().GetManualAddresses(), before.GetManualAddresses())
	}
	if _, fp := servedCertificate(t, a.HubPort()); fp != before.GetFingerprint() {
		t.Errorf("after a restart the served certificate's fingerprint is %s, want %s", fp, before.GetFingerprint())
	}
	if got := deviceIDs(listDevices(t, a, 0)); !slices.Equal(got, devices) {
		t.Errorf("after a restart the devices are %v, want %v", got, devices)
	}
	if got := syncKey(t, a.Desktop); !bytes.Equal(got, key) {
		t.Error("after a restart the hub holds another sync key")
	}
	add(t, a.Desktop, "after the restart")
	waitTitles(t, b.Desktop, "the joined Mac receives a task made after the hub's restart", "after the restart")
}

// AC-3: with no UI client attached (the window closed, the app still running), a change a paired
// device pushes is stored by the hub and applied by the hub's own replica.
func TestAC3_HubRunsWithTheWindowClosed(t *testing.T) {
	m := newHub(t, syncfake.NewBus())
	d := harness.NewDesktop(t, harness.Now)
	pairDesktop(t, m, d)
	// From here on nothing talks to the Mac's SyncControlService: no panel is open.
	add(t, d, "from the device")
	if err := d.SyncOnce(); err != nil {
		t.Fatalf("device: SyncOnce: %v", err)
	}
	waitTitles(t, m.Desktop, "the hub's own replica applies the device's change", "from the device")

	e := harness.NewDesktop(t, harness.Now)
	pairDesktop(t, m, e)
	e.Start()
	waitTitles(t, e, "another device receives the change the hub stored", "from the device")
}

// AC-4: with the panel showing off, `dayplan sync pair` from the CLI makes it show joined within
// about 5 s, and `dayplan sync unpair` makes it show off again; on a hub Mac both commands are
// refused and the role stays hub.
func TestAC4_CLIChangesAppearInThePanel(t *testing.T) {
	m := harness.NewMac(t, syncfake.NewBus(), harness.Now)
	w := watchStatus(t, m)
	w.until(t, soon, "the first status shows off", func(s *dayplanv1.SyncStatus) bool {
		return s.GetRole() == dayplanv1.SyncRole_SYNC_ROLE_OFF
	})

	st := harness.NewSyncStack(t)
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	m.Pair(t, st, code)
	if _, took := w.until(t, 10*time.Second, "the panel shows joined after `dayplan sync pair`", func(s *dayplanv1.SyncStatus) bool {
		return s.GetRole() == dayplanv1.SyncRole_SYNC_ROLE_JOINED
	}); took > 5*time.Second {
		t.Errorf("the panel showed joined %s after `dayplan sync pair`, want within about 5 s", took)
	}

	if r := harness.RunSync(t, m.Path(), "", "unpair"); r.Code != 0 {
		t.Fatalf("dayplan sync unpair: exit %d\nstderr: %s", r.Code, r.Stderr)
	}
	if _, took := w.until(t, 10*time.Second, "the panel shows off after `dayplan sync unpair`", func(s *dayplanv1.SyncStatus) bool {
		return s.GetRole() == dayplanv1.SyncRole_SYNC_ROLE_OFF
	}); took > 5*time.Second {
		t.Errorf("the panel showed off %s after `dayplan sync unpair`, want within about 5 s", took)
	}

	t.Run("refused on a hub", func(t *testing.T) {
		h := newHub(t, syncfake.NewBus())
		other := harness.NewSyncStack(t)
		code, err := other.Worker().SetupCode(context.Background())
		if err != nil {
			t.Fatalf("SetupCode: %v", err)
		}
		r := harness.RunSync(t, h.Path(), "", "pair", "--url", other.URL(), "--fingerprint", other.Worker().Fingerprint(), "--code", code)
		if r.Code == 0 {
			t.Errorf("dayplan sync pair on a hub Mac exited 0\nstdout: %s", r.Stdout)
		}
		if r := harness.RunSync(t, h.Path(), "", "unpair"); r.Code == 0 {
			t.Errorf("dayplan sync unpair on a hub Mac exited 0\nstdout: %s", r.Stdout)
		}
		if s := status(t, h); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_HUB {
			t.Errorf("after the refused commands the role is %v, want hub", s.GetRole())
		}
		if !syncState(t, h.Desktop).Paired || !hubConfig(t, h.Desktop).Enabled {
			t.Error("after the refused commands the hub's pairing or settings are gone")
		}
	})
}

// AC-30: a Mac with sync off opens no listening socket and makes no mDNS call (advertise,
// browse or discover) at launch and while it runs, until the user opens Join (browsing starts)
// or makes it the hub (listening and advertising start).
func TestAC30_NoNetworkAtLaunchWhileOff(t *testing.T) {
	bus := syncfake.NewBus()
	m := harness.NewMac(t, bus, harness.Now)
	add(t, m.Desktop, "while off")
	status(t, m)
	m.Restart(t)
	add(t, m.Desktop, "after a relaunch")
	if s := status(t, m); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_OFF {
		t.Fatalf("fixture: role %v, want off", s.GetRole())
	}
	if n := bus.Calls(); n != 0 {
		t.Errorf("a Mac with sync off made %d mDNS calls", n)
	}
	if !refused(m.HubPort()) {
		t.Errorf("a Mac with sync off listens on the hub port %d", m.HubPort())
	}

	_, stop := watchWorkers(t, m)
	eventually(t, soon, "opening Join browses the network", func() bool { return bus.Calls() > 0 })
	if len(bus.Services()) != 0 || !refused(m.HubPort()) {
		t.Error("opening Join advertised or listened")
	}
	stop()

	becomeHub(t, m)
	if len(bus.Services()) != 1 || refused(m.HubPort()) {
		t.Errorf("after BecomeHub: %d advertised services, port refused %v; want advertising and listening", len(bus.Services()), refused(m.HubPort()))
	}
}
