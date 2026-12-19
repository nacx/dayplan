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
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

var (
	daily   = domain.Rule{Cadence: domain.CadenceDaily}
	every3  = domain.Rule{Cadence: domain.CadenceEveryNDays, N: 3}
	mondays = domain.Rule{Cadence: domain.CadenceWeekly, Weekdays: 1 << time.Monday}
)

// Client-sent series IDs must be canonical UUIDs.
const (
	usedSeries  domain.ID = "0193a5b0-0000-7000-8000-0000000000e1" // series ID of srPast, which has no row
	freshSeries domain.ID = "0193a5b0-0000-7000-8000-0000000000e2"
)

// Tasks of the series fixture: srOpen is the open occurrence of series "s1" (daily, anchored
// yesterday) on tomorrow, srDone a completed past occurrence of it, srPlain a plain task and
// srPast a completed task whose series (usedSeries) was stopped.
const (
	srOpen  domain.ID = "open"
	srDone  domain.ID = "done"
	srPlain domain.ID = "plain"
	srPast  domain.ID = "past"
)

var srSeries = domain.Series{ID: "s1", Rule: daily, Anchor: today.AddDays(-1), Open: srOpen}

// seriesFixture returns a service over the series fixture, and its store.
func seriesFixture(t *testing.T) (*Service, *memStore) {
	t.Helper()
	store := newMemStore(
		domain.Task{ID: srDone, Day: today.AddDays(-1), Rank: "V", SeriesID: "s1", Phase: domain.PhaseDone, CompletedAt: now.AddDate(0, 0, -1)},
		domain.Task{ID: srOpen, Day: today.AddDays(1), Rank: "V", SeriesID: "s1"},
		domain.Task{ID: srPlain, Day: today, Rank: "V"},
		domain.Task{ID: srPast, Day: today, Rank: "l", SeriesID: usedSeries, Phase: domain.PhaseDone, CompletedAt: now},
	)
	store.series[srSeries.ID] = srSeries
	return newService(t, store), store
}

// assertSeries checks both the in-memory index of s and store hold exactly want.
func assertSeries(t *testing.T, s *Service, store *memStore, want ...domain.Series) {
	t.Helper()
	wantMap := map[domain.ID]domain.Series{}
	for _, ser := range want {
		wantMap[ser.ID] = ser
	}
	if !maps.Equal(store.series, wantMap) {
		t.Errorf("stored series = %+v, want %+v", store.series, wantMap)
	}
	if !maps.Equal(s.series.byID, wantMap) {
		t.Errorf("in-memory series = %+v, want %+v", s.series.byID, wantMap)
	}
}

func TestSetRecurrenceNewSeries(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srPlain, Rule: mondays})
	if err != nil {
		t.Fatal(err)
	}
	created := domain.Series{ID: "t001", Rule: mondays, Anchor: today, Open: srPlain}
	if res.Task.SeriesID != created.ID || res.Task.Day != today || res.Task.UpdatedAt != now || res.Revision != 1 {
		t.Errorf("result task = %+v at revision %d, want it in series t001 on today at revision 1", res.Task, res.Revision)
	}
	assertSeries(t, s, store, srSeries, created)
	if got := store.tasks[srPlain].SeriesID; got != created.ID {
		t.Errorf("stored series id = %q, want %q", got, created.ID)
	}
	ev := <-events
	if !slices.Equal(ids(ev.Upserted), []domain.ID{srPlain}) || !slices.Equal(ev.Series, []domain.Series{created}) ||
		len(ev.RemovedSeries) != 0 {
		t.Errorf("event = %+v, want the task and the new series", ev)
	}
	if !slices.Equal(res.Change.Series, ev.Series) {
		t.Errorf("result change series = %+v, want %+v", res.Change.Series, ev.Series)
	}

	// Undo removes the row and the task's series id; redo brings both back with the same id.
	ev, err = s.Undo(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	assertSeries(t, s, store, srSeries)
	if got := s.tasks[srPlain].SeriesID; got != "" {
		t.Errorf("after undo: series id = %q, want none", got)
	}
	if !slices.Equal(ev.RemovedSeries, []domain.ID{created.ID}) || len(ev.Series) != 0 {
		t.Errorf("undo event = %+v, want series t001 removed", ev)
	}
	ev, err = s.Redo(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	assertSeries(t, s, store, srSeries, created)
	if !slices.Equal(ev.Series, []domain.Series{created}) || len(ev.RemovedSeries) != 0 {
		t.Errorf("redo event = %+v, want series t001", ev)
	}
}

func TestSetRecurrenceClientChosenID(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	res, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srPlain, Rule: daily, SeriesID: freshSeries})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.SeriesID != freshSeries {
		t.Errorf("series id = %q, want the client's %q", res.Task.SeriesID, freshSeries)
	}
	assertSeries(t, s, store, srSeries, domain.Series{ID: freshSeries, Rule: daily, Anchor: today, Open: srPlain})

	// Ignored when the task's series is already active: the rule changes, the series stays.
	res, err = s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srPlain, Rule: every3, SeriesID: "0193a5b0-0000-7000-8000-0000000000e3"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.SeriesID != freshSeries {
		t.Errorf("series id after a change = %q, want %q", res.Task.SeriesID, freshSeries)
	}
}

func TestSetRecurrenceSameRuleIsNoOp(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	events := s.Subscribe(ctx)
	<-events                                         // baseline
	for _, id := range []domain.ID{srOpen, srDone} { // from any task of the series
		res, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: id, Rule: daily})
		if err != nil {
			t.Fatal(err)
		}
		if res.Revision != 0 || len(res.Change.Upserted) != 0 || len(res.Change.Series) != 0 {
			t.Errorf("SetRecurrence(%s) = %+v, want a no-op at revision 0", id, res)
		}
	}
	assertNoEvent(t, events)
	assertSeries(t, s, store, srSeries)
	if h := s.history.get("c1"); h != nil && len(h.undo) != 0 {
		t.Errorf("a no-op recorded %d steps", len(h.undo))
	}
}

