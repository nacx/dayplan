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
	"github.com/nacx/dayplan/internal/testutil"
)

// memStore is an in-memory Store for tests.
type memStore struct {
	tasks     map[domain.ID]domain.Task
	deleted   map[domain.ID]domain.Task // soft-deleted tasks, like the real store's deleted rows
	links     map[domain.Pair]domain.Link
	reminders map[domain.ID]domain.Reminder // kept when a task is removed, like the real store
	series    map[domain.ID]domain.Series
	stamps    Stamps // what LoadStamps returns (tests of the effective state)
	err       error
}

func newMemStore(ts ...domain.Task) *memStore {
	m := &memStore{
		tasks: map[domain.ID]domain.Task{}, deleted: map[domain.ID]domain.Task{}, links: map[domain.Pair]domain.Link{},
		reminders: map[domain.ID]domain.Reminder{}, series: map[domain.ID]domain.Series{},
	}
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

func (m *memStore) LoadLinks(context.Context) ([]domain.Link, error) {
	return slices.Collect(maps.Values(m.links)), nil
}

func (m *memStore) LoadReminders(context.Context) ([]domain.Reminder, error) {
	return slices.Collect(maps.Values(m.reminders)), nil
}

func (m *memStore) LoadSeries(context.Context) ([]domain.Series, error) {
	return slices.Collect(maps.Values(m.series)), nil
}

func (m *memStore) Apply(_ context.Context, mu Mutation) (Stamps, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, t := range mu.Insert {
		_, live := m.tasks[t.ID]
		_, deleted := m.deleted[t.ID]
		if live || deleted {
			return nil, fmt.Errorf("%w: task %q", ErrConflict, t.ID)
		}
	}
	for _, t := range slices.Concat(mu.Insert, mu.Upsert) {
		if old, ok := m.deleted[t.ID]; ok {
			t.CreatedAt = old.CreatedAt // like the real store's upsert, which keeps created_at
		}
		delete(m.deleted, t.ID)
		m.tasks[t.ID] = t
	}
	for _, id := range mu.Remove {
		if t, ok := m.tasks[id]; ok {
			m.deleted[id] = t
		}
		delete(m.tasks, id)
	}
	for _, p := range mu.LinkRemove {
		delete(m.links, p)
	}
	for _, l := range mu.LinkUpsert {
		m.links[l.Pair()] = l
	}
	for _, id := range mu.ReminderRemove {
		delete(m.reminders, id)
	}
	for _, r := range mu.ReminderUpsert {
		m.reminders[r.Task] = r
	}
	for _, id := range mu.SeriesRemove {
		delete(m.series, id)
	}
	for _, s := range mu.SeriesUpsert {
		m.series[s.ID] = s
	}
	return nil, nil
}

func (m *memStore) Outbox(context.Context, int) ([]GroupWrite, error) { return nil, nil }

func (m *memStore) LoadDeleted(context.Context) (map[domain.ID]time.Time, error) {
	out := make(map[domain.ID]time.Time, len(m.deleted))
	for id, t := range m.deleted {
		out[id] = t.CreatedAt
	}
	return out, nil
}

func (m *memStore) AckOutbox(context.Context, uint64) error { return nil }

func (m *memStore) LoadStamps(_ context.Context, e domain.Entity, g domain.Group) (map[string]domain.Stamp, error) {
	out := map[string]domain.Stamp{}
	for k, st := range m.stamps {
		if k.Entity == e && k.Group == g {
			out[k.ID] = st
		}
	}
	return out, nil
}

// Merge isn't supported: remote merges are tested on the real store.
func (m *memStore) Merge(context.Context, []GroupWrite) (Merged, error) {
	return Merged{}, fmt.Errorf("memStore merge: %w", errors.ErrUnsupported)
}

var (
	now   = time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	today = domain.DayOf(now)
)

func newService(t *testing.T, store *memStore) *Service {
	t.Helper()
	s, err := New(context.Background(), store, testutil.Fixed(now))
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

func TestAddTaskWithPriority(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		cmd      AddTask
		priority domain.Priority
	}{
		{"none", AddTask{}, domain.PriorityNone},
		{"low", AddTask{Priority: domain.PriorityLow}, domain.PriorityLow},
		{"medium", AddTask{Priority: domain.PriorityMedium}, domain.PriorityMedium},
		{"high", AddTask{Priority: domain.PriorityHigh}, domain.PriorityHigh},
		{"subtask", AddTask{Parent: mvA, Priority: domain.PriorityHigh}, domain.PriorityHigh},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(nestSeed()...)
			s := newService(t, store)
			before := maps.Clone(store.tasks)
			events := s.Subscribe(ctx)
			<-events // baseline

			tt.cmd.Client, tt.cmd.Title = "c1", "new"
			res, err := s.AddTask(ctx, tt.cmd)
			if err != nil {
				t.Fatal(err)
			}
			if res.Task.Priority != tt.priority || res.Task.ParentID != tt.cmd.Parent {
				t.Errorf("task = %+v, want priority %d under %q", res.Task, tt.priority, tt.cmd.Parent)
			}
			if store.tasks[res.Task.ID] != res.Task {
				t.Errorf("stored = %+v, want %+v", store.tasks[res.Task.ID], res.Task)
			}
			if ev := <-events; len(ev.Upserted) != 1 || ev.Upserted[0] != res.Task {
				t.Errorf("event = %+v, want the added task", ev)
			}
			if tt.cmd.Parent != "" && store.tasks[tt.cmd.Parent] != before[tt.cmd.Parent] {
				t.Errorf("parent = %+v, want unchanged %+v", store.tasks[tt.cmd.Parent], before[tt.cmd.Parent])
			}

			// One undo removes it: the priority is part of the add, not a second step.
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(store.tasks, before) {
				t.Errorf("after undo tasks = %v, want %v", slices.Collect(maps.Keys(store.tasks)), slices.Collect(maps.Keys(before)))
			}
			if ev, err := s.Undo(ctx, "c1"); err != nil || len(ev.Upserted) != 0 || len(ev.Removed) != 0 {
				t.Errorf("second undo = %+v, %v, want nothing left to undo", ev, err)
			}
		})
	}
}

func TestAddTaskInvalidPriority(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore())
	for _, p := range []domain.Priority{domain.PriorityHigh + 1, -1} {
		if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "x", Priority: p}); !errors.Is(err, ErrInvalid) {
			t.Errorf("AddTask(priority %d) err = %v, want ErrInvalid", p, err)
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

func TestSetPhase(t *testing.T) {
	ctx := context.Background()
	created := now.Add(-time.Hour)
	orig := domain.Task{ID: "t1", Day: today, Rank: "V", Title: "review PR", CreatedAt: created, UpdatedAt: created}
	store := newMemStore(orig)
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseWaitingReview})
	if err != nil {
		t.Fatal(err)
	}
	want := orig
	want.Phase, want.UpdatedAt = domain.PhaseWaitingReview, now
	if res.Task != want || res.Revision != 1 {
		t.Errorf("result = %+v, want %+v at revision 1", res, want)
	}
	if store.tasks["t1"] != want {
		t.Errorf("stored = %+v, want %+v", store.tasks["t1"], want)
	}
	if len(res.Change.Upserted) != 1 || res.Change.Upserted[0] != want {
		t.Errorf("Change.Upserted = %+v, want the waiting task", res.Change.Upserted)
	}
	if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want {
		t.Errorf("event = %+v, want the waiting task at revision 1", ev)
	}

	// Setting the phase the task already has is a no-op: same task, same revision, nothing published.
	res, err = s.SetPhase(ctx, SetPhase{Client: "c2", ID: "t1", Phase: domain.PhaseWaitingReview})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task != want || res.Revision != 1 {
		t.Errorf("same phase = %+v, want unchanged task at revision 1", res)
	}
	assertNoEvent(t, events)

	// From waiting to another waiting phase, then undo restores the earlier waiting phase; the
	// no-op recorded no step for c2.
	if _, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseFollowUp}); err != nil {
		t.Fatal(err)
	}
	<-events
	if _, err := s.Undo(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	assertNoEvent(t, events)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if got := store.tasks["t1"]; got.Phase != domain.PhaseWaitingReview {
		t.Errorf("after undo = %+v, want waiting for review", got)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != orig {
		t.Errorf("after second undo = %+v, want %+v", store.tasks["t1"], orig)
	}
}

func TestSetPhaseFails(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: "t1", Day: today, Rank: "V"}))
	events := s.Subscribe(ctx)
	<-events // baseline
	tests := []struct {
		name string
		cmd  SetPhase
		want error
	}{
		{"below the range", SetPhase{Client: "c1", ID: "t1", Phase: -1}, ErrInvalid},
		{"above the range", SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseBlocked + 1}, ErrInvalid},
		{"no client", SetPhase{ID: "t1", Phase: domain.PhaseDoing}, ErrInvalid},
		{"unknown task", SetPhase{Client: "c1", ID: "nope", Phase: domain.PhaseDoing}, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.SetPhase(ctx, tt.cmd); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
	assertNoEvent(t, events)
	if got := s.tasks["t1"]; got.Phase != domain.PhaseTodo {
		t.Errorf("task = %+v, want it unchanged", got)
	}
}

