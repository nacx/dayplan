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

package taskstatuses_test

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// wantKept fails the test unless got keeps everything of old a status change must not touch:
// its priority, day, order (rank and parent), title, notes, links and creation time.
func wantKept(t *testing.T, what string, got, old *dayplanv1.Task) {
	t.Helper()
	if got.GetPriority() != old.GetPriority() {
		t.Errorf("%s: priority = %s, want %s", what, got.GetPriority(), old.GetPriority())
	}
	if !harness.SameDay(got.GetDay(), old.GetDay()) {
		t.Errorf("%s: day = %v, want %v", what, got.GetDay(), old.GetDay())
	}
	if got.GetRank() != old.GetRank() || got.GetParentId() != old.GetParentId() {
		t.Errorf("%s: rank/parent = %q/%q, want %q/%q", what, got.GetRank(), got.GetParentId(), old.GetRank(), old.GetParentId())
	}
	if got.GetTitle() != old.GetTitle() || got.GetNotes() != old.GetNotes() {
		t.Errorf("%s: title/notes = %q/%q, want %q/%q", what, got.GetTitle(), got.GetNotes(), old.GetTitle(), old.GetNotes())
	}
	if !slices.EqualFunc(got.GetLinks(), old.GetLinks(), func(a, b *dayplanv1.TaskLink) bool { return proto.Equal(a, b) }) {
		t.Errorf("%s: links = %v, want %v", what, got.GetLinks(), old.GetLinks())
	}
	if !proto.Equal(got.GetCreatedAt(), old.GetCreatedAt()) {
		t.Errorf("%s: created_at = %v, want %v", what, got.GetCreatedAt(), old.GetCreatedAt())
	}
}

// AC-1: setting a To do task to Waiting for review shows that status in the response and a later snapshot, and keeps its priority, day, order, title, notes and links.
func TestAC1_SetAWaitingStatusViaAPI(t *testing.T) {
	ctx := context.Background()
	c := harness.NewClient(t)
	harness.Add(t, c, seed, "First", nil)
	target := harness.Add(t, c, seed, "Target", nil)
	prereq := harness.Add(t, c, seed, "Prerequisite", nil)
	harness.SetNotes(t, c, seed, target.GetId(), "some notes")
	if _, err := c.SetPriority(ctx, connect.NewRequest(&dayplanv1.SetPriorityRequest{
		ClientId: seed, TaskId: target.GetId(), Priority: dayplanv1.Priority_PRIORITY_HIGH.Enum(),
	})); err != nil {
		t.Fatalf("SetPriority: %v", err)
	}
	harness.Link(t, c, seed, target.GetId(), prereq.GetId(), dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON)
	before := harness.TodayList(t, c)
	old := before.Find(target.GetId())
	wantFixturePhase(t, before, target.GetId(), todo)
	if len(old.GetLinks()) == 0 || old.GetNotes() == "" || old.GetPriority() != dayplanv1.Priority_PRIORITY_HIGH {
		t.Fatalf("fixture: target = %v, want notes, a link and high priority", old)
	}

	res := harness.SetPhase(t, c, client, target.GetId(), review)

	if got := res.GetTask(); got.GetPhase() != review {
		t.Errorf("response phase = %s, want %s", got.GetPhase(), review)
	}
	wantKept(t, "response", res.GetTask(), old)
	if res.GetRevision() <= before.Revision {
		t.Errorf("response revision = %d, want after %d", res.GetRevision(), before.Revision)
	}
	after := harness.TodayList(t, c)
	wantPhase(t, "snapshot", after, target.GetId(), review)
	if got := after.Find(target.GetId()); got != nil {
		wantKept(t, "snapshot", got, old)
	}
	if !slices.Equal(after.IDs(), before.IDs()) {
		t.Errorf("order = %v, want unchanged %v", after.IDs(), before.IDs())
	}
}

// AC-2: each of the six statuses can be set in turn and is returned; Done sets completed_at and leaving Done (also to a waiting status) clears it.
func TestAC2_EveryStatusCanBeSetViaAPI(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Task", nil)

	// Every status in picker order, then out of Done back to To do, and Done straight to a
	// waiting status (the picker on a done task).
	for _, p := range []dayplanv1.Phase{todo, doing, feedback, review, followUp, done, todo, done, review, done, followUp, feedback} {
		res := harness.SetPhase(t, c, client, task.GetId(), p)
		if got := res.GetTask().GetPhase(); got != p {
			t.Errorf("SetPhase(%s): response phase = %s", p, got)
		}
		wantCompletion(t, "SetPhase("+p.String()+") response", res.GetTask())
		snap := harness.TodayList(t, c)
		wantPhase(t, "SetPhase("+p.String()+") snapshot", snap, task.GetId(), p)
		if got := snap.Find(task.GetId()); got != nil {
			wantCompletion(t, "SetPhase("+p.String()+") snapshot", got)
		}
	}
}