func TestSetRecurrenceChangeResetsAnchor(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	tasks := maps.Clone(store.tasks)
	events := s.Subscribe(ctx)
	<-events // baseline

	// Changed from a past occurrence: the anchor moves to the open occurrence's day.
	res, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srDone, Rule: every3})
	if err != nil {
		t.Fatal(err)
	}
	changed := domain.Series{ID: "s1", Rule: every3, Anchor: today.AddDays(1), Open: srOpen}
	assertSeries(t, s, store, changed)
	assertTasks(t, s, store, tasks)
	if res.Task != tasks[srDone] || res.Revision != 1 {
		t.Errorf("result = %+v, want the unchanged task at revision 1", res)
	}
	ev := <-events
	if len(ev.Upserted) != 0 || !slices.Equal(ev.Series, []domain.Series{changed}) {
		t.Errorf("event = %+v, want only the changed series", ev)
	}

	ev, err = s.Undo(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	assertSeries(t, s, store, srSeries)
	if len(ev.Upserted) != 0 || !slices.Equal(ev.Series, []domain.Series{srSeries}) {
		t.Errorf("undo event = %+v, want only the series as before", ev)
	}
}

func TestSetRecurrenceDoneTaskInActiveSeries(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srDone, Rule: mondays}); err != nil {
		t.Fatalf("changing the rule from a completed occurrence: %v", err)
	}
	assertSeries(t, s, store, domain.Series{ID: "s1", Rule: mondays, Anchor: today.AddDays(1), Open: srOpen})
}

func TestSetRecurrenceFails(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	sub := domain.Task{ID: "sub", ParentID: srPlain, Day: today, Rank: "V"}
	store.tasks[sub.ID] = sub
	s.put(sub)
	// A loaded task's series id counts as used although its series has no row.
	tests := []struct {
		name  string
		cmd   SetRecurrence
		want  error
		cause string // in the error text, so the case fails for the rule under test
	}{
		{"no client", SetRecurrence{ID: srPlain, Rule: daily}, ErrInvalid, "client"},
		{"invalid rule", SetRecurrence{Client: "c1", ID: srPlain, Rule: domain.Rule{Cadence: domain.CadenceEveryNDays}}, ErrInvalid, "rule"},
		{"invalid rule on a repeating task", SetRecurrence{Client: "c1", ID: srOpen, Rule: domain.Rule{Cadence: domain.CadenceWeekly}}, ErrInvalid, "rule"},
		{"series id not a canonical UUID", SetRecurrence{Client: "c1", ID: srPlain, Rule: daily, SeriesID: "S1"}, ErrInvalid, "series id"},
		{"unknown task", SetRecurrence{Client: "c1", ID: "nope", Rule: daily}, ErrNotFound, "nope"},
		{"subtask", SetRecurrence{Client: "c1", ID: sub.ID, Rule: daily}, ErrPrecondition, "subtask"},
		{"done task of a stopped series", SetRecurrence{Client: "c1", ID: srPast, Rule: daily}, ErrPrecondition, "done"},
		{"series id of a stopped series", SetRecurrence{Client: "c1", ID: srPlain, Rule: daily, SeriesID: usedSeries}, ErrConflict, string(usedSeries)},
	}
	tasks := maps.Clone(store.tasks)
	for _, tt := range tests {
		_, err := s.SetRecurrence(ctx, tt.cmd)
		if !errors.Is(err, tt.want) || !strings.Contains(err.Error(), tt.cause) {
			t.Errorf("%s: err = %v, want %v mentioning %q", tt.name, err, tt.want, tt.cause)
		}
	}
	// The ID of an active series, as a canonical UUID.
	active := domain.Series{ID: freshSeries, Rule: daily, Anchor: today, Open: srPlain}
	store.series[active.ID] = active
	s.series.set(active)
	if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: sub.ID, Rule: daily, SeriesID: freshSeries}); !errors.Is(err, ErrPrecondition) {
		t.Errorf("subtask with a used id: err = %v, want ErrPrecondition", err)
	}
	other := domain.Task{ID: "other", Day: today, Rank: "z"}
	store.tasks[other.ID] = other
	s.put(other)
	tasks[other.ID] = other
	if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: other.ID, Rule: daily, SeriesID: freshSeries}); !errors.Is(err, ErrConflict) {
		t.Errorf("series id of an active series: err = %v, want ErrConflict", err)
	}
	assertTasks(t, s, store, tasks)
	assertSeries(t, s, store, srSeries, active)
	if s.revision != 0 {
		t.Errorf("revision = %d, want 0", s.revision)
	}
}

func TestSetRecurrenceStoreFailure(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	store.err = errors.New("disk full")
	for _, cmd := range []SetRecurrence{
		{Client: "c1", ID: srPlain, Rule: daily},
		{Client: "c1", ID: srOpen, Rule: every3},
	} {
		if _, err := s.SetRecurrence(ctx, cmd); err == nil {
			t.Errorf("SetRecurrence(%s) succeeded, want the store error", cmd.ID)
		}
	}
	if _, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: srOpen}); err == nil {
		t.Error("StopRecurrence succeeded, want the store error")
	}
	assertSeries(t, s, store, srSeries)
	if s.tasks[srPlain].SeriesID != "" || s.series.isUsed("t001") {
		t.Errorf("a failed set changed memory: task %+v, used t001 %v", s.tasks[srPlain], s.series.isUsed("t001"))
	}
}

func TestStopRecurrence(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	tasks := maps.Clone(store.tasks)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: srDone})
	if err != nil {
		t.Fatal(err)
	}
	if res.Task != tasks[srDone] || res.Revision != 1 || !slices.Equal(res.Change.RemovedSeries, []domain.ID{"s1"}) {
		t.Errorf("result = %+v, want the unchanged task, revision 1 and s1 removed", res)
	}
	assertSeries(t, s, store)
	assertTasks(t, s, store, tasks) // the tasks keep their series id
	ev := <-events
	if len(ev.Upserted) != 0 || len(ev.Series) != 0 || !slices.Equal(ev.RemovedSeries, []domain.ID{"s1"}) {
		t.Errorf("event = %+v, want only s1 removed", ev)
	}
	if !s.series.isUsed("s1") {
		t.Error("a stopped series' id is no longer used")
	}

	// Stopping again, or a plain task, is a no-op.
	for _, id := range []domain.ID{srOpen, srPlain} {
		res, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: id})
		if err != nil {
			t.Fatal(err)
		}
		if res.Revision != 1 || len(res.Change.RemovedSeries) != 0 {
			t.Errorf("StopRecurrence(%s) = %+v, want a no-op at revision 1", id, res)
		}
	}
	assertNoEvent(t, events)

	ev, err = s.Undo(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	assertSeries(t, s, store, srSeries)
	if len(ev.Upserted) != 0 || !slices.Equal(ev.Series, []domain.Series{srSeries}) || len(ev.RemovedSeries) != 0 {
		t.Errorf("undo event = %+v, want only s1 back", ev)
	}
}

