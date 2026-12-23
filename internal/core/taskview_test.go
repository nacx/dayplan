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
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// watchTask opens a WatchTask stream for id, closed with the test.
func watchTask(t *testing.T, s *Service, id domain.ID) <-chan TaskView {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	views, err := s.WatchTask(ctx, string(id))
	if err != nil {
		t.Fatal(err)
	}
	return views
}

// The task view carries the task with its notes, its subtasks in order (completed ones
// included), the other end of each link with its relations, and the series of the task and of
// the related tasks, each once (ADR 0045).
func TestTaskViewContents(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "a", Notes: "# Plan"},                                             // the task
		domain.Task{ID: uid(2), Day: today, Rank: "b", ParentID: uid(1), Phase: domain.PhaseDone, CompletedAt: now}, // done subtask
		domain.Task{ID: uid(3), Day: today, Rank: "a", ParentID: uid(1), Notes: "sub notes"},                        // first subtask
		domain.Task{ID: uid(4), Day: today.AddDays(2), Rank: "a", Notes: "blocker notes"},                           // blocks 1, repeats
		domain.Task{ID: uid(5), Day: today, Rank: "c"},                                                              // blocked by 1
		domain.Task{ID: uid(6), Day: today.AddDays(-1), Rank: "a"},                                                  // 1 depends on it
		domain.Task{ID: uid(7), Day: today, Rank: "d"},                                                              // depends on 1
		domain.Task{ID: uid(8), Day: today, Rank: "e"},                                                              // unrelated, repeats
	))
	for _, l := range []LinkTasks{
		{Client: "c", Dependent: uid(1), Prereq: uid(4), Kind: domain.LinkBlocks},
		{Client: "c", Dependent: uid(5), Prereq: uid(1), Kind: domain.LinkBlocks},
		{Client: "c", Dependent: uid(1), Prereq: uid(6), Kind: domain.LinkDependsOn},
		{Client: "c", Dependent: uid(7), Prereq: uid(1), Kind: domain.LinkDependsOn},
	} {
		if _, err := s.LinkTasks(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	daily := domain.Rule{Cadence: domain.CadenceDaily}
	for _, id := range []domain.ID{uid(4), uid(8)} {
		if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c", ID: id, Rule: daily}); err != nil {
			t.Fatal(err)
		}
	}
	v := next(t, watchTask(t, s, uid(1)), "on watch")
	if v.Deleted || v.Task.ID != uid(1) || v.Task.Notes != "# Plan" {
		t.Fatalf("task = %+v (deleted %v), want task 1 with its notes", v.Task, v.Deleted)
	}
	if v.Revision != s.revision {
		t.Errorf("revision = %d, want %d", v.Revision, s.revision)
	}
	if !v.BlockedByPrerequisite || !v.Relations.Blocked {
		t.Errorf("blocked by prerequisite = %v, relations blocked = %v; want both (4 is open)", v.BlockedByPrerequisite, v.Relations.Blocked)
	}
	if got := dayIDs(v.Subtasks); !slices.Equal(got, []domain.ID{uid(3), uid(2)}) {
		t.Errorf("subtasks = %v, want 3, 2 (rank order, done included)", got)
	}
	if !v.Subtasks[0].HasNotes {
		t.Errorf("subtask 3 has notes = false, want true")
	}
	var related []domain.ID
	for _, r := range v.Related {
		related = append(related, r.ID)
	}
	// Links sort by role (blocked by, blocks, depends on, needed by), then by the other task.
	if want := []domain.ID{uid(4), uid(5), uid(6), uid(7)}; !slices.Equal(related, want) {
		t.Fatalf("related = %v, want %v", related, want)
	}
	if len(v.RelatedRelations) != len(v.Related) || len(v.RelatedRelations[0].Links) != 1 || v.RelatedRelations[0].Links[0].Other != uid(1) {
		t.Errorf("related relations = %+v, want task 4's link to 1 first", v.RelatedRelations)
	}
	if len(v.Series) != 1 || v.Series[0].ID != v.Related[0].SeriesID {
		t.Errorf("series = %+v, want only task 4's (the related task's) series", v.Series)
	}
}

// A subtask's view has no subtasks of its own.
func TestTaskViewOfASubtask(t *testing.T) {
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "a"},
		domain.Task{ID: uid(2), Day: today, Rank: "a", ParentID: uid(1)},
	))
	v := next(t, watchTask(t, s, uid(2)), "on watch")
	if v.Deleted || v.Task.ParentID != uid(1) || len(v.Subtasks) != 0 {
		t.Fatalf("subtask view = %+v, want subtask 2 of 1 with no subtasks", v)
	}
}

