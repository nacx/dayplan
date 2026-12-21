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

package androidgestures_test

import (
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Every drop below is the one the phone sends for the gesture in the AC: the visible rows right
// above and below the drop point (the dragged task left out) and the parent whose subtask list the
// point is in (empty: the top level), as the Mac's order.ts Drop.

// AC-11: C dropped between A and B in today's view reads A, C, B at once in the core's view (one
// new revision), and still A, C, B after a restart of the app (the same database reopened).
func TestAC11_DragReorders(t *testing.T) {
	stack := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := stack.Client()
	a := add(t, c, "A", nil)
	b := add(t, c, "B", nil)
	cc := add(t, c, "C", nil)
	before := harness.All(t, c)

	res := drop(t, c, dropReq{id: cc, day: harness.Today, above: a, below: b})
	if res.GetRevision() <= before.Revision {
		t.Errorf("revision after the drop = %d, want > %d", res.GetRevision(), before.Revision)
	}
	if res.GetTask().GetId() != cc {
		t.Errorf("the response's task = %q, want C", res.GetTask().GetTitle())
	}
	wantRows(t, "after the drop", view(t, c, harness.Today), "A", "C", "B")

	c = stack.Restart(t)
	wantRows(t, "after a restart", view(t, c, harness.Today), "A", "C", "B")
}

// AC-11 (other days): a drop in tomorrow's view reorders tomorrow's tasks the same way.
func TestAC11_DragReordersOnAnotherDay(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", harness.DayOffset(1))
	add(t, c, "B", harness.DayOffset(1))
	cc := add(t, c, "C", harness.DayOffset(1))
	drop(t, c, dropReq{id: cc, day: harness.DayOffset(1), below: a})
	wantRows(t, "tomorrow after the drop", view(t, c, harness.DayOffset(1)), "C", "A", "B")
}

// AC-12: B (top-level, no subtasks) dropped on the right part of top-level A (the drop names A as
// the parent and no rows) becomes A's last subtask, after A's existing subtask A1.
func TestAC12_DragMakesASubtask(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	sub(t, c, "A1", a)
	b := add(t, c, "B", nil)
	add(t, c, "C", nil)
	wantFixture(t, "before", view(t, c, harness.Today), "A", "A1", "B", "C")

	drop(t, c, dropReq{id: b, day: harness.Today, parent: a})
	v := view(t, c, harness.Today)
	wantTitles(t, "after the drop", v, "A", "C")
	wantSubs(t, "after the drop", v, "A", "A1", "B")
	if got := harness.All(t, c).Task(t, b).GetParentId(); got != a {
		t.Errorf("B's stored parent = %q, want A", got)
	}
}

// AC-13: the core refuses a nest the Mac refuses, and nothing changes: a task with subtasks, a
// repeating task, or any task under a Done top-level task. (The phone's gesture reads such a drop
// as a gap or nothing: JVM GesturesAcceptanceTest.ac13_*.)
func TestAC13_NestIsRefusedWhereTheMacRefusesIt(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	p := add(t, c, "P", nil)
	sub(t, c, "P1", p)
	r := add(t, c, "R", nil)
	harness.SetRecurrence(t, c, seed, r, harness.Daily())
	d := add(t, c, "D", nil)
	harness.Complete(t, c, seed, d)
	x := add(t, c, "X", nil)
	wantFixture(t, "before", view(t, c, harness.Today), "A", "P", "P1", "R", "D", "X")

	wantRefused(t, c, "a task with subtasks under A", dropReq{id: p, day: harness.Today, parent: a}, connect.CodeFailedPrecondition)
	wantRefused(t, c, "a repeating task under A", dropReq{id: r, day: harness.Today, parent: a}, connect.CodeFailedPrecondition)
	wantRefused(t, c, "a task under a Done task", dropReq{id: x, day: harness.Today, parent: d}, connect.CodeFailedPrecondition)
	wantRows(t, "after the refusals", view(t, c, harness.Today), "A", "P", "P1", "R", "D", "X")

	// The control: a plain task under the open A nests, so the refusals above are the nest rule's.
	drop(t, c, dropReq{id: x, day: harness.Today, parent: a})
	wantSubs(t, "the control nest", view(t, c, harness.Today), "A", "X")
}

// AC-14: A1 (A's subtask) dropped in the top-level gap after A's block becomes top-level right
// after A.
func TestAC14_DragUnnests(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	a1 := sub(t, c, "A1", a)
	b := add(t, c, "B", nil)
	wantFixture(t, "before", view(t, c, harness.Today), "A", "A1", "B")

	drop(t, c, dropReq{id: a1, day: harness.Today, above: a, below: b})
	v := view(t, c, harness.Today)
	wantTitles(t, "after the drop", v, "A", "A1", "B")
	wantSubs(t, "after the drop", v, "A")
	stored := harness.All(t, c).Task(t, a1)
	if stored.GetParentId() != "" {
		t.Errorf("A1's stored parent = %q, want none (top-level)", stored.GetParentId())
	}
	harness.WantDay(t, "A1", stored, harness.Today)
}

// AC-15: A3 dropped between A1 and A2 (A's subtask list) reads A1, A3, A2.
func TestAC15_SubtaskReorder(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	a1 := sub(t, c, "A1", a)
	a2 := sub(t, c, "A2", a)
	a3 := sub(t, c, "A3", a)

	drop(t, c, dropReq{id: a3, day: harness.Today, above: a1, below: a2, parent: a})
	wantSubs(t, "after the drop", view(t, c, harness.Today), "A", "A1", "A3", "A2")
}

// AC-16: parent A (subtasks A1, A2) dropped after B moves as one block: B, A, A1, A2.
func TestAC16_ParentDragsAsABlock(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	sub(t, c, "A1", a)
	sub(t, c, "A2", a)
	b := add(t, c, "B", nil)

	drop(t, c, dropReq{id: a, day: harness.Today, above: b})
	wantRows(t, "after the drop", view(t, c, harness.Today), "B", "A", "A1", "A2")
}

// AC-17: carried-over X (from yesterday) dropped between today's A and B takes today (no longer
// carried over) and today reads A, X, B.
func TestAC17_ACarriedTaskDroppedAmongTodaysTakesToday(t *testing.T) {
	c := harness.NewClient(t)
	x := add(t, c, "X", harness.DayOffset(-1))
	a := add(t, c, "A", nil)
	b := add(t, c, "B", nil)
	before := view(t, c, harness.Today)
	wantFixture(t, "before", before, "X", "A", "B")
	if !must(t, before, "X").GetCarriedOver() {
		t.Fatal("fixture: X isn't carried over")
	}

	drop(t, c, dropReq{id: x, day: harness.Today, above: a, below: b})
	v := view(t, c, harness.Today)
	wantRows(t, "after the drop", v, "A", "X", "B")
	if must(t, v, "X").GetCarriedOver() {
		t.Error("X is still carried over")
	}
	harness.WantDay(t, "X", harness.All(t, c).Task(t, x), harness.Today)
}

// AC-17: today's task A dropped into the carried-over block (between carried Y1 and Y2) lands
// first among today's own tasks and keeps today. (A starts second among today's own, so the drop
// is a change.)
func TestAC17_TodaysTaskDroppedAmongCarriedLandsFirstOfToday(t *testing.T) {
	c := harness.NewClient(t)
	y1 := add(t, c, "Y1", harness.DayOffset(-1))
	y2 := add(t, c, "Y2", harness.DayOffset(-1))
	add(t, c, "B", nil)
	a := add(t, c, "A", nil)
	wantFixture(t, "before", view(t, c, harness.Today), "Y1", "Y2", "B", "A")

	drop(t, c, dropReq{id: a, day: harness.Today, above: y1, below: y2})
	v := view(t, c, harness.Today)
	wantRows(t, "after the drop", v, "Y1", "Y2", "A", "B")
	if must(t, v, "A").GetCarriedOver() {
		t.Error("A is carried over")
	}
	harness.WantDay(t, "A", harness.All(t, c).Task(t, a), harness.Today)
}

// AC-17: reordering inside the carried-over block keeps each task's own day: Y2 dropped above Y1
// (both from yesterday) reads Y2, Y1, both still yesterday's and carried over.
func TestAC17_ReorderingInsideTheCarriedBlockKeepsTheDay(t *testing.T) {
	c := harness.NewClient(t)
	y1 := add(t, c, "Y1", harness.DayOffset(-1))
	y2 := add(t, c, "Y2", harness.DayOffset(-1))
	add(t, c, "A", nil)

	drop(t, c, dropReq{id: y2, day: harness.Today, below: y1})
	v := view(t, c, harness.Today)
	wantRows(t, "after the drop", v, "Y2", "Y1", "A")
	all := harness.All(t, c)
	for _, id := range []string{y1, y2} {
		harness.WantDay(t, "carried task", all.Task(t, id), harness.DayOffset(-1))
	}
	for _, title := range []string{"Y1", "Y2"} {
		if !must(t, v, title).GetCarriedOver() {
			t.Errorf("%s isn't carried over after the reorder", title)
		}
	}
}

// AC-18: a task planned yesterday and completed today, dragged among today's own tasks (completed
// shown), keeps its day: no reschedule, still done.
func TestAC18_CompletedTasksKeepTheirDay(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock)
	done := add(t, c, "Done carried", harness.DayOffset(-1))
	a := add(t, c, "A", nil)
	b := add(t, c, "B", nil)
	harness.Complete(t, c, seed, done)
	wantFixture(t, "before", view(t, c, harness.Today), "Done carried", "A", "B")

	drop(t, c, dropReq{id: done, day: harness.Today, above: a, below: b})
	stored := harness.All(t, c).Task(t, done)
	harness.WantDay(t, "the completed task", stored, harness.DayOffset(-1))
	harness.WantPhase(t, "the completed task", stored, dayplanv1.Phase_PHASE_DONE)
	if find(view(t, c, harness.Today), "Done carried") == nil {
		t.Error("the completed task left today's view")
	}
}

