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
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// nearly reports whether got is within a minute of want (last seen is kept to about a minute).
func nearly(got, want time.Time) bool {
	d := got.Sub(want)
	return d >= -time.Minute && d <= time.Minute
}

// AC-14: a hub with two other devices, one of which last synced 2 hours ago, lists this Mac
// first (not revocable), then each device with its name, paired date and a last seen matching its
// last call (± 1 min); `dayplan-sync devices` prints the same last seen.
func TestAC14_DevicesListWithLastSeen(t *testing.T) {
	m := harness.NewMac(t, syncfake.NewBus(), harness.Now)
	m.Network().Set(nil, "", "Studio Mac")
	becomeHub(t, m)
	port := m.HubPort()
	fp := status(t, m).GetHub().GetFingerprint()

	phone, phoneToken := pairRaw(t, m, port, "phone")
	harness.SyncPull(t, harness.SyncClient(hubURL(port), fp, phoneToken), 0, 0)
	later := harness.Now.Add(2 * time.Hour)
	m.Clock.Set(later)
	tablet, tabletToken := pairRaw(t, m, port, "tablet")
	harness.SyncPull(t, harness.SyncClient(hubURL(port), fp, tabletToken), 0, 0)

	ds := listDevices(t, m, 0)
	if len(ds) != 3 {
		t.Fatalf("%d devices listed, want this Mac and two others: %v", len(ds), ds)
	}
	if !ds[0].GetThisDevice() || ds[0].GetName() != "Studio Mac" {
		t.Errorf("first device %v, want this Mac named after the computer", ds[0])
	}
	for i, want := range []struct {
		id, name         string
		paired, lastSeen time.Time
	}{{phone, "phone", harness.Now, harness.Now}, {tablet, "tablet", later, later}} {
		d := ds[i+1]
		if d.GetDeviceId() != want.id || d.GetName() != want.name || d.GetThisDevice() {
			t.Errorf("device %d = %v, want %s (%s), not this Mac", i+1, d, want.name, want.id)
			continue
		}
		if got := d.GetPairedAt().AsTime(); !got.Equal(want.paired) {
			t.Errorf("%s paired at %s, want %s", want.name, got, want.paired)
		}
		if d.GetLastSeenAt() == nil || !nearly(d.GetLastSeenAt().AsTime(), want.lastSeen) {
			t.Errorf("%s last seen at %v, want %s ± 1 min", want.name, d.GetLastSeenAt(), want.lastSeen)
		}
	}
	harness.WantCode(t, "RevokeSyncDevice of this Mac", revoke(m, ds[0].GetDeviceId()), connect.CodeFailedPrecondition)
	if got := deviceIDs(listDevices(t, m, 1)); !slices.Equal(got, deviceIDs(ds)) {
		t.Errorf("listed one per page: %v, want %v", got, deviceIDs(ds))
	}

	t.Run("dayplan-sync devices", func(t *testing.T) {
		out, errOut, exit := runCLI(t, isolated(t), "devices", "--data", m.HubDir())
		if exit != 0 {
			t.Fatalf("dayplan-sync devices exited %d\nstdout:\n%s\nstderr:\n%s", exit, out, errOut)
		}
		seen := map[string]string{}
		for line := range strings.Lines(out) {
			fields := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
			if len(fields) >= 4 {
				seen[fields[0]] = fields[3]
			}
		}
		for id, want := range map[string]time.Time{phone: harness.Now, tablet: later} {
			at, err := time.Parse(time.RFC3339, seen[id])
			if err != nil || !nearly(at, want) {
				t.Errorf("dayplan-sync devices prints last seen %q for %s (%v), want %s ± 1 min, as the 4th tab-separated field:\n%s", seen[id], id, err, want.Format(time.RFC3339), out)
			}
		}
	})
}

// AC-15: revoking a paired device removes it from the list, ends its open Watch stream within a
// heartbeat, refuses its next call, and a revoked Mac reports it was removed from sync. Unknown,
// malformed and non-hub revocations are refused.
func TestAC15_RevokeADevice(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	b := harness.NewMac(t, bus, harness.Now)
	joinHub(t, a, b)
	waitStatus(t, b, "B syncs", synced)
	port := a.HubPort()
	fp := status(t, a).GetHub().GetFingerprint()

	phone, token := pairRaw(t, a, port, "phone")
	phoneClient := harness.SyncClient(hubURL(port), fp, token)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	stream := harness.SyncWatch(ctx, t, phoneClient)
	harness.SyncRecv(t, stream)

	if err := revoke(a, phone); err != nil {
		t.Fatalf("RevokeSyncDevice(phone): %v", err)
	}
	ended := make(chan error, 1)
	go func() { ended <- harness.SyncWatchEnd(stream) }()
	select {
	case err := <-ended:
		harness.WantCode(t, "the revoked device's Watch", err, connect.CodeUnauthenticated)
	case <-time.After(40 * harness.MacHeartbeat):
		t.Errorf("the revoked device's Watch didn't end within a heartbeat (%s)", harness.MacHeartbeat)
	}
	_, err := phoneClient.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{}))
	harness.WantCode(t, "Pull with the revoked token", err, connect.CodeUnauthenticated)
	if slices.Contains(deviceIDs(listDevices(t, a, 0)), phone) {
		t.Error("the revoked device is still listed")
	}

	mac := syncState(t, b.Desktop).Pairing.DeviceID
	if err := revoke(a, mac); err != nil {
		t.Fatalf("RevokeSyncDevice(B): %v", err)
	}
	waitStatus(t, b, "B reports it was removed from sync", func(s *dayplanv1.SyncStatus) bool {
		return s.GetState() == dayplanv1.SyncState_SYNC_STATE_UNAUTHORIZED
	})
	if got := listDevices(t, a, 0); len(got) != 1 || !got[0].GetThisDevice() {
		t.Errorf("after revoking both, the list is %v, want only this Mac", got)
	}

	harness.WantCode(t, "RevokeSyncDevice of an unknown device", revoke(a, "00000000-0000-4000-8000-000000000000"), connect.CodeNotFound)
	harness.WantCode(t, "RevokeSyncDevice of a malformed ID", revoke(a, "not-a-device"), connect.CodeInvalidArgument)
	harness.WantCode(t, "RevokeSyncDevice on a joined Mac", revoke(b, phone), connect.CodeFailedPrecondition)
	_, err = b.SyncControl().ListSyncDevices(context.Background(), connect.NewRequest(&dayplanv1.ListSyncDevicesRequest{}))
	harness.WantCode(t, "ListSyncDevices on a joined Mac", err, connect.CodeFailedPrecondition)
}

// AC-16: a hub with no other device lists only this Mac (the UI then reads "No other devices
// yet" with Pair a device; tested in e2e).
func TestAC16_EmptyDevicesList(t *testing.T) {
	m := newHub(t, syncfake.NewBus())
	ds := listDevices(t, m, 0)
	if len(ds) != 1 || !ds[0].GetThisDevice() || ds[0].GetPairedAt() == nil {
		t.Errorf("devices %v, want only this Mac with its paired date", ds)
	}
}
