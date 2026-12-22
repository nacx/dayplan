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

package androidskeleton_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// quiet is how long a negative check on the sync loop watches for requests: longer than the
// client's poll and its backoff floor together, so a running loop would have made one.
const quiet = syncclient.DefaultPoll + 2*syncclient.DefaultBackoffFloor

// AC-9: a fresh replica's sync status is unpaired, one pass now fails with "not paired", and the
// started loop makes no request. A fresh replica knows no worker, so the "no request" part is
// observed on a replica that was paired with a worker and then unpaired (ResetSync): it still
// sends that worker nothing.
func TestAC9_SyncIsIdleWhileUnpaired(t *testing.T) {
	t.Parallel()
	t.Run("fresh replica", func(t *testing.T) {
		c := open(t, dbPath(t))
		if s := syncStatus(t, c); s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNPAIRED {
			t.Errorf("a fresh replica's sync state is %v, want unpaired", s.GetState())
		}
		err := c.SyncOnce()
		if err == nil || err.Error() != bridge.ErrNotPairedMessage {
			t.Errorf("SyncOnce while unpaired = %v, want %q", err, bridge.ErrNotPairedMessage)
		}
		c.StartSync()
		t.Cleanup(c.StopSync)
		if s := syncStatus(t, c); s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNPAIRED {
			t.Errorf("with the loop started, the sync state is %v, want unpaired", s.GetState())
		}
	})

	t.Run("unpaired after pairing", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		c := open(t, dbPath(t))
		join(t, c, setupLink(t, st))
		var reset dayplanv1.ResetSyncResponse
		mustCall(t, c, dayplanv1connect.SyncControlServiceResetSyncProcedure, &dayplanv1.ResetSyncRequest{}, &reset)
		if s := syncStatus(t, c); s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNPAIRED {
			t.Fatalf("after ResetSync the sync state is %v, want unpaired", s.GetState())
		}
		err := c.SyncOnce()
		if err == nil || err.Error() != bridge.ErrNotPairedMessage {
			t.Errorf("SyncOnce after unpairing = %v, want %q", err, bridge.ErrNotPairedMessage)
		}

		calls := workerCalls(st)
		c.StartSync()
		t.Cleanup(c.StopSync)
		add(t, c, "Local only", nil)
		time.Sleep(quiet) // no sync point: an idle loop has nothing to report
		if n := workerCalls(st) - calls; n != 0 {
			t.Errorf("the unpaired replica's sync loop sent the worker %d requests, want none", n)
		}
	})
}

// AC-10: a replica the bridge pairs with a running worker (by a pairing link carrying the
// worker's address, fingerprint and code) and whose loop is started sends a task added with Call
// to the worker within 5 s, receives within 5 s a task a second replica pushed, and reports a
// syncing state with a last success.
func TestAC10_PairAndSyncThroughTheBridge(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	desktop := harness.NewDesktop(t, harness.Now)
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	desktop.Pair(t, st, code)
	_, observer := st.Register(t, "observer")

	c := open(t, dbPath(t))
	join(t, c, pairingLink(t, st))
	c.StartSync()
	t.Cleanup(c.StopSync)

	local := add(t, c, "From the phone", nil)
	eventually(t, 5*time.Second, "the phone's task reaches the worker", func() bool {
		records, _ := harness.SyncPullAll(t, st.Client(observer), 0, 500)
		for _, r := range records {
			if r.GetEntityId() == local.GetId() {
				return true
			}
		}
		return false
	})

	remote := harness.Add(t, desktop.Stack.Client(), me, "From the desktop", today())
	if err := desktop.SyncOnce(); err != nil {
		t.Fatalf("the desktop's sync pass: %v", err)
	}
	eventually(t, 5*time.Second, "the desktop's task reaches the phone", func() bool {
		return find(snapshot(t, c, today(), today()), remote.GetId()) != nil
	})

	eventually(t, 5*time.Second, "the phone reports a syncing state with a last success", func() bool {
		return synced(syncStatus(t, c))
	})
}

