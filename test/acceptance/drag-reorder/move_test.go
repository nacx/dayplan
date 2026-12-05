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

package dragreorder_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: moving C between A and B gives A, C, B, and a fresh snapshot returns the same order.
func TestAC1_MoveBetweenNeighbours(t *testing.T) {
	c := harness.NewClient(t)
	ts := addTasks(t, c, "A", "B", "C")
	a, b, cc := ts[0], ts[1], ts[2]

	res := move(t, c, moveReq{client: clientA, id: cc.GetId(), after: a.GetId(), before: b.GetId()})

	if res.GetTask().GetId() != cc.GetId() {
		t.Errorf("response task = %s, want the moved task %s", res.GetTask().GetId(), cc.GetId())
	}
	if !harness.SameDay(res.GetTask().GetDay(), harness.Today) {
		t.Errorf("moved task day = %v, want today %v", res.GetTask().GetDay(), harness.Today)
	}
	s := wantOrder(t, c, "A", "C", "B")
	if s.Revision != res.GetRevision() {
		t.Errorf("snapshot revision = %d, want the move's %d", s.Revision, res.GetRevision())
	}
	if got := s.Find(cc.GetId()); !proto.Equal(got, res.GetTask()) {
		t.Errorf("snapshot task = %v, want the response task %v", got, res.GetTask())
	}
	// A fresh read (and so a reload or another client) sees the same order.
	if again := wantOrder(t, c, "A", "C", "B"); !again.Equal(s) {
		t.Errorf("a second snapshot differs:\nfirst  %v\nsecond %v", s.Tasks, again.Tasks)
	}
}

// AC-2: moving C to the start gives C, A, B; moving it then to the end gives A, B, C.
func TestAC2_MoveToFirstAndLast(t *testing.T) {
	c := harness.NewClient(t)
	ts := addTasks(t, c, "A", "B", "C")
	a, b, cc := ts[0], ts[1], ts[2]

	move(t, c, moveReq{client: clientA, id: cc.GetId(), before: a.GetId()})
	wantOrder(t, c, "C", "A", "B")

	move(t, c, moveReq{client: clientA, id: cc.GetId(), after: b.GetId()})
	wantOrder(t, c, "A", "B", "C")
}

// AC-3: a move rewrites only the moved task, and its response carries a greater revision.
func TestAC3_OnlyTheMovedTaskChanges(t *testing.T) {
	c := harness.NewClient(t)
	ts := addTasks(t, c, "A", "B", "C")
	b, cc := ts[1], ts[2]
	before := harness.TodayList(t, c)

	res := move(t, c, moveReq{client: clientA, id: b.GetId(), after: cc.GetId()})

	if res.GetRevision() <= before.Revision {
		t.Errorf("move revision = %d, want greater than %d", res.GetRevision(), before.Revision)
	}
	after := wantOrder(t, c, "A", "C", "B")
	for _, id := range []string{ts[0].GetId(), cc.GetId()} {
		if got, want := after.Find(id), before.Find(id); !proto.Equal(got, want) {
			t.Errorf("untouched task changed:\nbefore %v\nafter  %v", want, got)
		}
	}
	was, now := before.Find(b.GetId()), after.Find(b.GetId())
	if now.GetRank() == was.GetRank() {
		t.Errorf("moved task rank = %q, want it changed", now.GetRank())
	}
	if now.GetTitle() != was.GetTitle() || now.GetNotes() != was.GetNotes() || now.GetPhase() != was.GetPhase() ||
		!harness.SameDay(now.GetDay(), was.GetDay()) || !proto.Equal(now.GetCreatedAt(), was.GetCreatedAt()) {
		t.Errorf("moved task data changed beyond its position:\nbefore %v\nafter  %v", was, now)
	}
}