// AC-19: with D (Done) hidden on the phone between A and B, B dropped above A (the phone names
// only A, the visible row below) reads B, A, D with completed shown: hidden tasks keep their
// relative order.
func TestAC19_HiddenCompletedTasksKeepTheirOrder(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	d := add(t, c, "D", nil)
	b := add(t, c, "B", nil)
	harness.Complete(t, c, seed, d)
	wantFixture(t, "before", view(t, c, harness.Today), "A", "D", "B")

	drop(t, c, dropReq{id: b, day: harness.Today, below: a})
	wantRows(t, "after the drop (completed shown)", view(t, c, harness.Today), "B", "A", "D")
}

// AC-20: a drop where the task already is (a top-level task between its neighbours, a subtask
// between its siblings) saves nothing: same revision, no upserted task, the same view.
func TestAC20_ADropOnItsOwnPlaceChangesNothing(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	b := add(t, c, "B", nil)
	cc := add(t, c, "C", nil)
	a1 := sub(t, c, "A1", a)
	a2 := sub(t, c, "A2", a)
	for _, tc := range []struct {
		name string
		req  dropReq
	}{
		{"B between A and C", dropReq{id: b, day: harness.Today, above: a, below: cc}},
		{"A1 first under A", dropReq{id: a1, day: harness.Today, below: a2, parent: a}},
		{"C at the end", dropReq{id: cc, day: harness.Today, above: b}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := harness.All(t, c)
			beforeView := rows(view(t, c, harness.Today))
			res := drop(t, c, tc.req)
			if res.GetRevision() != before.Revision {
				t.Errorf("revision = %d, want the unchanged %d", res.GetRevision(), before.Revision)
			}
			if n := len(res.GetUpserted()); n != 0 {
				t.Errorf("upserted %d tasks, want none", n)
			}
			if after := harness.All(t, c); !after.Equal(before) {
				t.Errorf("the stored tasks changed: %v → %v", before.Titles(), after.Titles())
			}
			wantRows(t, "after the drop", view(t, c, harness.Today), beforeView...)
		})
	}
}

