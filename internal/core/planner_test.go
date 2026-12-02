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
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// memStore is an in-memory Store for tests.
type memStore struct {
	tasks map[domain.ID]domain.Task
	err   error
}

func newMemStore(ts ...domain.Task) *memStore {
	m := &memStore{tasks: map[domain.ID]domain.Task{}}
	for _, t := range ts {
		m.tasks[t.ID] = t
	}
	return m
}

func (m *memStore) Load(context.Context) ([]domain.Task, error) {
	out := make([]domain.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, t)
	}
	return out, nil
}

func (m *memStore) Apply(_ context.Context, mu Mutation) error {
	if m.err != nil {
		return m.err
	}
	for _, t := range mu.Insert {
		if _, ok := m.tasks[t.ID]; ok {
			return fmt.Errorf("%w: task %q", ErrConflict, t.ID)
		}
	}
	for _, t := range slices.Concat(mu.Insert, mu.Upsert) {
		m.tasks[t.ID] = t
	}
	for _, id := range mu.Remove {
		delete(m.tasks, id)
	}
	return nil
}

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

var (
	now   = time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	today = domain.DayOf(now)
)

func newService(t *testing.T, store *memStore) *Service {
	t.Helper()
	s, err := New(context.Background(), store, fixedClock(now))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	s.newID = func() domain.ID { n++; return domain.ID(fmt.Sprintf("t%03d", n)) }
	return s
}

func TestAddTask(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	s := newService(t, store)

	res, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "  write docs  "})
	if err != nil {
		t.Fatal(err)
	}
	first := res.Task
	if res.Revision != 1 {
		t.Errorf("revision = %d, want 1", res.Revision)
	}
	if first.Title != "write docs" || first.Day != today || first.Phase != domain.PhaseTodo || first.CreatedAt != now {
		t.Errorf("unexpected task %+v", first)
	}
	if _, ok := store.tasks[first.ID]; !ok {
		t.Error("task was not persisted")
	}
	res, err = s.AddTask(ctx, AddTask{Client: "c1", Title: "review"})
	if err != nil {
		t.Fatal(err)
	}
	second := res.Task
	if second.Rank <= first.Rank {
		t.Errorf("new task rank %q is not after %q", second.Rank, first.Rank)
	}
	res, err = s.AddTask(ctx, AddTask{Client: "c1", Title: "later", Day: today.AddDays(3)})
	if err != nil {
		t.Fatal(err)
	}
	other := res.Task
	if other.Day != today.AddDays(3) {
		t.Errorf("day = %s, want %s", other.Day, today.AddDays(3))
	}
}

func TestAddTaskInvalid(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore())
	for _, title := range []string{"", "   ", strings.Repeat("x", domain.MaxTitleLen+1), strings.Repeat("日", domain.MaxTitleLen+1)} {
		if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: title}); !errors.Is(err, ErrInvalid) {
			t.Errorf("AddTask(%.10q) err = %v, want ErrInvalid", title, err)
		}
	}
	for _, client := range []ClientID{"", ClientID(strings.Repeat("c", maxClientLen+1)), ClientID(strings.Repeat("ç", maxClientLen+1))} {
		if _, err := s.AddTask(ctx, AddTask{Client: client, Title: "x"}); !errors.Is(err, ErrInvalid) {
			t.Errorf("AddTask(client %.10q) err = %v, want ErrInvalid", client, err)
		}
	}
	// Client-chosen IDs are stored and encoded in page tokens, so they must be UUIDs.
	for _, id := range []domain.ID{"chosen", "a|b", domain.ID(strings.Repeat("x", 1000))} {
		if _, err := s.AddTask(ctx, AddTask{Client: "c1", ID: id, Title: "x"}); !errors.Is(err, ErrInvalid) {
			t.Errorf("AddTask(id %.10q) err = %v, want ErrInvalid", id, err)
		}
	}
	assertUnchanged(t, s, 0)
}

func TestAddTaskCountsCharacters(t *testing.T) {
	// Limits count characters (code points), like the API and the UI, not UTF-8 bytes.
	ctx := context.Background()
	s := newService(t, newMemStore())
	title := strings.Repeat("日", domain.MaxTitleLen)
	res, err := s.AddTask(ctx, AddTask{Client: ClientID(strings.Repeat("ç", maxClientLen)), Title: title})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.Title != title {
		t.Errorf("title has %d bytes, want the %d-byte input", len(res.Task.Title), len(title))
	}
}

func TestAddTaskStoreFailureLeavesStateUnchanged(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	s := newService(t, store)
	store.err = errors.New("disk full")
	if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "x"}); err == nil {
		t.Fatal("expected error")
	}
	snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Tasks) != 0 || snap.Revision != 0 {
		t.Errorf("state changed after failed command: %+v", snap)
	}
}