// AC-6: a client watching changes receives the updated task with Waiting for review when another client sets it.
func TestAC6_WatchersSeeTheChange(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Task", nil)
	w := harness.Watch(t, c) // the other client's stream

	res := harness.SetPhase(t, c, client, task.GetId(), review)

	ev := w.At(t, res.GetRevision())
	if ev.GetOriginClientId() != client {
		t.Errorf("event origin = %q, want %q", ev.GetOriginClientId(), client)
	}
	got := harness.Upserted(ev, task.GetId())
	if got.GetPhase() != review {
		t.Errorf("event task = %v, want phase %s", got, review)
	}
	if !proto.Equal(got, res.GetTask()) {
		t.Errorf("event task = %v, want the response task %v", got, res.GetTask())
	}
}

// AC-7: on a task in Waiting for feedback, StartTask makes it In progress, StopTask leaves it unchanged, CompleteTask makes it Done, and UncompleteTask then makes it To do.
func TestAC7_ExistingPhaseRPCsOnAWaitingTask(t *testing.T) {
	t.Run("StartTask makes it In progress", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		harness.SetPhase(t, c, seed, task.GetId(), feedback)
		wantFixturePhase(t, harness.TodayList(t, c), task.GetId(), feedback)

		res := harness.Start(t, c, client, task.GetId())

		if got := res.GetTask().GetPhase(); got != doing {
			t.Errorf("response phase = %s, want %s", got, doing)
		}
		wantPhase(t, "snapshot", harness.TodayList(t, c), task.GetId(), doing)
	})

	t.Run("StopTask leaves it unchanged", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		harness.SetPhase(t, c, seed, task.GetId(), feedback)
		before := harness.TodayList(t, c)
		wantFixturePhase(t, before, task.GetId(), feedback)

		res := harness.Stop(t, c, client, task.GetId())

		if got := res.GetTask(); !proto.Equal(got, before.Find(task.GetId())) {
			t.Errorf("response task = %v, want unchanged %v", got, before.Find(task.GetId()))
		}
		if after := harness.TodayList(t, c); !after.Equal(before) {
			t.Errorf("StopTask changed the list:\nbefore %v\nafter  %v", before, after)
		}
	})

	t.Run("CompleteTask makes it Done, and UncompleteTask restores Waiting for feedback", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		harness.SetPhase(t, c, seed, task.GetId(), feedback)
		wantFixturePhase(t, harness.TodayList(t, c), task.GetId(), feedback)

		completed := harness.Complete(t, c, client, task.GetId())

		if got := completed.GetTask().GetPhase(); got != done {
			t.Errorf("complete: response phase = %s, want %s", got, done)
		}
		wantCompletion(t, "complete response", completed.GetTask())
		wantPhase(t, "complete snapshot", harness.TodayList(t, c), task.GetId(), done)

		reopened := harness.Uncomplete(t, c, client, task.GetId())

		if got := reopened.GetTask().GetPhase(); got != feedback {
			t.Errorf("uncomplete: response phase = %s, want %s (the waiting status is restored)", got, feedback)
		}
		wantCompletion(t, "uncomplete response", reopened.GetTask())
		wantPhase(t, "uncomplete snapshot", harness.TodayList(t, c), task.GetId(), feedback)
	})
}

// AC-8: a task in Waiting for review dated yesterday carries over into today's snapshot, counts in the pending count, and still blocks the task it blocks.
func TestAC8_WaitingTasksAreOpen(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Waiting", harness.DayOffset(-1))
	// The dependent is tomorrow's, so it doesn't count as pending itself.
	dependent := harness.Add(t, c, seed, "Dependent", harness.DayOffset(1))
	harness.Link(t, c, seed, dependent.GetId(), task.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)

	harness.SetPhase(t, c, client, task.GetId(), review)

	today := harness.TodayList(t, c)
	wantPhase(t, "today's snapshot (carried over)", today, task.GetId(), review)
	if got := harness.PendingCount(t, c); got != 1 {
		t.Errorf("pending count = %d, want 1 (the waiting task)", got)
	}
	tomorrow := harness.SnapshotRange(t, c, harness.DayOffset(1), harness.DayOffset(1), 0)
	if got := tomorrow.Find(dependent.GetId()); got == nil {
		t.Errorf("the dependent is not in tomorrow's snapshot")
	} else {
		harness.WantBlocked(t, "dependent of a waiting task", got, true)
	}
}

