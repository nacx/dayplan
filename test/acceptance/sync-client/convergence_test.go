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

package syncclient_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// syncOrigin is the prefix of the origin of changes merged from another replica.
var syncOrigin = string(core.SyncClient(""))

// AC-8: with two paired desktops running, a task created, edited, moved, linked, completed and
// deleted on A shows each change on B through the planner API within 5 s, and B's change stream
// emits it with a `sync:` origin.
func TestAC8_LiveEditsReachTheOtherDesktop(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	ca, cb := a.Stack.Client(), b.Stack.Client()
	other := harness.Add(t, ca, me, "prerequisite", nil).GetId()
	pairAll(t, st, a, b)
	a.Start()
	b.Start()
	waitConverged(t, 10*time.Second, a, b)

	var id string
	for _, step := range []struct {
		name string
		do   func()
		// want reports whether B's task (nil when absent) shows the change.
		want func(task *dayplanv1.Task, removed bool) bool
	}{
		{"create", func() { id = harness.Add(t, ca, me, "live", nil).GetId() }, func(task *dayplanv1.Task, _ bool) bool {
			return task.GetTitle() == "live"
		}},
		{"edit", func() { harness.SetTitle(t, ca, me, id, "live, edited") }, func(task *dayplanv1.Task, _ bool) bool {
			return task.GetTitle() == "live, edited"
		}},
		{"move", func() { harness.Move(t, ca, me, id, harness.DayOffset(1), "", "") }, func(task *dayplanv1.Task, _ bool) bool {
			return task != nil && harness.SameDay(task.GetDay(), harness.DayOffset(1))
		}},
		{"link", func() { harness.Link(t, ca, me, id, other, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON) }, func(task *dayplanv1.Task, _ bool) bool {
			return harness.LinksOf(task)[other] == dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON
		}},
		{"complete", func() { harness.Complete(t, ca, me, id) }, func(task *dayplanv1.Task, _ bool) bool {
			return task.GetPhase() == dayplanv1.Phase_PHASE_DONE
		}},
		{"delete", func() { harness.Remove(t, ca, me, id) }, func(_ *dayplanv1.Task, removed bool) bool {
			return removed
		}},
	} {
		w := harness.Watch(t, cb)
		start := time.Now()
		step.do()
		var ev *dayplanv1.WatchChangesResponse
		for ev == nil {
			next := w.Next(t)
			if step.want(harness.Upserted(next, id), slices.Contains(next.GetRemovedIds(), id)) {
				ev = next
			}
		}
		if took := time.Since(start); took > 5*time.Second {
			t.Errorf("%s: B's change stream emitted it after %s, want within 5 s", step.name, took)
		}
		if origin := ev.GetOriginClientId(); !strings.HasPrefix(origin, syncOrigin) {
			t.Errorf("%s: B's event has origin %q, want a %q origin", step.name, origin, syncOrigin)
		}
		if task := find(t, b, id); !step.want(task, task == nil) {
			t.Errorf("%s: B's planner API shows %v", step.name, task)
		}
	}
}

// AC-9: desktop A with tasks paired to an empty worker, and desktop B with other tasks pairing
// afterwards: once both sync they have converged on the union of both task sets. Pairing A again
// with another worker resets its cursor and pushes its whole state there.
func TestAC9_ExistingDataMergesOnPairing(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now.Add(time.Minute))
	for _, title := range []string{"a one", "a two"} {
		harness.Add(t, a.Stack.Client(), me, title, nil)
	}
	for _, title := range []string{"b one", "b two"} {
		harness.Add(t, b.Stack.Client(), me, title, nil)
	}
	a.Pair(t, st, setupCode(t, st))
	if err := a.SyncOnce(); err != nil {
		t.Fatalf("A: SyncOnce: %v", err)
	}
	b.Pair(t, st, pairingCode(t, st))
	syncUntilQuiet(t, b, a)
	wantConverged(t, a, b)
	if got, want := titles(t, b), []string{"a one", "a two", "b one", "b two"}; !slices.Equal(got, want) {
		t.Errorf("titles %v, want the union %v", got, want)
	}

	t.Run("pairing again with another worker pushes the whole state", func(t *testing.T) {
		other := harness.NewSyncStack(t)
		a.Pair(t, other, setupCode(t, other))
		if s := status(t, a.Path()); s["cursor"] != "0" {
			t.Errorf("status: cursor: %q after pairing again, want 0", s["cursor"])
		}
		if err := a.SyncOnce(); err != nil {
			t.Fatalf("A: SyncOnce: %v", err)
		}
		wantWorkerHoldsAll(t, other, a)
		if _, head := workerRecords(t, other); a.Status().Cursor != int64(head) { //nolint:gosec // seqs are far below 2^63
			t.Errorf("A's cursor %d, want the new worker's head %d", a.Status().Cursor, head)
		}
	})
}