// AC-21: a drop against a list a sync changed meanwhile is refused (FAILED_PRECONDITION) and
// nothing changes: the row below the point moved to tomorrow by another client, deleted by
// another client, or nested under another task (no longer a top-level row).
func TestAC21_AStaleDropIsRefused(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, c dayplanv1connect.PlannerServiceClient, a, b string)
	}{
		{"moved to tomorrow", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, _, b string) {
			harness.Move(t, c, other, b, harness.DayOffset(1), "", "")
		}},
		{"deleted", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, _, b string) {
			harness.Remove(t, c, other, b)
		}},
		{"nested", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, a, b string) {
			harness.Nest(t, c, other, b, a)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := harness.NewClient(t)
			a := add(t, c, "A", nil)
			b := add(t, c, "B", nil)
			cc := add(t, c, "C", nil)
			tc.change(t, c, a, b)
			wantRefused(t, c, "C between A and B after B "+tc.name, dropReq{id: cc, day: harness.Today, above: a, below: b}, connect.CodeFailedPrecondition)

			// The control: a drop against the latest list lands, so the refusal is the stale rows'.
			drop(t, c, dropReq{id: a, day: harness.Today, above: cc})
			if got := titles(view(t, c, harness.Today)); len(got) == 0 || got[len(got)-1] != "A" {
				t.Errorf("after the fresh drop of A after C: top-level rows %v, want A last", got)
			}
		})
	}
}

// AC-21 (edge: the dragged task deleted by a sync during the drag): the drop is NOT_FOUND (the
// phone ends the drag silently) and nothing changes.
func TestAC21_ADropOfADeletedTaskIsNotFound(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	b := add(t, c, "B", nil)
	cc := add(t, c, "C", nil)
	harness.Remove(t, c, other, cc)
	wantRefused(t, c, "a deleted task", dropReq{id: cc, day: harness.Today, above: a, below: b}, connect.CodeNotFound)
	wantRefused(t, c, "an unknown task", dropReq{id: "00000000-0000-4000-8000-000000000001", day: harness.Today, above: a}, connect.CodeNotFound)
}