// StopTask is an explicit status (to do): it clears the note instead of reopening, and it is a
// no-op on a task that isn't in progress, a done one included (so it never restores).
func TestStopTaskIsExplicit(t *testing.T) {
	ctx := context.Background()
	created := now.Add(-time.Hour)
	doing := domain.Task{ID: "t1", Day: today, Rank: "V", Phase: domain.PhaseDoing, StatusNote: "pairing", CreatedAt: created, UpdatedAt: created}
	done := domain.Task{ID: "t2", Day: today, Rank: "l", Phase: domain.PhaseDone, ReopenPhase: domain.PhaseDoing, StatusNote: "kept", CreatedAt: created, UpdatedAt: created, CompletedAt: created}
	s := newService(t, newMemStore(doing, done))

	res, err := s.StopTask(ctx, StopTask{Client: "c1", ID: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	want := doing
	want.Phase, want.StatusNote, want.UpdatedAt = domain.PhaseTodo, "", now
	if res.Task != want {
		t.Errorf("stopped = %+v, want %+v", res.Task, want)
	}
	if res, err := s.StopTask(ctx, StopTask{Client: "c1", ID: "t2"}); err != nil || res.Task != done {
		t.Errorf("stop a done task = %+v, %v; want it unchanged", res.Task, err)
	}
}

func TestValidStatusNote(t *testing.T) {
	const emoji = "\U0001F600" // one code point, four UTF-8 bytes
	tests := []struct {
		name, note, want string
		err              error
	}{
		{"empty clears", "", "", nil},
		{"whitespace only clears", " \t ", "", nil},
		{"trimmed", "  Legal sign-off\t", "Legal sign-off", nil},
		{"200 ASCII code points", strings.Repeat("a", 200), strings.Repeat("a", 200), nil},
		{"200 astral code points", strings.Repeat(emoji, 200), strings.Repeat(emoji, 200), nil},
		{"201 ASCII code points", strings.Repeat("a", 201), "", ErrInvalid},
		{"201 astral code points", strings.Repeat(emoji, 201), "", ErrInvalid},
		{"201 code points as sent, 200 once trimmed", strings.Repeat("a", 200) + " ", "", ErrInvalid},
		{"carriage return", "a\rb", "", ErrInvalid},
		{"line feed", "a\nb", "", ErrInvalid},
		{"trailing line feed", "ab\n", "", ErrInvalid},
		{"vertical tab", "a\vb", "", ErrInvalid},
		{"form feed", "a\fb", "", ErrInvalid},
		{"next line", "a\u0085b", "", ErrInvalid},
		{"line separator", "a\u2028b", "", ErrInvalid},
		{"paragraph separator", "a\u2029b", "", ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validStatusNote(tt.note)
			if !errors.Is(err, tt.err) || got != tt.want {
				t.Errorf("validStatusNote(%q) = %q, %v; want %q, %v", tt.note, got, err, tt.want, tt.err)
			}
		})
	}
}

// SetPhase with a note sets the phase and the note as one undo step; the note alone on the
// current phase is a change too, and the same phase and note is a no-op.
func TestSetPhaseWithNote(t *testing.T) {
	ctx := context.Background()
	created := now.Add(-time.Hour)
	orig := domain.Task{ID: "t1", Day: today, Rank: "V", Phase: domain.PhaseDoing, StatusNote: "pairing", CreatedAt: created, UpdatedAt: created}
	store := newMemStore(orig)
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline
	str := func(v string) *string { return &v }

	res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseBlocked, Note: str("  Legal sign-off ")})
	if err != nil {
		t.Fatal(err)
	}
	blocked := orig
	blocked.Phase, blocked.StatusNote, blocked.UpdatedAt = domain.PhaseBlocked, "Legal sign-off", now
	if res.Task != blocked || res.Revision != 1 || store.tasks["t1"] != blocked {
		t.Errorf("result = %+v (stored %+v), want %+v at revision 1", res, store.tasks["t1"], blocked)
	}
	<-events

	// The same phase and note (as trimmed) is a no-op.
	if res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseBlocked, Note: str("Legal sign-off ")}); err != nil || res.Task != blocked || res.Revision != 1 {
		t.Errorf("same phase and note = %+v, %v; want unchanged at revision 1", res, err)
	}
	// So is the same phase with no note: it keeps the note.
	if res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseBlocked}); err != nil || res.Task != blocked || res.Revision != 1 {
		t.Errorf("same phase, no note = %+v, %v; want unchanged at revision 1", res, err)
	}
	assertNoEvent(t, events)

	// The current phase with another note changes only the note; "" clears it.
	res, err = s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseBlocked, Note: str("")})
	if err != nil {
		t.Fatal(err)
	}
	cleared := blocked
	cleared.StatusNote = ""
	if res.Task != cleared || res.Revision != 2 {
		t.Errorf("clear on the same phase = %+v, want %+v at revision 2", res, cleared)
	}
	<-events

	// Each call is one undo step: back to Blocked with its note, then to In progress with its own.
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != blocked {
		t.Errorf("after undo = %+v, want %+v", store.tasks["t1"], blocked)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != orig {
		t.Errorf("after second undo = %+v, want %+v", store.tasks["t1"], orig)
	}
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != blocked {
		t.Errorf("after redo = %+v, want %+v", store.tasks["t1"], blocked)
	}
}

// SetPhase(Done) with a note completes and sets the note in one step; on a task that is already
// done a different note is one more step (the note only), and the same note is a no-op.
func TestSetPhaseDoneWithNote(t *testing.T) {
	ctx := context.Background()
	created := now.Add(-time.Hour)
	orig := domain.Task{ID: "t1", Day: today, Rank: "V", Phase: domain.PhaseBlocked, StatusNote: "legal", CreatedAt: created, UpdatedAt: created}
	store := newMemStore(orig)
	s := newService(t, store)
	str := func(v string) *string { return &v }

	res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseDone, Note: str("signed ")})
	if err != nil {
		t.Fatal(err)
	}
	done := orig
	done.Phase, done.ReopenPhase, done.StatusNote, done.CompletedAt, done.UpdatedAt = domain.PhaseDone, domain.PhaseBlocked, "signed", now, now
	if res.Task != done || res.Revision != 1 || store.tasks["t1"] != done {
		t.Errorf("complete with a note = %+v (stored %+v), want %+v at revision 1", res.Task, store.tasks["t1"], done)
	}

	if res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseDone, Note: str("signed")}); err != nil || res.Task != done || res.Revision != 1 {
		t.Errorf("done with the same note = %+v, %v; want unchanged at revision 1", res, err)
	}
	if res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseDone}); err != nil || res.Task != done || res.Revision != 1 {
		t.Errorf("done with no note = %+v, %v; want unchanged at revision 1", res, err)
	}

	res, err = s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: domain.PhaseDone, Note: str("countersigned")})
	if err != nil {
		t.Fatal(err)
	}
	renoted := done
	renoted.StatusNote = "countersigned"
	if res.Task != renoted || res.Revision != 2 {
		t.Errorf("done with another note = %+v, want %+v at revision 2", res, renoted)
	}

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != done {
		t.Errorf("after undo = %+v, want %+v", store.tasks["t1"], done)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != orig {
		t.Errorf("after second undo = %+v, want %+v", store.tasks["t1"], orig)
	}
}

func TestSetPhaseNoteFails(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: "t1", Day: today, Rank: "V", StatusNote: "kept"}))
	events := s.Subscribe(ctx)
	<-events // baseline
	for _, p := range []domain.Phase{domain.PhaseBlocked, domain.PhaseTodo, domain.PhaseDone} {
		for _, note := range []string{strings.Repeat("a", domain.MaxStatusNoteLen+1), "two\nlines"} {
			if _, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: "t1", Phase: p, Note: &note}); !errors.Is(err, ErrInvalid) {
				t.Errorf("phase %d, note %.12q: err = %v, want %v", p, note, err, ErrInvalid)
			}
		}
	}
	assertNoEvent(t, events)
	if got := s.tasks["t1"]; got.Phase != domain.PhaseTodo || got.StatusNote != "kept" {
		t.Errorf("task = %+v, want it unchanged", got)
	}
}