// AC-11: on a bridge replica paired with an unreachable worker, a reminder already overdue when
// the core opens is not delivered on WatchReminders before the first sync attempt has ended;
// once that attempt fails it is delivered, marked late (the ADR 0037 hold, released by the
// attempt rather than by its 10 s cap).
func TestAC11_TheLateReminderHoldIsBound(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	path := dbPath(t)
	c, err := bridge.Open(path, deviceName, "", nil, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	join(t, c, setupLink(t, st))
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// The app last ran five minutes ago and set a reminder for three minutes ago.
	now := time.Now()
	var task *dayplanv1.Task
	seedAt(t, path, now.Add(-5*time.Minute), func(pc dayplanv1connect.PlannerServiceClient) {
		task = harness.Add(t, pc, me, "Call the bank", nil)
		harness.SetReminder(t, pc, me, task.GetId(), now.Add(-3*time.Minute))
	})

	st.Proxy().Cut()
	c = open(t, path)
	s, r := stream(t, c, dayplanv1connect.PlannerServiceWatchRemindersProcedure, &dayplanv1.WatchRemindersRequest{})
	t.Cleanup(s.Cancel)
	if status, _ := r.waitHeaders(t); status != http.StatusOK {
		t.Fatalf("WatchReminders: status %d, want 200", status)
	}
	var opening dayplanv1.WatchRemindersResponse
	r.message(t, 0, &opening)
	if opening.GetReminder() != nil {
		t.Fatalf("the opening message delivers %v before any sync attempt", opening.GetReminder())
	}
	if n := st.Proxy().Attempts(); n != 0 {
		t.Fatalf("fixture: %d sync attempts before the loop started", n)
	}

	watched := time.Now()
	c.StartSync()
	t.Cleanup(c.StopSync)
	r.wait(t, core.HoldMax+5*time.Second, "the late reminder", func() bool { return len(r.msgs) > 1 || r.ends > 0 })
	attempts := st.Proxy().Attempts()
	elapsed := time.Since(watched)

	var due dayplanv1.WatchRemindersResponse
	r.message(t, 1, &due)
	if attempts == 0 {
		t.Errorf("the overdue reminder was delivered before any sync attempt")
	}
	if elapsed >= core.HoldMax {
		t.Errorf("the overdue reminder came %s after watching: released by the hold's cap, not by the failed attempt", elapsed)
	}
	got := due.GetReminder()
	if got.GetTaskId() != task.GetId() {
		t.Fatalf("delivered reminder of task %q, want %q", got.GetTaskId(), task.GetId())
	}
	if !got.GetLate() {
		t.Error("the overdue reminder is not marked late")
	}
}

// AC-12: Close with 2 open streams and a started, paired sync loop ends each stream exactly once
// and stops the loop (the worker sees no request after Close returns); a Call after Close fails
// without a panic; Open on the same path succeeds again.
func TestAC12_CloseEndsEverythingCleanly(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	path := dbPath(t)
	c, err := bridge.Open(path, deviceName, "", nil, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	join(t, c, setupLink(t, st))
	c.StartSync()
	task := add(t, c, "Before close", nil)
	eventually(t, soon, "the loop syncs", func() bool { return synced(syncStatus(t, c)) })
	_, changes := watchChanges(t, c)
	_, counts := stream(t, c, dayplanv1connect.PlannerServiceWatchPendingCountProcedure, &dayplanv1.WatchPendingCountRequest{})
	var first dayplanv1.WatchPendingCountResponse
	counts.message(t, 0, &first)

	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	st.Proxy().Cut() // counts every connection the phone attempts from now on
	for name, r := range map[string]*recorder{"WatchChanges": changes, "WatchPendingCount": counts} {
		r.waitEnd(t)
		r.wantEndedOnce(t, name)
	}

	t.Run("calls after Close", func(t *testing.T) {
		r, err := call(c, dayplanv1connect.PlannerServiceAddTaskProcedure, &dayplanv1.AddTaskRequest{ClientId: me, Title: "After close"})
		if err == nil && r != nil && r.Status == http.StatusOK {
			t.Error("AddTask after Close succeeded, want an error or an error response")
		}
		if err != nil && err.Error() != bridge.ErrClosedMessage {
			t.Errorf("Call after Close: error %q, want %q", err, bridge.ErrClosedMessage)
		}
		if _, err := c.StartStream(http.MethodPost, dayplanv1connect.PlannerServiceWatchChangesProcedure, streamHeaders,
			envelope(marshal(t, &dayplanv1.WatchChangesRequest{})), newRecorder()); err == nil {
			t.Error("StartStream after Close succeeded, want an error")
		}
		if err := c.SyncOnce(); err == nil || err.Error() != bridge.ErrClosedMessage {
			t.Errorf("SyncOnce after Close = %v, want %q", err, bridge.ErrClosedMessage)
		}
		c.StartSync() // a no-op
		c.StopSync()
		if err := c.Close(); err != nil {
			t.Errorf("a second Close: %v, want nil", err)
		}
	})

	time.Sleep(quiet) // a running loop would retry the cut connection within this
	if n := st.Proxy().Attempts(); n != 0 {
		t.Errorf("the phone attempted %d connections to the worker after Close returned, want none", n)
	}

	reopened := open(t, path)
	if find(snapshot(t, reopened, today(), today()), task.GetId()) == nil {
		t.Errorf("the reopened replica lacks task %s", task.GetId())
	}
	if s := syncStatus(t, reopened); s.GetState() == dayplanv1.SyncState_SYNC_STATE_UNPAIRED {
		t.Error("the reopened replica forgot its pairing")
	}
}
