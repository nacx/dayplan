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

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// noted adds a task for seed and puts it in phase p with the status note, checking the fixture.
func noted(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string, p dayplanv1.Phase, note string) *dayplanv1.Task {
	t.Helper()
	task := harness.Add(t, c, seed, title, nil)
	setPhaseNote(t, c, seed, task.GetId(), p, note)
	wantFixture(t, harness.TodayList(t, c), task.GetId(), p, note)
	return task
}

// AC-8: changing the status of a task in Waiting for review with the note "Ana's review" (SetPhase to any other open status, StartTask, and StopTask on an in-progress task) clears the note, and one Undo restores both the status and the note.
func TestAC8_AStatusChangeClearsTheNote(t *testing.T) {
	for _, p := range open {
		if p == review {
			continue
		}
		t.Run("SetPhase "+p.String(), func(t *testing.T) {
			c := harness.NewClient(t)
			task := noted(t, c, "Task", review, ana)

			res := harness.SetPhase(t, c, client, task.GetId(), p)

			harness.WantPhase(t, "response", res.GetTask(), p)
			wantNote(t, "response", res.GetTask(), "")
			wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), p, "")

			harness.Undo(t, c, client)

			wantStatus(t, "after one undo", harness.TodayList(t, c), task.GetId(), review, ana)
		})
	}

	t.Run("StartTask", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", review, ana)

		res := harness.Start(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), doing)
		wantNote(t, "response", res.GetTask(), "")
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), doing, "")

		harness.Undo(t, c, client)

		wantStatus(t, "after one undo", harness.TodayList(t, c), task.GetId(), review, ana)
	})

	t.Run("StopTask on an in-progress task", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", doing, ana)

		res := harness.Stop(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), todo)
		wantNote(t, "response", res.GetTask(), "")
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), todo, "")

		harness.Undo(t, c, client)

		wantStatus(t, "after one undo", harness.TodayList(t, c), task.GetId(), doing, ana)
	})
}

// AC-9: completing a Blocked task with the note "Legal sign-off" (CompleteTask, or SetPhase Done) makes it Done and keeps the note.
func TestAC9_CompletingKeepsTheNote(t *testing.T) {
	t.Run("CompleteTask", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)

		res := harness.Complete(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), done)
		wantNote(t, "response", res.GetTask(), legal)
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), done, legal)
	})

	t.Run("SetPhase Done", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)

		res := harness.SetPhase(t, c, client, task.GetId(), done)

		harness.WantPhase(t, "response", res.GetTask(), done)
		wantNote(t, "response", res.GetTask(), legal)
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), done, legal)
	})
}

// AC-10: reopening a task completed from Blocked with "Legal sign-off" makes it Blocked with that note again (also across a restart); a task completed from In progress, or any other open status, reopens to that status.
func TestAC10_ReopeningRestoresTheStatusAndTheNote(t *testing.T) {
	t.Run("from Blocked", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		harness.SetPhase(t, c, seed, task.GetId(), blocked)
		completed := harness.Complete(t, c, seed, task.GetId())
		if got := completed.GetTask().GetReopenPhase(); got != blocked {
			t.Errorf("done task reopen_phase = %s, want %s", got, blocked)
		}

		res := harness.Uncomplete(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), blocked)
		harness.WantPhase(t, "snapshot", harness.TodayList(t, c).Task(t, task.GetId()), blocked)
	})

	t.Run("from Blocked with its note", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)
		harness.Complete(t, c, seed, task.GetId())
		wantFixture(t, harness.TodayList(t, c), task.GetId(), done, legal)

		res := harness.Uncomplete(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), blocked)
		wantNote(t, "response", res.GetTask(), legal)
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), blocked, legal)
	})

	t.Run("from Blocked with its note across a restart", func(t *testing.T) {
		stack := harness.NewStack(t, harness.NewSettableClock(harness.Now))
		c := stack.Client()
		task := noted(t, c, "Task", blocked, legal)
		harness.Complete(t, c, seed, task.GetId())

		c = stack.Restart(t)
		wantFixture(t, harness.TodayList(t, c), task.GetId(), done, legal)
		harness.Uncomplete(t, c, client, task.GetId())

		wantStatus(t, "reopened after restart", harness.TodayList(t, c), task.GetId(), blocked, legal)
	})

	for _, p := range open {
		for _, how := range []string{"CompleteTask", "SetPhase Done"} {
			t.Run("from "+p.String()+" via "+how, func(t *testing.T) {
				c := harness.NewClient(t)
				task := harness.Add(t, c, seed, "Task", nil)
				if p != todo {
					harness.SetPhase(t, c, seed, task.GetId(), p)
				}
				if how == "CompleteTask" {
					harness.Complete(t, c, seed, task.GetId())
				} else {
					harness.SetPhase(t, c, seed, task.GetId(), done)
				}
				wantFixture(t, harness.TodayList(t, c), task.GetId(), done, "")

				res := harness.Uncomplete(t, c, client, task.GetId())

				harness.WantPhase(t, "response", res.GetTask(), p)
				if res.GetTask().GetCompletedAt() != nil {
					t.Errorf("reopened task completed_at = %v, want none", res.GetTask().GetCompletedAt())
				}
				harness.WantPhase(t, "snapshot", harness.TodayList(t, c).Task(t, task.GetId()), p)
			})
		}
	}
}

