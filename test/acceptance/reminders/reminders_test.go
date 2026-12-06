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
	"context"
	"fmt"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: a reminder set on an unfinished task reads back pending, in the response, a fresh read
// and the change seen by a second client watching changes.
func TestAC1_SetReminder(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	w := harness.Watch(t, c)

	when := at(0, 15, 0)
	res := harness.SetReminder(t, c, clientA, task.GetId(), when)

	wantReminder(t, "response", res.GetTask(), when)
	wantReminder(t, "fresh read", harness.All(t, c).Task(t, task.GetId()), when)
	ev := w.At(t, res.GetRevision())
	wantReminder(t, "watched change", harness.Upserted(ev, task.GetId()), when)
}

// AC-1: a reminder is kept to the minute (seconds are dropped) and may be on another day than
// the task's.
func TestAC1_SetReminderKeptToTheMinute(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Check the build", nil)

	res := harness.SetReminder(t, c, clientA, task.GetId(), at(2, 15, 0).Add(45*time.Second+500*time.Millisecond))

	wantReminder(t, "response", res.GetTask(), at(2, 15, 0))
	wantReminder(t, "fresh read", harness.All(t, c).Task(t, task.GetId()), at(2, 15, 0))
}

// AC-2: setting another future instant replaces the reminder; setting the same instant again
// changes nothing (same revision).
func TestAC2_ReplaceReminder(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 15, 0))

	res := harness.SetReminder(t, c, clientA, task.GetId(), at(1, 9, 0))
	wantReminder(t, "response", res.GetTask(), at(1, 9, 0))
	wantReminder(t, "fresh read", harness.All(t, c).Task(t, task.GetId()), at(1, 9, 0))

	again := harness.SetReminder(t, c, clientA, task.GetId(), at(1, 9, 0))
	if again.GetRevision() != res.GetRevision() {
		t.Errorf("setting the same instant: revision %d, want unchanged %d", again.GetRevision(), res.GetRevision())
	}
	wantReminder(t, "same instant", harness.All(t, c).Task(t, task.GetId()), at(1, 9, 0))
}

// AC-3: clearing a pending reminder leaves the task without one (seen by a watching client);
// clearing a task without a reminder succeeds and changes nothing.
func TestAC3_ClearReminder(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 15, 0))
	w := harness.Watch(t, c)

	res := harness.ClearReminder(t, c, clientA, task.GetId())
	wantReminder(t, "response", res.GetTask(), time.Time{})
	wantReminder(t, "fresh read", harness.All(t, c).Task(t, task.GetId()), time.Time{})
	wantReminder(t, "watched change", harness.Upserted(w.At(t, res.GetRevision()), task.GetId()), time.Time{})

	again := harness.ClearReminder(t, c, clientA, task.GetId())
	if again.GetRevision() != res.GetRevision() {
		t.Errorf("clearing a task without a reminder: revision %d, want unchanged %d", again.GetRevision(), res.GetRevision())
	}
	wantReminder(t, "clear again (response)", again.GetTask(), time.Time{})
}

// AC-3: nothing is delivered at a cleared reminder's old time.
func TestAC3_ClearedReminderIsNotDelivered(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 10, 0))
	harness.ClearReminder(t, c, clientA, task.GetId())
	m := marker(t, c, at(0, 11, 0))
	w := harness.WatchReminders(t, c)

	clock.Set(at(0, 11, 0))

	wantDue(t, "first delivery after the old time", w.Next(t), m, "Marker", at(0, 11, 0), false)
}