func TestAddTaskWithID(t *testing.T) {
	ctx := context.Background()
	const (
		live   domain.ID = "0193a5b0-0000-7000-8000-000000000001"
		chosen domain.ID = "0193a5b0-0000-7000-8000-000000000002"
	)
	store := newMemStore(domain.Task{ID: live, Day: today, Rank: "V"})
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.AddTask(ctx, AddTask{Client: "c1", ID: chosen, Title: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.ID != chosen || res.Revision != 1 {
		t.Errorf("result = %+v, want task chosen at revision 1", res)
	}
	if store.tasks[chosen] != res.Task {
		t.Errorf("stored = %+v, want %+v", store.tasks[chosen], res.Task)
	}
	if ev := <-events; ev.Revision != 1 || len(ev.Upserted) != 1 || ev.Upserted[0] != res.Task {
		t.Errorf("event = %+v, want the added task at revision 1", ev)
	}

	// A live duplicate is a conflict, caught before the store, and changes nothing.
	store.err = errors.New("store must not be called")
	for _, id := range []domain.ID{live, chosen} {
		if _, err := s.AddTask(ctx, AddTask{Client: "c1", ID: id, Title: "dup"}); !errors.Is(err, ErrConflict) {
			t.Errorf("AddTask(%s) err = %v, want ErrConflict", id, err)
		}
	}
	assertNoEvent(t, events)
	if s.revision != 1 || len(s.tasks) != 2 {
		t.Errorf("state changed after conflicts: revision %d, %d tasks", s.revision, len(s.tasks))
	}
}

func TestAddTaskStoreConflict(t *testing.T) {
	// The store is the authority for IDs only it knows (soft-deleted tasks).
	ctx := context.Background()
	store := newMemStore()
	s := newService(t, store)
	const deleted domain.ID = "0193a5b0-0000-7000-8000-000000000003"
	store.tasks[deleted] = domain.Task{ID: deleted}
	if _, err := s.AddTask(ctx, AddTask{Client: "c1", ID: deleted, Title: "x"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	assertUnchanged(t, s, 0)
}

func TestAddTaskAfter(t *testing.T) {
	ctx := context.Background()
	seed := []domain.Task{
		{ID: "a", Day: today, Rank: "V"},
		{ID: "b", Day: today, Rank: "l"},
		{ID: "c", Day: today, Rank: "s"},
		{ID: "carried", Day: today.AddDays(-2), Rank: "x"},
		{ID: "future", Day: today.AddDays(3), Rank: "1"},
		{ID: "sub", Day: today, Rank: "W", ParentID: "a"},
	}
	tests := []struct {
		name  string
		after domain.ID
		want  []domain.ID // today's top-level order after the add ("t001" is the new task)
	}{
		{"none appends", "", []domain.ID{"a", "b", "c", "t001"}},
		{"middle", "a", []domain.ID{"a", "t001", "b", "c"}},
		{"end", "c", []domain.ID{"a", "b", "c", "t001"}},
		{"carried over goes first", "carried", []domain.ID{"t001", "a", "b", "c"}},
		{"later day goes last", "future", []domain.ID{"a", "b", "c", "t001"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService(t, newMemStore(seed...))
			if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "new", After: tt.after}); err != nil {
				t.Fatal(err)
			}
			if got := topLevelOrder(s, today); !slices.Equal(got, tt.want) {
				t.Errorf("order = %v, want %v", got, tt.want)
			}

			// Undo and redo put it back in the same place: the step holds the whole task.
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			if got := topLevelOrder(s, today); !slices.Equal(got, tt.want) {
				t.Errorf("order after undo and redo = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAddTaskAfterFails(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		after    domain.ID
		storeErr error
		want     error
	}{
		{"unknown task", "missing", nil, ErrNotFound},
		{"store failure", "a", errors.New("disk full"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(domain.Task{ID: "a", Day: today, Rank: "V"})
			s := newService(t, store)
			events := s.Subscribe(ctx)
			<-events // baseline
			store.err = tt.storeErr

			_, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "new", After: tt.after})
			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Fatalf("err = %v, want %v", err, cmp.Or(tt.want, tt.storeErr))
			}
			assertNoEvent(t, events)
			assertUnchanged(t, s, 1)
			if h := s.history.get("c1"); h != nil && len(h.undo) != 0 {
				t.Errorf("recorded %d undo steps after a failed add", len(h.undo))
			}
		})
	}
}

// topLevelOrder returns the IDs of day's own top-level tasks, in order.
func topLevelOrder(s *Service, day domain.Day) []domain.ID {
	var ts []domain.Task
	for _, t := range s.tasks {
		if t.Day == day && t.ParentID == "" {
			ts = append(ts, t)
		}
	}
	sortTasks(ts)
	ids := make([]domain.ID, len(ts))
	for i, t := range ts {
		ids[i] = t.ID
	}
	return ids
}

func TestUpdateTask(t *testing.T) {
	ctx := context.Background()
	str := func(s string) *string { return &s }
	created := now.Add(-time.Hour)
	orig := domain.Task{ID: "t1", Day: today, Rank: "V", Title: "buy milk", Notes: "2 litres", CreatedAt: created, UpdatedAt: created}
	tests := []struct {
		name         string
		title, notes *string
		want         domain.Task
	}{
		{"title only", str("  buy oat milk "), nil, domain.Task{Title: "buy oat milk", Notes: "2 litres"}},
		{"notes only", nil, str("1 litre\nsemi-skimmed"), domain.Task{Title: "buy milk", Notes: "1 litre\nsemi-skimmed"}},
		{"both", str("milk"), str(""), domain.Task{Title: "milk", Notes: ""}},
		{"notes at the limit", nil, str(strings.Repeat("n", domain.MaxNotesLen)), domain.Task{Title: "buy milk", Notes: strings.Repeat("n", domain.MaxNotesLen)}},
		{"multibyte title at the limit", str(strings.Repeat("日", domain.MaxTitleLen)), nil, domain.Task{Title: strings.Repeat("日", domain.MaxTitleLen), Notes: "2 litres"}},
		{"multibyte notes at the limit", nil, str(strings.Repeat("日", domain.MaxNotesLen)), domain.Task{Title: "buy milk", Notes: strings.Repeat("日", domain.MaxNotesLen)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(orig)
			s := newService(t, store)
			events := s.Subscribe(ctx)
			<-events // baseline

			res, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: "t1", Title: tt.title, Notes: tt.notes})
			if err != nil {
				t.Fatal(err)
			}
			want := orig
			want.Title, want.Notes, want.UpdatedAt = tt.want.Title, tt.want.Notes, now
			if res.Task != want || res.Revision != 1 {
				t.Errorf("result = %+v, want %+v at revision 1", res, want)
			}
			if store.tasks["t1"] != want {
				t.Errorf("stored = %+v, want %+v", store.tasks["t1"], want)
			}
			if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want {
				t.Errorf("event = %+v, want the updated task at revision 1", ev)
			}
		})
	}
}

func TestUpdateTaskInvalid(t *testing.T) {
	ctx := context.Background()
	str := func(s string) *string { return &s }
	tests := []struct {
		name string
		cmd  UpdateTask
		want error
	}{
		{"blank title", UpdateTask{Client: "c1", ID: "open", Title: str("   ")}, ErrInvalid},
		{"over-long title", UpdateTask{Client: "c1", ID: "open", Title: str(strings.Repeat("x", domain.MaxTitleLen+1))}, ErrInvalid},
		{"multibyte title over the limit", UpdateTask{Client: "c1", ID: "open", Title: str(strings.Repeat("日", domain.MaxTitleLen+1))}, ErrInvalid},
		{"notes over the limit", UpdateTask{Client: "c1", ID: "open", Notes: str(strings.Repeat("n", domain.MaxNotesLen+1))}, ErrInvalid},
		{"multibyte notes over the limit", UpdateTask{Client: "c1", ID: "open", Notes: str(strings.Repeat("日", domain.MaxNotesLen+1))}, ErrInvalid},
		{"over-long session", UpdateTask{Client: "c1", ID: "open", Notes: str("x"), Session: strings.Repeat("s", maxSessionLen+1)}, ErrInvalid},
		{"nothing to update", UpdateTask{Client: "c1", ID: "open"}, ErrInvalid},
		{"without client", UpdateTask{ID: "open", Title: str("x")}, ErrInvalid},
		{"over-long client", UpdateTask{Client: ClientID(strings.Repeat("c", maxClientLen+1)), ID: "open", Title: str("x")}, ErrInvalid},
		{"not found", UpdateTask{Client: "c1", ID: "nope", Title: str("x")}, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			open := domain.Task{ID: "open", Day: today, Rank: "l", Title: "open"}
			s := newService(t, newMemStore(open))
			if _, err := s.UpdateTask(ctx, tt.cmd); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			assertUnchanged(t, s, 1)
			if s.tasks["open"] != open {
				t.Errorf("in-memory task changed: %+v", s.tasks["open"])
			}
		})
	}
}

