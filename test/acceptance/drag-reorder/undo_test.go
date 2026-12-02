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

// AC-8: undo returns a moved task to its prior place (and an adopted task to its original day),
// and redo moves it again.
func TestAC8_UndoAndRedoAMove(t *testing.T) {
	t.Run("within the day", func(t *testing.T) {
		c := harness.NewClient(t)
		ts := addTasks(t, c, "A", "B", "C")
		before := harness.TodayList(t, c)
		moved := move(t, c, moveReq{client: clientA, id: ts[2].GetId(), after: ts[0].GetId(), before: ts[1].GetId()})
		w := harness.Watch(t, c)

		u := harness.Undo(t, c, clientA)

		restored := wantOrder(t, c, "A", "B", "C")
		if !restored.SameTasks(before) {
			t.Errorf("after undo the list is not its prior state:\nwant %v\ngot  %v", before.Tasks, restored.Tasks)
		}
		if u.GetRevision() <= moved.GetRevision() {
			t.Errorf("undo revision = %d, want after the move's %d", u.GetRevision(), moved.GetRevision())
		}
		if got, want := harness.Upserted(w.Next(t), ts[2].GetId()), before.Find(ts[2].GetId()); !proto.Equal(got, want) {
			t.Errorf("undo event task = %v, want the prior state %v", got, want)
		}

		r := harness.Redo(t, c, clientA)

		s := wantOrder(t, c, "A", "C", "B")
		if r.GetRevision() <= u.GetRevision() {
			t.Errorf("redo revision = %d, want after the undo's %d", r.GetRevision(), u.GetRevision())
		}
		if got := s.Find(ts[2].GetId()); got.GetRank() != moved.GetTask().GetRank() {
			t.Errorf("redone rank = %q, want the move's %q", got.GetRank(), moved.GetTask().GetRank())
		}
	})

	t.Run("adopted task returns to its day", func(t *testing.T) {
		c := harness.NewClient(t)
		x := harness.Add(t, c, clientB, "X", harness.DayOffset(-1))
		ts := addTasks(t, c, "A", "B")
		before := harness.TodayList(t, c)
		move(t, c, moveReq{client: clientA, id: x.GetId(), day: harness.Today, after: ts[0].GetId(), before: ts[1].GetId()})
		wantOrder(t, c, "A", "X", "B")

		harness.Undo(t, c, clientA)

		restored := wantOrder(t, c, "X", "A", "B")
		if got, want := restored.Find(x.GetId()), before.Find(x.GetId()); !proto.Equal(got, want) {
			t.Errorf("after undo X = %v, want its prior state %v (day %v)", got, want, harness.DayOffset(-1))
		}

		harness.Redo(t, c, clientA)

		s := wantOrder(t, c, "A", "X", "B")
		if got := s.Find(x.GetId()).GetDay(); !harness.SameDay(got, harness.Today) {
			t.Errorf("after redo X day = %v, want today %v", got, harness.Today)
		}
	})
}

// AC-16: consecutive moves of the same task in one move_session undo as one step; a move
// without a session (a drag) is a step of its own.
func TestAC16_MoveSessionIsOneUndoStep(t *testing.T) {
	t.Run("a keyboard run undoes at once", func(t *testing.T) {
		c := harness.NewClient(t)
		ts := addTasks(t, c, "A", "B", "C", "D")
		a, b, cc, d := ts[0].GetId(), ts[1].GetId(), ts[2].GetId(), ts[3].GetId()
		before := harness.TodayList(t, c)

		move(t, c, moveReq{client: clientA, id: a, after: b, before: cc, session: "run-1"})
		move(t, c, moveReq{client: clientA, id: a, after: cc, before: d, session: "run-1"})
		move(t, c, moveReq{client: clientA, id: a, after: d, session: "run-1"})
		wantOrder(t, c, "B", "C", "D", "A")

		harness.Undo(t, c, clientA)

		if restored := wantOrder(t, c, "A", "B", "C", "D"); !restored.SameTasks(before) {
			t.Errorf("after one undo the list is not its state before the run:\nwant %v\ngot  %v", before.Tasks, restored.Tasks)
		}
		// The run was the only step: a second undo has nothing to undo.
		rev := harness.TodayList(t, c).Revision
		if u := harness.Undo(t, c, clientA); u.GetRevision() != rev || len(u.GetUpserted()) != 0 {
			t.Errorf("second undo = %v, want nothing undone at revision %d", u, rev)
		}

		harness.Redo(t, c, clientA)
		wantOrder(t, c, "B", "C", "D", "A")
	})

	t.Run("a drag then a keyboard move undoes only the keyboard move", func(t *testing.T) {
		c := harness.NewClient(t)
		ts := addTasks(t, c, "A", "B", "C", "D")
		a, b, cc, d := ts[0].GetId(), ts[1].GetId(), ts[2].GetId(), ts[3].GetId()

		move(t, c, moveReq{client: clientA, id: d, after: a, before: b})
		wantOrder(t, c, "A", "D", "B", "C")
		move(t, c, moveReq{client: clientA, id: d, after: b, before: cc, session: "run-1"})
		wantOrder(t, c, "A", "B", "D", "C")

		harness.Undo(t, c, clientA)
		wantOrder(t, c, "A", "D", "B", "C")

		harness.Undo(t, c, clientA)
		wantOrder(t, c, "A", "B", "C", "D")
	})

	t.Run("moves without a session are separate steps", func(t *testing.T) {
		c := harness.NewClient(t)
		ts := addTasks(t, c, "A", "B", "C")
		a, b, cc := ts[0].GetId(), ts[1].GetId(), ts[2].GetId()

		move(t, c, moveReq{client: clientA, id: a, after: b, before: cc})
		move(t, c, moveReq{client: clientA, id: a, after: cc})
		wantOrder(t, c, "B", "C", "A")

		harness.Undo(t, c, clientA)
		wantOrder(t, c, "B", "A", "C")
	})

	t.Run("a session reused on another task starts a new step", func(t *testing.T) {
		c := harness.NewClient(t)
		ts := addTasks(t, c, "A", "B", "C")
		a, b, cc := ts[0].GetId(), ts[1].GetId(), ts[2].GetId()

		move(t, c, moveReq{client: clientA, id: a, after: b, before: cc, session: "run-1"})
		wantOrder(t, c, "B", "A", "C")
		move(t, c, moveReq{client: clientA, id: cc, before: b, session: "run-1"})
		wantOrder(t, c, "C", "B", "A")

		harness.Undo(t, c, clientA)
		wantOrder(t, c, "B", "A", "C")
	})
}
