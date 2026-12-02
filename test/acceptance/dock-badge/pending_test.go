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

package dockbadge_test

import (
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: the pending count is the number of top-level, not-done tasks planned for today or earlier.
func TestAC1_CountOfPendingTasks(t *testing.T) {
	c := harness.NewClient(t)

	// Today: one Todo, one Doing (both count) and one Done (doesn't).
	harness.Add(t, c, client, "Today todo", nil)
	harness.Start(t, c, client, harness.Add(t, c, client, "Today doing", nil).GetId())
	harness.Complete(t, c, client, harness.Add(t, c, client, "Today done", nil).GetId())

	// Carried over from earlier days: Todo and Doing count; Done (completed today) doesn't.
	harness.Add(t, c, client, "Earlier todo", harness.DayOffset(-2))
	harness.Start(t, c, client, harness.Add(t, c, client, "Earlier doing", harness.DayOffset(-1)).GetId())
	harness.Complete(t, c, client, harness.Add(t, c, client, "Earlier done", harness.DayOffset(-3)).GetId())

	// Later days never count, whatever their phase.
	harness.Add(t, c, client, "Tomorrow todo", harness.DayOffset(1))
	harness.Start(t, c, client, harness.Add(t, c, client, "Next week doing", harness.DayOffset(7)).GetId())

	// Subtasks can't be created through the API yet (no command sets parent_id); "subtasks never
	// count" is covered by the domain unit test of Task.Pending.

	if got, want := harness.PendingCount(t, c), int32(4); got != want {
		t.Errorf("pending count = %d, want %d (today todo + doing, earlier todo + doing)", got, want)
	}
}

// AC-2: with nothing pending (no tasks, or only done and future tasks) the pending count is 0.
func TestAC2_CountWithNothingPending(t *testing.T) {
	c := harness.NewClient(t)

	if got := harness.PendingCount(t, c); got != 0 {
		t.Errorf("empty planner: pending count = %d, want 0", got)
	}

	harness.Complete(t, c, client, harness.Add(t, c, client, "Today done", nil).GetId())
	harness.Complete(t, c, client, harness.Add(t, c, client, "Earlier done", harness.DayOffset(-2)).GetId())
	harness.Add(t, c, client, "Tomorrow todo", harness.DayOffset(1))
	harness.Start(t, c, client, harness.Add(t, c, client, "Next week doing", harness.DayOffset(7)).GetId())

	if got := harness.PendingCount(t, c); got != 0 {
		t.Errorf("only done and future tasks: pending count = %d, want 0", got)
	}
}

// AC-3: a watcher receives the new count after every add, complete, uncomplete, delete, undo and redo.
func TestAC3_NotifiedOnEveryChange(t *testing.T) {
	c := harness.NewClient(t)
	harness.Add(t, c, client, "Carried over", harness.DayOffset(-1))
	harness.Add(t, c, client, "Future", harness.DayOffset(1))

	w := watchCount(t, c)
	if got, fresh := w.next(t, "on watch"), harness.PendingCount(t, c); got != 1 || got != fresh {
		t.Fatalf("first value = %d, want 1 (and equal to a fresh read, %d)", got, fresh)
	}

	var task string
	steps := []struct {
		name string
		do   func()
		want int32
	}{
		{"add", func() { task = harness.Add(t, c, client, "New", nil).GetId() }, 2},
		{"complete", func() { harness.Complete(t, c, client, task) }, 1},
		{"undo complete", func() { harness.Undo(t, c, client) }, 2},
		{"redo complete", func() { harness.Redo(t, c, client) }, 1},
		{"uncomplete", func() { harness.Uncomplete(t, c, client, task) }, 2},
		{"undo uncomplete", func() { harness.Undo(t, c, client) }, 1},
		{"redo uncomplete", func() { harness.Redo(t, c, client) }, 2},
		{"delete", func() { harness.Remove(t, c, client, task) }, 1},
		{"undo delete", func() { harness.Undo(t, c, client) }, 2},
		{"redo delete", func() { harness.Redo(t, c, client) }, 1},
		{"undo delete again", func() { harness.Undo(t, c, client) }, 2},
		{"add carried over", func() { harness.Add(t, c, client, "Another carried over", harness.DayOffset(-3)) }, 3},
		{"undo add", func() { harness.Undo(t, c, client) }, 2},
		{"redo add", func() { harness.Redo(t, c, client) }, 3},
	}
	for _, s := range steps {
		s.do()
		got := w.next(t, "after "+s.name)
		if got != s.want {
			t.Errorf("after %s: watched count = %d, want %d", s.name, got, s.want)
		}
		if fresh := harness.PendingCount(t, c); got != fresh {
			t.Errorf("after %s: watched count = %d, but a fresh read is %d", s.name, got, fresh)
		}
	}
}

// AC-4: when the local day rolls over with no command, a watcher gets the new count, now with tomorrow's task.
func TestAC4_NotifiedAtMidnight(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock, core.WithDayCheck(time.Millisecond))
	harness.Add(t, c, client, "Today", nil)
	harness.Add(t, c, client, "Tomorrow", harness.DayOffset(1))

	w := watchCount(t, c)
	if got := w.next(t, "on watch"); got != 1 {
		t.Fatalf("first value = %d, want 1 (the tomorrow task doesn't count yet)", got)
	}

	// Just past the next local midnight; no command is sent.
	y, m, d := harness.Now.Date()
	clock.Set(time.Date(y, m, d+1, 0, 0, 1, 0, time.Local))

	got := w.next(t, "after midnight")
	if got != 2 {
		t.Errorf("count after midnight = %d, want 2 (today's task carried over plus the new today's task)", got)
	}
	if fresh := harness.PendingCount(t, c); got != fresh {
		t.Errorf("count after midnight = %d, but a fresh read is %d", got, fresh)
	}
}