// AC-9: a task with no unfinished blocks prerequisites is not blocked in any waiting status.
func TestAC9_WaitingIsNotBlocked(t *testing.T) {
	for _, p := range waiting {
		t.Run(p.String(), func(t *testing.T) {
			c := harness.NewClient(t)
			free := harness.Add(t, c, seed, "No prerequisites", nil)
			unblocked := harness.Add(t, c, seed, "Finished prerequisite", nil)
			prereq := harness.Add(t, c, seed, "Prerequisite", nil)
			harness.Link(t, c, seed, unblocked.GetId(), prereq.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
			harness.Complete(t, c, seed, prereq.GetId())

			for _, task := range []*dayplanv1.Task{free, unblocked} {
				res := harness.SetPhase(t, c, client, task.GetId(), p)
				harness.WantBlocked(t, "response", res.GetTask(), false)
				snap := harness.TodayList(t, c)
				wantPhase(t, "snapshot", snap, task.GetId(), p)
				if got := snap.Find(task.GetId()); got != nil {
					harness.WantBlocked(t, "snapshot", got, false)
				}
			}
		})
	}
}

// AC-10: a parent set to Done through SetPhase completes its To do and Waiting for feedback subtasks; set then to Waiting for review it reopens both, each to the status it had before (To do and Waiting for feedback).
func TestAC10_SubtaskCascadeThroughAnyStatusChange(t *testing.T) {
	c := harness.NewClient(t)
	parent := harness.Add(t, c, seed, "Parent", nil)
	open := harness.AddSub(t, c, seed, "To do subtask", parent.GetId(), "")
	waits := harness.AddSub(t, c, seed, "Waiting subtask", parent.GetId(), open.GetId())
	harness.SetPhase(t, c, seed, waits.GetId(), feedback)
	fixture := harness.TodayList(t, c)
	wantFixturePhase(t, fixture, parent.GetId(), todo)
	wantFixturePhase(t, fixture, open.GetId(), todo)
	wantFixturePhase(t, fixture, waits.GetId(), feedback)
	for _, id := range []string{open.GetId(), waits.GetId()} {
		if got := fixture.Find(id).GetParentId(); got != parent.GetId() {
			t.Fatalf("fixture: task %s has parent %q, want %q", id, got, parent.GetId())
		}
	}

	harness.SetPhase(t, c, client, parent.GetId(), done)

	s := harness.TodayList(t, c)
	wantPhase(t, "parent set to Done", s, parent.GetId(), done)
	wantPhase(t, "parent set to Done", s, open.GetId(), done)
	wantPhase(t, "parent set to Done", s, waits.GetId(), done)

	harness.SetPhase(t, c, client, parent.GetId(), review)

	s = harness.TodayList(t, c)
	wantPhase(t, "parent set to Waiting for review", s, parent.GetId(), review)
	wantPhase(t, "parent set to Waiting for review", s, open.GetId(), todo)
	wantPhase(t, "parent set to Waiting for review", s, waits.GetId(), feedback)
	for _, id := range []string{parent.GetId(), open.GetId(), waits.GetId()} {
		if got := s.Find(id); got != nil {
			wantCompletion(t, "parent set to Waiting for review", got)
		}
	}
}

// AC-11: a task set to Needs follow-up (and the other waiting statuses) keeps its status when the store is reopened.
func TestAC11_StatusSurvivesARestart(t *testing.T) {
	stack := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := stack.Client()
	ids := map[dayplanv1.Phase]string{}
	for _, p := range waiting {
		task := harness.Add(t, c, client, p.String(), nil)
		harness.SetPhase(t, c, client, task.GetId(), p)
		ids[p] = task.GetId()
	}

	c = stack.Restart(t)

	s := harness.TodayList(t, c)
	for p, id := range ids {
		wantPhase(t, "after restart", s, id, p)
	}
}