func TestSetStatusNote(t *testing.T) {
	ctx := context.Background()
	created := now.Add(-time.Hour)
	done := domain.Task{ID: "t1", Day: today, Rank: "V", Phase: domain.PhaseDone, ReopenPhase: domain.PhaseBlocked, CreatedAt: created, UpdatedAt: created, CompletedAt: created}
	store := newMemStore(done)
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.SetStatusNote(ctx, SetStatusNote{Client: "c1", ID: "t1", Note: " signed "})
	if err != nil {
		t.Fatal(err)
	}
	want := done
	want.StatusNote, want.UpdatedAt = "signed", now
	if res.Task != want || res.Revision != 1 || store.tasks["t1"] != want {
		t.Errorf("result = %+v (stored %+v), want %+v at revision 1 (status and completion unchanged)", res.Task, store.tasks["t1"], want)
	}
	if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want {
		t.Errorf("event = %+v, want the noted task at revision 1", ev)
	}

	// Setting the note it already has (as trimmed) is a no-op.
	if res, err := s.SetStatusNote(ctx, SetStatusNote{Client: "c2", ID: "t1", Note: "signed"}); err != nil || res.Task != want || res.Revision != 1 {
		t.Errorf("same note = %+v, %v; want unchanged at revision 1", res, err)
	}
	assertNoEvent(t, events)

	// Consecutive edits never coalesce: each is its own undo step.
	if _, err := s.SetStatusNote(ctx, SetStatusNote{Client: "c1", ID: "t1", Note: ""}); err != nil {
		t.Fatal(err)
	}
	<-events
	if got := store.tasks["t1"].StatusNote; got != "" {
		t.Errorf("cleared note = %q, want none", got)
	}
	if _, err := s.Undo(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	assertNoEvent(t, events)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != want {
		t.Errorf("after undo = %+v, want %+v", store.tasks["t1"], want)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if store.tasks["t1"] != done {
		t.Errorf("after second undo = %+v, want %+v", store.tasks["t1"], done)
	}
}

func TestSetStatusNoteFails(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: "t1", Day: today, Rank: "V"}, domain.Task{ID: "t2", Day: today, Rank: "l", StatusNote: "kept"}))
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "t1"}); err != nil {
		t.Fatal(err)
	}
	events := s.Subscribe(ctx)
	<-events // baseline
	tests := []struct {
		name string
		cmd  SetStatusNote
		want error
	}{
		{"no client", SetStatusNote{ID: "t2", Note: "x"}, ErrInvalid},
		{"over-long", SetStatusNote{Client: "c1", ID: "t2", Note: strings.Repeat("ś", domain.MaxStatusNoteLen+1)}, ErrInvalid},
		{"line break", SetStatusNote{Client: "c1", ID: "t2", Note: "a\u2028b"}, ErrInvalid},
		{"unknown task", SetStatusNote{Client: "c1", ID: "nope", Note: "x"}, ErrNotFound},
		{"deleted task", SetStatusNote{Client: "c1", ID: "t1", Note: "x"}, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.SetStatusNote(ctx, tt.cmd); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
	assertNoEvent(t, events)
	if got := s.tasks["t2"].StatusNote; got != "kept" {
		t.Errorf("note = %q, want it unchanged", got)
	}
}

func TestSetCollapsed(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(moveSeed()...)
	s := newService(t, store)
	orig := store.tasks[mvA]
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.SetCollapsed(ctx, SetCollapsed{Client: "c1", ID: mvA, Collapsed: true})
	if err != nil {
		t.Fatal(err)
	}
	// A view preference: only the flag changes, UpdatedAt included.
	want := orig
	want.Collapsed = true
	if res.Task != want || res.Revision != 1 || len(res.Change.Upserted) != 1 || res.Change.Upserted[0] != want {
		t.Errorf("result = %+v, want %+v at revision 1 with it in Change", res, want)
	}
	if store.tasks[mvA] != want {
		t.Errorf("stored = %+v, want %+v", store.tasks[mvA], want)
	}
	if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want {
		t.Errorf("event = %+v, want the collapsed task at revision 1", ev)
	}

	// The same value again is a no-op: same revision, nothing published, zero Change.
	res, err = s.SetCollapsed(ctx, SetCollapsed{Client: "c1", ID: mvA, Collapsed: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task != want || res.Revision != 1 || len(res.Change.Upserted) != 0 {
		t.Errorf("same value = %+v, want the unchanged task at revision 1", res)
	}
	assertNoEvent(t, events)

	// No undo step: there is nothing to undo.
	if ev, err := s.Undo(ctx, "c1"); err != nil || ev.Revision != 1 || len(ev.Upserted) != 0 {
		t.Errorf("undo = %+v, %v, want nothing to undo at revision 1", ev, err)
	}
	if store.tasks[mvA] != want {
		t.Errorf("after undo = %+v, want still collapsed", store.tasks[mvA])
	}
}

func TestSetCollapsedFails(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(moveSeed()...))
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: mvB}); err != nil {
		t.Fatal(err)
	}
	events := s.Subscribe(ctx)
	<-events // baseline
	for _, tc := range []struct {
		name string
		cmd  SetCollapsed
		want error
	}{
		{"no client", SetCollapsed{ID: mvA, Collapsed: true}, ErrInvalid},
		{"malformed id", SetCollapsed{Client: "c1", ID: "A", Collapsed: true}, ErrInvalid},
		{"unknown task", SetCollapsed{Client: "c1", ID: "0193a5b0-0000-7000-8000-0000000000ff", Collapsed: true}, ErrNotFound},
		{"deleted task", SetCollapsed{Client: "c1", ID: mvB, Collapsed: true}, ErrNotFound},
	} {
		if _, err := s.SetCollapsed(ctx, tc.cmd); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
	assertNoEvent(t, events)
}

// Collapsing in the middle of a move run neither ends the run nor is undone by it.
func TestSetCollapsedKeepsMoveRun(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(moveSeed()...)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	move := func(cmd MoveTask) {
		t.Helper()
		cmd.Client, cmd.ID, cmd.Session = "c1", mvC, "run"
		if _, err := s.MoveTask(ctx, cmd); err != nil {
			t.Fatal(err)
		}
	}
	move(MoveTask{After: mvA, Before: mvB})
	if _, err := s.SetCollapsed(ctx, SetCollapsed{Client: "c1", ID: mvC, Collapsed: true}); err != nil {
		t.Fatal(err)
	}
	move(MoveTask{Before: mvA})

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	want := maps.Clone(before)
	c := want[mvC]
	c.Collapsed = true
	want[mvC] = c
	assertTasks(t, s, store, want)
	if ev, err := s.Undo(ctx, "c1"); err != nil || len(ev.Upserted)+len(ev.Removed) != 0 {
		t.Errorf("second undo = %+v, %v, want the run undone as one step", ev, err)
	}
}

// Undo and redo keep the current Collapsed of every task they restore, even when the step's
// states hold another value (a nest expands its parent: undoing it must not collapse it again).
func TestUndoRedoKeepView(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(moveSeed()...)
	s := newService(t, store)
	if _, err := s.SetCollapsed(ctx, SetCollapsed{Client: "c1", ID: mvA, Collapsed: true}); err != nil {
		t.Fatal(err)
	}
	// A nest-like step: B becomes a subtask of A, and A (collapsed) is expanded.
	a0, b0 := store.tasks[mvA], store.tasks[mvB]
	a1, b1 := a0, b0.NestUnder(a0, "X", now)
	a1.Collapsed = false
	s.mu.Lock()
	st := change(mvA, &a0, &a1)
	st.before[mvB], st.after[mvB] = &b0, &b1
	_, err := s.apply(ctx, "c1", st, true)
	s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if got := s.tasks[mvA]; got.Collapsed || store.tasks[mvA].Collapsed {
		t.Errorf("after undo: A collapsed, want kept expanded")
	}
	if got := s.tasks[mvB]; got.ParentID != "" {
		t.Errorf("after undo: B parent = %q, want top level", got.ParentID)
	}
	// The history keeps its own states: collapsing now and redoing keeps A collapsed.
	if _, err := s.SetCollapsed(ctx, SetCollapsed{Client: "c1", ID: mvA, Collapsed: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if got := s.tasks[mvA]; !got.Collapsed || !store.tasks[mvA].Collapsed {
		t.Errorf("after redo: A expanded, want kept collapsed")
	}
	if got := s.tasks[mvB]; got.ParentID != mvA {
		t.Errorf("after redo: B parent = %q, want %q", got.ParentID, mvA)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if top := s.history.get("c1").undo[0]; !top.before[mvA].Collapsed || top.after[mvA].Collapsed {
		t.Errorf("the recorded step changed: before %v, after %v", top.before[mvA].Collapsed, top.after[mvA].Collapsed)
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

// Task IDs for move tests: MoveTask neighbours are client-sent, so they must be canonical UUIDs.
const (
	mvA   domain.ID = "0193a5b0-0000-7000-8000-00000000000a"
	mvB   domain.ID = "0193a5b0-0000-7000-8000-00000000000b"
	mvC   domain.ID = "0193a5b0-0000-7000-8000-00000000000c"
	mvD   domain.ID = "0193a5b0-0000-7000-8000-00000000000d"
	mvX   domain.ID = "0193a5b0-0000-7000-8000-000000000011"
	mvX1  domain.ID = "0193a5b0-0000-7000-8000-000000000021"
	mvX2  domain.ID = "0193a5b0-0000-7000-8000-000000000022"
	mvSub domain.ID = "0193a5b0-0000-7000-8000-000000000031"
	mvT1  domain.ID = "0193a5b0-0000-7000-8000-000000000041"
	mvT2  domain.ID = "0193a5b0-0000-7000-8000-000000000042"
	mvM   domain.ID = "0193a5b0-0000-7000-8000-000000000043"
)

// moveSeed is today's A, B, C and done D; X carried over from two days ago; X1, X2 from
// yesterday; a subtask of A; and on a later day M, then T1 and T2 tied on the same rank.
func moveSeed() []domain.Task {
	created := now.AddDate(0, 0, -3)
	task := func(id domain.ID, day domain.Day, rank string) domain.Task {
		return domain.Task{ID: id, Day: day, Rank: rank, Title: string(id), CreatedAt: created, UpdatedAt: created}
	}
	sub := task(mvSub, today, "W")
	sub.ParentID = mvA
	return []domain.Task{
		task(mvA, today, "V"), task(mvB, today, "l"), task(mvC, today, "s"), task(mvD, today, "u").Complete(created),
		task(mvX, today.AddDays(-2), "x"),
		task(mvX1, today.AddDays(-1), "V"), task(mvX2, today.AddDays(-1), "l"),
		sub,
		task(mvM, today.AddDays(7), "V"), task(mvT1, today.AddDays(7), "x"), task(mvT2, today.AddDays(7), "x"),
	}
}

func TestMoveTask(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		cmd  MoveTask
		day  domain.Day  // the day whose order is checked, and the moved task's day after the move
		want []domain.ID // day's top-level order after the move
	}{
		{"between", MoveTask{ID: mvC, After: mvA, Before: mvB}, today, []domain.ID{mvA, mvC, mvB, mvD}},
		{"first", MoveTask{ID: mvC, Before: mvA}, today, []domain.ID{mvC, mvA, mvB, mvD}},
		{"last", MoveTask{ID: mvA, After: mvD}, today, []domain.ID{mvB, mvC, mvD, mvA}},
		{"done task", MoveTask{ID: mvD, After: mvA, Before: mvB}, today, []domain.ID{mvA, mvD, mvB, mvC}},
		{"carried over adopts the day", MoveTask{ID: mvX, Day: today, After: mvA, Before: mvB}, today, []domain.ID{mvA, mvX, mvB, mvC, mvD}},
		{"carried over reorders on its own day", MoveTask{ID: mvX2, Before: mvX1}, today.AddDays(-1), []domain.ID{mvX2, mvX1}},
		{"own day given explicitly", MoveTask{ID: mvC, Day: today, Before: mvA}, today, []domain.ID{mvC, mvA, mvB, mvD}},
		{"to an empty day", MoveTask{ID: mvB, Day: today.AddDays(3)}, today.AddDays(3), []domain.ID{mvB}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(moveSeed()...)
			s := newService(t, store)
			old := s.tasks[tt.cmd.ID]
			events := s.Subscribe(ctx)
			<-events // baseline

			tt.cmd.Client = "c1"
			res, err := s.MoveTask(ctx, tt.cmd)
			if err != nil {
				t.Fatal(err)
			}
			if got := topLevelOrder(s, tt.day); !slices.Equal(got, tt.want) {
				t.Errorf("order = %v, want %v", got, tt.want)
			}
			want := old.MoveTo(tt.day, res.Task.Rank, now)
			if res.Task != want || res.Revision != 1 {
				t.Errorf("result = %+v at revision %d, want %+v at revision 1", res.Task, res.Revision, want)
			}
			if store.tasks[want.ID] != want {
				t.Errorf("stored = %+v, want %+v", store.tasks[want.ID], want)
			}
			if ev := <-events; ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0] != want || len(ev.Removed) != 0 {
				t.Errorf("event = %+v, want only the moved task at revision 1", ev)
			}
			if h := s.history.get("c1"); h == nil || len(h.undo) != 1 {
				t.Errorf("undo history = %+v, want one step", h)
			}
		})
	}
}

func TestMoveTaskNoOp(t *testing.T) {
	// Placing a task where it already is changes nothing, like completing a done task.
	ctx := context.Background()
	tests := []struct {
		name string
		cmd  MoveTask
	}{
		{"between its neighbours", MoveTask{ID: mvB, After: mvA, Before: mvC}},
		{"first to the start", MoveTask{ID: mvA, Before: mvB}},
		{"last to the end", MoveTask{ID: mvD, After: mvC}},
		{"own day given explicitly", MoveTask{ID: mvB, Day: today, After: mvA, Before: mvC}},
		{"carried over within its day", MoveTask{ID: mvX1, Before: mvX2}},
		{"alone on its day", MoveTask{ID: mvX}},
		{"between tied neighbours it sorts after", MoveTask{ID: mvT2, After: mvT1}},
		{"subtask alone under its parent", MoveTask{ID: mvSub}},
		{"subtask with its own parent and day given", MoveTask{ID: mvSub, Parent: parentID(mvA), Day: today}},
		{"top-level task with the top level given", MoveTask{ID: mvB, Parent: parentID(""), After: mvA, Before: mvC}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(moveSeed()...)
			s := newService(t, store)
			before := maps.Clone(store.tasks)
			events := s.Subscribe(ctx)
			<-events // baseline

			tt.cmd.Client = "c1"
			res, err := s.MoveTask(ctx, tt.cmd)
			if err != nil {
				t.Fatal(err)
			}
			if res.Task != before[tt.cmd.ID] || res.Revision != 0 {
				t.Errorf("result = %+v at revision %d, want the unchanged task at revision 0", res.Task, res.Revision)
			}
			assertTasks(t, s, store, before)
			assertNoEvent(t, events)
			if h := s.history.get("c1"); h != nil && len(h.undo) != 0 {
				t.Errorf("a no-op move recorded %d undo steps", len(h.undo))
			}
		})
	}
}

func TestMoveTaskFails(t *testing.T) {
	ctx := context.Background()
	const unknown domain.ID = "0193a5b0-0000-7000-8000-0000000000ff"
	tests := []struct {
		name     string
		cmd      MoveTask
		deleted  domain.ID // deleted by another client before the move
		storeErr error
		want     error
	}{
		// Stateless: malformed whatever the stored state.
		{"no client", MoveTask{ID: mvC, After: mvA, Before: mvB}, "", nil, ErrInvalid},
		{"over-long session", MoveTask{Client: "c1", ID: mvC, After: mvA, Before: mvB, Session: strings.Repeat("ś", maxSessionLen+1)}, "", nil, ErrInvalid},
		{"after not a UUID", MoveTask{Client: "c1", ID: mvC, After: "a", Before: mvB}, "", nil, ErrInvalid},
		{"before not canonical", MoveTask{Client: "c1", ID: mvC, Before: domain.ID(strings.ToUpper(string(mvA)))}, "", nil, ErrInvalid},
		{"after is the task", MoveTask{Client: "c1", ID: mvC, After: mvC}, "", nil, ErrInvalid},
		{"before is the task", MoveTask{Client: "c1", ID: mvC, After: mvB, Before: mvC}, "", nil, ErrInvalid},
		{"after equals before", MoveTask{Client: "c1", ID: mvC, After: mvA, Before: mvA}, "", nil, ErrInvalid},
		{"subtask before its own parent (parent unset)", MoveTask{Client: "c1", ID: mvSub, Before: mvA}, "", nil, ErrPrecondition},

		// The moved task.
		{"unknown task", MoveTask{Client: "c1", ID: unknown, After: mvA, Before: mvB}, "", nil, ErrNotFound},
		{"deleted task", MoveTask{Client: "c1", ID: mvC, After: mvA, Before: mvB}, mvC, nil, ErrNotFound},

		// Neighbours checked against the stored order.
		{"unknown after", MoveTask{Client: "c1", ID: mvC, After: unknown}, "", nil, ErrPrecondition},
		{"deleted before", MoveTask{Client: "c1", ID: mvC, After: mvA, Before: mvB}, mvB, nil, ErrPrecondition},
		{"subtask after", MoveTask{Client: "c1", ID: mvC, After: mvSub, Before: mvB}, "", nil, ErrPrecondition},
		{"subtask before", MoveTask{Client: "c1", ID: mvC, After: mvA, Before: mvSub}, "", nil, ErrPrecondition},
		{"neighbour on another day", MoveTask{Client: "c1", ID: mvC, After: mvX, Before: mvA}, "", nil, ErrPrecondition},
		{"neighbours not on the target day", MoveTask{Client: "c1", ID: mvC, Day: today.AddDays(1), After: mvA, Before: mvB}, "", nil, ErrPrecondition},
		{"not adjacent", MoveTask{Client: "c1", ID: mvD, After: mvA, Before: mvC}, "", nil, ErrPrecondition},
		{"reversed", MoveTask{Client: "c1", ID: mvC, After: mvB, Before: mvA}, "", nil, ErrPrecondition},
		{"after without before is not the last", MoveTask{Client: "c1", ID: mvC, After: mvA}, "", nil, ErrPrecondition},
		{"before without after is not the first", MoveTask{Client: "c1", ID: mvC, Before: mvB}, "", nil, ErrPrecondition},
		{"no neighbours on a day with other tasks", MoveTask{Client: "c1", ID: mvC}, "", nil, ErrPrecondition},
		{"equal neighbour ranks", MoveTask{Client: "c1", ID: mvM, After: mvT1, Before: mvT2}, "", nil, ErrPrecondition},

		{"store failure", MoveTask{Client: "c1", ID: mvC, After: mvA, Before: mvB}, "", errors.New("disk full"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(moveSeed()...)
			s := newService(t, store)
			if tt.deleted != "" {
				if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c2", ID: tt.deleted}); err != nil {
					t.Fatal(err)
				}
			}
			before, revision := maps.Clone(store.tasks), s.revision
			events := s.Subscribe(ctx)
			<-events // baseline
			store.err = tt.storeErr

			_, err := s.MoveTask(ctx, tt.cmd)
			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Fatalf("err = %v, want %v", err, cmp.Or(tt.want, tt.storeErr))
			}
			assertTasks(t, s, store, before)
			if s.revision != revision {
				t.Errorf("revision = %d, want unchanged %d", s.revision, revision)
			}
			assertNoEvent(t, events)
			if h := s.history.get("c1"); h != nil && len(h.undo) != 0 {
				t.Errorf("a failed move recorded %d undo steps", len(h.undo))
			}
		})
	}
}

