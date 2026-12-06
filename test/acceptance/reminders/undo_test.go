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

package reminders_test

import (
	"fmt"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-6: set, change and clear are one undo step each; Undo restores the previous reminder state
// newest first and Redo applies the edits again.
func TestAC6_UndoAndRedoReminderEdits(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	first, second, none := at(0, 15, 0), at(1, 9, 0), time.Time{}

	check := func(what string, want time.Time, ev interface{ GetUpserted() []*dayplanv1.Task }) {
		t.Helper()
		if ev != nil {
			got := harness.Upserted(ev, task.GetId())
			if got == nil {
				t.Errorf("%s: task not among the upserted tasks", what)
			} else {
				wantReminder(t, what+" (response)", got, want)
			}
		}
		wantReminder(t, what, harness.All(t, c).Task(t, task.GetId()), want)
	}

	wantReminder(t, "set", harness.SetReminder(t, c, clientA, task.GetId(), first).GetTask(), first)
	wantReminder(t, "change", harness.SetReminder(t, c, clientA, task.GetId(), second).GetTask(), second)
	wantReminder(t, "clear", harness.ClearReminder(t, c, clientA, task.GetId()).GetTask(), none)

	for i, want := range []time.Time{second, first, none} {
		check(fmt.Sprintf("undo %d", i+1), want, harness.Undo(t, c, clientA))
	}
	for i, want := range []time.Time{first, second, none} {
		check(fmt.Sprintf("redo %d", i+1), want, harness.Redo(t, c, clientA))
	}
}

// AC-8: completing a task cancels its reminder; un-completing it or undoing the completion
// before the time makes it pending again.
func TestAC8_CompletingCancelsUncompletingRestores(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 12, 0))

	wantReminder(t, "complete (response)", harness.Complete(t, c, clientA, task.GetId()).GetTask(), time.Time{})
	wantReminder(t, "complete", harness.All(t, c).Task(t, task.GetId()), time.Time{})
	wantReminder(t, "uncomplete (response)", harness.Uncomplete(t, c, clientA, task.GetId()).GetTask(), at(0, 12, 0))
	wantReminder(t, "uncomplete", harness.All(t, c).Task(t, task.GetId()), at(0, 12, 0))

	harness.Complete(t, c, clientA, task.GetId())
	wantReminder(t, "complete again", harness.All(t, c).Task(t, task.GetId()), time.Time{})
	harness.Undo(t, c, clientA)
	wantReminder(t, "undo complete", harness.All(t, c).Task(t, task.GetId()), at(0, 12, 0))
	harness.Redo(t, c, clientA)
	wantReminder(t, "redo complete", harness.All(t, c).Task(t, task.GetId()), time.Time{})
}

// AC-8: a completed task's reminder is not delivered at its time; un-completing it or undoing the
// completion after the time delivers it right away, marked late.
func TestAC8_RestoredAfterItsTimeIsDeliveredLate(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	late := harness.Add(t, c, clientA, "Uncompleted after its time", nil)
	undone := harness.Add(t, c, clientB, "Completion undone after its time", nil)
	harness.SetReminder(t, c, clientA, late.GetId(), at(0, 10, 0))
	harness.SetReminder(t, c, clientB, undone.GetId(), at(0, 10, 30))
	w := harness.WatchReminders(t, c)

	// Completed across their time: nothing is delivered (the marker comes first).
	harness.Complete(t, c, clientA, late.GetId())
	harness.Complete(t, c, clientB, undone.GetId())
	m := marker(t, c, at(0, 11, 0))
	clock.Set(at(0, 11, 0))
	wantDue(t, "first delivery after the completed tasks' times", w.Next(t), m, "Marker", at(0, 11, 0), false)

	// Restored after the time: delivered right away, late, and consumed.
	harness.Uncomplete(t, c, clientA, late.GetId())
	wantDue(t, "uncomplete after the time", w.Next(t), late, "Uncompleted after its time", at(0, 10, 0), true)
	harness.Undo(t, c, clientB)
	wantDue(t, "undo complete after the time", w.Next(t), undone, "Completion undone after its time", at(0, 10, 30), true)
	wantReminder(t, "delivered after uncomplete", harness.All(t, c).Task(t, late.GetId()), time.Time{})
	wantReminder(t, "delivered after undo", harness.All(t, c).Task(t, undone.GetId()), time.Time{})
}

// AC-8: clearing a completed task's reminder drops the one un-completing would restore.
func TestAC8_ClearOnCompletedTaskDropsTheReminder(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 15, 0))
	harness.Complete(t, c, clientA, task.GetId())

	harness.ClearReminder(t, c, clientA, task.GetId())
	harness.Uncomplete(t, c, clientA, task.GetId())

	wantReminder(t, "uncompleted after clearing", harness.All(t, c).Task(t, task.GetId()), time.Time{})
}

// AC-9: deleting a task cancels its reminder; undoing the delete before the time makes it
// pending again.
func TestAC9_DeletingCancelsUndoRestores(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 12, 0))

	harness.Remove(t, c, clientA, task.GetId())
	if harness.All(t, c).Find(task.GetId()) != nil {
		t.Fatal("deleted task still read")
	}
	res := harness.Undo(t, c, clientA)
	if got := harness.Upserted(res, task.GetId()); got == nil {
		t.Error("undo delete: task not among the upserted tasks")
	} else {
		wantReminder(t, "undo delete (response)", got, at(0, 12, 0))
	}
	wantReminder(t, "undo delete", harness.All(t, c).Task(t, task.GetId()), at(0, 12, 0))
}

// AC-9: a deleted task's reminder is not delivered at its time; undoing the delete after the time
// delivers it right away, marked late.
func TestAC9_UndoDeleteAfterItsTimeIsDeliveredLate(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	task := harness.Add(t, c, clientB, "Restored after its time", nil)
	harness.SetReminder(t, c, clientB, task.GetId(), at(0, 10, 0))
	w := harness.WatchReminders(t, c)

	// Deleted across its time: nothing is delivered (the marker comes first).
	harness.Remove(t, c, clientB, task.GetId())
	m := marker(t, c, at(0, 11, 0))
	clock.Set(at(0, 11, 0))
	wantDue(t, "first delivery after the deleted task's time", w.Next(t), m, "Marker", at(0, 11, 0), false)

	// Restored after the time: delivered right away, late, and consumed.
	harness.Undo(t, c, clientB)
	wantDue(t, "undo delete after the time", w.Next(t), task, "Restored after its time", at(0, 10, 0), true)
	wantReminder(t, "delivered after undo", harness.All(t, c).Task(t, task.GetId()), time.Time{})
}
