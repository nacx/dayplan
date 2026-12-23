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
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// addSub sends the detail's "Add subtask" (AddTask with the parent and the phone's own task ID, no
// position: the end of the subtasks) and returns the raw outcome.
func addSub(c dayplanv1connect.PlannerServiceClient, parent, title string) (*dayplanv1.AddTaskResponse, error) {
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{
		ClientId: phone, Title: title, ParentTaskId: parent, TaskId: uuid.NewString(),
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// reorder sends the detail's subtask drag (DropTask inside parent, on the parent's day, between
// above and below: empty for an end) and fails the test on an error.
func reorder(t *testing.T, c dayplanv1connect.PlannerServiceClient, id, parent, above, below string) {
	t.Helper()
	_, err := c.DropTask(context.Background(), connect.NewRequest(&dayplanv1.DropTaskRequest{
		ClientId: phone, TaskId: id, Day: current(t, c, parent).GetTask().GetDay(),
		AboveTaskId: above, BelowTaskId: below, ParentTaskId: parent,
	}))
	if err != nil {
		t.Fatalf("DropTask(%s between %q and %q under %s): %v", id, above, below, parent, err)
	}
}

// progress returns how many of the day row id's subtasks are done, and how many it has (the row's
// "1/3").
func progress(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (done, total int) {
	t.Helper()
	dt := mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), id)
	for _, s := range dt.GetSubtasks() {
		if s.GetTask().GetPhase() == dayplanv1.Phase_PHASE_DONE {
			done++
		}
	}
	return done, len(dt.GetSubtasks())
}

// AC-7: "Add subtask" with A then B adds them at the end of P's subtasks in that order (the task
// view and the day list agree, P reads 0/2); renaming A to A1 reads in both. A completed P takes no
// new subtask (the line isn't offered: the core refuses it).
func TestAC7_SubtasksAddAndRename(t *testing.T) {
	c := harness.NewClient(t)
	p := add(t, c, "P", nil)
	w, v := first(t, c, p)
	wantSubs(t, "fixture", v)

	resA, err := addSub(c, p, "A")
	if err != nil {
		t.Fatalf("add A: %v", err)
	}
	if _, err := addSub(c, p, "B"); err != nil {
		t.Fatalf("add B: %v", err)
	}
	untilTask(t, w, "P's subtasks A, B", func(v *dayplanv1.WatchTaskResponse) bool { return slices.Equal(subTitles(v), []string{"A", "B"}) })
	if done, total := progress(t, c, p); done != 0 || total != 2 {
		t.Errorf("P's row reads %d/%d, want 0/2", done, total)
	}

	a := resA.GetTask().GetId()
	if _, err := update(c, &dayplanv1.Task{Id: a, Title: "A1"}, "", "title"); err != nil {
		t.Fatalf("rename A: %v", err)
	}
	untilTask(t, w, "A renamed A1", func(v *dayplanv1.WatchTaskResponse) bool { return slices.Equal(subTitles(v), []string{"A1", "B"}) })

	done := add(t, c, "Done parent", nil)
	harness.Complete(t, c, seed, done)
	before := current(t, c, done)
	_, err = addSub(c, done, "C")
	harness.WantCode(t, "a subtask of a completed parent", err, connect.CodeFailedPrecondition)
	if after := current(t, c, done); after.GetRevision() != before.GetRevision() || len(after.GetSubtasks()) != 0 {
		t.Errorf("a refused add changed the completed parent: subtasks %v", subTitles(after))
	}
}

// AC-8: in P's detail with A, B, C: A's check tapped twice completes it (StartTask, CompleteTask)
// and P reads 1/3; C dragged above B (DropTask inside P) reads A, C, B in the task view and the day
// list; B deleted is gone, and the delete's undo puts it back in place.
func TestAC8_SubtasksCompleteReorderDelete(t *testing.T) {
	c := harness.NewClient(t)
	p := add(t, c, "P", nil)
	a := sub(t, c, "A", p)
	b := sub(t, c, "B", p)
	cc := sub(t, c, "C", p)
	w, _ := first(t, c, p)

	harness.Start(t, c, phone, a)
	harness.Complete(t, c, phone, a)
	untilTask(t, w, "A done", func(v *dayplanv1.WatchTaskResponse) bool {
		return len(v.GetSubtasks()) == 3 && v.GetSubtasks()[0].GetTask().GetPhase() == dayplanv1.Phase_PHASE_DONE
	})
	if done, total := progress(t, c, p); done != 1 || total != 3 {
		t.Errorf("P's row reads %d/%d, want 1/3", done, total)
	}

	reorder(t, c, cc, p, a, b)
	untilTask(t, w, "C above B", func(v *dayplanv1.WatchTaskResponse) bool { return slices.Equal(subTitles(v), []string{"A", "C", "B"}) })
	dt := mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), p)
	got := []string{}
	for _, s := range dt.GetSubtasks() {
		got = append(got, s.GetTask().GetTitle())
	}
	if !slices.Equal(got, []string{"A", "C", "B"}) {
		t.Errorf("the day list's subtasks of P = %v, want [A C B]", got)
	}

	del := harness.Remove(t, c, phone, b)
	untilTask(t, w, "B deleted", func(v *dayplanv1.WatchTaskResponse) bool { return slices.Equal(subTitles(v), []string{"A", "C"}) })
	harness.UndoAt(t, c, phone, del.GetRevision())
	untilTask(t, w, "B back in place", func(v *dayplanv1.WatchTaskResponse) bool { return slices.Equal(subTitles(v), []string{"A", "C", "B"}) })
}

// AC-8: a reorder to either end of the subtasks lands there (no row on one side).
func TestAC8_ReorderToTheEnds(t *testing.T) {
	c := harness.NewClient(t)
	p := add(t, c, "P", nil)
	a := sub(t, c, "A", p)
	b := sub(t, c, "B", p)
	cc := sub(t, c, "C", p)
	w, _ := first(t, c, p)

	reorder(t, c, cc, p, "", a)
	untilTask(t, w, "C first", func(v *dayplanv1.WatchTaskResponse) bool { return slices.Equal(subTitles(v), []string{"C", "A", "B"}) })
	reorder(t, c, cc, p, b, "")
	untilTask(t, w, "C last again", func(v *dayplanv1.WatchTaskResponse) bool { return slices.Equal(subTitles(v), []string{"A", "B", "C"}) })
}