// Task IDs for nest tests, besides moveSeed's.
const (
	nsS2 domain.ID = "0193a5b0-0000-7000-8000-000000000201"
	nsXS domain.ID = "0193a5b0-0000-7000-8000-000000000202"
)

// nestSeed is moveSeed with a second subtask of A (after the first) and a done subtask of the
// carried-over X.
func nestSeed() []domain.Task {
	ts := moveSeed()
	created := now.AddDate(0, 0, -3)
	s2 := domain.Task{ID: nsS2, ParentID: mvA, Day: today, Rank: "x", Title: "S2", CreatedAt: created, UpdatedAt: created}
	xs := domain.Task{ID: nsXS, ParentID: mvX, Day: today.AddDays(-2), Rank: "V", Title: "XS", CreatedAt: created, UpdatedAt: created}
	return append(ts, s2, xs.Complete(created))
}

// childOrder returns the IDs of the live subtasks of parent, in order.
func childOrder(s *Service, parent domain.ID) []domain.ID {
	var ids []domain.ID
	for _, c := range s.children(s.tasks[parent]) {
		ids = append(ids, c.ID)
	}
	return ids
}

// assertFailed checks a failed command: err wraps want (or is any error when want is nil), and
// the tasks, revision, subscribers and c1's history are untouched.
func assertFailed(t *testing.T, s *Service, store *memStore, events <-chan ChangeEvent, before map[domain.ID]domain.Task,
	revision uint64, err, want error,
) {
	t.Helper()
	if err == nil || (want != nil && !errors.Is(err, want)) {
		t.Fatalf("err = %v, want %v", err, cmp.Or(want, errors.New("any error")))
	}
	assertTasks(t, s, store, before)
	if s.revision != revision {
		t.Errorf("revision = %d, want unchanged %d", s.revision, revision)
	}
	assertNoEvent(t, events)
	if h := s.history.get("c1"); h != nil && len(h.undo) != 0 {
		t.Errorf("a failed command recorded %d undo steps", len(h.undo))
	}
}

