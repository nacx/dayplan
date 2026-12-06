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

package recurringtasks_test

import (
	"testing"

	"google.golang.org/genproto/googleapis/type/dayofweek"

	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-14: completing an open occurrence, deleting it, setting a cadence, changing it and stopping a
// series are one undo step each: undo restores every task and series exactly (the generated
// occurrence is gone, the rule is as before), and redo restores the action, with the generated
// occurrence under its first id.
func TestAC14_UndoRecurrenceActions(t *testing.T) {
	type action func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string)
	tests := []struct {
		name      string
		repeating bool // the fixture task repeats daily (set by seed)
		generates bool // the action generates the next occurrence
		do        action
	}{
		{"complete the open occurrence", true, true, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
			t.Helper()
			harness.Complete(t, c, client, id)
		}},
		{"delete the open occurrence", true, true, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
			t.Helper()
			harness.Remove(t, c, client, id)
		}},
		{"set a cadence", false, false, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
			t.Helper()
			harness.SetRecurrence(t, c, client, id, harness.Weekly(dayofweek.DayOfWeek_MONDAY, dayofweek.DayOfWeek_THURSDAY))
		}},
		{"change the cadence", true, false, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
			t.Helper()
			harness.SetRecurrence(t, c, client, id, harness.EveryNDays(3))
		}},
		{"stop the series", true, false, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
			t.Helper()
			harness.StopRecurrence(t, c, client, id)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			harness.Add(t, c, seed, "Other", nil)
			var id string
			if tt.repeating {
				id = repeatTask(t, c, "Stretch", harness.Today, harness.Daily()).GetId()
			} else {
				id = harness.Add(t, c, seed, "Stretch", harness.Today).GetId()
			}
			sub := harness.AddSub(t, c, seed, "Warm up", id, "").GetId()

			before := all(t, c)
			tt.do(t, c, id)
			after := all(t, c)
			if sameState(after, before) {
				t.Fatal("the action changed no task and no series")
			}
			if tt.generates {
				var generated []string
				for _, task := range after.Tasks {
					if before.Find(task.GetId()) == nil && task.GetId() != sub {
						generated = append(generated, task.GetId())
					}
				}
				if len(generated) != 2 { // the occurrence and its copied subtask
					t.Fatalf("the action generated %v, want the next occurrence and its subtask", generated)
				}
			}

			harness.Undo(t, c, client)
			wantState(t, "after undo", all(t, c), before)
			harness.Redo(t, c, client)
			wantState(t, "after redo", all(t, c), after)
		})
	}
}

// AC-14: client A sets a cadence, client B completes the task (generating N), A undoes the set
// (N no longer repeats) and redoes it (N repeats again); completing N then generates the next
// occurrence.
func TestAC14_UndoAndRedoASetAfterAnotherClientsCompletion(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Stretch", harness.Today).GetId()
	set := harness.SetRecurrence(t, c, client, task, harness.Daily())
	sid := set.GetTask().GetSeriesId()
	if sid == "" {
		t.Fatal("fixture: no series_id after SetRecurrence")
	}
	n := next(t, "B completes", harness.Complete(t, c, other, task), set.GetTask())

	harness.Undo(t, c, client)
	s := all(t, c)
	wantNotRepeating(t, "after A's undo", s, s.Task(t, n.GetId()))

	harness.Redo(t, c, client)
	wantSeries(t, "after A's redo", all(t, c), sid, harness.Daily(), nil)

	m := next(t, "completing N after the redo", harness.Complete(t, c, other, n.GetId()), n)
	harness.WantDay(t, "next occurrence", m, harness.DayOffset(2))
}
