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

package dependencies_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-2: a task stays blocked while any blocker is unfinished; completing the last one unblocks
// it and uncompleting a blocker blocks it again.
func TestAC2_CompletingTheBlockerUnblocks(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Get quote A", nil)
	cc := harness.Add(t, c, clientA, "Get quote C", harness.DayOffset(-2)) // carried over from an earlier day
	b := harness.Add(t, c, clientA, "Choose supplier", nil)
	harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	harness.Link(t, c, clientA, b.GetId(), cc.GetId(), blockedBy)
	harness.WantBlocked(t, "blocked by A and C", all(t, c).Task(t, b.GetId()), true)

	steps := []struct {
		name    string
		do      func()
		blocked bool
	}{
		{"A completed", func() { harness.Complete(t, c, clientA, a.GetId()) }, true},
		{"C completed too", func() { harness.Complete(t, c, clientA, cc.GetId()) }, false},
		{"C uncompleted", func() { harness.Uncomplete(t, c, clientA, cc.GetId()) }, true},
		{"C's uncomplete undone", func() { harness.Undo(t, c, clientA) }, false},
		{"C's uncomplete redone", func() { harness.Redo(t, c, clientA) }, true},
	}
	for _, step := range steps {
		step.do()
		got := all(t, c).Task(t, b.GetId())
		harness.WantBlocked(t, step.name, got, step.blocked)
		// Completed blockers keep their links.
		wantLinks(t, step.name, got, map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy, cc.GetId(): roleBlockedBy})
	}
}

// AC-12: a blocker on a later day blocks, and a read of only today returns the link with the
// other task's title and day.
func TestAC12_CrossDayLinks(t *testing.T) {
	c := harness.NewClient(t)
	later := harness.DayOffset(5)
	a := harness.Add(t, c, clientA, "Collect the parcel", later)
	b := harness.Add(t, c, clientA, "Assemble the shelf", nil)
	harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)

	s := read(t, c, harness.Today, harness.Today)
	if s.Find(a.GetId()) != nil {
		t.Fatal("today's read lists A, which is planned in 5 days")
	}
	got := s.Task(t, b.GetId())
	harness.WantBlocked(t, "today's read", got, true)
	wantLinks(t, "today's read", got, map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})

	other, ok := s.related[a.GetId()]
	if !ok {
		t.Fatalf("today's read: A is not among the related tasks (related: %d tasks)", len(s.related))
	}
	if other.GetTitle() != a.GetTitle() {
		t.Errorf("related A: title %q, want %q", other.GetTitle(), a.GetTitle())
	}
	if !proto.Equal(other.GetDay(), later) {
		t.Errorf("related A: day %v, want %v", other.GetDay(), later)
	}
	wantLinks(t, "related A", other, map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
}

// AC-13: a watcher sees another client's link, replace and unlink, and the dependents of a
// completed or uncompleted blocker, with their links and blocked state.
func TestAC13_ChangesAreStreamed(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Fix the bug", nil)
	b := harness.Add(t, c, clientA, "Release the fix", nil)
	w := harness.Watch(t, c)

	hardB := map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy}
	hardA := map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks}
	softB := map[string]dayplanv1.LinkRole{a.GetId(): roleDependsOn}
	softA := map[string]dayplanv1.LinkRole{b.GetId(): roleNeededBy}

	steps := []struct {
		name    string
		do      func() uint64
		b, a    map[string]dayplanv1.LinkRole // nil = the task needn't be in the event
		blocked bool
	}{
		{"link", func() uint64 { return harness.Link(t, c, clientB, b.GetId(), a.GetId(), blockedBy).GetRevision() }, hardB, hardA, true},
		{"complete the blocker", func() uint64 { return harness.Complete(t, c, clientB, a.GetId()).GetRevision() }, hardB, nil, false},
		{"uncomplete the blocker", func() uint64 { return harness.Uncomplete(t, c, clientB, a.GetId()).GetRevision() }, hardB, nil, true},
		{"replace", func() uint64 { return harness.Link(t, c, clientB, b.GetId(), a.GetId(), dependsOn).GetRevision() }, softB, softA, false},
		{"unlink", func() uint64 { return unlink(t, c, clientB, a.GetId(), b.GetId()).GetRevision() }, noLinks, noLinks, false},
	}
	for _, step := range steps {
		ev := w.At(t, step.do())
		if ev.GetOriginClientId() != clientB {
			t.Errorf("%s: origin %q, want %q", step.name, ev.GetOriginClientId(), clientB)
		}
		gotB := mustUpserted(t, step.name, ev, b.GetId())
		wantLinks(t, step.name+" (event)", gotB, step.b)
		harness.WantBlocked(t, step.name+" (event)", gotB, step.blocked)
		if step.a != nil {
			wantLinks(t, step.name+" (event)", mustUpserted(t, step.name, ev, a.GetId()), step.a)
		}
	}
}

// AC-15: a blocked task still counts as pending and can be started, edited and completed.
func TestAC15_BlockedTasksStillPendingAndActionable(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Receive invoice", nil)
	b := harness.Add(t, c, clientA, "Pay invoice", nil)
	harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	harness.WantBlocked(t, "linked", all(t, c).Task(t, b.GetId()), true)

	if got, want := harness.PendingCount(t, c), int32(2); got != want {
		t.Errorf("pending count = %d, want %d (A and the blocked B)", got, want)
	}

	started := harness.Start(t, c, clientA, b.GetId()).GetTask()
	if started.GetPhase() != dayplanv1.Phase_PHASE_DOING {
		t.Errorf("start blocked B: phase %s, want %s", started.GetPhase(), dayplanv1.Phase_PHASE_DOING)
	}
	edited := harness.SetTitle(t, c, clientA, b.GetId(), "Pay the invoice").GetTask()
	if edited.GetTitle() != "Pay the invoice" {
		t.Errorf("edit blocked B: title %q, want %q", edited.GetTitle(), "Pay the invoice")
	}
	got := all(t, c).Task(t, b.GetId())
	harness.WantBlocked(t, "started and edited", got, true) // A is still unfinished
	wantLinks(t, "started and edited", got, map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})

	done := harness.Complete(t, c, clientA, b.GetId()).GetTask()
	if done.GetPhase() != dayplanv1.Phase_PHASE_DONE {
		t.Errorf("complete blocked B: phase %s, want %s", done.GetPhase(), dayplanv1.Phase_PHASE_DONE)
	}
	if got, want := harness.PendingCount(t, c), int32(1); got != want {
		t.Errorf("after completing B: pending count = %d, want %d (A)", got, want)
	}
}