// failingService returns a service over nestSeed with deleted removed by another client, and
// what assertFailed needs: the stored tasks and revision then, and a subscription past its
// baseline. The store fails every later write with storeErr.
func failingService(t *testing.T, deleted domain.ID, storeErr error) (*Service, *memStore, <-chan ChangeEvent, map[domain.ID]domain.Task, uint64) {
	t.Helper()
	ctx := context.Background()
	store := newMemStore(nestSeed()...)
	s := newService(t, store)
	if deleted != "" {
		if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c2", ID: deleted}); err != nil {
			t.Fatal(err)
		}
	}
	events := s.Subscribe(ctx)
	<-events // baseline
	store.err = storeErr
	return s, store, events, maps.Clone(store.tasks), s.revision
}

func TestNestTask(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name      string
		id        domain.ID
		parent    domain.ID
		collapsed bool        // the parent starts collapsed
		day       domain.Day  // the nested task's day after
		want      []domain.ID // the parent's subtasks after
	}{
		{"last after the existing subtasks", mvB, mvA, false, today, []domain.ID{mvSub, nsS2, mvB}},
		{"first subtask", mvC, mvB, false, today, []domain.ID{mvC}},
		{"done task", mvD, mvB, false, today, []domain.ID{mvD}},
		{"carried over adopts the parent's day", mvX1, mvB, false, today, []domain.ID{mvX1}},
		{"adopts a carried-over parent's day", mvB, mvX, false, today.AddDays(-2), []domain.ID{nsXS, mvB}},
		{"expands a collapsed parent", mvC, mvA, true, today, []domain.ID{mvSub, nsS2, mvC}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seed := nestSeed()
			for i := range seed {
				if seed[i].ID == tt.parent {
					seed[i].Collapsed = tt.collapsed
				}
			}
			store := newMemStore(seed...)
			s := newService(t, store)
			old, p := s.tasks[tt.id], s.tasks[tt.parent]
			before := maps.Clone(store.tasks)
			events := s.Subscribe(ctx)
			<-events // baseline

			res, err := s.NestTask(ctx, NestTask{Client: "c1", ID: tt.id, Parent: tt.parent})
			if err != nil {
				t.Fatal(err)
			}
			want := old.NestUnder(p, res.Task.Rank, now)
			if res.Task != want || want.Day != tt.day || res.Revision != 1 {
				t.Errorf("result = %+v at revision %d, want %+v on %s at revision 1", res.Task, res.Revision, want, tt.day)
			}
			if got := childOrder(s, tt.parent); !slices.Equal(got, tt.want) {
				t.Errorf("subtasks = %v, want %v", got, tt.want)
			}
			// Expanding is a view change of the parent: only the flag, UpdatedAt kept.
			expanded := p
			expanded.Collapsed = false
			after := maps.Clone(before)
			after[tt.id], after[tt.parent] = want, expanded
			assertTasks(t, s, store, after)
			wantChanged := []domain.Task{want}
			if tt.collapsed {
				wantChanged = []domain.Task{expanded, want}
				sortTasks(wantChanged)
			}
			ev := <-events
			if got := slices.Clone(ev.Upserted); ev.Revision != 1 || len(ev.Removed) != 0 || !slices.Equal(sorted(got), wantChanged) {
				t.Errorf("event = %+v, want %v at revision 1", ev, wantChanged)
			}
			if !slices.Equal(sorted(slices.Clone(res.Change.Upserted)), wantChanged) {
				t.Errorf("result change = %v, want %v", res.Change.Upserted, wantChanged)
			}

			// One undo step; undo keeps the parent expanded (a view preference).
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			undone := maps.Clone(before)
			undone[tt.parent] = expanded
			assertTasks(t, s, store, undone)
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, after)
		})
	}
}

// sorted returns ts in (day, rank, id) order.
func sorted(ts []domain.Task) []domain.Task {
	sortTasks(ts)
	return ts
}

func TestNestTaskFails(t *testing.T) {
	ctx := context.Background()
	const unknown domain.ID = "0193a5b0-0000-7000-8000-0000000000ff"
	tests := []struct {
		name     string
		cmd      NestTask
		deleted  domain.ID // deleted by another client before the nest
		storeErr error
		want     error
	}{
		{"no client", NestTask{ID: mvB, Parent: mvA}, "", nil, ErrInvalid},
		{"malformed task id", NestTask{Client: "c1", ID: "b", Parent: mvA}, "", nil, ErrInvalid},
		{"malformed parent id", NestTask{Client: "c1", ID: mvB, Parent: domain.ID(strings.ToUpper(string(mvA)))}, "", nil, ErrInvalid},
		{"no parent", NestTask{Client: "c1", ID: mvB}, "", nil, ErrInvalid},
		{"under itself", NestTask{Client: "c1", ID: mvB, Parent: mvB}, "", nil, ErrInvalid},
		{"unknown task", NestTask{Client: "c1", ID: unknown, Parent: mvA}, "", nil, ErrNotFound},
		{"deleted task", NestTask{Client: "c1", ID: mvB, Parent: mvA}, mvB, nil, ErrNotFound},
		{"a subtask", NestTask{Client: "c1", ID: mvSub, Parent: mvB}, "", nil, ErrPrecondition},
		{"unknown parent", NestTask{Client: "c1", ID: mvB, Parent: unknown}, "", nil, ErrPrecondition},
		{"deleted parent", NestTask{Client: "c1", ID: mvB, Parent: mvC}, mvC, nil, ErrPrecondition},
		{"parent is a subtask", NestTask{Client: "c1", ID: mvB, Parent: mvSub}, "", nil, ErrPrecondition},
		{"parent is done", NestTask{Client: "c1", ID: mvB, Parent: mvD}, "", nil, ErrPrecondition},
		{"task has subtasks", NestTask{Client: "c1", ID: mvA, Parent: mvB}, "", nil, ErrPrecondition},
		{"store failure", NestTask{Client: "c1", ID: mvB, Parent: mvA}, "", errors.New("disk full"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, store, events, before, revision := failingService(t, tt.deleted, tt.storeErr)
			_, err := s.NestTask(ctx, tt.cmd)
			assertFailed(t, s, store, events, before, revision, err, tt.want)
		})
	}
}

func TestUnnestTask(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		id       domain.ID
		day      domain.Day  // the order checked: the task's day, kept
		wantTop  []domain.ID // day's top-level order after
		parent   domain.ID
		wantSubs []domain.ID // the former parent's subtasks after
	}{
		{"first subtask lands after the parent", mvSub, today, []domain.ID{mvA, mvSub, mvB, mvC, mvD}, mvA, []domain.ID{nsS2}},
		{"last subtask lands after the parent", nsS2, today, []domain.ID{mvA, nsS2, mvB, mvC, mvD}, mvA, []domain.ID{mvSub}},
		{"done subtask of a carried-over parent keeps its day and phase", nsXS, today.AddDays(-2), []domain.ID{mvX, nsXS}, mvX, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(nestSeed()...)
			s := newService(t, store)
			old := s.tasks[tt.id]
			before := maps.Clone(store.tasks)
			events := s.Subscribe(ctx)
			<-events // baseline

			res, err := s.UnnestTask(ctx, UnnestTask{Client: "c1", ID: tt.id})
			if err != nil {
				t.Fatal(err)
			}
			want := old.Unnest(res.Task.Rank, now)
			if res.Task != want || want.Day != tt.day || want.Done() != old.Done() || res.Revision != 1 {
				t.Errorf("result = %+v at revision %d, want %+v at revision 1", res.Task, res.Revision, want)
			}
			if got := topLevelOrder(s, tt.day); !slices.Equal(got, tt.wantTop) {
				t.Errorf("top-level order = %v, want %v", got, tt.wantTop)
			}
			if got := childOrder(s, tt.parent); !slices.Equal(got, tt.wantSubs) {
				t.Errorf("subtasks of the parent = %v, want %v", got, tt.wantSubs)
			}
			after := maps.Clone(before)
			after[tt.id] = want
			assertTasks(t, s, store, after)
			if ev := <-events; ev.Revision != 1 || len(ev.Upserted) != 1 || ev.Upserted[0] != want || len(ev.Removed) != 0 {
				t.Errorf("event = %+v, want only the un-nested task at revision 1", ev)
			}
			if len(res.Change.Upserted) != 1 || res.Change.Upserted[0] != want {
				t.Errorf("result change = %v, want only the un-nested task", res.Change.Upserted)
			}

			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, before)
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, after)
		})
	}
}

