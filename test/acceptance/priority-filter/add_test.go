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

package priorityfilter_test

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-16: AddTask with priority HIGH, MEDIUM or LOW creates a task with that priority in the response, in later reads and in the change stream.
func TestAC16_AddTaskWithPriority(t *testing.T) {
	for _, p := range []dayplanv1.Priority{high, medium, low} {
		t.Run(p.String(), func(t *testing.T) {
			c := harness.NewClient(t)
			w := harness.Watch(t, c)

			res := mustAdd(t, c, &dayplanv1.AddTaskRequest{ClientId: client, Title: "Task", Priority: p})

			task := res.GetTask()
			if got := task.GetPriority(); got != p {
				t.Errorf("response priority = %v, want %v", got, p)
			}
			if got := harness.TodayList(t, c).Task(t, task.GetId()).GetPriority(); got != p {
				t.Errorf("read priority = %v, want %v", got, p)
			}
			got := harness.Upserted(w.At(t, res.GetRevision()), task.GetId())
			if got.GetPriority() != p {
				t.Errorf("event task = %v, want priority %v", got, p)
			}
			if !proto.Equal(got, task) {
				t.Errorf("event task = %v, want the response task %v", got, task)
			}
		})
	}
}

// AC-16: AddTask with a priority also works for a subtask (AddTask with parent_task_id).
func TestAC16_AddSubtaskWithPriority(t *testing.T) {
	c := harness.NewClient(t)
	parent := harness.Add(t, c, seed, "Parent", nil)

	res := mustAdd(t, c, &dayplanv1.AddTaskRequest{ClientId: client, Title: "Sub", ParentTaskId: parent.GetId(), Priority: high})

	sub := harness.All(t, c).Task(t, res.GetTask().GetId())
	if sub.GetParentId() != parent.GetId() {
		t.Errorf("subtask parent = %q, want %q", sub.GetParentId(), parent.GetId())
	}
	if got := res.GetTask().GetPriority(); got != high {
		t.Errorf("response priority = %v, want %v", got, high)
	}
	if got := sub.GetPriority(); got != high {
		t.Errorf("read priority = %v, want %v", got, high)
	}
	if got := harness.All(t, c).Task(t, parent.GetId()).GetPriority(); got != none {
		t.Errorf("parent priority = %v, want unchanged %v", got, none)
	}
}

// AC-16: AddTask without priority, or with PRIORITY_UNSPECIFIED, creates a task with no priority, as before.
func TestAC16_OmittedOrUnspecifiedPriorityIsNone(t *testing.T) {
	tests := []struct {
		name string
		req  *dayplanv1.AddTaskRequest
	}{
		{"omitted", &dayplanv1.AddTaskRequest{ClientId: client, Title: "Task"}},
		{"PRIORITY_UNSPECIFIED", &dayplanv1.AddTaskRequest{ClientId: client, Title: "Task", Priority: none}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)

			res := mustAdd(t, c, tt.req)

			if got := res.GetTask().GetPriority(); got != none {
				t.Errorf("response priority = %v, want %v", got, none)
			}
			if got := harness.TodayList(t, c).Task(t, res.GetTask().GetId()).GetPriority(); got != none {
				t.Errorf("read priority = %v, want %v", got, none)
			}
		})
	}
}

// AC-16: AddTask with a priority outside the enum is INVALID_ARGUMENT and creates nothing.
func TestAC16_UndefinedPriorityIsRejected(t *testing.T) {
	for _, p := range []dayplanv1.Priority{dayplanv1.Priority(7), dayplanv1.Priority(-1)} {
		t.Run(p.String(), func(t *testing.T) {
			c := harness.NewClient(t)
			harness.Add(t, c, seed, "Existing", nil)
			before := harness.All(t, c)

			_, err := addWith(c, &dayplanv1.AddTaskRequest{ClientId: client, Title: "Bad", Priority: p})

			harness.WantCode(t, "AddTask(priority "+p.String()+")", err, connect.CodeInvalidArgument)
			if after := harness.All(t, c); !after.Equal(before) {
				t.Errorf("the failed call changed the snapshot:\nbefore %v\nafter  %v", before, after)
			}
			if res := harness.Undo(t, c, client); len(res.GetUpserted()) != 0 || len(res.GetRemovedIds()) != 0 {
				t.Errorf("undo after the failed call = %v, want nothing to undo", res)
			}
		})
	}
}

// AC-16: one Undo removes a task added with a priority in a single step; nothing is left to undo.
func TestAC16_OneUndoRemovesTheTask(t *testing.T) {
	c := harness.NewClient(t)
	harness.Add(t, c, seed, "Existing", nil)
	before := harness.All(t, c)
	res := mustAdd(t, c, &dayplanv1.AddTaskRequest{ClientId: client, Title: "New", Priority: medium})
	id := res.GetTask().GetId()
	if got := harness.All(t, c).Task(t, id).GetPriority(); got != medium {
		t.Fatalf("fixture: added task priority = %v, want %v", got, medium)
	}

	u := harness.Undo(t, c, client)

	if got := u.GetRemovedIds(); len(got) != 1 || got[0] != id {
		t.Errorf("undo removed %v, want only %s", got, id)
	}
	after := harness.All(t, c)
	if after.Find(id) != nil {
		t.Errorf("task %s is still there after one undo", id)
	}
	if !after.SameTasks(before) {
		t.Errorf("after undo: tasks = %v, want as before the add %v", after.Titles(), before.Titles())
	}
	if again := harness.Undo(t, c, client); len(again.GetUpserted()) != 0 || len(again.GetRemovedIds()) != 0 {
		t.Errorf("second undo = %v, want nothing left to undo", again)
	}
}
