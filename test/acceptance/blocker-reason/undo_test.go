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

package blockerreason_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-20: Undo of a SetStatusNote (set or clear) or a SetPhase with a note restores the earlier status and note exactly, Redo reapplies it, each change is its own undo step, and undoing a delete brings the note back.
func TestAC20_UndoAndRedo(t *testing.T) {
	t.Run("SetStatusNote", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", review, ana)

		setStatusNote(t, c, client, task.GetId(), "Ana's second review")
		harness.Undo(t, c, client)
		wantStatus(t, "after undo", harness.TodayList(t, c), task.GetId(), review, ana)
		harness.Redo(t, c, client)
		wantStatus(t, "after redo", harness.TodayList(t, c), task.GetId(), review, "Ana's second review")
	})

	t.Run("SetStatusNote clearing", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", review, ana)

		setStatusNote(t, c, client, task.GetId(), "")
		harness.Undo(t, c, client)
		wantStatus(t, "after undo", harness.TodayList(t, c), task.GetId(), review, ana)
		harness.Redo(t, c, client)
		wantStatus(t, "after redo", harness.TodayList(t, c), task.GetId(), review, "")
	})

	t.Run("SetPhase with a note", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", review, ana)
		before := harness.TodayList(t, c).Task(t, task.GetId())

		setPhaseNote(t, c, client, task.GetId(), blocked, legal)
		harness.Undo(t, c, client)
		after := harness.TodayList(t, c).Task(t, task.GetId())
		wantNote(t, "after undo", after, ana)
		harness.WantPhase(t, "after undo", after, review)
		if !proto.Equal(after, before) {
			t.Errorf("after undo: task = %v, want exactly %v", after, before)
		}
		harness.Redo(t, c, client)
		wantStatus(t, "after redo", harness.TodayList(t, c), task.GetId(), blocked, legal)
	})

	t.Run("SetPhase Done with a note on a task with another note", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)

		setPhaseNote(t, c, client, task.GetId(), done, "Signed")
		wantStatus(t, "applied", harness.TodayList(t, c), task.GetId(), done, "Signed")
		harness.Undo(t, c, client)
		wantStatus(t, "after undo", harness.TodayList(t, c), task.GetId(), blocked, legal)
		harness.Redo(t, c, client)
		wantStatus(t, "after redo", harness.TodayList(t, c), task.GetId(), done, "Signed")
	})

	t.Run("each change is one undo step", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)

		setStatusNote(t, c, client, task.GetId(), "First")
		setStatusNote(t, c, client, task.GetId(), "Second")
		setPhaseNote(t, c, client, task.GetId(), blocked, legal)

		harness.Undo(t, c, client)
		wantStatus(t, "after one undo", harness.TodayList(t, c), task.GetId(), todo, "Second")
		harness.Undo(t, c, client)
		wantStatus(t, "after two undos", harness.TodayList(t, c), task.GetId(), todo, "First")
		harness.Undo(t, c, client)
		wantStatus(t, "after three undos", harness.TodayList(t, c), task.GetId(), todo, "")
	})

	// Edge case: deleting a task and undoing the delete brings the note back with the task.
	t.Run("undoing a delete brings the note back", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)

		harness.Remove(t, c, client, task.GetId())
		if harness.TodayList(t, c).Find(task.GetId()) != nil {
			t.Fatalf("the deleted task is still listed")
		}
		harness.Undo(t, c, client)

		wantStatus(t, "after undoing the delete", harness.TodayList(t, c), task.GetId(), blocked, legal)
	})
}

// AC-21: a client watching changes receives a SetPhase with a note (with the derived blocked state) and a SetStatusNote made by another client.
func TestAC21_OtherClientsSeeIt(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Task", nil)
	w := harness.Watch(t, c) // the other client's stream

	set := setPhaseNote(t, c, client, task.GetId(), blocked, legal)

	ev := w.At(t, set.GetRevision())
	if ev.GetOriginClientId() != client {
		t.Errorf("SetPhase event origin = %q, want %q", ev.GetOriginClientId(), client)
	}
	got := harness.Upserted(ev, task.GetId())
	if got == nil {
		t.Fatalf("SetPhase event %v does not upsert the task", ev)
	}
	harness.WantPhase(t, "SetPhase event", got, blocked)
	wantNote(t, "SetPhase event", got, legal)
	harness.WantBlocked(t, "SetPhase event", got, true)

	edit := setStatusNote(t, c, client, task.GetId(), "Legal sign-off by Friday")

	ev = w.At(t, edit.GetRevision())
	got = harness.Upserted(ev, task.GetId())
	if got == nil {
		t.Fatalf("SetStatusNote event %v does not upsert the task", ev)
	}
	harness.WantPhase(t, "SetStatusNote event", got, blocked)
	wantNote(t, "SetStatusNote event", got, "Legal sign-off by Friday")
	harness.WantBlocked(t, "SetStatusNote event", got, true)
	if !proto.Equal(got, edit.GetTask()) {
		t.Errorf("SetStatusNote event task = %v, want the response task %v", got, edit.GetTask())
	}

	unblock := harness.SetPhase(t, c, client, task.GetId(), review)

	got = harness.Upserted(w.At(t, unblock.GetRevision()), task.GetId())
	if got == nil {
		t.Fatalf("SetPhase event does not upsert the task")
	}
	harness.WantBlocked(t, "leaving Blocked event", got, false)
	wantNote(t, "leaving Blocked event", got, "")
}