func TestUnnestTaskFails(t *testing.T) {
	ctx := context.Background()
	const unknown domain.ID = "0193a5b0-0000-7000-8000-0000000000ff"
	tests := []struct {
		name     string
		cmd      UnnestTask
		deleted  domain.ID // deleted by another client before the un-nest
		storeErr error
		want     error
	}{
		{"no client", UnnestTask{ID: mvSub}, "", nil, ErrInvalid},
		{"malformed id", UnnestTask{Client: "c1", ID: "sub"}, "", nil, ErrInvalid},
		{"unknown task", UnnestTask{Client: "c1", ID: unknown}, "", nil, ErrNotFound},
		{"deleted task", UnnestTask{Client: "c1", ID: mvSub}, mvSub, nil, ErrNotFound},
		{"top-level task", UnnestTask{Client: "c1", ID: mvB}, "", nil, ErrPrecondition},
		{"store failure", UnnestTask{Client: "c1", ID: mvSub}, "", errors.New("disk full"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, store, events, before, revision := failingService(t, tt.deleted, tt.storeErr)
			_, err := s.UnnestTask(ctx, tt.cmd)
			assertFailed(t, s, store, events, before, revision, err, tt.want)
		})
	}
}

func TestAddSubtask(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		cmd    AddTask
		parent domain.ID
		day    domain.Day  // the new task's day
		want   []domain.ID // the parent's subtasks after ("t001" is the new task)
	}{
		{"last subtask", AddTask{Parent: mvA}, mvA, today, []domain.ID{mvSub, nsS2, "t001"}},
		{"after the first subtask", AddTask{Parent: mvA, After: mvSub}, mvA, today, []domain.ID{mvSub, "t001", nsS2}},
		{"after the last subtask", AddTask{Parent: mvA, After: nsS2}, mvA, today, []domain.ID{mvSub, nsS2, "t001"}},
		{"first subtask", AddTask{Parent: mvB}, mvB, today, []domain.ID{"t001"}},
		{"parent's day given", AddTask{Parent: mvB, Day: today}, mvB, today, []domain.ID{"t001"}},
		{"carried-over parent's day", AddTask{Parent: mvX}, mvX, today.AddDays(-2), []domain.ID{nsXS, "t001"}},
		{"later parent's day", AddTask{Parent: mvM, Day: today.AddDays(7)}, mvM, today.AddDays(7), []domain.ID{"t001"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(nestSeed()...)
			s := newService(t, store)

			tt.cmd.Client, tt.cmd.Title = "c1", "new"
			res, err := s.AddTask(ctx, tt.cmd)
			if err != nil {
				t.Fatal(err)
			}
			if res.Task.ParentID != tt.parent || res.Task.Day != tt.day {
				t.Errorf("task = %+v, want under %s on %s", res.Task, tt.parent, tt.day)
			}
			if got := childOrder(s, tt.parent); !slices.Equal(got, tt.want) {
				t.Errorf("subtasks = %v, want %v", got, tt.want)
			}
			assertIndex(t, s)

			// Undo and redo remove and restore it in place: the step holds the whole task.
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			if got := childOrder(s, tt.parent); slices.Contains(got, "t001") {
				t.Errorf("subtasks after undo = %v, want no new task", got)
			}
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			if got := childOrder(s, tt.parent); !slices.Equal(got, tt.want) {
				t.Errorf("subtasks after redo = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAddSubtaskFails(t *testing.T) {
	ctx := context.Background()
	const unknown domain.ID = "0193a5b0-0000-7000-8000-0000000000ff"
	tests := []struct {
		name     string
		cmd      AddTask
		deleted  domain.ID // deleted by another client before the add
		storeErr error
		want     error
	}{
		{"malformed parent id", AddTask{Parent: "a"}, "", nil, ErrInvalid},
		{"parent equal to the task id", AddTask{ID: unknown, Parent: unknown}, "", nil, ErrInvalid},
		// Not ErrConflict: the task id is live, but the self-parent rule comes first.
		{"parent equal to a live task id", AddTask{ID: mvA, Parent: mvA}, "", nil, ErrInvalid},
		{"after equal to the parent", AddTask{Parent: mvA, After: mvA}, "", nil, ErrInvalid},
		{"unknown parent", AddTask{Parent: unknown}, "", nil, ErrPrecondition},
		{"deleted parent", AddTask{Parent: mvB}, mvB, nil, ErrPrecondition},
		{"parent is a subtask", AddTask{Parent: mvSub}, "", nil, ErrPrecondition},
		{"parent is done", AddTask{Parent: mvD}, "", nil, ErrPrecondition},
		{"day other than the parent's", AddTask{Parent: mvA, Day: today.AddDays(1)}, "", nil, ErrPrecondition},
		{"after a top-level task", AddTask{Parent: mvA, After: mvB}, "", nil, ErrPrecondition},
		{"after another parent's subtask", AddTask{Parent: mvX, After: mvSub}, "", nil, ErrPrecondition},
		{"after an unknown task", AddTask{Parent: mvA, After: unknown}, "", nil, ErrNotFound},
		{"top-level after a subtask", AddTask{After: mvSub}, "", nil, ErrPrecondition},
		{"store failure", AddTask{Parent: mvA}, "", errors.New("disk full"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, store, events, before, revision := failingService(t, tt.deleted, tt.storeErr)
			tt.cmd.Client, tt.cmd.Title = "c1", "new"
			_, err := s.AddTask(ctx, tt.cmd)
			assertFailed(t, s, store, events, before, revision, err, tt.want)
		})
	}
}

// TestAddSubtaskRetry checks that a retried add whose first attempt went through is a conflict
// (ALREADY_EXISTS, the dedup signal) while the task is live, even when the parent checks would
// now fail; once it is deleted with its parent, the parent checks come first.
func TestAddSubtaskRetry(t *testing.T) {
	ctx := context.Background()
	const x domain.ID = "0193a5b0-0000-7000-8000-0000000000aa"
	tests := []struct {
		name    string
		between func(t *testing.T, s *Service) // what happens between the two attempts
		want    error
	}{
		{"parent completed", func(t *testing.T, s *Service) {
			if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c2", ID: mvA}); err != nil {
				t.Fatal(err)
			}
		}, ErrConflict},
		{"task un-nested and given subtasks", func(t *testing.T, s *Service) {
			if _, err := s.UnnestTask(ctx, UnnestTask{Client: "c2", ID: x}); err != nil {
				t.Fatal(err)
			}
			if _, err := s.NestTask(ctx, NestTask{Client: "c2", ID: mvB, Parent: x}); err != nil {
				t.Fatal(err)
			}
		}, ErrConflict},
		// The task went with its parent: only the store knows its ID, after the parent checks.
		{"parent deleted", func(t *testing.T, s *Service) {
			if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c2", ID: mvA}); err != nil {
				t.Fatal(err)
			}
		}, ErrPrecondition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService(t, newMemStore(nestSeed()...))
			add := AddTask{Client: "c1", ID: x, Title: "new", Parent: mvA}
			if _, err := s.AddTask(ctx, add); err != nil {
				t.Fatal(err)
			}
			tt.between(t, s)
			revision := s.revision
			if _, err := s.AddTask(ctx, add); !errors.Is(err, tt.want) {
				t.Errorf("retry err = %v, want %v", err, tt.want)
			}
			if s.revision != revision {
				t.Errorf("revision = %d, want %d", s.revision, revision)
			}
		})
	}
}

// parentID is a MoveTask Parent: the task id, or "" for the top level.
func parentID(id domain.ID) *domain.ID { return &id }

func TestMoveTaskWithParent(t *testing.T) {
	ctx := context.Background()
	later := today.AddDays(3)
	tests := []struct {
		name    string
		cmd     MoveTask
		flagged bool       // the moved task starts done with CompletedWithParent
		done    bool       // A and its subtasks start done
		parent  domain.ID  // the moved task's parent after
		day     domain.Day // the moved task's day after
		// order is the order after the move: the parent's subtasks, or day's top level.
		order []domain.ID
		carry []domain.ID // subtasks whose day follows the moved task
	}{
		{"reorder among siblings, parent unset", MoveTask{ID: nsS2, Before: mvSub}, false, false, mvA, today, []domain.ID{nsS2, mvSub}, nil},
		{"reorder among siblings, parent given", MoveTask{ID: nsS2, Parent: parentID(mvA), Before: mvSub}, false, false, mvA, today, []domain.ID{nsS2, mvSub}, nil},
		{"re-parent under a task without subtasks", MoveTask{ID: mvSub, Parent: parentID(mvB)}, false, false, mvB, today, []domain.ID{mvSub}, nil},
		{"re-parent adopts a carried-over parent's day", MoveTask{ID: mvSub, Parent: parentID(mvX), After: nsXS}, false, false, mvX, today.AddDays(-2), []domain.ID{nsXS, mvSub}, nil},
		{"re-parent with the parent's day given", MoveTask{ID: mvSub, Parent: parentID(mvX), Day: today.AddDays(-2), Before: nsXS}, false, false, mvX, today.AddDays(-2), []domain.ID{mvSub, nsXS}, nil},
		{"re-parent clears CompletedWithParent", MoveTask{ID: nsXS, Parent: parentID(mvB)}, true, false, mvB, today, []domain.ID{nsXS}, nil},
		{"top-level task between subtasks", MoveTask{ID: mvC, Parent: parentID(mvA), After: mvSub, Before: nsS2}, false, false, mvA, today, []domain.ID{mvSub, mvC, nsS2}, nil},
		// ARCH-6: by rank the subtask already sits between A and B, so only the parent makes
		// this a move rather than a no-op.
		{"un-nest where its rank already fits", MoveTask{ID: mvSub, Parent: parentID(""), After: mvA, Before: mvB}, false, false, "", today, []domain.ID{mvA, mvSub, mvB, mvC, mvD}, nil},
		{"un-nest to another day", MoveTask{ID: mvSub, Parent: parentID(""), Day: later}, false, false, "", later, []domain.ID{mvSub}, nil},
		{"top level kept explicitly", MoveTask{ID: mvC, Parent: parentID(""), Before: mvA}, false, false, "", today, []domain.ID{mvC, mvA, mvB, mvD}, nil},
		// A done parent refuses new subtasks, not a reorder among the ones it has.
		{"reorder under a done parent, parent unset", MoveTask{ID: nsS2, Before: mvSub}, false, true, mvA, today, []domain.ID{nsS2, mvSub}, nil},
		{"reorder under a done parent, parent given", MoveTask{ID: mvSub, Parent: parentID(mvA), After: nsS2}, false, true, mvA, today, []domain.ID{nsS2, mvSub}, nil},
		{"parent to another day carries its subtasks", MoveTask{ID: mvA, Day: later}, false, false, "", later, []domain.ID{mvA}, []domain.ID{mvSub, nsS2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seed := nestSeed()
			for i := range seed {
				if seed[i].ID == tt.cmd.ID && tt.flagged {
					seed[i].CompletedWithParent = true
				}
				if tt.done && (seed[i].ID == mvA || seed[i].ParentID == mvA) {
					seed[i] = seed[i].Complete(seed[i].CreatedAt)
				}
			}
			store := newMemStore(seed...)
			s := newService(t, store)
			old := s.tasks[tt.cmd.ID]
			before := maps.Clone(store.tasks)
			events := s.Subscribe(ctx)
			<-events // baseline

			tt.cmd.Client = "c1"
			res, err := s.MoveTask(ctx, tt.cmd)
			if err != nil {
				t.Fatal(err)
			}
			want := old.MoveTo(tt.day, res.Task.Rank, now)
			want.ParentID = tt.parent
			if tt.parent != old.ParentID {
				want.CompletedWithParent = false
			}
			if res.Task != want || res.Revision != 1 {
				t.Fatalf("result = %+v at revision %d, want %+v at revision 1", res.Task, res.Revision, want)
			}
			got := topLevelOrder(s, tt.day)
			if tt.parent != "" {
				got = childOrder(s, tt.parent)
			}
			if !slices.Equal(got, tt.order) {
				t.Errorf("order = %v, want %v", got, tt.order)
			}
			after := maps.Clone(before)
			after[want.ID] = want
			changed := []domain.Task{want}
			for _, id := range tt.carry {
				c := before[id].MoveTo(tt.day, before[id].Rank, now)
				after[id] = c
				changed = append(changed, c)
			}
			assertTasks(t, s, store, after)
			sortTasks(changed)
			if ev := <-events; ev.Revision != 1 || len(ev.Removed) != 0 || !slices.Equal(sorted(slices.Clone(ev.Upserted)), changed) {
				t.Errorf("event = %+v, want %v at revision 1", ev, changed)
			}
			if !slices.Equal(sorted(slices.Clone(res.Change.Upserted)), changed) {
				t.Errorf("result change = %v, want %v", res.Change.Upserted, changed)
			}

			// One undo step back, and redo again.
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, before)
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, after)
		})
	}
}