// AC-10: with two paired desktops running, while the worker is unreachable both edit different
// tasks and the same task; status shows an error meanwhile; once the worker is back they converge
// within 10 s without a restart, and status shows a newer last successful sync and no last error.
func TestAC10_OfflineEditsCatchUp(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	ca, cb := a.Stack.Client(), b.Stack.Client()
	shared := harness.Add(t, ca, me, "shared", nil).GetId()
	pairAll(t, st, a, b)
	a.Start()
	b.Start()
	waitConverged(t, 10*time.Second, a, b)
	eventually(t, 10*time.Second, "both report a successful sync", func() bool {
		return a.Status().LastSuccessMs != 0 && b.Status().LastSuccessMs != 0
	})
	before := map[string]int64{"A": a.Status().LastSuccessMs, "B": b.Status().LastSuccessMs}

	st.Proxy().Cut()
	a.Clock.Set(harness.Now.Add(time.Minute))
	b.Clock.Set(harness.Now.Add(time.Minute))
	harness.Add(t, ca, me, "offline on A", nil)
	harness.Add(t, cb, me, "offline on B", nil)
	harness.SetTitle(t, ca, me, shared, "shared, from A")
	harness.SetTitle(t, cb, me, shared, "shared, from B")
	harness.SetNotes(t, cb, me, shared, "notes from B")
	eventually(t, 10*time.Second, "both report an error while the worker is down", func() bool {
		sa, sb := a.Status(), b.Status()
		return sa.LastError != "" && sa.State == syncclient.StateOffline && sb.LastError != "" && sb.State == syncclient.StateOffline
	})

	a.Clock.Set(harness.Now.Add(2 * time.Minute))
	b.Clock.Set(harness.Now.Add(2 * time.Minute))
	restored := time.Now()
	st.Proxy().Restore()
	waitConverged(t, 10*time.Second, a, b)
	eventually(t, 10*time.Second-time.Since(restored), "both report a newer successful sync and no error", func() bool {
		sa, sb := a.Status(), b.Status()
		return sa.LastError == "" && sb.LastError == "" && sa.LastSuccessMs > before["A"] && sb.LastSuccessMs > before["B"]
	})
	for _, title := range []string{"offline on A", "offline on B"} {
		if !slices.Contains(titles(t, a), title) {
			t.Errorf("the converged desktops lack %q", title)
		}
	}
}

// AC-11: two paired desktops edit the same task's fields, day and status, and the links among
// three tasks, between syncs; after both sync they have converged.
func TestAC11_ConcurrentEditsConverge(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	ca, cb := a.Stack.Client(), b.Stack.Client()
	t1 := harness.Add(t, ca, me, "one", nil).GetId()
	t2 := harness.Add(t, ca, me, "two", nil).GetId()
	t3 := harness.Add(t, ca, me, "three", nil).GetId()
	pairAll(t, st, a, b)
	syncUntilQuiet(t, a, b)
	wantConverged(t, a, b)

	a.Clock.Set(harness.Now.Add(time.Second))
	b.Clock.Set(harness.Now.Add(2 * time.Second))
	blocked := dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY
	harness.SetTitle(t, ca, me, t1, "one, from A")
	harness.SetNotes(t, ca, me, t1, "notes from A")
	harness.SetPriority(t, ca, me, t1, dayplanv1.Priority_PRIORITY_HIGH)
	harness.Move(t, ca, me, t1, harness.DayOffset(1), "", "")
	harness.Complete(t, ca, me, t1)
	harness.Link(t, ca, me, t2, t1, blocked)
	harness.Link(t, ca, me, t3, t2, blocked)

	harness.SetTitle(t, cb, me, t1, "one, from B")
	harness.SetPriority(t, cb, me, t1, dayplanv1.Priority_PRIORITY_LOW)
	harness.Move(t, cb, me, t1, harness.DayOffset(2), "", "")
	harness.SetPhase(t, cb, me, t1, dayplanv1.Phase_PHASE_WAITING_FOR_REVIEW)
	harness.Link(t, cb, me, t1, t3, blocked)

	syncUntilQuiet(t, a, b)
	wantConverged(t, a, b)
}