func TestCompleteTask(t *testing.T) {
	ctx := context.Background()
	created := now.AddDate(0, 0, -2)
	open := domain.Task{ID: "old", Day: today.AddDays(-2), Rank: "V", Title: "file taxes", CreatedAt: created, UpdatedAt: created}
	store := newMemStore(open)
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "old"})
	if err != nil {
		t.Fatal(err)
	}
	want := open.Complete(now)
	if res.Task != want || res.Revision != 1 {
		t.Errorf("result = %+v, want %+v at revision 1", res, want)
	}
	if store.tasks["old"] != want {
		t.Errorf("stored = %+v, want %+v", store.tasks["old"], want)
	}
	if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want {
		t.Errorf("event = %+v, want the completed task at revision 1", ev)
	}
	snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Tasks) != 1 || snap.Tasks[0] != want {
		t.Errorf("today's snapshot = %+v, want the task completed today", snap.Tasks)
	}

	// Completing a done task is a no-op: same task, same revision, nothing published.
	res, err = s.CompleteTask(ctx, CompleteTask{Client: "c2", ID: "old"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task != want || res.Revision != 1 {
		t.Errorf("second complete = %+v, want unchanged task at revision 1", res)
	}
	assertNoEvent(t, events)
}

func TestUncompleteTask(t *testing.T) {
	ctx := context.Background()
	created := now.Add(-time.Hour)
	done := domain.Task{ID: "t1", Day: today, Rank: "V", Title: "x", CreatedAt: created}.Complete(created)
	store := newMemStore(done)
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	want := done.Reopen(now)
	if res.Task != want || res.Revision != 1 || want.Done() || !want.CompletedAt.IsZero() {
		t.Errorf("result = %+v, want %+v at revision 1", res, want)
	}
	if store.tasks["t1"] != want {
		t.Errorf("stored = %+v, want %+v", store.tasks["t1"], want)
	}
	if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want {
		t.Errorf("event = %+v, want the reopened task at revision 1", ev)
	}

	// Uncompleting a task that isn't done is a no-op.
	res, err = s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task != want || res.Revision != 1 {
		t.Errorf("second uncomplete = %+v, want unchanged task at revision 1", res)
	}
	assertNoEvent(t, events)
}

func TestSetPriority(t *testing.T) {
	ctx := context.Background()
	created := now.Add(-time.Hour)
	orig := domain.Task{ID: "t1", Day: today, Rank: "V", Title: "buy milk", Notes: "2 litres", CreatedAt: created, UpdatedAt: created}
	store := newMemStore(orig)
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "t1", Priority: domain.PriorityHigh})
	if err != nil {
		t.Fatal(err)
	}
	want := orig
	want.Priority, want.UpdatedAt = domain.PriorityHigh, now
	if res.Task != want || res.Revision != 1 {
		t.Errorf("result = %+v, want %+v at revision 1", res, want)
	}
	if store.tasks["t1"] != want {
		t.Errorf("stored = %+v, want %+v", store.tasks["t1"], want)
	}
	if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want {
		t.Errorf("event = %+v, want the task with high priority at revision 1", ev)
	}

	// Setting the priority the task already has is a no-op: same task, same revision, nothing published.
	res, err = s.SetPriority(ctx, SetPriority{Client: "c2", ID: "t1", Priority: domain.PriorityHigh})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task != want || res.Revision != 1 {
		t.Errorf("same priority = %+v, want unchanged task at revision 1", res)
	}
	assertNoEvent(t, events)

	// The no-op records no step: undo reverts the first change.
	if _, err := s.Undo(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	assertNoEvent(t, events)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != orig {
		t.Errorf("after undo = %+v, want %+v", store.tasks["t1"], orig)
	}

	// Clearing it back to none is a change too.
	if _, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "t1", Priority: domain.PriorityLow}); err != nil {
		t.Fatal(err)
	}
	res, err = s.SetPriority(ctx, SetPriority{Client: "c1", ID: "t1", Priority: domain.PriorityNone})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.Priority != domain.PriorityNone || res.Revision != 4 {
		t.Errorf("clear = %+v, want no priority at revision 4", res)
	}
}