func TestMoveTaskWithParentFails(t *testing.T) {
	ctx := context.Background()
	const unknown domain.ID = "0193a5b0-0000-7000-8000-0000000000ff"
	tests := []struct {
		name     string
		cmd      MoveTask
		deleted  domain.ID // deleted by another client before the move
		storeErr error
		want     error
		cause    string // in the error text, so the case fails for the rule under test
	}{
		// Stateless.
		{"malformed parent", MoveTask{ID: mvB, Parent: parentID("a")}, "", nil, ErrInvalid, "not a canonical UUID"},
		{"parent equal to the task", MoveTask{ID: mvB, Parent: parentID(mvB)}, "", nil, ErrInvalid, "its own parent"},
		{"after equal to the parent", MoveTask{ID: mvB, Parent: parentID(mvA), After: mvA}, "", nil, ErrInvalid, "can't be a neighbour"},
		{"before equal to the parent", MoveTask{ID: mvB, Parent: parentID(mvA), Before: mvA}, "", nil, ErrInvalid, "can't be a neighbour"},

		// The target parent (each would succeed otherwise: the parent has no subtasks).
		{"unknown parent", MoveTask{ID: mvB, Parent: parentID(unknown)}, "", nil, ErrPrecondition, "unknown or deleted"},
		{"deleted parent", MoveTask{ID: mvB, Parent: parentID(mvC)}, mvC, nil, ErrPrecondition, "unknown or deleted"},
		{"parent is a subtask", MoveTask{ID: mvB, Parent: parentID(nsS2)}, "", nil, ErrPrecondition, "is a subtask"},
		{"subtask under a subtask", MoveTask{ID: mvSub, Parent: parentID(nsS2)}, "", nil, ErrPrecondition, "is a subtask"},
		{"parent is done", MoveTask{ID: mvB, Parent: parentID(mvD)}, "", nil, ErrPrecondition, "is done"},
		{"subtask re-parented under a done parent", MoveTask{ID: mvSub, Parent: parentID(mvD)}, "", nil, ErrPrecondition, "is done"},
		{"a parent with subtasks into a subtask slot", MoveTask{ID: mvA, Parent: parentID(mvB)}, "", nil, ErrPrecondition, "has subtasks"},
		{"day other than the parent's", MoveTask{ID: mvB, Parent: parentID(mvA), Day: today.AddDays(1), After: nsS2}, "", nil, ErrPrecondition, "not the day of parent"},
		{"subtask to another day on its own", MoveTask{ID: mvSub, Day: today.AddDays(1)}, "", nil, ErrPrecondition, "not the day of parent"},

		// Neighbours are siblings under the target parent.
		{"top-level neighbour under a parent", MoveTask{ID: mvB, Parent: parentID(mvA), After: mvC}, "", nil, ErrPrecondition, "is not a subtask of"},
		{"another parent's subtask", MoveTask{ID: mvB, Parent: parentID(mvX), After: mvSub}, "", nil, ErrPrecondition, "is not a subtask of"},
		{"subtask reorder (parent unset) with top-level neighbours", MoveTask{ID: mvSub, After: mvB, Before: mvC}, "", nil, ErrPrecondition, "is not a subtask of"},
		{"un-nest next to a subtask", MoveTask{ID: mvSub, Parent: parentID(""), After: nsS2}, "", nil, ErrPrecondition, "is not a top-level task"},
		{"subtasks not adjacent", MoveTask{ID: mvB, Parent: parentID(mvA), After: mvSub}, "", nil, ErrPrecondition, "not adjacent"},

		{"store failure", MoveTask{ID: mvSub, Parent: parentID(mvB)}, "", errors.New("disk full"), nil, "disk full"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, store, events, before, revision := failingService(t, tt.deleted, tt.storeErr)
			tt.cmd.Client = "c1"
			_, err := s.MoveTask(ctx, tt.cmd)
			assertFailed(t, s, store, events, before, revision, err, tt.want)
			if !strings.Contains(err.Error(), tt.cause) {
				t.Errorf("err = %v, want it to mention %q", err, tt.cause)
			}
		})
	}
}

// Subtasks seeded for the cascade tests: P (today) has S1 and S2 (done); B is P's sibling today
// and Q the only task of the target day.
const (
	csP  domain.ID = "0193a5b0-0000-7000-8000-000000000051"
	csS1 domain.ID = "0193a5b0-0000-7000-8000-000000000052"
	csS2 domain.ID = "0193a5b0-0000-7000-8000-000000000053"
	csB  domain.ID = "0193a5b0-0000-7000-8000-000000000054"
	csQ  domain.ID = "0193a5b0-0000-7000-8000-000000000055"
)

var cascadeDay = today.AddDays(3)

func cascadeSeed() []domain.Task {
	created := now.AddDate(0, 0, -3)
	task := func(id domain.ID, day domain.Day, rank string, parent domain.ID) domain.Task {
		return domain.Task{ID: id, Day: day, Rank: rank, ParentID: parent, Title: string(id), CreatedAt: created, UpdatedAt: created}
	}
	return []domain.Task{
		task(csP, today, "V", ""), task(csB, today, "l", ""),
		task(csS1, today, "V", csP), task(csS2, today, "x", csP).Complete(created),
		task(csQ, cascadeDay, "V", ""),
	}
}

func TestMoveTaskCarriesSubtasks(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(cascadeSeed()...)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.MoveTask(ctx, MoveTask{Client: "c1", ID: csP, Day: cascadeDay, After: csQ})
	if err != nil {
		t.Fatal(err)
	}
	moved := maps.Clone(before)
	moved[csP] = before[csP].MoveTo(cascadeDay, res.Task.Rank, now)
	for _, id := range []domain.ID{csS1, csS2} {
		moved[id] = before[id].MoveTo(cascadeDay, before[id].Rank, now)
	}
	if res.Task != moved[csP] {
		t.Errorf("result = %+v, want %+v", res.Task, moved[csP])
	}
	assertTasks(t, s, store, moved)
	want := []domain.Task{moved[csP], moved[csS1], moved[csS2]} // sorted by ID
	if ev := <-events; ev.Revision != 1 || !slices.Equal(ev.Upserted, want) || len(ev.Removed) != 0 {
		t.Errorf("event = %+v, want the task and its subtasks at revision 1", ev)
	}
	if h := s.history.get("c1"); h == nil || len(h.undo) != 1 {
		t.Errorf("undo history = %+v, want one step", h)
	}

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, moved)
}

