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

package androiddetails_test

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-11: with T and U on today and Y on Friday: the picker's empty query lists today's tasks but not
// T (nor a subtask or a completed task); "Y" finds Friday's Y. Y picked as Blocked by blocks T (the
// task view and T's row follow); U picked as Depends on links it; Y picked again unlinks it; an
// unlink is gone at once and after a restart.
func TestAC11_AddAndRemoveLinks(t *testing.T) {
	s := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := s.Client()
	task := add(t, c, "T", nil)
	u := add(t, c, "U", nil)
	y := add(t, c, "Y", fri)
	child := sub(t, c, "U child", u)
	done := add(t, c, "Done today", nil)
	harness.Complete(t, c, seed, done)
	w, _ := first(t, c, task)

	empty := search(t, c, task, "", today)
	if !slices.Contains(candidateIDs(empty), u) {
		t.Errorf("the empty query doesn't list today's U: %v", candidateIDs(empty))
	}
	for name, id := range map[string]string{"T itself": task, "a subtask": child, "a completed task": done, "Friday's Y": y} {
		if slices.Contains(candidateIDs(empty), id) {
			t.Errorf("the empty query lists %s", name)
		}
	}
	found := search(t, c, task, "Y", today)
	if cand := candidate(found, y); cand == nil {
		t.Fatalf("searching \"Y\" doesn't find Friday's Y: %v", candidateIDs(found))
	} else if cand.GetCreatesCycle() {
		t.Errorf("Y reads as creating a cycle")
	}

	harness.Link(t, c, phone, task, y, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	untilTask(t, w, "T blocked by Y", func(v *dayplanv1.WatchTaskResponse) bool {
		return harness.LinksOf(v.GetTask())[y] == dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY && v.GetBlockedByPrerequisite() && slices.Contains(relatedIDs(v), y)
	})
	if !mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), task).GetBlockedByPrerequisite() {
		t.Errorf("T's row has no blocked glyph after it was blocked by Y")
	}

	harness.Link(t, c, phone, task, u, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON)
	untilTask(t, w, "T depends on U", func(v *dayplanv1.WatchTaskResponse) bool {
		return harness.LinksOf(v.GetTask())[u] == dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON
	})

	harness.Unlink(t, c, phone, task, y)
	untilTask(t, w, "the link to Y removed", func(v *dayplanv1.WatchTaskResponse) bool {
		_, linked := harness.LinksOf(v.GetTask())[y]
		return !linked && !slices.Contains(relatedIDs(v), y) && !v.GetBlockedByPrerequisite()
	})

	harness.Unlink(t, c, phone, task, u)
	untilTask(t, w, "the link to U removed", func(v *dayplanv1.WatchTaskResponse) bool { return len(v.GetTask().GetLinks()) == 0 })
	c = s.Restart(t)
	if v := current(t, c, task); len(v.GetTask().GetLinks()) != 0 || len(v.GetRelated()) != 0 {
		t.Errorf("after a restart T has links %v, want none", v.GetTask().GetLinks())
	}
}

// AC-11: picking an existing link with the other kind replaces it (one link between two tasks).
func TestAC11_PickingTheOtherKindReplacesTheLink(t *testing.T) {
	c := harness.NewClient(t)
	task := add(t, c, "T", nil)
	u := add(t, c, "U", nil)
	w, _ := first(t, c, task)

	harness.Link(t, c, phone, task, u, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON)
	harness.Link(t, c, phone, task, u, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	v := untilTask(t, w, "the link replaced", func(v *dayplanv1.WatchTaskResponse) bool {
		return harness.LinksOf(v.GetTask())[u] == dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY
	})
	if n := len(v.GetTask().GetLinks()); n != 1 {
		t.Errorf("T has %d links to U, want one", n)
	}
}

// AC-12: with A blocked by B and B blocked by C, C's picker searching "A" lists A as creating a
// cycle (C blocked by A closes A ← B ← C ← A), and linking C as blocked by A is refused
// (FAILED_PRECONDITION) and changes nothing; a free task links. Picking a task already linked the
// other way isn't a cycle: it replaces that link (one link per pair).
func TestAC12_CyclesAreRefused(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	b := add(t, c, "B", nil)
	cc := add(t, c, "C", nil)
	free := add(t, c, "Another", nil)
	harness.Link(t, c, seed, a, b, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.Link(t, c, seed, b, cc, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)

	found := search(t, c, cc, "A", today)
	if cand := candidate(found, a); cand == nil {
		t.Fatalf("searching \"A\" from C doesn't list A: %v", candidateIDs(found))
	} else if !cand.GetCreatesCycle() {
		t.Errorf("A isn't marked as creating a cycle in C's picker")
	}
	if cand := candidate(search(t, c, cc, "Another", today), free); cand == nil || cand.GetCreatesCycle() {
		t.Errorf("a free task isn't listed, or reads as creating a cycle: %v", cand)
	}

	before := current(t, c, cc)
	_, err := harness.LinkErr(c, phone, cc, a, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.WantCode(t, "C blocked by A", err, connect.CodeFailedPrecondition)
	if after := current(t, c, cc); after.GetRevision() != before.GetRevision() {
		t.Errorf("a refused cycle changed C's view (revision %d → %d)", before.GetRevision(), after.GetRevision())
	}

	// Control: a link that closes no cycle is accepted.
	harness.Link(t, c, phone, cc, free, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)

	// B's picker: A is already linked the other way (A blocked by B); picking it replaces the link.
	if cand := candidate(search(t, c, b, "A", today), a); cand == nil || cand.GetCreatesCycle() {
		t.Errorf("A in B's picker is missing or reads as a cycle (it would replace A's link): %v", cand)
	}
	harness.Link(t, c, phone, b, a, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	v := current(t, c, b)
	if got := harness.LinksOf(v.GetTask())[a]; got != dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY {
		t.Errorf("B's link to A = %s, want BLOCKED_BY (replaced)", got)
	}
	if n := len(current(t, c, a).GetTask().GetLinks()); n != 1 {
		t.Errorf("A has %d links, want only the replaced one", n)
	}
}