func TestStopRecurrenceFails(t *testing.T) {
	ctx := context.Background()
	s, _ := seriesFixture(t)
	if _, err := s.StopRecurrence(ctx, StopRecurrence{ID: srOpen}); !errors.Is(err, ErrInvalid) {
		t.Errorf("no client: err = %v, want ErrInvalid", err)
	}
	if _, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown task: err = %v, want ErrNotFound", err)
	}
}

// moveOpen applies, for client, a step that moves the open occurrence of series id to the live
// task open, which joins the series, as a generation does.
func moveOpen(t *testing.T, s *Service, client ClientID, id, open domain.ID) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.series.byID[id]
	moved := cur
	moved.Open = open
	st := seriesChange(id, &cur, &moved)
	task := s.tasks[open]
	joined := task
	joined.SeriesID = id
	st.before = map[domain.ID]*domain.Task{open: &task}
	st.after = map[domain.ID]*domain.Task{open: &joined}
	if _, err := s.apply(context.Background(), client, st, true); err != nil {
		t.Fatal(err)
	}
}

func TestUndoRedoKeepOpen(t *testing.T) {
	ctx := context.Background()
	t.Run("rule change", func(t *testing.T) {
		s, store := seriesFixture(t)
		if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srOpen, Rule: every3}); err != nil {
			t.Fatal(err)
		}
		moveOpen(t, s, "c2", "s1", srPlain)
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		want := srSeries
		want.Open = srPlain
		assertSeries(t, s, store, want)
		if _, err := s.Redo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		want.Rule, want.Anchor = every3, today.AddDays(1)
		assertSeries(t, s, store, want)
	})

	// A first set undone after another client's generation: the row is removed, and the redo
	// restores the open occurrence it had then, not the recorded one (the lastOpen tombstone).
	t.Run("first set", func(t *testing.T) {
		s, store := seriesFixture(t)
		if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srPlain, Rule: daily}); err != nil {
			t.Fatal(err)
		}
		moveOpen(t, s, "c2", "t001", srOpen)
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		assertSeries(t, s, store, srSeries)
		if _, err := s.Redo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		assertSeries(t, s, store, srSeries, domain.Series{ID: "t001", Rule: daily, Anchor: today, Open: srOpen})
	})

	t.Run("stop", func(t *testing.T) {
		s, store := seriesFixture(t)
		moveOpen(t, s, "c2", "s1", srPlain)
		if _, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: srOpen}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		want := srSeries
		want.Open = srPlain
		assertSeries(t, s, store, want)
	})

	// A step that moves the open pointer itself restores it as recorded.
	t.Run("generation step", func(t *testing.T) {
		s, store := seriesFixture(t)
		moveOpen(t, s, "c1", "s1", srPlain)
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		assertSeries(t, s, store, srSeries)
	})
}

func TestSnapshotSeries(t *testing.T) {
	ctx := context.Background()
	_, store := seriesFixture(t)
	// A related task (other day) of a second series, linked to the plain task.
	rel := domain.Task{ID: "rel", Day: today.AddDays(5), Rank: "V", SeriesID: "s2"}
	s2 := domain.Series{ID: "s2", Rule: every3, Anchor: rel.Day, Open: rel.ID}
	store.tasks[rel.ID], store.series[s2.ID] = rel, s2
	store.links[domain.PairOf(srPlain, rel.ID)] = domain.Link{Prereq: rel.ID, Dependent: srPlain, Kind: domain.LinkBlocks}
	s, err := New(ctx, store, testutil.Fixed(now))
	if err != nil {
		t.Fatal(err)
	}
	snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	// Today shows plain and past (a stopped series), and carries no s1 task (open is tomorrow).
	if !slices.Equal(snap.Series, []domain.Series{s2}) {
		t.Errorf("today's series = %+v, want only s2 (of the related task)", snap.Series)
	}
	snap, err = s.Snapshot(ctx, SnapshotQuery{From: today.AddDays(-1), To: today.AddDays(1)})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(snap.Series, []domain.Series{srSeries, s2}) {
		t.Errorf("series = %+v, want s1 once and s2", snap.Series)
	}
}

func TestNewLoadsSeries(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: srPlain, Rule: mondays}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := New(ctx, store, testutil.Fixed(now))
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(reloaded.series.byID, s.series.byID) {
		t.Errorf("reloaded series = %+v, want %+v", reloaded.series.byID, s.series.byID)
	}
	for _, id := range []domain.ID{"s1", "t001", usedSeries} {
		if !reloaded.series.isUsed(id) {
			t.Errorf("reloaded: series id %q not used", id)
		}
	}
}

// The IDs generate derives for the generate fixture: the next occurrence of srOpen in s1 and
// the copies of its subtasks k1 and k2 (docs/adr/0029-sync-model.md).
var (
	gen1   = domain.OccurrenceID("s1", srOpen)
	gen1k1 = domain.SubtaskOccurrenceID(gen1, "k1")
	gen1k2 = domain.SubtaskOccurrenceID(gen1, "k2")
)