func TestSetPriorityDeletedTask(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: "t1", Day: today, Rank: "V"}))
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "t1"}); err != nil {
		t.Fatal(err)
	}
	events := s.Subscribe(ctx)
	<-events // baseline
	if _, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "t1", Priority: domain.PriorityLow}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want %v", err, ErrNotFound)
	}
	assertNoEvent(t, events)
	if snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today}); err != nil || len(snap.Tasks) != 0 || snap.Revision != 1 {
		t.Errorf("snapshot = %+v, %v, want no tasks at revision 1", snap, err)
	}
}

func TestDeleteTask(t *testing.T) {
	ctx := context.Background()
	keep := domain.Task{ID: "keep", Day: today, Rank: "V"}
	gone := domain.Task{ID: "gone", Day: today, Rank: "l"}
	store := newMemStore(keep, gone)
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	ev, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "gone"})
	if err != nil {
		t.Fatal(err)
	}
	if ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 0 || len(ev.Removed) != 1 || ev.Removed[0] != "gone" {
		t.Errorf("returned event = %+v, want gone removed at revision 1", ev)
	}
	if got := <-events; got.Revision != 1 || len(got.Removed) != 1 || got.Removed[0] != "gone" {
		t.Errorf("published event = %+v, want gone removed at revision 1", got)
	}
	if _, ok := store.tasks["gone"]; ok {
		t.Error("task was not removed from the store")
	}
	snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Tasks) != 1 || snap.Tasks[0] != keep {
		t.Errorf("snapshot = %+v, want only keep", snap.Tasks)
	}
}