// The view follows changes to the task, its subtasks, its links and its reminder; a commit that
// doesn't change it sends nothing.
func TestWatchTaskFollowsChanges(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "a"},
		domain.Task{ID: uid(2), Day: today.AddDays(3), Rank: "a"},
		domain.Task{ID: uid(3), Day: today, Rank: "b"},
	))
	views := watchTask(t, s, uid(1))
	next(t, views, "on watch")
	title := "renamed"
	if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c", ID: uid(1), Title: &title}); err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "after a rename"); v.Task.Title != title {
		t.Fatalf("title = %q, want %q", v.Task.Title, title)
	}
	if _, err := s.AddTask(ctx, AddTask{Client: "c", ID: uid(9), Title: "sub", Parent: uid(1)}); err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "after a subtask"); len(v.Subtasks) != 1 || v.Subtasks[0].Task.ID != uid(9) {
		t.Fatalf("subtasks = %v, want 9", dayIDs(v.Subtasks))
	}
	if _, err := s.LinkTasks(ctx, LinkTasks{Client: "c", Dependent: uid(1), Prereq: uid(2), Kind: domain.LinkBlocks}); err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "after a link"); len(v.Related) != 1 || v.Related[0].ID != uid(2) {
		t.Fatalf("related = %+v, want 2", v.Related)
	}
	title2 := "the blocker"
	if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c", ID: uid(2), Title: &title2}); err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "after the related task's rename"); v.Related[0].Title != title2 {
		t.Fatalf("related title = %q, want %q", v.Related[0].Title, title2)
	}
	at := now.Add(2 * time.Hour)
	if _, err := s.SetReminder(ctx, SetReminder{Client: "c", ID: uid(1), At: at}); err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "after a reminder"); !v.Relations.Reminder.Equal(at.Truncate(time.Minute)) {
		t.Fatalf("reminder = %v, want %v", v.Relations.Reminder, at)
	}
	if _, err := s.AddTask(ctx, AddTask{Client: "c", Title: "unrelated"}); err != nil {
		t.Fatal(err)
	}
	none(t, views, "after an unrelated add")
}

// A deleted task is the Deleted view (at the delete's revision), and an undo sends it again; a
// task that never existed is Deleted from the first value.
func TestWatchTaskDeletedAndRevived(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "a", Notes: "kept"}))
	views := watchTask(t, s, uid(1))
	next(t, views, "on watch")
	ev, err := s.DeleteTask(ctx, DeleteTask{Client: "c", ID: uid(1)})
	if err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "after the delete"); !v.Deleted || v.Revision != ev.Revision || v.Task.ID != "" {
		t.Fatalf("after the delete: %+v, want deleted at %d with nothing else", v, ev.Revision)
	}
	if _, err := s.Undo(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "after the undo"); v.Deleted || v.Task.Notes != "kept" {
		t.Fatalf("after the undo: %+v, want the task back with its notes", v)
	}
	if v := next(t, watchTask(t, s, uid(99)), "a task that never existed"); !v.Deleted {
		t.Fatalf("never existed: %+v, want deleted", v)
	}
}

// A malformed ID is ErrInvalid before the stream starts.
func TestWatchTaskInvalidID(t *testing.T) {
	s := newService(t, newMemStore())
	for _, id := range []string{"", "task-1", "0193B0A6-5D3C-7A1E-9F00-00000000000A"} {
		if _, err := s.WatchTask(context.Background(), id); !errors.Is(err, ErrInvalid) {
			t.Errorf("WatchTask(%q) = %v, want ErrInvalid", id, err)
		}
	}
}

// BenchmarkTaskView builds the view of a task with 20 subtasks and 20 links among 10k tasks
// (AC-25: the detail's stream is rebuilt on every commit while it is open).
func BenchmarkTaskView(b *testing.B) {
	ts := make([]domain.Task, 0, 10_000)
	for i := range 10_000 {
		t := domain.Task{ID: benchID(i), Day: today.AddDays(i % 30), Rank: fmt.Sprintf("V%04dV", i)}
		if i >= 1 && i <= 20 {
			t.ParentID, t.Day = benchID(0), today
		}
		if i == 0 {
			t.Notes = strings.Repeat("n", 10_000)
		}
		ts = append(ts, t)
	}
	store := newMemStore(ts...)
	for i := 21; i <= 40; i++ {
		l := domain.Link{Dependent: benchID(0), Prereq: benchID(i), Kind: domain.LinkDependsOn}
		store.links[l.Pair()] = l
	}
	s, err := New(context.Background(), store, testutil.Fixed(now))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		s.mu.Lock()
		v := s.taskView(benchID(0))
		s.mu.Unlock()
		if len(v.Subtasks) != 20 || len(v.Related) != 20 {
			b.Fatalf("view: %d subtasks, %d related", len(v.Subtasks), len(v.Related))
		}
	}
}