// generateFixture returns a service over the series fixture where srOpen has two subtasks (k1,
// then the done k2) and a plain task sits on the next occurrence's day (today + 2), and its store.
func generateFixture(t *testing.T) (*Service, *memStore) {
	t.Helper()
	_, store := seriesFixture(t) // a fresh service below loads the added tasks
	for _, task := range []domain.Task{
		{ID: "k1", ParentID: srOpen, Day: today.AddDays(1), Rank: "V", Title: "first", Notes: "n", Priority: domain.PriorityHigh},
		{ID: "k2", ParentID: srOpen, Day: today.AddDays(1), Rank: "l", Title: "second", Phase: domain.PhaseDone, CompletedAt: now},
		{ID: "later", Day: today.AddDays(2), Rank: "V"},
	} {
		store.tasks[task.ID] = task
	}
	open := store.tasks[srOpen]
	open.Title, open.Notes, open.Priority, open.PostponeCount = "water plants", "balcony", domain.PriorityLow, 2
	store.tasks[srOpen] = open
	return newService(t, store), store
}

// wantGenerated checks that the next occurrence of srOpen (gen1, with copies gen1k1 of k1 and
// gen1k2 of k2) exists on today + 2, last on its day, as a reopened copy, and that series s1 points at it.
func wantGenerated(t *testing.T, s *Service, store *memStore) {
	t.Helper()
	day := today.AddDays(2)
	want := map[domain.ID]domain.Task{
		gen1:   {ID: gen1, Day: day, Title: "water plants", Notes: "balcony", Priority: domain.PriorityLow, SeriesID: "s1", CreatedAt: now, UpdatedAt: now},
		gen1k1: {ID: gen1k1, ParentID: gen1, Day: day, Rank: "V", Title: "first", Notes: "n", Priority: domain.PriorityHigh, CreatedAt: now, UpdatedAt: now},
		gen1k2: {ID: gen1k2, ParentID: gen1, Day: day, Rank: "l", Title: "second", CreatedAt: now, UpdatedAt: now},
	}
	for id, w := range want {
		got := s.tasks[id]
		if id == gen1 {
			if got.Rank <= s.tasks["later"].Rank {
				t.Errorf("next occurrence rank %q is not after %q (last on its day)", got.Rank, s.tasks["later"].Rank)
			}
			w.Rank = got.Rank
		}
		if got != w || store.tasks[id] != w {
			t.Errorf("task %s = %+v (stored %+v), want %+v", id, got, store.tasks[id], w)
		}
	}
	moved := srSeries
	moved.Open = gen1
	assertSeries(t, s, store, moved)
}

func TestCompleteGeneratesNextOccurrence(t *testing.T) {
	ctx := context.Background()
	s, store := generateFixture(t)
	events := s.Subscribe(ctx)
	<-events // baseline

	res, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Task.Done() || res.Revision != 1 {
		t.Errorf("result = %+v, want the done task at revision 1", res)
	}
	wantGenerated(t, s, store)
	moved := srSeries
	moved.Open = gen1
	ev := <-events
	wantIDs := slices.Sorted(slices.Values([]domain.ID{"k1", srOpen, gen1, gen1k1, gen1k2})) // k2 was done already: unchanged
	if !slices.Equal(ids(ev.Upserted), wantIDs) || !slices.Equal(ev.Series, []domain.Series{moved}) || len(ev.Removed) != 0 {
		t.Errorf("event = %+v, want %v and series s1", ev, wantIDs)
	}
	if !slices.Equal(res.Series, []domain.Series{moved}) || !slices.Equal(ids(res.Change.Upserted), wantIDs) {
		t.Errorf("result series = %+v, change = %v, want s1 and %v", res.Series, ids(res.Change.Upserted), wantIDs)
	}

	// Undo removes the occurrence and its subtasks and restores the open pointer; redo brings them
	// back with the same ids.
	before := maps.Clone(store.tasks)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []domain.ID{gen1, gen1k1, gen1k2} {
		if _, ok := s.tasks[id]; ok {
			t.Errorf("after undo: %s is still live", id)
		}
	}
	if s.tasks[srOpen].Done() {
		t.Error("after undo: the open occurrence is still done")
	}
	assertSeries(t, s, store, srSeries)
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
	assertSeries(t, s, store, moved)
}

// The status picker's Done is a completion: SetPhase(PhaseDone) on the open occurrence generates
// the next one like CompleteTask, while a waiting status is open and generates nothing.
func TestSetPhaseGeneratesOnlyOnDone(t *testing.T) {
	ctx := context.Background()
	s, store := generateFixture(t)
	for _, p := range []domain.Phase{domain.PhaseWaitingFeedback, domain.PhaseWaitingReview, domain.PhaseFollowUp, domain.PhaseDoing} {
		res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: srOpen, Phase: p})
		if err != nil {
			t.Fatal(err)
		}
		if res.Task.Done() || len(res.Change.Upserted) != 1 {
			t.Errorf("phase %d: result = %+v, want only the open task changed", p, res)
		}
		if _, ok := s.tasks[gen1]; ok {
			t.Fatalf("phase %d generated an occurrence", p)
		}
		assertSeries(t, s, store, srSeries)
	}

	res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: srOpen, Phase: domain.PhaseDone})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Task.Done() {
		t.Errorf("result = %+v, want the done task", res)
	}
	wantGenerated(t, s, store)
	moved := srSeries
	moved.Open = gen1
	if !slices.Equal(res.Series, []domain.Series{moved}) || !slices.Contains(ids(res.Change.Upserted), gen1) {
		t.Errorf("result series = %+v, change = %v, want s1 and t001", res.Series, ids(res.Change.Upserted))
	}

	// Leaving Done is a reopen: nothing more is generated.
	if _, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: srOpen, Phase: domain.PhaseWaitingReview}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.tasks[domain.OccurrenceID("s1", gen1)]; ok {
		t.Error("reopening generated another occurrence")
	}
}

// One completion rule: SetPhase(Done) with a note still generates the next occurrence, which
// doesn't copy the note.
func TestSetPhaseDoneWithNoteGenerates(t *testing.T) {
	ctx := context.Background()
	s, store := generateFixture(t)
	note := "watered"

	res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: srOpen, Phase: domain.PhaseDone, Note: &note})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Task.Done() || res.Task.StatusNote != note {
		t.Errorf("result = %+v, want the done task with its note", res.Task)
	}
	wantGenerated(t, s, store)
}

