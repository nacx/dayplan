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

package priority_test

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// withoutUpdatedAt returns a copy of task with updated_at cleared, so two states of a task can
// be compared on everything a priority change must not touch.
func withoutUpdatedAt(task *dayplanv1.Task) *dayplanv1.Task {
	out, _ := proto.Clone(task).(*dayplanv1.Task)
	out.UpdatedAt = nil
	return out
}

// AC-1: SetPriority HIGH on a task with no priority shows HIGH in the response and the snapshot, and leaves its phase, day, order, title, notes and completion unchanged.
func TestAC1_SetPriorityViaAPI(t *testing.T) {
	c := harness.NewClient(t)
	harness.Add(t, c, clientB, "First", nil)
	target := harness.Add(t, c, clientB, "Target", nil)
	harness.Add(t, c, clientB, "Last", nil)
	harness.SetNotes(t, c, clientB, target.GetId(), "some notes")
	harness.Start(t, c, clientB, target.GetId()) // a non-default phase, so a phase reset would show
	before := harness.TodayList(t, c)
	old := before.Find(target.GetId())
	if old.GetPriority() != none {
		t.Fatalf("a new task has priority %v, want %v", old.GetPriority(), none)
	}

	res := harness.SetPriority(t, c, clientA, target.GetId(), high)

	want := withoutUpdatedAt(old)
	want.Priority = high
	if got := res.GetTask(); !proto.Equal(withoutUpdatedAt(got), want) {
		t.Errorf("response task = %v, want %v", got, want)
	}
	if res.GetRevision() <= before.Revision {
		t.Errorf("response revision = %d, want after %d", res.GetRevision(), before.Revision)
	}
	after := harness.TodayList(t, c)
	if got := after.Find(target.GetId()); !proto.Equal(withoutUpdatedAt(got), want) {
		t.Errorf("snapshot task = %v, want %v", got, want)
	}
	if !slices.Equal(after.IDs(), before.IDs()) {
		t.Errorf("order = %v, want unchanged %v", after.IDs(), before.IDs())
	}
	for _, id := range before.IDs() {
		if id == target.GetId() {
			continue
		}
		if got, want := after.Find(id), before.Find(id); !proto.Equal(got, want) {
			t.Errorf("other task %s = %v, want untouched %v", id, got, want)
		}
	}
}

// AC-2: SetPriority accepts LOW, MEDIUM, HIGH and UNSPECIFIED (none) in turn, and after each call the task has the requested level.
func TestAC2_EveryLevelIsSettable(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Task", nil)

	for _, p := range []dayplanv1.Priority{low, medium, high, none} {
		res := harness.SetPriority(t, c, clientA, task.GetId(), p)
		if got := res.GetTask().GetPriority(); got != p {
			t.Errorf("SetPriority(%v): response priority = %v", p, got)
		}
		if got := priorityOf(t, c, task.GetId()); got != p {
			t.Errorf("SetPriority(%v): snapshot priority = %v", p, got)
		}
	}
}

// AC-3: a task set to MEDIUM still has priority MEDIUM after the core restarts on the same database.
func TestAC3_PrioritySurvivesRestart(t *testing.T) {
	stack := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := stack.Client()
	task := harness.Add(t, c, clientA, "Task", nil)
	harness.SetPriority(t, c, clientA, task.GetId(), medium)

	c = stack.Restart(t)

	if got := priorityOf(t, c, task.GetId()); got != medium {
		t.Errorf("priority after restart = %v, want %v", got, medium)
	}
}

// AC-8: a client watching changes receives the task with its new priority when another client sets it.
func TestAC8_OtherClientsSeeTheChange(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Task", nil)
	w := harness.Watch(t, c) // client B's stream

	res := harness.SetPriority(t, c, clientA, task.GetId(), high)

	ev := w.At(t, res.GetRevision())
	if ev.GetOriginClientId() != clientA {
		t.Errorf("event origin = %q, want %q", ev.GetOriginClientId(), clientA)
	}
	got := harness.Upserted(ev, task.GetId())
	if got.GetPriority() != high {
		t.Errorf("event task = %v, want priority %v", got, high)
	}
	if !proto.Equal(got, res.GetTask()) {
		t.Errorf("event task = %v, want the response task %v", got, res.GetTask())
	}
}

// AC-9: a task at HIGH keeps priority HIGH when it is completed and then reopened.
func TestAC9_CompletedTasksKeepPriority(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Task", nil)
	harness.SetPriority(t, c, clientA, task.GetId(), high)

	done := harness.Complete(t, c, clientA, task.GetId())
	if got := done.GetTask(); got.GetPhase() != dayplanv1.Phase_PHASE_DONE || got.GetPriority() != high {
		t.Errorf("completed task = %v, want done with priority %v", got, high)
	}
	if got := priorityOf(t, c, task.GetId()); got != high {
		t.Errorf("completed task in snapshot: priority = %v, want %v", got, high)
	}

	reopened := harness.Uncomplete(t, c, clientA, task.GetId())
	if got := reopened.GetTask(); got.GetPhase() == dayplanv1.Phase_PHASE_DONE || got.GetPriority() != high {
		t.Errorf("reopened task = %v, want not done with priority %v", got, high)
	}
	if got := priorityOf(t, c, task.GetId()); got != high {
		t.Errorf("reopened task in snapshot: priority = %v, want %v", got, high)
	}
}
