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
	add(t, c, "Today todo", nil)
	start(t, c, add(t, c, "Today doing", nil).GetId())
	complete(t, c, add(t, c, "Today done", nil).GetId())

	// Carried over from earlier days: Todo and Doing count; Done (completed today) doesn't.
	add(t, c, "Earlier todo", dayOffset(-2))
	start(t, c, add(t, c, "Earlier doing", dayOffset(-1)).GetId())
	complete(t, c, add(t, c, "Earlier done", dayOffset(-3)).GetId())

	// Later days never count, whatever their phase.
	add(t, c, "Tomorrow todo", dayOffset(1))
	start(t, c, add(t, c, "Next week doing", dayOffset(7)).GetId())

	// Subtasks can't be created through the API yet (no command sets parent_id); "subtasks never
	// count" is covered by the domain unit test of Task.Pending.

	if got, want := pendingCount(t, c), int32(4); got != want {
		t.Errorf("pending count = %d, want %d (today todo + doing, earlier todo + doing)", got, want)
	}
}

// AC-2: with nothing pending (no tasks, or only done and future tasks) the pending count is 0.
func TestAC2_CountWithNothingPending(t *testing.T) {
	c := harness.NewClient(t)

	if got := pendingCount(t, c); got != 0 {
		t.Errorf("empty planner: pending count = %d, want 0", got)
	}

	complete(t, c, add(t, c, "Today done", nil).GetId())
	complete(t, c, add(t, c, "Earlier done", dayOffset(-2)).GetId())
	add(t, c, "Tomorrow todo", dayOffset(1))
	start(t, c, add(t, c, "Next week doing", dayOffset(7)).GetId())

	if got := pendingCount(t, c); got != 0 {
		t.Errorf("only done and future tasks: pending count = %d, want 0", got)
	}
}

// AC-3: a watcher receives the new count after every add, complete, uncomplete, delete, undo and redo.
func TestAC3_NotifiedOnEveryChange(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "Carried over", dayOffset(-1))
	add(t, c, "Future", dayOffset(1))

	w := watchCount(t, c)
	if got, fresh := w.next(t, "on watch"), pendingCount(t, c); got != 1 || got != fresh {
		t.Fatalf("first value = %d, want 1 (and equal to a fresh read, %d)", got, fresh)
	}

	var task string
	steps := []struct {
		name string
		do   func()
		want int32
	}{
		{"add", func() { task = add(t, c, "New", nil).GetId() }, 2},
		{"complete", func() { complete(t, c, task) }, 1},
		{"undo complete", func() { undo(t, c) }, 2},
		{"redo complete", func() { redo(t, c) }, 1},
		{"uncomplete", func() { uncomplete(t, c, task) }, 2},
		{"undo uncomplete", func() { undo(t, c) }, 1},
		{"redo uncomplete", func() { redo(t, c) }, 2},
		{"delete", func() { remove(t, c, task) }, 1},
		{"undo delete", func() { undo(t, c) }, 2},
		{"redo delete", func() { redo(t, c) }, 1},
		{"undo delete again", func() { undo(t, c) }, 2},
		{"add carried over", func() { add(t, c, "Another carried over", dayOffset(-3)) }, 3},
		{"undo add", func() { undo(t, c) }, 2},
		{"redo add", func() { redo(t, c) }, 3},
	}
	for _, s := range steps {
		s.do()
		got := w.next(t, "after "+s.name)
		if got != s.want {
			t.Errorf("after %s: watched count = %d, want %d", s.name, got, s.want)
		}
		if fresh := pendingCount(t, c); got != fresh {
			t.Errorf("after %s: watched count = %d, but a fresh read is %d", s.name, got, fresh)
		}
	}
}

// AC-4: when the local day rolls over with no command, a watcher gets the new count, now with tomorrow's task.
func TestAC4_NotifiedAtMidnight(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock, core.WithDayCheck(time.Millisecond))
	add(t, c, "Today", nil)
	add(t, c, "Tomorrow", dayOffset(1))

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
	if fresh := pendingCount(t, c); got != fresh {
		t.Errorf("count after midnight = %d, but a fresh read is %d", got, fresh)
	}
}