func TestDeleteGeneratesNextOccurrence(t *testing.T) {
	ctx := context.Background()
	s, store := generateFixture(t)
	before := maps.Clone(store.tasks)

	ev, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: srOpen})
	if err != nil {
		t.Fatal(err)
	}
	wantGenerated(t, s, store)
	moved := srSeries
	moved.Open = gen1
	if !slices.Equal(ev.Removed, []domain.ID{"k1", "k2", srOpen}) || !slices.Equal(ids(ev.Upserted), slices.Sorted(slices.Values([]domain.ID{gen1, gen1k1, gen1k2}))) ||
		!slices.Equal(ev.Series, []domain.Series{moved}) {
		t.Errorf("event = %+v, want the occurrence and its subtasks removed, the next one upserted with s1", ev)
	}

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
	assertSeries(t, s, store, srSeries)
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	wantGenerated(t, s, store)
}

// Only the top-level open occurrence of an active series generates; undo and redo replay the
// recorded step and never generate.
func TestGenerateOnlyFromTheOpenOccurrence(t *testing.T) {
	ctx := context.Background()
	s, store := seriesFixture(t)
	count := func() int {
		n := 0
		for _, task := range s.tasks {
			if task.SeriesID == "s1" {
				n++
			}
		}
		return n
	}

	// A no-op complete still reports the task's series.
	res, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srDone})
	if err != nil {
		t.Fatal(err)
	}
	if res.Revision != 0 || !slices.Equal(res.Series, []domain.Series{srSeries}) {
		t.Errorf("no-op complete = %+v, want revision 0 with series s1", res)
	}

	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatal(err)
	}
	if count() != 3 {
		t.Fatalf("after completing the open occurrence: %d tasks in s1, want 3", count())
	}
	for range 2 {
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Redo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
	}
	if count() != 3 {
		t.Errorf("after undo and redo: %d tasks in s1, want 3 (no generation)", count())
	}

	// srOpen is no longer the open occurrence: uncompleting it leaves gen1, and completing or
	// deleting it, or deleting srDone, generates nothing.
	for _, do := range []func() error{
		func() error { _, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: srOpen}); return err },
		func() error { _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); return err },
		func() error { _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: srDone}); return err },
		func() error { _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srPlain}); return err },
	} {
		if err := do(); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := s.tasks[gen1]; !ok || count() != 2 {
		t.Errorf("t001 live = %v, %d live tasks in s1, want t001 and srOpen only", ok, count())
	}
	moved := srSeries
	moved.Open = gen1
	assertSeries(t, s, store, moved)

	// A stopped series generates nothing.
	if _, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: gen1}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: gen1}); err != nil {
		t.Fatal(err)
	}
	if count() != 2 {
		t.Errorf("after completing in a stopped series: %d tasks in s1, want 2", count())
	}
}

// Completing or deleting the open occurrence of a series with no cadence day left by
// domain.LastDay succeeds and generates nothing: the series stays as it is.
func TestGenerateStopsAtLastDay(t *testing.T) {
	ctx := context.Background()
	last := domain.LastDay
	monthly15 := domain.Rule{Cadence: domain.CadenceMonthly, DayOfMonth: 15}
	tests := []struct {
		name   string
		rule   domain.Rule
		anchor domain.Day
	}{
		{"daily", daily, last},
		{"monthly", monthly15, last},
		{"every 3 days", every3, last},
	}
	commands := []struct {
		name string
		do   func(s *Service) error
	}{
		{"complete", func(s *Service) error {
			_, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "end"})
			return err
		}},
		{"delete", func(s *Service) error {
			_, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "end"})
			return err
		}},
	}
	for _, tt := range tests {
		for _, cmd := range commands {
			t.Run(tt.name+", "+cmd.name, func(t *testing.T) {
				store := newMemStore(domain.Task{ID: "end", Day: last, Rank: "V", SeriesID: "s1"})
				ser := domain.Series{ID: "s1", Rule: tt.rule, Anchor: tt.anchor, Open: "end"}
				store.series[ser.ID] = ser
				s := newService(t, store)
				if err := cmd.do(s); err != nil {
					t.Fatal(err)
				}
				for id := range store.tasks {
					if id != "end" {
						t.Errorf("task %s was generated, want none after %s", id, last)
					}
				}
				assertSeries(t, s, store, ser)
			})
		}
	}
}

// insertLog is a memStore that records the order of each Apply's inserts.
type insertLog struct {
	*memStore
	inserts [][]domain.ID
}

func (l *insertLog) Apply(ctx context.Context, m Mutation) (Stamps, error) {
	l.inserts = append(l.inserts, ids(m.Insert))
	return l.memStore.Apply(ctx, m)
}

// A generated occurrence is inserted before its copied subtasks even when their ids sort first
// (parent_id is a foreign key in the SQLite store).
func TestGenerateInsertsParentFirst(t *testing.T) {
	ctx := context.Background()
	_, mem := generateFixture(t)
	// A live task holds the derived ID, so the occurrence falls back to a random ID ("z9") that
	// sorts after its copies' IDs, which are derived from it.
	mem.tasks[gen1] = domain.Task{ID: gen1, Day: today, Rank: "a"}
	store := &insertLog{memStore: mem}
	s, err := New(ctx, store, testutil.Fixed(now))
	if err != nil {
		t.Fatal(err)
	}
	s.newID = func() domain.ID { return "z9" }
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatal(err)
	}
	copies := slices.Sorted(slices.Values([]domain.ID{domain.SubtaskOccurrenceID("z9", "k1"), domain.SubtaskOccurrenceID("z9", "k2")}))
	if want := [][]domain.ID{append([]domain.ID{"z9"}, copies...)}; !slices.EqualFunc(store.inserts, want, slices.Equal) {
		t.Errorf("inserts = %v, want %v", store.inserts, want)
	}
}

// Generated tasks get the IDs derived from their series and occurrence (docs/adr/0029-sync-model.md),
// which match an independent UUIDv5 implementation.
func TestGenerateDerivesIDs(t *testing.T) {
	ns := uuid.MustParse("1a98b967-57f6-4df1-b6b2-bd93aab4e351")
	if want := domain.ID(uuid.NewSHA1(ns, []byte("occurrence/s1/"+string(srOpen))).String()); gen1 != want {
		t.Errorf("occurrence ID = %s, want %s", gen1, want)
	}
	if want := domain.ID(uuid.NewSHA1(ns, []byte("subtask/"+string(gen1)+"/k1")).String()); gen1k1 != want {
		t.Errorf("subtask ID = %s, want %s", gen1k1, want)
	}
}