// AC-4: a reminder at or before the current minute (or unset) is rejected as invalid and the task
// is unchanged; the next minute is accepted.
func TestAC4_RejectPastTime(t *testing.T) {
	c := harness.NewClient(t) // harness.Now is 09:00:00
	bare := harness.Add(t, c, clientA, "No reminder", nil)
	set := harness.Add(t, c, clientA, "Has a reminder", nil)
	harness.SetReminder(t, c, clientA, set.GetId(), at(0, 15, 0))
	before := harness.All(t, c)

	cases := []struct {
		name string
		at   *timestamppb.Timestamp
	}{
		{"exactly now", timestamppb.New(harness.Now)},
		{"later in the current minute", timestamppb.New(harness.Now.Add(59 * time.Second))},
		{"the minute before", timestamppb.New(at(0, 8, 59))},
		{"yesterday", timestamppb.New(at(-1, 15, 0))},
		{"unset", nil},
		{"after 9999-12-31T23:59Z", timestamppb.New(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))},
	}
	for _, tc := range cases {
		for _, task := range []string{bare.GetId(), set.GetId()} {
			_, err := setReminderErr(c, clientA, task, tc.at)
			harness.WantCode(t, fmt.Sprintf("%s on %s", tc.name, task), err, connect.CodeInvalidArgument)
		}
	}
	if after := harness.All(t, c); !after.Equal(before) {
		t.Errorf("rejected reminders changed the planner:\nbefore %v\nafter  %v", before.Tasks, after.Tasks)
	}

	res := harness.SetReminder(t, c, clientA, bare.GetId(), at(0, 9, 1))
	wantReminder(t, "the next minute", res.GetTask(), at(0, 9, 1))
}

// AC-5: setting a reminder on a completed task fails with a failed precondition and leaves it
// unchanged.
func TestAC5_OnlyUnfinishedTasks(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Already done", nil)
	harness.Complete(t, c, clientA, task.GetId())
	before := harness.All(t, c)

	_, err := setReminderErr(c, clientA, task.GetId(), timestamppb.New(at(0, 15, 0)))
	harness.WantCode(t, "reminder on a completed task", err, connect.CodeFailedPrecondition)

	if after := harness.All(t, c); !after.Equal(before) {
		t.Errorf("a rejected reminder changed the planner:\nbefore %v\nafter  %v", before.Tasks, after.Tasks)
	}
	wantReminder(t, "completed task", harness.All(t, c).Task(t, task.GetId()), time.Time{})

	// In progress is unfinished too.
	doing := harness.Add(t, c, clientA, "In progress", nil)
	harness.Start(t, c, clientA, doing.GetId())
	wantReminder(t, "task in progress", harness.SetReminder(t, c, clientA, doing.GetId(), at(0, 15, 0)).GetTask(), at(0, 15, 0))
}

// AC-5: a subtask accepts a reminder like a top-level task. Moving its parent to another day
// carries it with its reminder; completing the parent completes it, which cancels the reminder
// (AC-8), and undoing that completion reopens it with the reminder pending again. A completed
// subtask is rejected like any completed task.
func TestAC5_SubtasksAcceptReminders(t *testing.T) {
	c := harness.NewClient(t)
	parent := harness.Add(t, c, clientA, "Plan the trip", nil)
	sub := harness.AddSub(t, c, clientA, "Book the hotel", parent.GetId(), "")
	when := at(0, 15, 0)

	res := harness.SetReminder(t, c, clientA, sub.GetId(), when)
	wantReminder(t, "subtask (response)", res.GetTask(), when)
	wantReminder(t, "subtask (fresh read)", harness.All(t, c).Task(t, sub.GetId()), when)
	wantReminder(t, "its parent", harness.All(t, c).Task(t, parent.GetId()), time.Time{})

	harness.Move(t, c, clientA, parent.GetId(), harness.DayOffset(2), "", "")
	moved := harness.All(t, c).Task(t, sub.GetId())
	if !harness.SameDay(moved.GetDay(), harness.DayOffset(2)) {
		t.Errorf("subtask on %v after its parent moved, want %v", moved.GetDay(), harness.DayOffset(2))
	}
	wantReminder(t, "subtask carried with its parent", moved, when)

	harness.Complete(t, c, clientA, parent.GetId())
	wantReminder(t, "subtask completed with its parent", harness.All(t, c).Task(t, sub.GetId()), time.Time{})
	harness.Undo(t, c, clientA)
	wantReminder(t, "subtask reopened by the undo", harness.All(t, c).Task(t, sub.GetId()), when)

	done := harness.AddSub(t, c, clientA, "Pack", parent.GetId(), "")
	harness.Complete(t, c, clientA, done.GetId())
	_, err := setReminderErr(c, clientA, done.GetId(), timestamppb.New(when))
	harness.WantCode(t, "reminder on a completed subtask", err, connect.CodeFailedPrecondition)
}