func TestTaskCommandsInvalid(t *testing.T) {
	ctx := context.Background()
	done := domain.Task{ID: "done", Day: today, Rank: "V"}.Complete(now)
	tooLong := ClientID(strings.Repeat("c", maxClientLen+1))
	tests := []struct {
		name string
		call func(s *Service) error
		want error
	}{
		{"complete unknown", func(s *Service) error {
			_, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "nope"})
			return err
		}, ErrNotFound},
		{"uncomplete unknown", func(s *Service) error {
			_, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: "nope"})
			return err
		}, ErrNotFound},
		{"delete unknown", func(s *Service) error {
			_, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "nope"})
			return err
		}, ErrNotFound},
		{"complete without client", func(s *Service) error {
			_, err := s.CompleteTask(ctx, CompleteTask{ID: "open"})
			return err
		}, ErrInvalid},
		{"uncomplete with over-long client", func(s *Service) error {
			_, err := s.UncompleteTask(ctx, UncompleteTask{Client: tooLong, ID: "done"})
			return err
		}, ErrInvalid},
		{"delete without client", func(s *Service) error {
			_, err := s.DeleteTask(ctx, DeleteTask{ID: "open"})
			return err
		}, ErrInvalid},
		{"set priority unknown", func(s *Service) error {
			_, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "nope", Priority: domain.PriorityLow})
			return err
		}, ErrNotFound},
		{"set priority without client", func(s *Service) error {
			_, err := s.SetPriority(ctx, SetPriority{ID: "open", Priority: domain.PriorityLow})
			return err
		}, ErrInvalid},
		{"set priority with over-long client", func(s *Service) error {
			_, err := s.SetPriority(ctx, SetPriority{Client: tooLong, ID: "open", Priority: domain.PriorityLow})
			return err
		}, ErrInvalid},
		{"set unknown priority", func(s *Service) error {
			_, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "open", Priority: 7})
			return err
		}, ErrInvalid},
		{"set negative priority", func(s *Service) error {
			_, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "open", Priority: -1})
			return err
		}, ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService(t, newMemStore(domain.Task{ID: "open", Day: today, Rank: "l"}, done))
			if err := tt.call(s); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			assertUnchanged(t, s, 2)
		})
	}
}

func TestTaskCommandsStoreFailureLeavesStateUnchanged(t *testing.T) {
	ctx := context.Background()
	done := domain.Task{ID: "done", Day: today, Rank: "V"}.Complete(now)
	tests := []struct {
		name string
		call func(s *Service) error
	}{
		{"complete", func(s *Service) error {
			_, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "open"})
			return err
		}},
		{"uncomplete", func(s *Service) error {
			_, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: "done"})
			return err
		}},
		{"delete", func(s *Service) error {
			_, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "open"})
			return err
		}},
		{"update", func(s *Service) error {
			title := "renamed"
			_, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: "open", Title: &title})
			return err
		}},
		{"priority", func(s *Service) error {
			_, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "open", Priority: domain.PriorityMedium})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			open := domain.Task{ID: "open", Day: today, Rank: "l"}
			store := newMemStore(open, done)
			s := newService(t, store)
			events := s.Subscribe(ctx)
			<-events // baseline
			store.err = errors.New("disk full")
			if err := tt.call(s); err == nil {
				t.Fatal("expected error")
			}
			assertUnchanged(t, s, 2)
			if s.tasks["open"] != open || s.tasks["done"] != done {
				t.Errorf("in-memory tasks changed: %+v", s.tasks)
			}
			assertNoEvent(t, events)
		})
	}
}