// AC-4: a carried-over task moved between today's A and B adopts today, keeping its creation
// time (and, when done today, its completion time).
func TestAC4_CarriedOverTaskAdoptsToday(t *testing.T) {
	for _, done := range []bool{false, true} {
		name := "unfinished carried-over task"
		if done {
			name = "task from an earlier day completed today"
		}
		t.Run(name, func(t *testing.T) {
			c := harness.NewClient(t)
			x := harness.Add(t, c, clientB, "X", harness.DayOffset(-2))
			if done {
				x = harness.Complete(t, c, clientB, x.GetId()).GetTask()
			}
			ts := addTasks(t, c, "A", "B")
			wantOrder(t, c, "X", "A", "B")

			res := move(t, c, moveReq{client: clientA, id: x.GetId(), day: harness.Today, after: ts[0].GetId(), before: ts[1].GetId()})

			s := wantOrder(t, c, "A", "X", "B")
			got := s.Find(x.GetId())
			if !harness.SameDay(got.GetDay(), harness.Today) || !harness.SameDay(res.GetTask().GetDay(), harness.Today) {
				t.Errorf("moved task day = %v (response %v), want today %v", got.GetDay(), res.GetTask().GetDay(), harness.Today)
			}
			if !proto.Equal(got.GetCreatedAt(), x.GetCreatedAt()) {
				t.Errorf("created_at = %v, want unchanged %v", got.GetCreatedAt(), x.GetCreatedAt())
			}
			if !proto.Equal(got.GetCompletedAt(), x.GetCompletedAt()) || got.GetPhase() != x.GetPhase() {
				t.Errorf("completion = %v / %v, want unchanged %v / %v", got.GetCompletedAt(), got.GetPhase(), x.GetCompletedAt(), x.GetPhase())
			}
		})
	}
}

// AC-5: today's B dropped above carried-over X lands first among today's tasks (the UI sends
// no after and today's first task as before) and stays on today: X, B, A.
func TestAC5_TodayTaskIntoCarriedOverBlock(t *testing.T) {
	c := harness.NewClient(t)
	x := harness.Add(t, c, clientB, "X", harness.DayOffset(-1))
	ts := addTasks(t, c, "A", "B")
	a, b := ts[0], ts[1]
	wantOrder(t, c, "X", "A", "B")

	move(t, c, moveReq{client: clientA, id: b.GetId(), before: a.GetId()})

	s := wantOrder(t, c, "X", "B", "A")
	if got := s.Find(b.GetId()).GetDay(); !harness.SameDay(got, harness.Today) {
		t.Errorf("B day = %v, want today %v", got, harness.Today)
	}
	if got := s.Find(x.GetId()).GetDay(); !harness.SameDay(got, harness.DayOffset(-1)) {
		t.Errorf("X day = %v, want its own day %v", got, harness.DayOffset(-1))
	}
}

// AC-6: reordering carried-over X1, X2 of the same earlier day keeps both on their day: X2, X1.
func TestAC6_ReorderWithinCarriedOverKeepsDays(t *testing.T) {
	c := harness.NewClient(t)
	y := harness.Add(t, c, clientB, "Y", harness.DayOffset(-2))
	x1 := harness.Add(t, c, clientB, "X1", harness.DayOffset(-1))
	x2 := harness.Add(t, c, clientB, "X2", harness.DayOffset(-1))
	addTasks(t, c, "A")
	wantOrder(t, c, "Y", "X1", "X2", "A")

	move(t, c, moveReq{client: clientA, id: x2.GetId(), before: x1.GetId()})

	s := wantOrder(t, c, "Y", "X2", "X1", "A")
	for _, task := range []struct {
		id   string
		want int
	}{{x1.GetId(), -1}, {x2.GetId(), -1}, {y.GetId(), -2}} {
		if got := s.Find(task.id).GetDay(); !harness.SameDay(got, harness.DayOffset(task.want)) {
			t.Errorf("task %s day = %v, want %v", task.id, got, harness.DayOffset(task.want))
		}
	}
}

// AC-7: completed tasks are movable and valid neighbours, and stay done when moved.
func TestAC7_CompletedTasksMoveAndAreNeighbours(t *testing.T) {
	c := harness.NewClient(t)
	ts := addTasks(t, c, "A", "D", "B")
	a, d, b := ts[0], ts[1], ts[2]
	d = harness.Complete(t, c, clientB, d.GetId()).GetTask()
	wantOrder(t, c, "A", "D", "B")

	move(t, c, moveReq{client: clientA, id: d.GetId(), after: b.GetId()})
	s := wantOrder(t, c, "A", "B", "D")
	if got := s.Find(d.GetId()); got.GetCompletedAt() == nil || !proto.Equal(got.GetCompletedAt(), d.GetCompletedAt()) || got.GetPhase() != d.GetPhase() {
		t.Errorf("moved done task = %v, want it still done as %v", got, d)
	}

	move(t, c, moveReq{client: clientA, id: a.GetId(), after: b.GetId(), before: d.GetId()})
	wantOrder(t, c, "B", "A", "D")
}