// AC-7: moving a task to another day, reordering it, editing it and its carry-over keep its
// reminder.
func TestAC7_MovingKeepsTheReminder(t *testing.T) {
	c := harness.NewClient(t)
	other := harness.Add(t, c, clientA, "Other", nil)
	task := harness.Add(t, c, clientA, "Carried over", harness.DayOffset(-1))
	when := at(0, 15, 0)
	harness.SetReminder(t, c, clientA, task.GetId(), when)

	wantReminder(t, "carried over into today's list", harness.TodayList(t, c).Find(task.GetId()), when)

	steps := []struct {
		name string
		do   func()
	}{
		{"move to a later day", func() {
			wantReminder(t, "move to a later day (response)", harness.Move(t, c, clientA, task.GetId(), harness.DayOffset(2), "", "").GetTask(), when)
		}},
		{"move back to today, after another task", func() {
			harness.Move(t, c, clientA, task.GetId(), harness.Today, other.GetId(), "")
		}},
		{"reorder before the other task", func() {
			harness.Move(t, c, clientA, task.GetId(), nil, "", other.GetId())
		}},
		{"edit the title", func() { harness.SetTitle(t, c, clientA, task.GetId(), "Renamed") }},
		{"edit the notes", func() { harness.SetNotes(t, c, clientA, task.GetId(), "Some notes") }},
		{"start it", func() { harness.Start(t, c, clientA, task.GetId()) }},
	}
	for _, s := range steps {
		s.do()
		wantReminder(t, s.name, harness.All(t, c).Task(t, task.GetId()), when)
	}
}

// AC-7: a task carried over to the next day when the day rolls over keeps its reminder.
func TestAC7_CarryOverKeepsTheReminder(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	task := harness.Add(t, c, clientA, "Carry me", nil)
	when := at(1, 10, 0)
	harness.SetReminder(t, c, clientA, task.GetId(), when)

	clock.Set(at(1, 0, 0).Add(30 * time.Second))

	tomorrow := harness.SnapshotRange(t, c, harness.DayOffset(1), harness.DayOffset(1), 0)
	got := tomorrow.Find(task.GetId())
	if got == nil {
		t.Fatalf("task not carried over to the new today: %v", tomorrow.Titles())
	}
	wantReminder(t, "carried over after midnight", got, when)
}

// AC-25: the day-level snoozed_until field is deprecated, still part of the contract (existing
// clients build against it), never set, and ignored when a client sends it.
func TestAC25_OldSnoozeRetired(t *testing.T) {
	field := (&dayplanv1.Task{}).ProtoReflect().Descriptor().Fields().ByName("snoozed_until")
	if field == nil || field.Number() != 9 {
		t.Fatalf("Task.snoozed_until = 9 is gone from the contract: %v", field)
	}
	if opts, ok := field.Options().(*descriptorpb.FieldOptions); !ok || !opts.GetDeprecated() {
		t.Error("Task.snoozed_until is not marked deprecated")
	}

	c := harness.NewClient(t)
	w := harness.Watch(t, c)
	added := harness.Add(t, c, clientA, "Plain task", nil)
	set := harness.SetReminder(t, c, clientA, added.GetId(), at(0, 15, 0))
	// A client that still sends the field: it is ignored, the task stays in today's list.
	upd, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:   clientA,
		Task:       &dayplanv1.Task{Id: added.GetId(), Title: "Renamed", SnoozedUntil: harness.DayOffset(3)}, //nolint:staticcheck // AC-25: existing clients still set the deprecated field
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))
	if err != nil {
		t.Fatalf("UpdateTask with snoozed_until: %v", err)
	}

	reads := map[string]*dayplanv1.Task{
		"AddTask response":     added,
		"SetReminder response": set.GetTask(),
		"UpdateTask response":  upd.Msg.GetTask(),
		"watched change":       harness.Upserted(w.At(t, upd.Msg.GetRevision()), added.GetId()),
		"today's list":         harness.TodayList(t, c).Find(added.GetId()),
	}
	for what, task := range reads {
		if task == nil {
			t.Errorf("%s: task missing (snoozed_until must not hide it)", what)
			continue
		}
		if task.GetSnoozedUntil() != nil { //nolint:staticcheck // AC-25: existing clients still read the deprecated field
			t.Errorf("%s: snoozed_until = %v, want unset", what, task.GetSnoozedUntil()) //nolint:staticcheck // AC-25: see above
		}
	}
}