// A live task that holds a derived ID is never touched: the generated task gets a random ID
// instead, the occurrence and each copy on its own.
func TestGenerateFallsBackOnLiveClash(t *testing.T) {
	ctx := context.Background()
	t.Run("occurrence", func(t *testing.T) {
		_, store := generateFixture(t)
		clash := domain.Task{ID: gen1, Day: today, Rank: "a", Title: "unrelated"}
		store.tasks[gen1] = clash
		s := newService(t, store)
		s.newID = func() domain.ID { return "random" }
		if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
			t.Fatal(err)
		}
		if s.tasks[gen1] != clash || store.tasks[gen1] != clash {
			t.Errorf("live task = %+v, want it untouched", s.tasks[gen1])
		}
		if ser, _ := s.series.active("s1"); ser.Open != "random" {
			t.Errorf("open occurrence = %s, want the fallback ID", ser.Open)
		}
		if got := s.tasks[domain.SubtaskOccurrenceID("random", "k1")]; got.ParentID != "random" {
			t.Errorf("copy of k1 = %+v, want it derived from the fallback ID", got)
		}
	})
	t.Run("subtask", func(t *testing.T) {
		_, store := generateFixture(t)
		clash := domain.Task{ID: gen1k1, Day: today, Rank: "a", Title: "unrelated"}
		store.tasks[gen1k1] = clash
		s := newService(t, store)
		s.newID = func() domain.ID { return "random" }
		if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
			t.Fatal(err)
		}
		if s.tasks[gen1k1] != clash {
			t.Errorf("live task = %+v, want it untouched", s.tasks[gen1k1])
		}
		if got := s.tasks["random"]; got.ParentID != gen1 || got.Title != "first" {
			t.Errorf("copy of k1 = %+v, want the fallback ID under %s", got, gen1)
		}
		if got := s.tasks[gen1k2]; got.ParentID != gen1 {
			t.Errorf("copy of k2 = %+v, want its derived ID", got)
		}
	})
}

// Undoing a generation and then generating again brings the same occurrence back under its
// derived ID, copied afresh from the open occurrence (title, subtasks, day) but with its first
// creation time; a subtask the open occurrence no longer has stays deleted. The deleted index
// survives a restart, and undo and redo of the revive behave like any generation.
func TestGenerateRevivesAfterUndo(t *testing.T) {
	ctx := context.Background()
	s, store := generateFixture(t)
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if s.deleted[gen1] != now || s.deleted[gen1k1] != now {
		t.Fatalf("deleted index = %v, want %s and %s at %s", s.deleted, gen1, gen1k1, now)
	}
	// A client can't take the deleted occurrence's ID.
	_, err := s.AddTask(ctx, AddTask{Client: "c1", ID: gen1, Title: "x"})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("AddTask with the deleted occurrence's ID: err = %v, want ErrConflict", err)
	}

	// Two days later, after a restart, the open occurrence has a new title and no k1.
	later := now.Add(48 * time.Hour)
	s, err = New(ctx, store, testutil.Fixed(later))
	if err != nil {
		t.Fatal(err)
	}
	if s.deleted[gen1] != now {
		t.Fatalf("reloaded deleted index = %v, want %s", s.deleted, gen1)
	}
	title := "water all plants"
	if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: srOpen, Title: &title}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: "k1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatal(err)
	}
	next, ok := s.tasks[gen1]
	day := domain.DayOf(later).AddDays(1)
	if !ok || next.Title != "water all plants" || next.Day != day || !next.CreatedAt.Equal(now) ||
		!next.UpdatedAt.Equal(later) || next.Done() || store.tasks[gen1] != next {
		t.Errorf("revived occurrence = %+v (stored %+v), want it live on %s, retitled, created at %s", next, store.tasks[gen1], day, now)
	}
	if copied := s.tasks[gen1k2]; copied.ParentID != gen1 || !copied.CreatedAt.Equal(now) {
		t.Errorf("revived copy of k2 = %+v, want it under %s, created at %s", copied, gen1, now)
	}
	if _, live := s.tasks[gen1k1]; live {
		t.Errorf("the copy of the deleted k1 came back")
	}
	if _, ok := s.deleted[gen1]; ok {
		t.Errorf("deleted index still holds the revived %s", gen1)
	}
	moved := srSeries
	moved.Open = gen1
	assertSeries(t, s, store, moved)

	revived := maps.Clone(store.tasks)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, live := s.tasks[gen1]; live || !s.deleted[gen1].Equal(now) {
		t.Errorf("after undo: %s live %v, deleted at creation %s, want deleted with %s", gen1, live, s.deleted[gen1], now)
	}
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, revived)
	assertSeries(t, s, store, moved)
}

// A revived occurrence may still have a stored link on a pair generation copies a link to (made
// while it was live): the copy replaces it, and undo restores it.
func TestGenerateReviveRestoresStoredLinkOnUndo(t *testing.T) {
	ctx := context.Background()
	_, store := generateFixture(t)
	store.deleted[gen1] = domain.Task{ID: gen1, Day: today, Rank: "a", SeriesID: "s1", CreatedAt: now.Add(-time.Hour)}
	blocks := domain.Link{Prereq: srPlain, Dependent: srOpen, Kind: domain.LinkBlocks}
	old := domain.Link{Prereq: gen1, Dependent: srPlain, Kind: domain.LinkDependsOn}
	store.links[blocks.Pair()], store.links[old.Pair()] = blocks, old
	s := newService(t, store)

	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatal(err)
	}
	copied := domain.Link{Prereq: srPlain, Dependent: gen1, Kind: domain.LinkBlocks}
	assertLinks(t, s, store, blocks, copied)
	if !s.tasks[gen1].CreatedAt.Equal(now.Add(-time.Hour)) {
		t.Errorf("revived occurrence created at %s, want %s", s.tasks[gen1].CreatedAt, now.Add(-time.Hour))
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertLinks(t, s, store, blocks, old)
}