// AC-11: a done task with no recorded earlier status other than To do (completed from To do) reopens To do with no note.
func TestAC11_ReopenWithNoEarlierStatus(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Task", nil)
	harness.Complete(t, c, seed, task.GetId())
	wantFixture(t, harness.TodayList(t, c), task.GetId(), done, "")

	res := harness.Uncomplete(t, c, client, task.GetId())

	harness.WantPhase(t, "response", res.GetTask(), todo)
	wantNote(t, "response", res.GetTask(), "")
	wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), todo, "")
}

// AC-12: on a done task with a note, an explicit status (SetPhase to any open status, Blocked included, or StartTask) sets exactly that status and clears the note.
func TestAC12_AnExplicitStatusOnADoneTaskClearsTheNote(t *testing.T) {
	for _, p := range open {
		t.Run("SetPhase "+p.String(), func(t *testing.T) {
			c := harness.NewClient(t)
			task := noted(t, c, "Task", blocked, legal)
			harness.Complete(t, c, seed, task.GetId())
			wantFixture(t, harness.TodayList(t, c), task.GetId(), done, legal)

			res := harness.SetPhase(t, c, client, task.GetId(), p)

			harness.WantPhase(t, "response", res.GetTask(), p)
			wantNote(t, "response", res.GetTask(), "")
			wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), p, "")
		})
	}

	t.Run("StartTask", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)
		harness.Complete(t, c, seed, task.GetId())
		wantFixture(t, harness.TodayList(t, c), task.GetId(), done, legal)

		res := harness.Start(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), doing)
		wantNote(t, "response", res.GetTask(), "")
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), doing, "")
	})
}

// AC-13: a Blocked subtask with a note completed by its parent's completion is Blocked again with its note when the parent is reopened (and an in-progress sibling is in progress again); a done parent reopened by its subtask restores its own earlier status and note too.
func TestAC13_SubtasksReopenedByTheirParentRestoreToo(t *testing.T) {
	t.Run("parent reopen restores its subtasks", func(t *testing.T) {
		c := harness.NewClient(t)
		parent := harness.Add(t, c, seed, "Parent", nil)
		sub := harness.AddSub(t, c, seed, "Blocked subtask", parent.GetId(), "")
		sibling := harness.AddSub(t, c, seed, "In-progress subtask", parent.GetId(), sub.GetId())
		setPhaseNote(t, c, seed, sub.GetId(), blocked, legal)
		harness.Start(t, c, seed, sibling.GetId())
		harness.Complete(t, c, seed, parent.GetId())
		s := harness.TodayList(t, c)
		wantFixture(t, s, sub.GetId(), done, legal)
		wantFixture(t, s, sibling.GetId(), done, "")

		harness.Uncomplete(t, c, client, parent.GetId())

		s = harness.TodayList(t, c)
		wantStatus(t, "parent reopened", s, parent.GetId(), todo, "")
		wantStatus(t, "parent reopened", s, sub.GetId(), blocked, legal)
		wantStatus(t, "parent reopened", s, sibling.GetId(), doing, "")
	})

	t.Run("subtask reopen restores its done parent", func(t *testing.T) {
		c := harness.NewClient(t)
		parent := harness.Add(t, c, seed, "Parent", nil)
		sub := harness.AddSub(t, c, seed, "Subtask", parent.GetId(), "")
		setPhaseNote(t, c, seed, parent.GetId(), blocked, legal)
		harness.Complete(t, c, seed, parent.GetId())
		s := harness.TodayList(t, c)
		wantFixture(t, s, parent.GetId(), done, legal)
		wantFixture(t, s, sub.GetId(), done, "")

		harness.Uncomplete(t, c, client, sub.GetId())

		s = harness.TodayList(t, c)
		wantStatus(t, "subtask reopened", s, sub.GetId(), todo, "")
		wantStatus(t, "subtask reopened", s, parent.GetId(), blocked, legal)
	})

	// Edge case: a subtask's status and note are its own; a parent isn't Blocked because a
	// subtask is.
	t.Run("a Blocked subtask doesn't make its parent Blocked", func(t *testing.T) {
		c := harness.NewClient(t)
		parent := harness.Add(t, c, seed, "Parent", nil)
		sub := harness.AddSub(t, c, seed, "Subtask", parent.GetId(), "")

		setPhaseNote(t, c, client, sub.GetId(), blocked, legal)

		s := harness.TodayList(t, c)
		wantStatus(t, "parent of a Blocked subtask", s, parent.GetId(), todo, "")
		harness.WantBlocked(t, "parent of a Blocked subtask", s.Task(t, parent.GetId()), false)
	})
}

// AC-14: a Blocked task with a note goes to In progress with no note on StartTask (Space and s), and to Done keeping the note on CompleteTask (x).
func TestAC14_KeysFromBlocked(t *testing.T) {
	t.Run("StartTask", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)

		res := harness.Start(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), doing)
		wantNote(t, "response", res.GetTask(), "")
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), doing, "")
	})

	t.Run("CompleteTask", func(t *testing.T) {
		c := harness.NewClient(t)
		task := noted(t, c, "Task", blocked, legal)

		res := harness.Complete(t, c, client, task.GetId())

		harness.WantPhase(t, "response", res.GetTask(), done)
		wantNote(t, "response", res.GetTask(), legal)
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), done, legal)
	})
}
