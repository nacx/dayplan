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

package core

import (
	"context"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

func TestPendingCount(t *testing.T) {
	ctx := context.Background()
	done := now.Add(-time.Hour)
	store := newMemStore(
		domain.Task{ID: "todo", Day: today, Rank: "a"},
		domain.Task{ID: "doing", Day: today, Rank: "b", Phase: domain.PhaseDoing},
		domain.Task{ID: "carried", Day: today.AddDays(-2), Rank: "a"},
		domain.Task{ID: "done", Day: today, Rank: "c", Phase: domain.PhaseDone, CompletedAt: done},
		domain.Task{ID: "done-carried", Day: today.AddDays(-1), Rank: "b", Phase: domain.PhaseDone, CompletedAt: done},
		domain.Task{ID: "future", Day: today.AddDays(1), Rank: "a"},
		domain.Task{ID: "snoozed", Day: today, Rank: "d", SnoozedUntil: today.AddDays(2)},
		domain.Task{ID: "sub-todo", ParentID: "todo", Day: today, Rank: "a"},
		domain.Task{ID: "sub-doing", ParentID: "carried", Day: today.AddDays(-2), Rank: "a", Phase: domain.PhaseDoing},
		domain.Task{ID: "sub-snoozed", ParentID: "snoozed", Day: today, Rank: "a", SnoozedUntil: today.AddDays(2)},
	)
	tests := []struct {
		name string
		at   time.Time
		want int
	}{
		// todo, doing, carried; snoozed, future, done and subtasks don't count.
		{"today", now, 3},
		// future is now carried over; snoozed is still hidden.
		{"next day", now.AddDate(0, 0, 1), 4},
		// snoozed comes back on its snooze day.
		{"snooze day", now.AddDate(0, 0, 2), 5},
		// Days before every task: nothing is planned yet.
		{"before everything", now.AddDate(0, 0, -3), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := New(ctx, store, fixedClock(tt.at))
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.PendingCount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("PendingCount = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPendingCountFollowsCommands(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore())
	count := func() int {
		t.Helper()
		n, err := s.PendingCount(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("empty planner: PendingCount = %d, want 0", n)
	}
	res, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "write report"})
	if err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Fatalf("after add: PendingCount = %d, want 1", n)
	}
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: res.Task.ID}); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 0 {
		t.Fatalf("after complete: PendingCount = %d, want 0", n)
	}
	if _, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: res.Task.ID}); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Fatalf("after uncomplete: PendingCount = %d, want 1", n)
	}
}