// The next occurrence copies the live links the open occurrence is blocked by or depends on; the
// links where it is the prerequisite, its subtasks' links and links to deleted tasks stay. Undo
// removes the copies and redo brings them back.
func TestGenerateCopiesOutgoingLinks(t *testing.T) {
	ctx := context.Background()
	_, store := generateFixture(t)
	links := []domain.Link{
		{Prereq: srPlain, Dependent: srOpen, Kind: domain.LinkBlocks},    // copied
		{Prereq: "later", Dependent: srOpen, Kind: domain.LinkDependsOn}, // copied
		{Prereq: srOpen, Dependent: srDone, Kind: domain.LinkBlocks},     // srOpen is the prerequisite
		{Prereq: "later", Dependent: "k1", Kind: domain.LinkBlocks},      // a subtask's link
		{Prereq: "gone", Dependent: srOpen, Kind: domain.LinkBlocks},     // not live
	}
	for _, l := range links {
		store.links[l.Pair()] = l
	}
	s := newService(t, store)
	events := s.Subscribe(ctx)
	<-events // baseline

	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatal(err)
	}
	copied := append(slices.Clone(links),
		domain.Link{Prereq: srPlain, Dependent: gen1, Kind: domain.LinkBlocks},
		domain.Link{Prereq: "later", Dependent: gen1, Kind: domain.LinkDependsOn},
	)
	assertLinks(t, s, store, copied...)
	ev := <-events
	if got := ids(ev.Upserted); !slices.Contains(got, srPlain) || !slices.Contains(got, "later") {
		t.Errorf("event upserted = %v, want the copied links' prerequisites", got)
	}
	want := Relations{Links: []LinkRef{{Other: srPlain, Role: domain.RoleBlockedBy}, {Other: "later", Role: domain.RoleDependsOn}}, Blocked: true}
	if got := ev.Relations[gen1]; !equalRelations(got, want) {
		t.Errorf("next occurrence relations = %+v, want %+v", got, want)
	}

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertLinks(t, s, store, links...)
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertLinks(t, s, store, copied...)
}

// nestFixture returns a service over a plain parent uid(1), the open occurrence uid(2) and a past
// occurrence uid(3) of the active series "s9", and uid(4), a task of a stopped series.
func nestFixture(t *testing.T) (*Service, *memStore) {
	t.Helper()
	store := newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "V"},
		domain.Task{ID: uid(2), Day: today, Rank: "l", SeriesID: "s9"},
		domain.Task{ID: uid(3), Day: today, Rank: "a", SeriesID: "s9", Phase: domain.PhaseDone, CompletedAt: now},
		domain.Task{ID: uid(4), Day: today, Rank: "q", SeriesID: "stopped"},
	)
	store.series["s9"] = domain.Series{ID: "s9", Rule: daily, Anchor: today, Open: uid(2)}
	return newService(t, store), store
}

func TestSeriesTasksCannotBeNested(t *testing.T) {
	ctx := context.Background()
	s, store := nestFixture(t)
	parent := uid(1)
	tests := []struct {
		name string
		do   func() error
	}{
		{"nest the open occurrence", func() error {
			_, err := s.NestTask(ctx, NestTask{Client: "c1", ID: uid(2), Parent: parent})
			return err
		}},
		{"nest a past occurrence", func() error {
			_, err := s.NestTask(ctx, NestTask{Client: "c1", ID: uid(3), Parent: parent})
			return err
		}},
		{"move the open occurrence under a parent", func() error {
			_, err := s.MoveTask(ctx, MoveTask{Client: "c1", ID: uid(2), Parent: &parent})
			return err
		}},
		{"move a past occurrence under a parent", func() error {
			_, err := s.MoveTask(ctx, MoveTask{Client: "c1", ID: uid(3), Parent: &parent})
			return err
		}},
	}
	tasks := maps.Clone(store.tasks)
	for _, tt := range tests {
		if err := tt.do(); !errors.Is(err, ErrPrecondition) || !strings.Contains(err.Error(), "repeating series") {
			t.Errorf("%s: err = %v, want ErrPrecondition about the repeating series", tt.name, err)
		}
	}
	assertTasks(t, s, store, tasks)
	if s.revision != 0 {
		t.Errorf("revision = %d, want 0", s.revision)
	}
	// A task of a stopped series is a plain task.
	if _, err := s.NestTask(ctx, NestTask{Client: "c1", ID: uid(4), Parent: parent}); err != nil {
		t.Errorf("nest a task of a stopped series: %v", err)
	}
}