// AC-12: when a synced desktop B stops, A edits, and B starts again, B receives A's edits; B's
// cursor after the restart continues from the saved one (it doesn't pull from 0: a record it
// skipped before isn't skipped again), and nothing is applied twice (B's own task is unchanged).
func TestAC12_RestartsKeepThePosition(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	ca := a.Stack.Client()
	edited := harness.Add(t, ca, me, "from A", nil).GetId()
	own := harness.Add(t, b.Stack.Client(), me, "B's own", nil).GetId()
	pairAll(t, st, a, b)
	harness.SyncPush(t, rawClient(t, st), taskRecord(newReplicaID(), "title", newReplicaID(), 1, titleValue(t, "sealed")))
	a.Start()
	b.Start()
	waitConverged(t, 10*time.Second, a, b)
	eventually(t, 10*time.Second, "B skipped the sealed record and caught up", func() bool {
		_, head := workerRecords(t, st)
		s := b.Status()
		return s.Skipped >= 1 && s.Cursor == int64(head) && s.Pending == 0 //nolint:gosec // seqs are far below 2^63
	})
	b.Stop()
	progress := syncState(t, b).Progress
	saved := progress.Cursor
	if saved == 0 {
		t.Fatal("fixture: B saved no cursor")
	}
	if progress.Skipped != 1 {
		t.Fatalf("B counted the sealed record as skipped %d times before stopping, want once (the cursor moves past it)", progress.Skipped)
	}
	ownBefore := find(t, b, own)

	added := harness.Add(t, ca, me, "while B was away", nil).GetId()
	harness.SetTitle(t, ca, me, edited, "from A, edited")
	eventually(t, 10*time.Second, "A pushed its edits", func() bool {
		return workerHas(t, st, a, added) && workerHas(t, st, a, edited)
	})

	b.Restart(t)
	if s := b.Status(); s.Cursor != saved || s.Skipped != 1 {
		t.Errorf("B's status after the restart: cursor %d and %d skipped, want the saved %d and 1", s.Cursor, s.Skipped, saved)
	}
	b.Start()
	waitConverged(t, 10*time.Second, a, b)
	s := b.Status()
	if s.Cursor < saved {
		t.Errorf("B's cursor %d went below the saved %d", s.Cursor, saved)
	}
	if s.Skipped != 1 {
		t.Errorf("B has skipped %d records, want still 1: it pulled from before its saved cursor", s.Skipped)
	}
	if ownAfter := find(t, b, own); !proto.Equal(ownAfter, ownBefore) {
		t.Errorf("B's own task changed after the restart:\n%v\nwant\n%v", ownAfter, ownBefore)
	}
}

// AC-13: when the worker restarts on the same data, both running clients reopen Watch by
// themselves, and an edit on A after the restart reaches B within 5 s.
func TestAC13_WorkerRestartAndWatch(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	harness.Add(t, a.Stack.Client(), me, "before the restart", nil)
	pairAll(t, st, a, b)
	a.Start()
	b.Start()
	waitConverged(t, 10*time.Second, a, b)
	eventually(t, 10*time.Second, "both clients open Watch", func() bool { return st.Calls("Watch") >= 2 })
	watches := st.Calls("Watch")

	st.Restart(t)
	eventually(t, 10*time.Second, "both clients reopen Watch", func() bool { return st.Calls("Watch") >= watches+2 })
	id := harness.Add(t, a.Stack.Client(), me, "after the restart", nil).GetId()
	eventually(t, 5*time.Second, "B shows A's edit", func() bool { return find(t, b, id) != nil })
}