func TestUndoRedoEachIntent(t *testing.T) {
	ctx := context.Background()
	str := func(v string) *string { return &v }
	tests := []struct {
		name string
		do   func(s *Service) error
	}{
		{"add", func(s *Service) error {
			_, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "new"})
			return err
		}},
		{"title update", func(s *Service) error {
			_, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: "open", Title: str("renamed")})
			return err
		}},
		{"notes update", func(s *Service) error {
			_, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: "open", Notes: str("new notes")})
			return err
		}},
		{"complete", func(s *Service) error {
			_, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "open"})
			return err
		}},
		{"uncomplete", func(s *Service) error {
			_, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: "done"})
			return err
		}},
		{"delete", func(s *Service) error {
			_, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "open"})
			return err
		}},
		{"priority", func(s *Service) error {
			_, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "open", Priority: domain.PriorityHigh})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created := now.AddDate(0, 0, -1)
			open := domain.Task{ID: "open", Day: today, Rank: "V", Title: "open", Notes: "old notes", CreatedAt: created, UpdatedAt: created}
			done := domain.Task{ID: "done", Day: today, Rank: "l", Title: "done", CreatedAt: created}.Complete(created)
			store := newMemStore(open, done)
			s := newService(t, store)
			before := maps.Clone(store.tasks)
			if err := tt.do(s); err != nil {
				t.Fatal(err)
			}
			after := maps.Clone(store.tasks)
			events := s.Subscribe(ctx)
			<-events // baseline

			ev, err := s.Undo(ctx, "c1")
			if err != nil {
				t.Fatal(err)
			}
			if ev.Revision != 2 || ev.Origin != "c1" {
				t.Errorf("undo event = %+v, want origin c1 at revision 2", ev)
			}
			assertTasks(t, s, store, before)
			if got := <-events; got.Revision != 2 || len(got.Upserted)+len(got.Removed) != 1 {
				t.Errorf("published undo event = %+v, want one task at revision 2", got)
			}

			ev, err = s.Redo(ctx, "c1")
			if err != nil {
				t.Fatal(err)
			}
			if ev.Revision != 3 || ev.Origin != "c1" {
				t.Errorf("redo event = %+v, want origin c1 at revision 3", ev)
			}
			assertTasks(t, s, store, after)
			if got := <-events; got.Revision != 3 {
				t.Errorf("published redo event = %+v, want revision 3", got)
			}
		})
	}
}

func TestUndoNotesSessionIsOneStep(t *testing.T) {
	ctx := context.Background()
	open := domain.Task{ID: "open", Day: today, Rank: "V", Title: "open"}
	store := newMemStore(open)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	for _, notes := range []string{"a", "ab", "abc"} {
		if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: "open", Notes: &notes, Session: "s1"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
	if ev, err := s.Undo(ctx, "c1"); err != nil || len(ev.Upserted)+len(ev.Removed) != 0 {
		t.Errorf("second undo = %+v, %v, want nothing left to undo", ev, err)
	}
}

func TestUndoPriorityRunIsOneStep(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(domain.Task{ID: "open", Day: today, Rank: "V", Title: "open"})
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	for _, p := range []domain.Priority{domain.PriorityLow, domain.PriorityMedium, domain.PriorityHigh} {
		if _, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "open", Priority: p}); err != nil {
			t.Fatal(err)
		}
	}
	after := maps.Clone(store.tasks)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
	if ev, err := s.Undo(ctx, "c1"); err != nil || len(ev.Upserted)+len(ev.Removed) != 0 {
		t.Errorf("second undo = %+v, %v, want nothing left to undo", ev, err)
	}
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, after)
}

func TestUndoPriorityRunSplitByOtherTask(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(
		domain.Task{ID: "t1", Day: today, Rank: "V", Title: "one"},
		domain.Task{ID: "t2", Day: today, Rank: "W", Title: "two"},
	)
	s := newService(t, store)
	set := func(id domain.ID, p domain.Priority) {
		t.Helper()
		if _, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: id, Priority: p}); err != nil {
			t.Fatal(err)
		}
	}
	set("t1", domain.PriorityLow)
	set("t2", domain.PriorityHigh)
	afterT2 := maps.Clone(store.tasks)
	set("t1", domain.PriorityMedium)

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, afterT2)
}