// Undo and redo fail, keeping the step, when they would leave a series' open occurrence nested
// or deleted, or nest a task of an active series, after another client's change.
func TestUndoRedoChecksSeries(t *testing.T) {
	ctx := context.Background()
	parent, open, past := uid(1), uid(2), uid(3)
	wantFail := func(t *testing.T, what string, err error, cause string) {
		t.Helper()
		if !errors.Is(err, ErrPrecondition) || !strings.Contains(err.Error(), cause) {
			t.Errorf("%s: err = %v, want ErrPrecondition mentioning %q", what, err, cause)
		}
	}
	stop := func(t *testing.T, s *Service) {
		t.Helper()
		if _, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: open}); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("undo a stop after the open occurrence was nested", func(t *testing.T) {
		s, _ := nestFixture(t)
		stop(t, s)
		if _, err := s.NestTask(ctx, NestTask{Client: "c2", ID: open, Parent: parent}); err != nil {
			t.Fatal(err)
		}
		_, err := s.Undo(ctx, "c1")
		wantFail(t, "undo", err, "subtask")
		if _, err := s.Undo(ctx, "c2"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Undo(ctx, "c1"); err != nil { // the step was kept
			t.Errorf("undo after the unnest: %v", err)
		}
	})

	t.Run("undo a stop after the open occurrence was deleted", func(t *testing.T) {
		s, _ := nestFixture(t)
		stop(t, s)
		if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c2", ID: open}); err != nil {
			t.Fatal(err)
		}
		_, err := s.Undo(ctx, "c1")
		wantFail(t, "undo", err, "deleted")
		if _, ok := s.series.active("s9"); ok {
			t.Error("the failed undo brought the series back")
		}
	})

	t.Run("undo a stop after the open occurrence started another series", func(t *testing.T) {
		s, store := nestFixture(t)
		stop(t, s)
		if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c2", ID: open, Rule: every3, SeriesID: freshSeries}); err != nil {
			t.Fatal(err)
		}
		_, err := s.Undo(ctx, "c1")
		wantFail(t, "undo", err, "repeats in series")
		assertSeries(t, s, store, domain.Series{ID: freshSeries, Rule: every3, Anchor: today, Open: open})
		if _, err := s.Undo(ctx, "c2"); err != nil {
			t.Fatal(err)
		}
		// Undoing the set gives open its series id back, so the kept step now applies.
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Errorf("undo after the other series was undone: %v", err)
		}
		assertSeries(t, s, store, domain.Series{ID: "s9", Rule: daily, Anchor: today, Open: open})
	})

	// Another client nests a former member while the series is stopped: bringing the series back
	// would leave a subtask in an active series, so the undo fails and keeps its step.
	t.Run("undo a stop after a past occurrence was nested", func(t *testing.T) {
		s, store := nestFixture(t)
		stop(t, s)
		if _, err := s.NestTask(ctx, NestTask{Client: "c2", ID: past, Parent: parent}); err != nil {
			t.Fatal(err)
		}
		tasks := maps.Clone(store.tasks)
		_, err := s.Undo(ctx, "c1")
		wantFail(t, "undo", err, "is a subtask")
		assertTasks(t, s, store, tasks)
		assertSeries(t, s, store)
		if _, err := s.Undo(ctx, "c2"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Undo(ctx, "c1"); err != nil { // the step was kept
			t.Errorf("undo after the unnest: %v", err)
		}
		assertSeries(t, s, store, domain.Series{ID: "s9", Rule: daily, Anchor: today, Open: open})
	})

	// The same for a redo of a first set: its series generated two occurrences before the undo,
	// and the first of them was nested while the series was gone.
	t.Run("redo a first set after a past occurrence was nested", func(t *testing.T) {
		s, store := nestFixture(t)
		n := 100
		s.newID = func() domain.ID { n++; return uid(n) }
		first := uid(4)
		next1 := domain.OccurrenceID(freshSeries, first)
		next2 := domain.OccurrenceID(freshSeries, next1)
		if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: first, Rule: daily, SeriesID: freshSeries}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []domain.ID{first, next1} {
			if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c2", ID: id}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.NestTask(ctx, NestTask{Client: "c2", ID: next1, Parent: parent}); err != nil {
			t.Fatal(err)
		}
		tasks := maps.Clone(store.tasks)
		_, err := s.Redo(ctx, "c1")
		wantFail(t, "redo", err, "is a subtask")
		assertTasks(t, s, store, tasks)
		if _, ok := s.series.active(freshSeries); ok {
			t.Error("the failed redo brought the series back")
		}
		if _, err := s.Undo(ctx, "c2"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Redo(ctx, "c1"); err != nil { // the step was kept
			t.Errorf("redo after the unnest: %v", err)
		}
		if ser, ok := s.series.active(freshSeries); !ok || ser.Open != next2 {
			t.Errorf("series after the redo = %+v, %v; want it back with open %s", ser, ok, next2)
		}
	})

	t.Run("redo a nest after the series came back", func(t *testing.T) {
		s, store := nestFixture(t)
		stop(t, s)
		if _, err := s.NestTask(ctx, NestTask{Client: "c2", ID: past, Parent: parent}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Undo(ctx, "c2"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		tasks := maps.Clone(store.tasks)
		_, err := s.Redo(ctx, "c2")
		wantFail(t, "redo", err, "repeating series")
		assertTasks(t, s, store, tasks)
	})
}

// AC-26 (occurrence-ids PRAC-1): a deleted successor's stored link (made by another client) that
// closes a Blocks cycle when generation brings it back is unlinked in the same step, so the
// completion succeeds; undo restores it.
func TestGenerateReviveUnlinksCycleClosingLink(t *testing.T) {
	ctx := context.Background()
	_, store := generateFixture(t)
	store.deleted[gen1] = domain.Task{ID: gen1, Day: today, Rank: "a", SeriesID: "s1", CreatedAt: now.Add(-time.Hour)}
	// gen1 blocks later, later blocks plain: plain blocks gen1 (a copy of plain blocks open) closes it.
	stale := domain.Link{Prereq: gen1, Dependent: "later", Kind: domain.LinkBlocks}
	chain := domain.Link{Prereq: "later", Dependent: srPlain, Kind: domain.LinkBlocks}
	blocks := domain.Link{Prereq: srPlain, Dependent: srOpen, Kind: domain.LinkBlocks}
	for _, l := range []domain.Link{stale, chain, blocks} {
		store.links[l.Pair()] = l
	}
	s := newService(t, store)

	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatalf("CompleteTask: %v, want the revive to succeed", err)
	}
	copied := domain.Link{Prereq: srPlain, Dependent: gen1, Kind: domain.LinkBlocks}
	assertLinks(t, s, store, chain, blocks, copied)
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertLinks(t, s, store, stale, chain, blocks)
}

// A revived link that closes no cycle stays, and isn't part of the step.
func TestGenerateReviveKeepsHarmlessLink(t *testing.T) {
	ctx := context.Background()
	_, store := generateFixture(t)
	store.deleted[gen1] = domain.Task{ID: gen1, Day: today, Rank: "a", SeriesID: "s1", CreatedAt: now.Add(-time.Hour)}
	kept := domain.Link{Prereq: gen1, Dependent: "later", Kind: domain.LinkBlocks}
	store.links[kept.Pair()] = kept
	s := newService(t, store)
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: srOpen}); err != nil {
		t.Fatal(err)
	}
	assertLinks(t, s, store, kept)
	h := s.history.getOrCreate("c1")
	if st := h.undo[len(h.undo)-1]; st.linksAfter[kept.Pair()] != nil {
		t.Errorf("the step rewrites the harmless revived link %v", kept)
	}
}