// AC-9: moving a task to where it already is changes nothing, keeps the revision, publishes
// nothing and records no undo step.
func TestAC9_NoOpMoveRecordsNothing(t *testing.T) {
	tests := []struct {
		name string
		req  func(a, b, cc string) moveReq
	}{
		{"middle between its neighbours", func(a, b, cc string) moveReq { return moveReq{id: b, after: a, before: cc} }},
		{"first to the start", func(a, b, _ string) moveReq { return moveReq{id: a, before: b} }},
		{"last to the end", func(_, b, cc string) moveReq { return moveReq{id: cc, after: b} }},
		{"its own day given explicitly", func(a, b, cc string) moveReq {
			return moveReq{id: b, after: a, before: cc, day: harness.Today}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			ts := addTasks(t, c, "A", "B", "C")
			before := harness.TodayList(t, c)
			w := harness.Watch(t, c)

			req := tt.req(ts[0].GetId(), ts[1].GetId(), ts[2].GetId())
			req.client = clientA
			res := move(t, c, req)

			if res.GetRevision() != before.Revision {
				t.Errorf("no-op move revision = %d, want unchanged %d", res.GetRevision(), before.Revision)
			}
			if got := before.Find(req.id); !proto.Equal(res.GetTask(), got) {
				t.Errorf("no-op move task = %v, want unchanged %v", res.GetTask(), got)
			}
			if after := harness.TodayList(t, c); !after.Equal(before) {
				t.Errorf("no-op move changed the list:\nbefore %v\nafter  %v", before, after)
			}
			// No event: the next one is the marker's.
			marker := harness.Add(t, c, clientB, "marker", harness.DayOffset(1))
			if ev := w.Next(t); harness.Upserted(ev, marker.GetId()) == nil {
				t.Errorf("event after a no-op move = %v, want the marker's", ev)
			}
			// No undo step: clientA's history is empty, so undo changes nothing.
			markerRev := harness.TodayList(t, c).Revision
			if u := harness.Undo(t, c, clientA); u.GetRevision() != markerRev || len(u.GetUpserted()) != 0 || len(u.GetRemovedIds()) != 0 {
				t.Errorf("undo after a no-op move = %v, want nothing undone at revision %d", u, markerRev)
			}
			wantOrder(t, c, "A", "B", "C")
		})
	}
}

// AC-11: a watching client receives one change for the moved task only.
func TestAC11_OtherClientsSeeMoves(t *testing.T) {
	c := harness.NewClient(t)
	ts := addTasks(t, c, "A", "B", "C")
	w := harness.Watch(t, c)

	res := move(t, c, moveReq{client: clientB, id: ts[2].GetId(), after: ts[0].GetId(), before: ts[1].GetId()})

	ev := w.Next(t)
	if ev.GetRevision() != res.GetRevision() {
		t.Errorf("event revision = %d, want the move's %d", ev.GetRevision(), res.GetRevision())
	}
	if ev.GetOriginClientId() != clientB {
		t.Errorf("event origin = %q, want %q", ev.GetOriginClientId(), clientB)
	}
	if len(ev.GetUpserted()) != 1 || len(ev.GetRemovedIds()) != 0 {
		t.Errorf("event = %v, want exactly the moved task upserted", ev)
	}
	if got := harness.Upserted(ev, ts[2].GetId()); !proto.Equal(got, res.GetTask()) {
		t.Errorf("event task = %v, want the moved task %v", got, res.GetTask())
	}
	// The move is one change: the next event is the marker's.
	marker := harness.Add(t, c, clientB, "marker", harness.DayOffset(1))
	if next := w.Next(t); harness.Upserted(next, marker.GetId()) == nil {
		t.Errorf("event after the move = %v, want the marker's", next)
	}
	if got := harness.TodayList(t, c).Find(ts[2].GetId()); !proto.Equal(got, res.GetTask()) {
		t.Errorf("snapshot task = %v, want the moved task %v", got, res.GetTask())
	}
}
