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

package domain

import (
	"fmt"
	"testing"
	"time"
)

func TestTaskInRange(t *testing.T) {
	from, to := NewDay(2026, 12, 1), NewDay(2026, 12, 7)
	at := func(d Day) time.Time { return time.Date(d.Year, d.Month, d.Day, 15, 0, 0, 0, time.UTC) }
	tests := []struct {
		name string
		task Task
		want bool
	}{
		{"inside", Task{Day: from.AddDays(2)}, true},
		{"after range", Task{Day: to.AddDays(1)}, false},
		{"unfinished before range carries over", Task{Day: from.AddDays(-3)}, true},
		{"done before range", Task{Day: from.AddDays(-3), Phase: PhaseDone}, false},
		{"done inside", Task{Day: to, Phase: PhaseDone}, true},
		{"carried over, completed within range", Task{Day: from.AddDays(-3), Phase: PhaseDone, CompletedAt: at(from)}, true},
		{"carried over, completed before range", Task{Day: from.AddDays(-3), Phase: PhaseDone, CompletedAt: at(from.AddDays(-1))}, false},
		{"planned after range, completed within range", Task{Day: to.AddDays(2), Phase: PhaseDone, CompletedAt: at(to)}, true},
		{"planned after range, completed after range", Task{Day: to.AddDays(2), Phase: PhaseDone, CompletedAt: at(to.AddDays(1))}, false},
		{"not done ignores a stale completion time", Task{Day: to.AddDays(2), CompletedAt: at(from)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.task.InRange(from, to); got != tt.want {
				t.Errorf("InRange = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTaskShownOn(t *testing.T) {
	today := NewDay(2026, 12, 21)
	at := func(d Day) time.Time { return time.Date(d.Year, d.Month, d.Day, 15, 0, 0, 0, time.UTC) }
	yesterday, tomorrow := today.AddDays(-1), today.AddDays(1)
	tests := []struct {
		name string
		task Task
		day  Day
		want bool
	}{
		{"today: own", Task{Day: today}, today, true},
		{"today: carried over", Task{Day: today.AddDays(-3)}, today, true},
		{"today: carried, completed today", Task{Day: yesterday, Phase: PhaseDone, CompletedAt: at(today)}, today, true},
		{"today: done before today", Task{Day: yesterday, Phase: PhaseDone, CompletedAt: at(yesterday)}, today, false},
		{"today: tomorrow's open task", Task{Day: tomorrow}, today, false},
		{"tomorrow: own open task", Task{Day: tomorrow}, tomorrow, true},
		{"tomorrow: nothing carries in", Task{Day: yesterday}, tomorrow, false},
		{"tomorrow: today's open task", Task{Day: today}, tomorrow, false},
		{"yesterday: own open task", Task{Day: yesterday}, yesterday, true},
		{"yesterday: own task completed later", Task{Day: yesterday, Phase: PhaseDone, CompletedAt: at(today)}, yesterday, true},
		{"yesterday: earlier open task doesn't carry", Task{Day: today.AddDays(-3)}, yesterday, false},
		{"yesterday: other day's task completed yesterday", Task{Day: today.AddDays(-3), Phase: PhaseDone, CompletedAt: at(yesterday)}, yesterday, true},
		{"yesterday: not done ignores a stale completion time", Task{Day: today.AddDays(-3), CompletedAt: at(yesterday)}, yesterday, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.task.ShownOn(tt.day, today); got != tt.want {
				t.Errorf("ShownOn(%v, %v) = %v, want %v", tt.day, today, got, tt.want)
			}
		})
	}
}

func TestTaskPending(t *testing.T) {
	today := NewDay(2026, 12, 2)
	at := func(d Day) time.Time { return time.Date(d.Year, d.Month, d.Day, 15, 0, 0, 0, time.UTC) }
	tests := []struct {
		name string
		task Task
		want bool
	}{
		{"todo today", Task{Day: today}, true},
		{"doing today", Task{Day: today, Phase: PhaseDoing}, true},
		{"done today", Task{Day: today, Phase: PhaseDone, CompletedAt: at(today)}, false},
		{"todo carried over from a past day", Task{Day: today.AddDays(-3)}, true},
		{"doing carried over from a past day", Task{Day: today.AddDays(-3), Phase: PhaseDoing}, true},
		{"done on a past day", Task{Day: today.AddDays(-3), Phase: PhaseDone, CompletedAt: at(today.AddDays(-3))}, false},
		{"planned on an earlier day, completed today", Task{Day: today.AddDays(-1), Phase: PhaseDone, CompletedAt: at(today)}, false},
		{"todo on a future day", Task{Day: today.AddDays(1)}, false},
		{"doing on a future day", Task{Day: today.AddDays(1), Phase: PhaseDoing}, false},
		{"subtask todo today", Task{ParentID: "p", Day: today}, false},
		{"subtask doing carried over", Task{ParentID: "p", Day: today.AddDays(-1), Phase: PhaseDoing}, false},
		{"subtask done today", Task{ParentID: "p", Day: today, Phase: PhaseDone, CompletedAt: at(today)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.task.Pending(today); got != tt.want {
				t.Errorf("Pending = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTaskCompleteAndReopen(t *testing.T) {
	created := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	at := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	later := at.Add(time.Hour)
	task := Task{ID: "t1", Day: DayOf(created), Rank: "V", Title: "file taxes", CreatedAt: created, UpdatedAt: created}

	tests := []struct {
		name string
		got  Task
		want Task
	}{
		{
			name: "complete an open task",
			got:  task.Complete(at),
			want: Task{ID: "t1", Day: DayOf(created), Rank: "V", Title: "file taxes", Phase: PhaseDone, CreatedAt: created, UpdatedAt: at, CompletedAt: at},
		},
		{
			name: "reopen a done task",
			got:  task.Complete(at).Reopen(later),
			want: Task{ID: "t1", Day: DayOf(created), Rank: "V", Title: "file taxes", Phase: PhaseTodo, CreatedAt: created, UpdatedAt: later},
		},
		{
			name: "reopen a task in progress",
			got:  Task{ID: "t1", Phase: PhaseDoing, CreatedAt: created}.Reopen(later),
			want: Task{ID: "t1", Phase: PhaseTodo, CreatedAt: created, UpdatedAt: later},
		},
		{
			name: "complete clears completed with parent",
			got:  Task{ID: "t1", CompletedWithParent: true}.Complete(at),
			want: Task{ID: "t1", Phase: PhaseDone, UpdatedAt: at, CompletedAt: at},
		},
		{
			name: "reopen clears completed with parent",
			got:  Task{ID: "t1", Phase: PhaseDone, CompletedAt: at, CompletedWithParent: true}.Reopen(later),
			want: Task{ID: "t1", Phase: PhaseTodo, UpdatedAt: later},
		},
		{
			name: "start clears completed with parent",
			got:  Task{ID: "t1", Phase: PhaseDone, CompletedAt: at, CompletedWithParent: true}.Start(later),
			want: Task{ID: "t1", Phase: PhaseDoing, UpdatedAt: later},
		},
		{
			name: "complete records the phase it leaves and keeps the note",
			got:  Task{ID: "t1", Phase: PhaseBlocked, StatusNote: "legal"}.Complete(at),
			want: Task{ID: "t1", Phase: PhaseDone, ReopenPhase: PhaseBlocked, StatusNote: "legal", UpdatedAt: at, CompletedAt: at},
		},
		{
			name: "complete a done task keeps the recorded phase",
			got:  Task{ID: "t1", Phase: PhaseDone, ReopenPhase: PhaseWaitingReview, CompletedAt: at}.Complete(later),
			want: Task{ID: "t1", Phase: PhaseDone, ReopenPhase: PhaseWaitingReview, UpdatedAt: later, CompletedAt: later},
		},
		{
			name: "reopen restores the recorded phase and keeps the note",
			got:  Task{ID: "t1", Phase: PhaseBlocked, StatusNote: "legal"}.Complete(at).Reopen(later),
			want: Task{ID: "t1", Phase: PhaseBlocked, StatusNote: "legal", UpdatedAt: later},
		},
		{
			name: "reopen restores in progress",
			got:  Task{ID: "t1", Phase: PhaseDoing}.Complete(at).Reopen(later),
			want: Task{ID: "t1", Phase: PhaseDoing, UpdatedAt: later},
		},
		{
			name: "reopen with no recorded phase is todo and keeps the note",
			got:  Task{ID: "t1", Phase: PhaseDone, StatusNote: "old", CompletedAt: at}.Reopen(later),
			want: Task{ID: "t1", Phase: PhaseTodo, StatusNote: "old", UpdatedAt: later},
		},
		{
			name: "start a done task is explicit: no restore, note cleared",
			got:  Task{ID: "t1", Phase: PhaseBlocked, StatusNote: "legal"}.Complete(at).Start(later),
			want: Task{ID: "t1", Phase: PhaseDoing, UpdatedAt: later},
		},
		{
			name: "start an open task clears the note",
			got:  Task{ID: "t1", Phase: PhaseWaitingReview, StatusNote: "Ana"}.Start(later),
			want: Task{ID: "t1", Phase: PhaseDoing, UpdatedAt: later},
		},
		{
			name: "with status note changes only the note",
			got:  Task{ID: "t1", Phase: PhaseDone, ReopenPhase: PhaseDoing, CompletedAt: at}.WithStatusNote("x", later),
			want: Task{ID: "t1", Phase: PhaseDone, ReopenPhase: PhaseDoing, StatusNote: "x", UpdatedAt: later, CompletedAt: at},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got  %+v\nwant %+v", tt.got, tt.want)
			}
		})
	}
	if task.Done() || !task.CompletedAt.IsZero() {
		t.Errorf("Complete changed the receiver: %+v", task)
	}
}

func TestPriorityValid(t *testing.T) {
	tests := []struct {
		p    Priority
		want bool
	}{
		{-1, false},
		{PriorityNone, true},
		{PriorityLow, true},
		{PriorityMedium, true},
		{PriorityHigh, true},
		{4, false},
	}
	for _, tt := range tests {
		if got := tt.p.Valid(); got != tt.want {
			t.Errorf("Priority(%d).Valid() = %v, want %v", tt.p, got, tt.want)
		}
	}
}

func TestTaskWithPriority(t *testing.T) {
	created := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	at := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	task := Task{
		ID: "t1", Day: DayOf(created), Rank: "V", Title: "file taxes", Notes: "receipts",
		Phase: PhaseDoing, PostponeCount: 2, CreatedAt: created, UpdatedAt: created,
	}

	got := task.WithPriority(PriorityHigh, at)

	want := task
	want.Priority = PriorityHigh
	want.UpdatedAt = at
	if got != want {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if task.Priority != PriorityNone || !task.UpdatedAt.Equal(created) {
		t.Errorf("WithPriority changed the receiver: %+v", task)
	}
}

func TestPhaseValid(t *testing.T) {
	tests := []struct {
		p    Phase
		want bool
	}{
		{-1, false},
		{PhaseTodo, true},
		{PhaseDoing, true},
		{PhaseDone, true},
		{PhaseWaitingFeedback, true},
		{PhaseWaitingReview, true},
		{PhaseFollowUp, true},
		{PhaseBlocked, true},
		{7, false},
	}
	for _, tt := range tests {
		if got := tt.p.Valid(); got != tt.want {
			t.Errorf("Phase(%d).Valid() = %v, want %v", tt.p, got, tt.want)
		}
	}
}

func TestTaskWithPhase(t *testing.T) {
	created := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	done := time.Date(2026, 11, 30, 17, 0, 0, 0, time.UTC)
	at := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	base := Task{
		ID: "t1", ParentID: "p1", Day: DayOf(created), Rank: "V", Title: "file taxes", Notes: "receipts",
		Priority: PriorityLow, PostponeCount: 2, CreatedAt: created, UpdatedAt: created, StatusNote: "a note",
	}
	from := map[string]Task{}
	for name, p := range map[string]Phase{"todo": PhaseTodo, "doing": PhaseDoing, "waiting": PhaseWaitingReview, "blocked": PhaseBlocked} {
		task := base
		task.Phase = p
		from[name] = task
	}
	doneTask := base
	doneTask.Phase, doneTask.CompletedAt, doneTask.CompletedWithParent = PhaseDone, done, true
	doneTask.ReopenPhase = PhaseBlocked
	from["done"] = doneTask

	targets := []Phase{PhaseTodo, PhaseDoing, PhaseDone, PhaseWaitingFeedback, PhaseWaitingReview, PhaseFollowUp, PhaseBlocked}
	for name, task := range from {
		for _, p := range targets {
			t.Run(fmt.Sprintf("%s to %d", name, p), func(t *testing.T) {
				got := task.WithPhase(p, at)

				// An explicit status clears the note and the recorded phase; completing keeps the
				// note and records the phase it leaves (a done task keeps the recorded one).
				want := task
				want.Phase = p
				want.UpdatedAt = at
				want.CompletedWithParent = false
				want.CompletedAt = time.Time{}
				want.StatusNote = ""
				want.ReopenPhase = PhaseTodo
				if p == PhaseDone {
					want.CompletedAt = at
					want.StatusNote = task.StatusNote
					want.ReopenPhase = task.Phase
					if task.Done() {
						want.ReopenPhase = task.ReopenPhase
					}
				}
				if got != want {
					t.Errorf("got  %+v\nwant %+v", got, want)
				}
			})
		}
	}
}

func TestMoveTo(t *testing.T) {
	created := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	at := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	today := DayOf(at)
	tests := []struct {
		name string
		task Task
	}{
		{"open task", Task{ID: "t1", Day: DayOf(created), Rank: "V", Title: "x", CreatedAt: created, UpdatedAt: created}},
		{"in progress", Task{ID: "t1", Day: DayOf(created), Rank: "V", Phase: PhaseDoing, CreatedAt: created}},
		{"done", Task{ID: "t1", Day: DayOf(created), Rank: "V", CreatedAt: created}.Complete(at.Add(-time.Hour))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Only the day, rank and update time change: the history (creation, completion,
			// phase) is kept, so a carried-over task adopted today is still the same task.
			want := tt.task
			want.Day, want.Rank, want.UpdatedAt = today, "l", at
			if got := tt.task.MoveTo(today, "l", at); got != want {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestNestUnder(t *testing.T) {
	created := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	at := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	parent := Task{ID: "p", Day: DayOf(created), Rank: "V", CreatedAt: created}
	flagged := Task{ID: "t1", Day: DayOf(at), Rank: "l", CreatedAt: created}.Complete(at.Add(-time.Hour))
	flagged.CompletedWithParent = true
	tests := []struct {
		name string
		task Task
	}{
		{"open task", Task{ID: "t1", Day: DayOf(at), Rank: "l", Title: "x", CreatedAt: created, UpdatedAt: created}},
		{"in progress", Task{ID: "t1", Day: DayOf(at), Rank: "l", Phase: PhaseDoing, CreatedAt: created}},
		{"done, flag cleared", flagged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// It takes the parent and its day; the phase and history are kept.
			want := tt.task
			want.ParentID, want.Day, want.Rank, want.UpdatedAt = parent.ID, parent.Day, "x", at
			want.CompletedWithParent = false
			if got := tt.task.NestUnder(parent, "x", at); got != want {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestUnnest(t *testing.T) {
	created := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	at := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	flagged := Task{ID: "t1", ParentID: "p", Day: DayOf(created), Rank: "l", CreatedAt: created}.Complete(at.Add(-time.Hour))
	flagged.CompletedWithParent = true
	tests := []struct {
		name string
		task Task
	}{
		{"open subtask", Task{ID: "t1", ParentID: "p", Day: DayOf(created), Rank: "l", Title: "x", CreatedAt: created}},
		{"done subtask, flag cleared", flagged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// It keeps its day (a carried-over parent's day), phase and history.
			want := tt.task
			want.ParentID, want.Rank, want.UpdatedAt = "", "x", at
			want.CompletedWithParent = false
			if got := tt.task.Unnest("x", at); got != want {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestOccurrence(t *testing.T) {
	created := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	done := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	template := Task{
		ID: "t1", ParentID: "p0", Day: DayOf(created), Rank: "l", Title: "standup notes",
		Notes: "- agenda", Priority: PriorityHigh, PostponeCount: 3, CreatedAt: created,
		Collapsed: true, SeriesID: "s1", Phase: PhaseBlocked, StatusNote: "legal sign-off",
	}.Complete(done)
	template.CompletedWithParent = true
	next := NewDay(2026, 12, 2)
	tests := []struct {
		name   string
		task   Task
		parent ID
	}{
		{"done top-level occurrence", template, ""},
		{"open template", template.Reopen(done), ""},
		{"subtask copy", Task{ID: "c1", ParentID: "t1", Rank: "V", Title: "sub", Phase: PhaseDoing, CreatedAt: created}, "t2"},
		// A former member nested while its series was stopped keeps its series id; its copies don't.
		{"subtask copy of a former member", Task{ID: "c2", ParentID: "t1", Rank: "W", Title: "old", SeriesID: "s0", CreatedAt: created}, "t2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// New identity, place and history; title, notes and priority copied, and the series on
			// a top-level occurrence only. The status note and the reopen phase are not copied.
			want := Task{
				ID: "new", ParentID: tt.parent, Day: next, Rank: "x", Title: tt.task.Title,
				Notes: tt.task.Notes, Priority: tt.task.Priority, CreatedAt: now, UpdatedAt: now,
			}
			if tt.parent == "" {
				want.SeriesID = tt.task.SeriesID
			}
			if got := tt.task.Occurrence("new", tt.parent, next, "x", now); got != want {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}