func TestRedoSealsRun(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(domain.Task{ID: "open", Day: today, Rank: "V", Title: "open"})
	s := newService(t, store)
	set := func(p domain.Priority) {
		t.Helper()
		if _, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: "open", Priority: p}); err != nil {
			t.Fatal(err)
		}
	}
	set(domain.PriorityLow)
	low := maps.Clone(store.tasks)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	set(domain.PriorityMedium)

	// The change after the redo is its own step: undo goes back to low, then to none.
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, low)
	if h := s.history.get("c1"); len(h.undo) != 1 {
		t.Errorf("undo has %d steps left, want 1", len(h.undo))
	}
}

func TestNotesSessionSealedAfterRedo(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(domain.Task{ID: "open", Day: today, Rank: "V", Title: "open"})
	s := newService(t, store)
	edit := func(notes string) {
		t.Helper()
		if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: "open", Notes: &notes, Session: "s1"}); err != nil {
			t.Fatal(err)
		}
	}
	edit("a")
	edit("ab")
	redone := maps.Clone(store.tasks)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	edit("abc") // same session, but the redo sealed the history

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, redone)
}

func TestUndoRedoEmptyHistory(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: "open", Day: today, Rank: "V"}))
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "other", ID: "open"}); err != nil {
		t.Fatal(err)
	}
	events := s.Subscribe(ctx)
	<-events // baseline
	for name, call := range map[string]func(context.Context, ClientID) (ChangeEvent, error){"undo": s.Undo, "redo": s.Redo} {
		ev, err := call(ctx, "c1")
		if err != nil {
			t.Fatal(err)
		}
		if ev.Revision != 1 || len(ev.Upserted) != 0 || len(ev.Removed) != 0 {
			t.Errorf("%s = %+v, want nothing at revision 1", name, ev)
		}
		if _, err := call(ctx, ""); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s without client err = %v, want ErrInvalid", name, err)
		}
	}
	assertNoEvent(t, events)
	if len(s.history.byClient) != 1 {
		t.Errorf("undo/redo created histories: %v", s.history.byClient)
	}
}

func TestUndoIsPerClientAndOrdered(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	s := newService(t, store)
	add := func(client ClientID, title string) domain.Task {
		t.Helper()
		res, err := s.AddTask(ctx, AddTask{Client: client, Title: title})
		if err != nil {
			t.Fatal(err)
		}
		return res.Task
	}
	a1 := add("a", "a1")
	afterA1 := maps.Clone(store.tasks)
	add("a", "a2")
	b1 := add("b", "b1")

	ev, err := s.Undo(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ev.Removed, []domain.ID{"t002"}) {
		t.Errorf("a's first undo removed %v, want its newest add t002", ev.Removed)
	}
	if _, err := s.Undo(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.tasks[a1.ID]; ok || store.tasks[b1.ID] != b1 {
		t.Errorf("after a's undos the store = %v, want only b1", store.tasks)
	}
	if ev, _ := s.Undo(ctx, "a"); len(ev.Removed)+len(ev.Upserted) != 0 {
		t.Errorf("a's third undo = %+v, want nothing", ev)
	}
	if _, err := s.Redo(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	afterA1[b1.ID] = b1
	assertTasks(t, s, store, afterA1)
}

func TestUndoRedoStoreFailureKeepsStep(t *testing.T) {
	ctx := context.Background()
	open := domain.Task{ID: "open", Day: today, Rank: "V"}
	store := newMemStore(open)
	s := newService(t, store)
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "open"}); err != nil {
		t.Fatal(err)
	}
	completed := maps.Clone(store.tasks)
	events := s.Subscribe(ctx)
	<-events // baseline

	store.err = errors.New("disk full")
	if _, err := s.Undo(ctx, "c1"); err == nil {
		t.Fatal("undo: expected error")
	}
	assertTasks(t, s, store, completed)
	assertNoEvent(t, events)
	store.err = nil
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, map[domain.ID]domain.Task{"open": open})
	<-events

	store.err = errors.New("disk full")
	if _, err := s.Redo(ctx, "c1"); err == nil {
		t.Fatal("redo: expected error")
	}
	assertTasks(t, s, store, map[domain.ID]domain.Task{"open": open})
	assertNoEvent(t, events)
	store.err = nil
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, completed)
}

func TestFailedCommandRecordsNoStep(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(domain.Task{ID: "open", Day: today, Rank: "V"})
	s := newService(t, store)
	store.err = errors.New("disk full")
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "open"}); err == nil {
		t.Fatal("expected error")
	}
	if h := s.history.get("c1"); h != nil && len(h.undo) != 0 {
		t.Errorf("a failed command recorded %d steps", len(h.undo))
	}
}

// assertTasks checks both the in-memory graph of s and store hold exactly want.
func assertTasks(t *testing.T, s *Service, store *memStore, want map[domain.ID]domain.Task) {
	t.Helper()
	if !maps.Equal(s.tasks, want) {
		t.Errorf("in-memory tasks = %+v, want %+v", s.tasks, want)
	}
	if !maps.Equal(store.tasks, want) {
		t.Errorf("stored tasks = %+v, want %+v", store.tasks, want)
	}
}