func TestMoveTaskSameDayKeepsSubtasks(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(cascadeSeed()...)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	if _, err := s.MoveTask(ctx, MoveTask{Client: "c1", ID: csP, After: csB}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []domain.ID{csS1, csS2} {
		if store.tasks[id] != before[id] {
			t.Errorf("subtask %s = %+v, want unchanged %+v", id, store.tasks[id], before[id])
		}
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
		{"move", func(s *Service) error {
			_, err := s.MoveTask(ctx, MoveTask{Client: "c1", ID: "open", Day: today.AddDays(1), Session: "s1"})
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

func TestUndoMoveSessionIsOneStep(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(moveSeed()...)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	// A keyboard run: C up twice (A, B, C, D → A, C, B, D → C, A, B, D), then down once.
	for _, cmd := range []MoveTask{{After: mvA, Before: mvB}, {Before: mvA}, {After: mvA, Before: mvB}} {
		cmd.Client, cmd.ID, cmd.Session = "c1", mvC, "run"
		if _, err := s.MoveTask(ctx, cmd); err != nil {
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

func TestUndoMoveSessionCascadeMerge(t *testing.T) {
	// A move session with one step to another day (carrying the subtasks) and one within a day
	// is one step either way round: undo restores every subtask, redo moves them all again.
	ctx := context.Background()
	tests := []struct {
		name string
		cmds []MoveTask
	}{
		{"crossing then same day", []MoveTask{{Day: cascadeDay, After: csQ}, {Before: csQ}}},
		{"same day then crossing", []MoveTask{{After: csB}, {Day: cascadeDay, After: csQ}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(cascadeSeed()...)
			s := newService(t, store)
			before := maps.Clone(store.tasks)
			for _, cmd := range tt.cmds {
				cmd.Client, cmd.ID, cmd.Session = "c1", csP, "run"
				if _, err := s.MoveTask(ctx, cmd); err != nil {
					t.Fatal(err)
				}
			}
			moved := maps.Clone(store.tasks)
			for _, id := range []domain.ID{csP, csS1, csS2} {
				if moved[id].Day != cascadeDay {
					t.Errorf("%s on %s, want %s", id, moved[id].Day, cascadeDay)
				}
			}
			if h := s.history.get("c1"); h == nil || len(h.undo) != 1 {
				t.Fatalf("undo history = %+v, want one step", h)
			}
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, before)
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, moved)
		})
	}
}

func TestUndoEditAndMoveSameSessionAreTwoSteps(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(moveSeed()...)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	notes := "notes"
	if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: mvC, Notes: &notes, Session: "s1"}); err != nil {
		t.Fatal(err)
	}
	edited := maps.Clone(store.tasks)
	if _, err := s.MoveTask(ctx, MoveTask{Client: "c1", ID: mvC, Before: mvA, Session: "s1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, edited)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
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
	assertIndex(t, s)
}

// assertIndex checks s's subtasks index matches its live tasks, as if built from scratch.
func assertIndex(t *testing.T, s *Service) {
	t.Helper()
	want := make(map[domain.ID]map[domain.ID]struct{})
	for id, task := range s.tasks {
		if task.ParentID == "" {
			continue
		}
		if want[task.ParentID] == nil {
			want[task.ParentID] = make(map[domain.ID]struct{})
		}
		want[task.ParentID][id] = struct{}{}
	}
	if !maps.EqualFunc(s.subtasks, want, maps.Equal) {
		t.Errorf("subtasks index = %v, want %v", s.subtasks, want)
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

// BenchmarkSnapshot measures a month snapshot over a 10k-task graph, without links and with
// 5k links (half of them across days, so pages carry related tasks) (budget: well under 16ms).
func BenchmarkSnapshot(b *testing.B) {
	for _, links := range []int{0, 5_000} {
		b.Run(fmt.Sprintf("links=%d", links), func(b *testing.B) {
			store := newMemStore(benchTasks()...)
			for i := range links {
				// Disjoint pairs (2i, 2i+1): no cycles; consecutive tasks are on different days.
				l := domain.Link{Prereq: benchID(2 * i), Dependent: benchID(2*i + 1), Kind: domain.LinkKind(1 + i%2)}
				store.links[l.Pair()] = l
			}
			s, err := New(context.Background(), store, testutil.Fixed(now))
			if err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for b.Loop() {
				if _, err := s.Snapshot(context.Background(), SnapshotQuery{From: today.AddDays(-42), To: today.AddDays(42)}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// benchID returns the ID of the i-th task of benchTasks: a canonical UUID (commands validate
// IDs) that sorts like i.
func benchID(i int) domain.ID {
	return domain.ID(fmt.Sprintf("00000000-0000-4000-8000-%012d", i))
}

// benchTasks returns the 10k tasks of the benchmark graph, spread over a year around today.
func benchTasks() []domain.Task {
	ts := make([]domain.Task, 0, 10_000)
	for i := range 10_000 {
		ts = append(ts, domain.Task{
			ID:    benchID(i),
			Day:   today.AddDays(i%365 - 180),
			Rank:  fmt.Sprintf("V%04dV", i),
			Phase: domain.Phase(i % 3),
		})
	}
	return ts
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
	s, err := New(ctx, newMemStore(ts...), testutil.Fixed(now))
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

func TestUndoAt(t *testing.T) {
	ctx := context.Background()
	open := func(id string) domain.Task { return domain.Task{ID: domain.ID(id), Day: today, Rank: "V", Title: id} }
	priority := func(t *testing.T, s *Service, id domain.ID, p domain.Priority) uint64 {
		t.Helper()
		res, err := s.SetPriority(ctx, SetPriority{Client: "c1", ID: id, Priority: p})
		if err != nil {
			t.Fatal(err)
		}
		return res.Revision
	}
	del := func(t *testing.T, s *Service, id domain.ID) uint64 {
		t.Helper()
		ev, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: id})
		if err != nil {
			t.Fatal(err)
		}
		return ev.Revision
	}

	t.Run("matching revision undoes that step only", func(t *testing.T) {
		store := newMemStore(open("a"), open("b"))
		s := newService(t, store)
		priority(t, s, "a", domain.PriorityHigh)
		afterPriority := maps.Clone(store.tasks)
		r := del(t, s, "b")
		if _, err := s.UndoAt(ctx, "c1", r); err != nil {
			t.Fatal(err)
		}
		assertTasks(t, s, store, afterPriority)
		// The earlier step is still there for a plain Undo.
		if h := s.history.get("c1"); len(h.undo) != 1 {
			t.Errorf("undo stack = %d steps, want 1", len(h.undo))
		}
	})

	t.Run("later command fails and keeps everything", func(t *testing.T) {
		store := newMemStore(open("a"), open("b"))
		s := newService(t, store)
		r := del(t, s, "b")
		priority(t, s, "a", domain.PriorityLow)
		before := maps.Clone(store.tasks)
		events := s.Subscribe(ctx)
		<-events // baseline
		if _, err := s.UndoAt(ctx, "c1", r); !errors.Is(err, ErrPrecondition) {
			t.Fatalf("UndoAt = %v, want ErrPrecondition", err)
		}
		assertTasks(t, s, store, before)
		assertNoEvent(t, events)
		if h := s.history.get("c1"); len(h.undo) != 2 || len(h.redo) != 0 {
			t.Errorf("history = %d undo, %d redo, want 2, 0", len(h.undo), len(h.redo))
		}
	})

	t.Run("no history fails", func(t *testing.T) {
		s := newService(t, newMemStore(open("a")))
		if _, err := s.UndoAt(ctx, "c1", 1); !errors.Is(err, ErrPrecondition) {
			t.Errorf("UndoAt = %v, want ErrPrecondition", err)
		}
		if _, err := s.UndoAt(ctx, "", 1); !errors.Is(err, ErrInvalid) {
			t.Errorf("UndoAt without client = %v, want ErrInvalid", err)
		}
		if len(s.history.byClient) != 0 {
			t.Errorf("UndoAt created histories: %v", s.history.byClient)
		}
	})

	t.Run("a merged run is named by its newest revision", func(t *testing.T) {
		store := newMemStore(open("a"))
		s := newService(t, store)
		before := maps.Clone(store.tasks)
		first := priority(t, s, "a", domain.PriorityLow)
		last := priority(t, s, "a", domain.PriorityHigh)
		if _, err := s.UndoAt(ctx, "c1", first); !errors.Is(err, ErrPrecondition) {
			t.Errorf("UndoAt(first) = %v, want ErrPrecondition", err)
		}
		if _, err := s.UndoAt(ctx, "c1", last); err != nil {
			t.Fatal(err)
		}
		assertTasks(t, s, store, before)
	})

	t.Run("a redone step is named by the redo's revision", func(t *testing.T) {
		store := newMemStore(open("a"))
		s := newService(t, store)
		before := maps.Clone(store.tasks)
		r := del(t, s, "a")
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		redo, err := s.Redo(ctx, "c1")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.UndoAt(ctx, "c1", r); !errors.Is(err, ErrPrecondition) {
			t.Errorf("UndoAt(delete's revision) = %v, want ErrPrecondition", err)
		}
		if _, err := s.UndoAt(ctx, "c1", redo.Revision); err != nil {
			t.Fatal(err)
		}
		assertTasks(t, s, store, before)
	})

	t.Run("a step dropped by a remote change fails", func(t *testing.T) {
		store := newMemStore(open("a"), open("b"))
		s := newService(t, store)
		priority(t, s, "a", domain.PriorityHigh)
		r := del(t, s, "b")
		s.mu.Lock()
		s.history.drop([]EntityRef{{Entity: domain.EntityTask, ID: "b"}})
		s.mu.Unlock()
		before := maps.Clone(store.tasks)
		if _, err := s.UndoAt(ctx, "c1", r); !errors.Is(err, ErrPrecondition) {
			t.Fatalf("UndoAt = %v, want ErrPrecondition", err)
		}
		assertTasks(t, s, store, before)
	})
}
