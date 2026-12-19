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
	"testing"
	"time"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// The status line's wording ("Synced 5 min ago", "Offline · last synced …", "Not synced since
// <date>: <reason>", "This device was removed from sync") and the attention mark are rendered by
// the UI from these fields (unit and e2e tests); these tests pin the fields.

// joinedPair returns a hub A and a Mac B joined to it and syncing.
func joinedPair(t *testing.T) (a, b *harness.Mac) {
	t.Helper()
	bus := syncfake.NewBus()
	a = newHub(t, bus)
	b = harness.NewMac(t, bus, harness.Now)
	joinHub(t, a, b)
	waitStatus(t, b, "B syncs", synced)
	return a, b
}

// AC-22: a paired Mac that synced shows syncing with its last success, no pending changes once
// pushed, no failure and no attention, also when the last sync was minutes ago.
func TestAC22_NormalStatus(t *testing.T) {
	a, b := joinedPair(t)
	add(t, b.Desktop, "pushed")
	s := waitStatus(t, b, "B pushed its change", func(s *dayplanv1.SyncStatus) bool {
		return synced(s) && s.GetPendingChanges() == 0
	})
	if s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_JOINED || s.GetAttention() || s.GetLastError() != "" || s.GetFailingSince() != nil {
		t.Errorf("status %v, want joined and syncing with no failure and no attention", s)
	}
	if s.GetPairedAt() == nil {
		t.Error("no paired time for a Mac that joined with a link")
	}
	if last := s.GetLastSuccessAt().AsTime(); last.Before(harness.Now) || last.After(b.Clock.Now()) {
		t.Errorf("last success at %s, want between pairing and now", last)
	}

	b.Clock.Set(harness.Now.Add(5 * time.Minute))
	if s := status(t, b); s.GetState() != dayplanv1.SyncState_SYNC_STATE_SYNCING || s.GetAttention() || s.GetLastSuccessAt() == nil {
		t.Errorf("5 minutes later: status %v, want syncing with a last success and no attention", s)
	}
	if s := waitStatus(t, a, "the hub syncs", synced); s.GetAttention() || s.GetLastError() != "" {
		t.Errorf("the hub's status %v, want no failure and no attention", s)
	}
}

// AC-23: a paired Mac whose worker is unreachable shows offline with its last success, when the
// failures started, a short reason and pending changes, and no attention for up to a day.
func TestAC23_QuietFailuresUpToADay(t *testing.T) {
	a, b := joinedPair(t)
	stopHub(t, a)
	s := waitStatus(t, b, "B goes offline", func(s *dayplanv1.SyncStatus) bool {
		return s.GetState() == dayplanv1.SyncState_SYNC_STATE_OFFLINE
	})
	if s.GetLastSuccessAt() == nil || s.GetFailingSince() == nil || s.GetLastError() == "" || s.GetAttention() {
		t.Errorf("offline status %v, want the last success, the failure start and a reason, without attention", s)
	}
	add(t, b.Desktop, "made offline")
	waitStatus(t, b, "the offline change is pending", func(s *dayplanv1.SyncStatus) bool {
		return s.GetPendingChanges() >= 1
	})

	b.Clock.Set(s.GetLastSuccessAt().AsTime().Add(23 * time.Hour))
	if s := status(t, b); s.GetState() != dayplanv1.SyncState_SYNC_STATE_OFFLINE || s.GetAttention() {
		t.Errorf("23 h of failures: status %v, want offline without attention", s)
	}
}

// AC-24: a paired Mac whose sync has failed for more than a day draws attention with the date and
// a reason; a successful sync clears both.
func TestAC24_FailureNoticeAfterADay(t *testing.T) {
	a, b := joinedPair(t)
	stopHub(t, a)
	s := waitStatus(t, b, "B goes offline", func(s *dayplanv1.SyncStatus) bool {
		return s.GetState() == dayplanv1.SyncState_SYNC_STATE_OFFLINE
	})
	since := s.GetLastSuccessAt().AsTime()

	b.Clock.Set(since.Add(24*time.Hour + time.Minute))
	s = waitStatus(t, b, "B draws attention after a day of failures", func(s *dayplanv1.SyncStatus) bool {
		return s.GetAttention()
	})
	if s.GetState() != dayplanv1.SyncState_SYNC_STATE_OFFLINE || s.GetLastError() == "" || !s.GetLastSuccessAt().AsTime().Equal(since) {
		t.Errorf("after a day: status %v, want offline with a reason and the last success at %s", s, since)
	}

	startHub(t, a)
	s = waitStatus(t, b, "a successful sync clears the notice", func(s *dayplanv1.SyncStatus) bool {
		return synced(s) && !s.GetAttention()
	})
	if s.GetLastError() != "" || s.GetFailingSince() != nil {
		t.Errorf("after a success: status %v, want no failure", s)
	}
}

// AC-25: a joined Mac whose device was revoked shows unauthorized with attention, can't show a
// pairing link, and can reset sync.
func TestAC25_RevokedDeviceStatus(t *testing.T) {
	a, b := joinedPair(t)
	if err := revoke(a, syncState(t, b.Desktop).Pairing.DeviceID); err != nil {
		t.Fatalf("RevokeSyncDevice(B): %v", err)
	}
	s := waitStatus(t, b, "B reports it was removed", func(s *dayplanv1.SyncStatus) bool {
		return s.GetState() == dayplanv1.SyncState_SYNC_STATE_UNAUTHORIZED
	})
	if s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_JOINED || !s.GetAttention() {
		t.Errorf("revoked: status %v, want joined, unauthorized, with attention", s)
	}
	_, err := b.SyncControl().CreatePairingLink(context.Background(), connect.NewRequest(&dayplanv1.CreatePairingLinkRequest{}))
	harness.WantCode(t, "CreatePairingLink on a removed device", err, connect.CodeFailedPrecondition)
	if s := resetSync(t, b); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_OFF || s.GetAttention() {
		t.Errorf("after ResetSync: status %v, want off without attention", s)
	}
}