// assertUnchanged checks s still holds n tasks for today at revision 0.
func assertUnchanged(t *testing.T, s *Service, n int) {
	t.Helper()
	snap, err := s.Snapshot(context.Background(), SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Tasks) != n || snap.Revision != 0 {
		t.Errorf("state changed after failed command: %+v", snap)
	}
}

// assertNoEvent checks nothing has been published on events.
func assertNoEvent(t *testing.T, events <-chan ChangeEvent) {
	t.Helper()
	select {
	case ev := <-events:
		t.Errorf("unexpected event %+v", ev)
	default:
	}
}

func TestSnapshot(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: "old-open", Day: today.AddDays(-5), Rank: "V"},
		domain.Task{ID: "old-done", Day: today.AddDays(-5), Rank: "V", Phase: domain.PhaseDone},
		domain.Task{ID: "today-b", Day: today, Rank: "l"},
		domain.Task{ID: "today-a", Day: today, Rank: "V"},
		domain.Task{ID: "next-week", Day: today.AddDays(7), Rank: "V"},
	))
	snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today.AddDays(1)})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, tk := range snap.Tasks {
		ids = append(ids, string(tk.ID))
	}
	if got, want := strings.Join(ids, ","), "old-open,today-a,today-b"; got != want {
		t.Errorf("snapshot = %s, want %s", got, want)
	}
	if _, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today.AddDays(-1)}); !errors.Is(err, ErrInvalid) {
		t.Errorf("inverted range err = %v, want ErrInvalid", err)
	}
}

func TestSubscribe(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	s := newService(t, newMemStore())
	events := s.Subscribe(ctx)
	if ev := <-events; ev.Revision != 0 || len(ev.Upserted) != 0 {
		t.Errorf("baseline event = %+v, want revision 0 and no changes", ev)
	}

	added, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "x"})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-events:
		if ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != added.Task {
			t.Errorf("unexpected event %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}

	cancel()
	select {
	case _, ok := <-events:
		if ok {
			t.Error("unexpected event after cancel")
		}
	case <-time.After(time.Second):
		t.Fatal("channel not closed after cancel")
	}
}

func TestSlowSubscriberIsDropped(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore())
	events := s.Subscribe(ctx)
	for i := range subscriberBuffer + 1 {
		if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: fmt.Sprint(i)}); err != nil {
			t.Fatal(err)
		}
	}
	n := 0 // the baseline event takes one slot of the buffer
	for range events {
		n++
	}
	if n != subscriberBuffer {
		t.Errorf("received %d events before close, want %d", n, subscriberBuffer)
	}
}

// BenchmarkSnapshot measures a month snapshot over a 10k-task graph (budget: well under 16ms).
func BenchmarkSnapshot(b *testing.B) {
	var ts []domain.Task
	for i := range 10_000 {
		ts = append(ts, domain.Task{
			ID:    domain.ID(fmt.Sprintf("t%05d", i)),
			Day:   today.AddDays(i%365 - 180),
			Rank:  fmt.Sprintf("V%04dV", i),
			Phase: domain.Phase(i % 3),
		})
	}
	s, err := New(context.Background(), newMemStore(ts...), fixedClock(now))
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := s.Snapshot(context.Background(), SnapshotQuery{From: today.AddDays(-42), To: today.AddDays(42)}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkPublishWithPendingWatcher measures a complete plus an uncomplete, each changing the
// pending count, over a 10k-task graph while the count is watched (budget: well under 16ms).
func BenchmarkPublishWithPendingWatcher(b *testing.B) {
	ctx := context.Background()
	ts := []domain.Task{{ID: "target", Day: today, Rank: "a"}}
	for i := range 10_000 {
		ts = append(ts, domain.Task{
			ID:    domain.ID(fmt.Sprintf("t%05d", i)),
			Day:   today.AddDays(i%365 - 180),
			Rank:  fmt.Sprintf("V%04dV", i),
			Phase: domain.Phase(i % 3),
		})
	}
	s, err := New(ctx, newMemStore(ts...), fixedClock(now))
	if err != nil {
		b.Fatal(err)
	}
	wctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.WatchPendingCount(wctx) // never read: latest-value sends must not block
	b.ResetTimer()
	for b.Loop() {
		if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "target"}); err != nil {
			b.Fatal(err)
		}
		if _, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: "target"}); err != nil {
			b.Fatal(err)
		}
	}
}
