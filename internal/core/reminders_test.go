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
	"maps"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

func TestWithReminderCheck(t *testing.T) {
	for _, tt := range []struct {
		d, want time.Duration
	}{
		{d: 50 * time.Millisecond, want: 50 * time.Millisecond},
		{d: 0, want: DefaultReminderCheck},
		{d: -time.Second, want: DefaultReminderCheck},
	} {
		s, err := New(context.Background(), newMemStore(), testutil.Fixed(now), WithReminderCheck(tt.d))
		if err != nil {
			t.Fatal(err)
		}
		if s.reminderCheck != tt.want {
			t.Errorf("WithReminderCheck(%v): reminderCheck = %v, want %v", tt.d, s.reminderCheck, tt.want)
		}
	}
}

// remindAt is a valid reminder instant: today (now is 09:30) at h:m UTC.
func remindAt(h, m int) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, time.UTC)
}

// mustSetReminder sets task id's reminder to at for client.
func mustSetReminder(t *testing.T, s *Service, client ClientID, id domain.ID, at time.Time) Result {
	t.Helper()
	res, err := s.SetReminder(context.Background(), SetReminder{Client: client, ID: id, At: at})
	if err != nil {
		t.Fatalf("SetReminder(%s, %v): %v", id, at, err)
	}
	return res
}

// mustDo returns a check for a command answering a ChangeEvent: it fails the test on error.
// Use as mustDo(t, "undo")(s.Undo(ctx, "c1")).
func mustDo(t *testing.T, what string) func(ChangeEvent, error) ChangeEvent {
	return func(ev ChangeEvent, err error) ChangeEvent {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		return ev
	}
}

// mustResult is mustDo for a command answering a Result.
func mustResult(t *testing.T, what string) func(Result, error) Result {
	return func(res Result, err error) Result {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		return res
	}
}

// assertReminders checks that the store and the service hold exactly the stored reminders want
// (by task), whatever their tasks' state.
func assertReminders(t *testing.T, s *Service, store *memStore, want map[domain.ID]time.Time) {
	t.Helper()
	eq := func(got map[domain.ID]domain.Reminder) bool {
		return maps.EqualFunc(got, want, func(r domain.Reminder, at time.Time) bool { return r.At.Equal(at) })
	}
	if !eq(store.reminders) {
		t.Errorf("stored reminders = %v, want %v", store.reminders, want)
	}
	if !eq(s.reminders) {
		t.Errorf("in-memory reminders = %v, want %v", s.reminders, want)
	}
}

// wantActive checks the active reminder of task id as every read path sees it: the relations of
// a Snapshot that covers it (zero when it isn't in the snapshot, as when deleted).
func wantActive(t *testing.T, s *Service, what string, id domain.ID, want time.Time) {
	t.Helper()
	snap, err := s.Snapshot(context.Background(), SnapshotQuery{From: today.AddDays(-7), To: today.AddDays(7)})
	if err != nil {
		t.Fatal(err)
	}
	if got := snap.Relations[id].Reminder; !got.Equal(want) {
		t.Errorf("%s: snapshot reminder of %s = %v, want %v", what, id, got, want)
	}
}

func TestSetReminder(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 1)
	a := uid(1)
	events := s.Subscribe(ctx)
	<-events // baseline

	// Kept to the minute.
	res := mustSetReminder(t, s, "c1", a, remindAt(15, 0).Add(42*time.Second))
	if res.Revision != 1 || !res.Relations.Reminder.Equal(remindAt(15, 0)) || res.Task.ID != a {
		t.Errorf("SetReminder = %+v, want the task with 15:00 at revision 1", res)
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{a: remindAt(15, 0)})
	ev := <-events
	if ev.Revision != 1 || ev.Origin != "c1" || len(ev.Upserted) != 1 || ev.Upserted[0].ID != a ||
		!ev.Relations[a].Reminder.Equal(remindAt(15, 0)) {
		t.Errorf("event = %+v, want a with its reminder at revision 1", ev)
	}
	wantActive(t, s, "set", a, remindAt(15, 0))

	// Replacing it.
	res = mustSetReminder(t, s, "c1", a, remindAt(16, 30))
	if res.Revision != 2 || !res.Relations.Reminder.Equal(remindAt(16, 30)) {
		t.Errorf("replace = %+v, want 16:30 at revision 2", res)
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{a: remindAt(16, 30)})
	<-events

	// The same instant (to the minute, in any location) changes nothing.
	madrid := remindAt(16, 30).Add(20 * time.Second).In(time.FixedZone("CET", 3600))
	res = mustSetReminder(t, s, "c1", a, madrid)
	if res.Revision != 2 || !res.Relations.Reminder.Equal(remindAt(16, 30)) {
		t.Errorf("same instant = %+v, want unchanged at revision 2", res)
	}
	assertNoEvent(t, events)
	if h := s.history.get("c1"); len(h.undo) != 2 {
		t.Errorf("undo has %d steps, want 2 (set, replace)", len(h.undo))
	}

	// The next minute is valid; the task itself never changes.
	res = mustSetReminder(t, s, "c1", a, now.Add(time.Minute))
	if !res.Relations.Reminder.Equal(now.Add(time.Minute)) || res.Task != s.tasks[a] || !res.Task.UpdatedAt.IsZero() {
		t.Errorf("next minute = %+v, want the unchanged task with 09:31", res)
	}
}

func TestSetReminderUnfinishedTasks(t *testing.T) {
	sub := domain.Task{ID: uid(2), ParentID: uid(1), Day: today, Rank: "V", Title: "subtask"}
	doing := domain.Task{ID: uid(3), Day: today, Rank: "W", Title: "doing", Phase: domain.PhaseDoing}
	s := newService(t, newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "V"}, sub, doing))
	for _, id := range []domain.ID{sub.ID, doing.ID} {
		if res := mustSetReminder(t, s, "c1", id, remindAt(15, 0)); !res.Relations.Reminder.Equal(remindAt(15, 0)) {
			t.Errorf("SetReminder(%s) = %+v, want 15:00", id, res)
		}
	}
}

func TestSetReminderInvalid(t *testing.T) {
	ctx := context.Background()
	done := domain.Task{ID: uid(3), Day: today, Rank: "X", Phase: domain.PhaseDone, CompletedAt: now}
	store := newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "V"}, domain.Task{ID: uid(2), Day: today, Rank: "W"}, done)
	s := newService(t, store)
	mustSetReminder(t, s, "c1", uid(1), remindAt(15, 0))
	mustDo(t, "delete")(s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: uid(2)}))
	events := s.Subscribe(ctx)
	<-events // baseline
	rev := s.revision
	steps := len(s.history.get("c1").undo)

	tests := []struct {
		name    string
		cmd     SetReminder
		wantErr error
	}{
		{"empty client", SetReminder{ID: uid(1), At: remindAt(16, 0)}, ErrInvalid},
		{"long client", SetReminder{Client: ClientID(make([]byte, maxClientLen+1)), ID: uid(1), At: remindAt(16, 0)}, ErrInvalid},
		{"not a UUID", SetReminder{Client: "c1", ID: "t1", At: remindAt(16, 0)}, ErrInvalid},
		{"upper-case UUID", SetReminder{Client: "c1", ID: "00000000-0000-7000-8000-00000000000A", At: remindAt(16, 0)}, ErrInvalid},
		{"unknown task", SetReminder{Client: "c1", ID: uid(9), At: remindAt(16, 0)}, ErrNotFound},
		{"deleted task", SetReminder{Client: "c1", ID: uid(2), At: remindAt(16, 0)}, ErrNotFound},
		{"done task", SetReminder{Client: "c1", ID: done.ID, At: remindAt(16, 0)}, ErrPrecondition},
		{"current minute", SetReminder{Client: "c1", ID: uid(1), At: now.Add(59 * time.Second)}, ErrInvalid},
		{"exactly now", SetReminder{Client: "c1", ID: uid(1), At: now}, ErrInvalid},
		{"past", SetReminder{Client: "c1", ID: uid(1), At: remindAt(8, 0)}, ErrInvalid},
		{"zero", SetReminder{Client: "c1", ID: uid(1)}, ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.SetReminder(ctx, tt.cmd); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{uid(1): remindAt(15, 0)})
	assertNoEvent(t, events)
	if s.revision != rev || len(s.history.get("c1").undo) != steps {
		t.Errorf("rejected commands changed the revision (%d → %d) or history", rev, s.revision)
	}
}

func TestClearReminder(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	mustSetReminder(t, s, "c1", a, remindAt(15, 0))
	events := s.Subscribe(ctx)
	<-events // baseline

	res := mustResult(t, "clear")(s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: a}))
	if res.Revision != 2 || !res.Relations.Reminder.IsZero() || res.Task.ID != a {
		t.Errorf("ClearReminder = %+v, want a without a reminder at revision 2", res)
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{})
	if ev := <-events; ev.Revision != 2 || len(ev.Upserted) != 1 || !ev.Relations[a].Reminder.IsZero() {
		t.Errorf("event = %+v, want a without a reminder", ev)
	}

	// Without a stored reminder it changes nothing.
	for _, id := range []domain.ID{a, b} {
		if res := mustResult(t, "clear again")(s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: id})); res.Revision != 2 {
			t.Errorf("ClearReminder(%s) without a reminder = %+v, want revision 2", id, res)
		}
	}
	assertNoEvent(t, events)
	if h := s.history.get("c1"); len(h.undo) != 2 {
		t.Errorf("undo has %d steps, want 2 (set, clear)", len(h.undo))
	}
}

func TestClearReminderInvalid(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 2)
	mustSetReminder(t, s, "c1", uid(1), remindAt(15, 0))
	mustSetReminder(t, s, "c1", uid(2), remindAt(15, 0))
	mustDo(t, "delete")(s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: uid(2)}))
	rev := s.revision
	tests := []struct {
		name    string
		cmd     ClearReminder
		wantErr error
	}{
		{"empty client", ClearReminder{ID: uid(1)}, ErrInvalid},
		{"not a UUID", ClearReminder{Client: "c1", ID: "t1"}, ErrInvalid},
		{"unknown task", ClearReminder{Client: "c1", ID: uid(9)}, ErrNotFound},
		{"deleted task", ClearReminder{Client: "c1", ID: uid(2)}, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.ClearReminder(ctx, tt.cmd); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{uid(1): remindAt(15, 0), uid(2): remindAt(15, 0)})
	if s.revision != rev {
		t.Errorf("revision = %d, want %d", s.revision, rev)
	}
}

func TestReminderStoreFailure(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 1)
	a := uid(1)
	mustSetReminder(t, s, "c1", a, remindAt(15, 0))
	events := s.Subscribe(ctx)
	<-events // baseline
	store.err = errors.New("disk full")
	if _, err := s.SetReminder(ctx, SetReminder{Client: "c1", ID: a, At: remindAt(16, 0)}); !errors.Is(err, store.err) {
		t.Errorf("SetReminder err = %v, want the store's", err)
	}
	if _, err := s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: a}); !errors.Is(err, store.err) {
		t.Errorf("ClearReminder err = %v, want the store's", err)
	}
	if _, err := s.Undo(ctx, "c1"); !errors.Is(err, store.err) {
		t.Errorf("Undo err = %v, want the store's", err)
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{a: remindAt(15, 0)})
	assertNoEvent(t, events)
	if h := s.history.get("c1"); len(h.undo) != 1 || len(h.redo) != 0 {
		t.Errorf("history = %d undo, %d redo; want 1, 0", len(h.undo), len(h.redo))
	}
	if s.revision != 1 {
		t.Errorf("revision = %d, want 1", s.revision)
	}
}

func TestUndoRedoReminderChanges(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 1)
	a := uid(1)
	mustSetReminder(t, s, "c1", a, remindAt(15, 0))
	mustSetReminder(t, s, "c1", a, remindAt(16, 0))
	mustResult(t, "clear")(s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: a}))

	// Each state after undoing (and before redoing) one more step; zero = none.
	states := []time.Time{remindAt(16, 0), remindAt(15, 0), {}}
	check := func(what string, ev ChangeEvent, want time.Time) {
		t.Helper()
		if len(ev.Upserted) != 1 || ev.Upserted[0].ID != a || !ev.Relations[a].Reminder.Equal(want) {
			t.Errorf("%s: event = %+v, want a with reminder %v", what, ev, want)
		}
		stored := map[domain.ID]time.Time{}
		if !want.IsZero() {
			stored[a] = want
		}
		assertReminders(t, s, store, stored)
		wantActive(t, s, what, a, want)
	}
	for _, want := range states {
		check("undo", mustDo(t, "undo")(s.Undo(ctx, "c1")), want)
	}
	for _, want := range []time.Time{remindAt(15, 0), remindAt(16, 0), {}} {
		check("redo", mustDo(t, "redo")(s.Redo(ctx, "c1")), want)
	}
}

func TestCompletingHidesReminder(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 1)
	a := uid(1)
	mustSetReminder(t, s, "c1", a, remindAt(15, 0))
	stored := map[domain.ID]time.Time{a: remindAt(15, 0)}

	res := mustResult(t, "complete")(s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: a}))
	if !res.Relations.Reminder.IsZero() {
		t.Errorf("CompleteTask reminder = %v, want none (inactive)", res.Relations.Reminder)
	}
	assertReminders(t, s, store, stored) // cancelled by derivation, nothing written
	wantActive(t, s, "completed", a, time.Time{})

	res = mustResult(t, "uncomplete")(s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: a}))
	if !res.Relations.Reminder.Equal(remindAt(15, 0)) {
		t.Errorf("UncompleteTask reminder = %v, want 15:00 back", res.Relations.Reminder)
	}

	// Undoing the uncomplete hides it again, redoing restores it, and so does starting the task.
	if ev := mustDo(t, "undo")(s.Undo(ctx, "c1")); !ev.Relations[a].Reminder.IsZero() {
		t.Errorf("undo uncomplete: reminder = %v, want none", ev.Relations[a].Reminder)
	}
	if ev := mustDo(t, "redo")(s.Redo(ctx, "c1")); !ev.Relations[a].Reminder.Equal(remindAt(15, 0)) {
		t.Errorf("redo uncomplete: reminder = %v, want 15:00", ev.Relations[a].Reminder)
	}
	mustResult(t, "complete")(s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: a}))
	if res := mustResult(t, "start")(s.StartTask(ctx, StartTask{Client: "c1", ID: a})); !res.Relations.Reminder.Equal(remindAt(15, 0)) {
		t.Errorf("StartTask on a done task: reminder = %v, want 15:00", res.Relations.Reminder)
	}
	assertReminders(t, s, store, stored)
}

func TestClearReminderOnCompletedTask(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 1)
	a := uid(1)
	mustSetReminder(t, s, "c1", a, remindAt(15, 0))
	done := mustResult(t, "complete")(s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: a}))

	res := mustResult(t, "clear")(s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: a}))
	if res.Revision != done.Revision+1 || res.Task != done.Task || !res.Relations.Reminder.IsZero() {
		t.Errorf("ClearReminder on a done task = %+v, want the unchanged task at a new revision", res)
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{})
	if res := mustResult(t, "uncomplete")(s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: a})); !res.Relations.Reminder.IsZero() {
		t.Errorf("uncomplete after clear: reminder = %v, want none", res.Relations.Reminder)
	}

	// Undo the uncomplete, then the clear: the hidden reminder is stored again and comes back
	// with the next uncomplete.
	mustDo(t, "undo uncomplete")(s.Undo(ctx, "c1"))
	mustDo(t, "undo clear")(s.Undo(ctx, "c1"))
	assertReminders(t, s, store, map[domain.ID]time.Time{a: remindAt(15, 0)})
	wantActive(t, s, "still done", a, time.Time{})
	if res := mustResult(t, "uncomplete")(s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: a})); !res.Relations.Reminder.Equal(remindAt(15, 0)) {
		t.Errorf("uncomplete after undoing the clear: reminder = %v, want 15:00", res.Relations.Reminder)
	}
}

func TestDeletingHidesReminder(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 1)
	a := uid(1)
	mustSetReminder(t, s, "c1", a, remindAt(15, 0))

	ev := mustDo(t, "delete")(s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: a}))
	if len(ev.Upserted) != 0 || len(ev.Removed) != 1 {
		t.Errorf("delete event = %+v, want a removed", ev)
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{a: remindAt(15, 0)}) // kept for undo
	if got := s.reminderOf(a); !got.IsZero() {
		t.Errorf("reminder of a deleted task = %v, want none", got)
	}

	ev = mustDo(t, "undo")(s.Undo(ctx, "c1"))
	if len(ev.Upserted) != 1 || !ev.Relations[a].Reminder.Equal(remindAt(15, 0)) {
		t.Errorf("undo delete event = %+v, want a with 15:00", ev)
	}
	wantActive(t, s, "undeleted", a, remindAt(15, 0))
}

func TestReminderKeptByTaskChanges(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 3)
	a := uid(1)
	mustSetReminder(t, s, "c1", a, remindAt(15, 0))
	title := "renamed"
	for _, tt := range []struct {
		name string
		do   func() (Result, error)
	}{
		{"edit", func() (Result, error) { return s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: a, Title: &title}) }},
		{"priority", func() (Result, error) {
			return s.SetPriority(ctx, SetPriority{Client: "c1", ID: a, Priority: domain.PriorityHigh})
		}},
		{"start", func() (Result, error) { return s.StartTask(ctx, StartTask{Client: "c1", ID: a}) }},
		{"reorder", func() (Result, error) { return s.MoveTask(ctx, MoveTask{Client: "c1", ID: a, After: uid(3)}) }},
		{"move to tomorrow", func() (Result, error) {
			return s.MoveTask(ctx, MoveTask{Client: "c1", ID: a, Day: today.AddDays(1)})
		}},
		{"move to yesterday", func() (Result, error) {
			return s.MoveTask(ctx, MoveTask{Client: "c1", ID: a, Day: today.AddDays(-1)})
		}},
	} {
		res := mustResult(t, tt.name)(tt.do())
		if !res.Relations.Reminder.Equal(remindAt(15, 0)) {
			t.Errorf("%s: reminder = %v, want 15:00 kept", tt.name, res.Relations.Reminder)
		}
		wantActive(t, s, tt.name, a, remindAt(15, 0))
	}
	// Undoing every task change keeps it too.
	for range 6 {
		if ev := mustDo(t, "undo")(s.Undo(ctx, "c1")); !ev.Relations[a].Reminder.Equal(remindAt(15, 0)) {
			t.Errorf("undo: reminder = %v, want 15:00 kept", ev.Relations[a].Reminder)
		}
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{a: remindAt(15, 0)})
}

func TestUndoOlderEditKeepsLaterReminder(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 1)
	a := uid(1)
	title := "renamed"
	mustResult(t, "edit")(s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: a, Title: &title}))
	mustSetReminder(t, s, "c2", a, remindAt(15, 0))
	mustSetReminder(t, s, "c2", a, remindAt(16, 0))

	ev := mustDo(t, "undo edit")(s.Undo(ctx, "c1"))
	if len(ev.Upserted) != 1 || ev.Upserted[0].Title != "task 1" || !ev.Relations[a].Reminder.Equal(remindAt(16, 0)) {
		t.Errorf("undo edit = %+v, want the old title with 16:00 kept", ev)
	}
	mustDo(t, "redo edit")(s.Redo(ctx, "c1"))
	assertReminders(t, s, store, map[domain.ID]time.Time{a: remindAt(16, 0)})
}

func TestNewLoadsReminders(t *testing.T) {
	store := newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "V"},
		domain.Task{ID: uid(2), Day: today, Rank: "W", Phase: domain.PhaseDone},
	)
	for _, id := range []domain.ID{uid(1), uid(2), uid(3)} { // uid(3): a deleted task's
		store.reminders[id] = domain.Reminder{Task: id, At: remindAt(15, 0)}
	}
	s := newService(t, store)
	if len(s.reminders) != 3 {
		t.Errorf("loaded %d reminders, want 3 (deleted tasks' included)", len(s.reminders))
	}
	for id, want := range map[domain.ID]time.Time{uid(1): remindAt(15, 0), uid(2): {}, uid(3): {}} {
		if got := s.relations(id).Reminder; !got.Equal(want) {
			t.Errorf("reminder of %s = %v, want %v", id, got, want)
		}
	}
}

func TestReminderSurvivesLinks(t *testing.T) {
	// Relations of a linked task carry its reminder too, and a reminder change on one end of a
	// link doesn't widen the event to the other.
	ctx := context.Background()
	s, _ := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	mustLink(t, s, b, a, domain.LinkBlocks)
	res := mustSetReminder(t, s, "c1", b, remindAt(15, 0))
	if !res.Relations.Blocked || len(res.Relations.Links) != 1 || !res.Relations.Reminder.Equal(remindAt(15, 0)) {
		t.Errorf("relations = %+v, want blocked by a with 15:00", res.Relations)
	}
	events := s.Subscribe(ctx)
	<-events // baseline
	mustSetReminder(t, s, "c1", b, remindAt(16, 0))
	if ev := <-events; len(ev.Upserted) != 1 || ev.Upserted[0].ID != b {
		t.Errorf("event = %+v, want only b", ev)
	}
	if equalRelations(Relations{Reminder: remindAt(15, 0)}, Relations{Reminder: remindAt(16, 0)}) {
		t.Error("equalRelations ignores the reminder")
	}
}

func TestReminderRestoredDue(t *testing.T) {
	// Undoing a clear after the reminder's time restores it as is (the scheduler then delivers it
	// at once): undo never re-validates the instant.
	ctx := context.Background()
	clock := testutil.NewSettable(now)
	store := newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "V"})
	s, err := New(ctx, store, clock)
	if err != nil {
		t.Fatal(err)
	}
	a := uid(1)
	mustSetReminder(t, s, "c1", a, remindAt(10, 0))
	mustResult(t, "clear")(s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: a}))
	clock.Set(remindAt(11, 0))
	if ev := mustDo(t, "undo")(s.Undo(ctx, "c1")); !ev.Relations[a].Reminder.Equal(remindAt(10, 0)) {
		t.Errorf("undo clear after its time: reminder = %v, want 10:00", ev.Relations[a].Reminder)
	}
}

// schedulerFixture returns a service over store on a settable clock at now, whose scheduler
// notices a moved clock within a millisecond.
func schedulerFixture(t *testing.T, store Store) (*Service, *testutil.Settable) {
	t.Helper()
	clock := testutil.NewSettable(now)
	s, err := New(context.Background(), store, clock, WithReminderCheck(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	return s, clock
}

// watchDue registers a reminder watcher for the test's lifetime.
func watchDue(t *testing.T, s *Service) <-chan DueReminder {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return s.WatchReminders(ctx)
}

// nextDue returns the next due reminder on ch, failing the test if none arrives.
func nextDue(t *testing.T, ch <-chan DueReminder, what string) DueReminder {
	t.Helper()
	select {
	case d, ok := <-ch:
		if !ok {
			t.Fatalf("%s: channel closed", what)
		}
		return d
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: no due reminder received", what)
	}
	return DueReminder{}
}

// wantDue checks a delivered reminder's task, time and late flag.
func wantDue(t *testing.T, what string, got DueReminder, id domain.ID, at time.Time, late bool) {
	t.Helper()
	if got.TaskID != id || !got.At.Equal(at) || got.Late != late {
		t.Errorf("%s: got %s at %v late=%v, want %s at %v late=%v", what, got.TaskID, got.At, got.Late, id, at, late)
	}
}

func TestSchedulerDeliversDueOnceInOrder(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(openTasks(4)...)
	s, clock := schedulerFixture(t, store)
	// Same time: task id order. Set in reverse so map order can't pass by chance.
	mustSetReminder(t, s, "c1", uid(2), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(3), remindAt(11, 0))
	mustSetReminder(t, s, "c1", uid(4), remindAt(12, 0))
	events := s.Subscribe(ctx)
	<-events // baseline
	w1, w2 := watchDue(t, s), watchDue(t, s)

	clock.Set(remindAt(10, 0))
	for name, w := range map[string]<-chan DueReminder{"w1": w1, "w2": w2} {
		first := nextDue(t, w, name+" first")
		wantDue(t, name+" first", first, uid(1), remindAt(10, 0), false)
		if first.Title != "task 1" || first.Day != today {
			t.Errorf("%s first: title %q day %v, want %q %v", name, first.Title, first.Day, "task 1", today)
		}
		wantDue(t, name+" second", nextDue(t, w, name+" second"), uid(2), remindAt(10, 0), false)
	}

	// Consumed in one unrecorded change by the scheduler.
	ev := <-events
	if ev.Origin != ReminderClient || len(ev.Upserted) != 2 {
		t.Errorf("consumption event: origin %q, %d upserted; want %q, 2", ev.Origin, len(ev.Upserted), ReminderClient)
	}
	for _, id := range []domain.ID{uid(1), uid(2)} {
		if !ev.Relations[id].Reminder.IsZero() {
			t.Errorf("consumption event: %s still has a reminder", id)
		}
	}
	s.mu.Lock()
	if h := s.history.get(ReminderClient); h != nil && len(h.undo) != 0 {
		t.Errorf("scheduler recorded %d undo steps", len(h.undo))
	}
	assertReminders(t, s, store, map[domain.ID]time.Time{uid(3): remindAt(11, 0), uid(4): remindAt(12, 0)})
	s.mu.Unlock()

	// Once: the next delivery on both is the 11:00 one.
	clock.Set(remindAt(11, 0))
	wantDue(t, "w1 next", nextDue(t, w1, "w1 next"), uid(3), remindAt(11, 0), false)
	wantDue(t, "w2 next", nextDue(t, w2, "w2 next"), uid(3), remindAt(11, 0), false)
}

func TestFireDueLate(t *testing.T) {
	for _, tt := range []struct {
		name string
		at   time.Time
		late bool
	}{
		{"at its time", remindAt(10, 0), false},
		{"just under LateAfter", remindAt(10, 0).Add(LateAfter - time.Second), false},
		{"LateAfter", remindAt(10, 0).Add(LateAfter), true},
		{"hours later", remindAt(13, 0), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clock := testutil.NewSettable(now)
			s, err := New(context.Background(), newMemStore(openTasks(1)...), clock)
			if err != nil {
				t.Fatal(err)
			}
			mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
			clock.Set(tt.at)
			ch := make(chan DueReminder, 1)
			s.mu.Lock()
			s.reminderSubs[ch] = struct{}{}
			ok, left := s.fireDue(context.Background())
			s.mu.Unlock()
			if !ok || left {
				t.Fatalf("fireDue = %v, %v; want true, false", ok, left)
			}
			wantDue(t, tt.name, nextDue(t, ch, tt.name), uid(1), remindAt(10, 0), tt.late)
		})
	}
}

func TestSchedulerClockJump(t *testing.T) {
	// Asleep from 09:30 to 12:00: both missed reminders are delivered once, late, in time order;
	// the future one stays.
	store := newMemStore(openTasks(4)...)
	s, clock := schedulerFixture(t, store)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 30))
	mustSetReminder(t, s, "c1", uid(2), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(3), remindAt(13, 0))
	w := watchDue(t, s)

	clock.Set(remindAt(12, 0))
	wantDue(t, "first", nextDue(t, w, "first"), uid(2), remindAt(10, 0), true)
	wantDue(t, "second", nextDue(t, w, "second"), uid(1), remindAt(10, 30), true)

	// Marker: the next delivery is a new reminder, so nothing was delivered twice.
	mustSetReminder(t, s, "c1", uid(4), remindAt(12, 30))
	clock.Set(remindAt(12, 30))
	wantDue(t, "marker", nextDue(t, w, "marker"), uid(4), remindAt(12, 30), false)
	wantActive(t, s, "future", uid(3), remindAt(13, 0))
}

func TestSchedulerKickRearms(t *testing.T) {
	// The cap is an hour, so only apply's kick can wake the scheduler for a new earlier reminder.
	clock := testutil.NewSettable(now)
	s, err := New(context.Background(), newMemStore(openTasks(3)...), clock, WithReminderCheck(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	mustSetReminder(t, s, "c1", uid(1), remindAt(9, 31))
	mustSetReminder(t, s, "c1", uid(3), remindAt(11, 0))
	clock.Set(remindAt(9, 31).Add(59*time.Second + 990*time.Millisecond))
	w := watchDue(t, s)
	// Receiving it means the scheduler has armed its hour-long wait (or will before the next
	// command gets the lock).
	wantDue(t, "first", nextDue(t, w, "first"), uid(1), remindAt(9, 31), false)

	mustSetReminder(t, s, "c1", uid(2), remindAt(9, 32))
	clock.Set(remindAt(9, 32))
	wantDue(t, "earlier reminder", nextDue(t, w, "earlier reminder"), uid(2), remindAt(9, 32), false)
}

func TestSchedulerInactiveRemindersWait(t *testing.T) {
	// Done and deleted tasks' reminders never fire; restoring them after their time delivers them
	// at once, late. The cap is an hour, so the restore's kick is what delivers them.
	ctx := context.Background()
	clock := testutil.NewSettable(now)
	store := newMemStore(openTasks(3)...)
	s, err := New(ctx, store, clock, WithReminderCheck(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(2), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(3), remindAt(10, 45))
	mustResult(t, "complete")(s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: uid(1)}))
	mustDo(t, "delete")(s.DeleteTask(ctx, DeleteTask{Client: "c2", ID: uid(2)}))
	clock.Set(remindAt(10, 45))
	w := watchDue(t, s) // the first iteration sees 10:45

	wantDue(t, "marker", nextDue(t, w, "marker"), uid(3), remindAt(10, 45), false)
	mustResult(t, "uncomplete")(s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: uid(1)}))
	wantDue(t, "uncompleted", nextDue(t, w, "uncompleted"), uid(1), remindAt(10, 0), true)
	mustDo(t, "undo delete")(s.Undo(ctx, "c2"))
	wantDue(t, "undeleted", nextDue(t, w, "undeleted"), uid(2), remindAt(10, 0), true)
	s.mu.Lock()
	assertReminders(t, s, store, map[domain.ID]time.Time{})
	s.mu.Unlock()
}

func TestSchedulerDropsFullWatcher(t *testing.T) {
	// A watcher that never reads gets a bufferful, then is dropped once reminderDrain passes
	// with it still full. The reminder that didn't fit is kept for the next watcher.
	n := reminderBuffer + 1
	store := newMemStore(openTasks(n)...)
	s, clock := schedulerFixture(t, store)
	for i := 1; i <= n; i++ {
		mustSetReminder(t, s, "c1", uid(i), remindAt(10, 0))
	}
	w := watchDue(t, s)
	s.mu.Lock()
	done := s.remindersDone
	s.mu.Unlock()

	clock.Set(remindAt(10, 0))
	// It was the only watcher, so the scheduler stops.
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("scheduler still running after its only watcher was dropped")
	}
	got := 0
	for range w {
		got++
	}
	if got != reminderBuffer {
		t.Errorf("dropped watcher received %d reminders, want %d", got, reminderBuffer)
	}
	s.mu.Lock()
	assertReminders(t, s, store, map[domain.ID]time.Time{uid(n): remindAt(10, 0)})
	s.mu.Unlock()

	wantDue(t, "next watcher", nextDue(t, watchDue(t, s), "next watcher"), uid(n), remindAt(10, 0), false)
}

func TestSchedulerBurstWaitsForSlowWatcher(t *testing.T) {
	// More due reminders than a buffer holds, read slowly: the scheduler consumes only what fits
	// and waits for room, so every reminder arrives exactly once, in order, and the watcher is
	// never dropped.
	n := 2*reminderBuffer + 1
	store := newMemStore(openTasks(n)...)
	s, clock := schedulerFixture(t, store)
	for i := 1; i <= n; i++ {
		mustSetReminder(t, s, "c1", uid(i), remindAt(10, 0))
	}
	w := watchDue(t, s)

	clock.Set(remindAt(10, 0))
	for i := 1; i <= n; i++ {
		what := fmt.Sprintf("reminder %d", i)
		wantDue(t, what, nextDue(t, w, what), uid(i), remindAt(10, 0), false)
		time.Sleep(time.Millisecond)
	}
	s.mu.Lock()
	assertReminders(t, s, store, map[domain.ID]time.Time{})
	s.mu.Unlock()

	// Once: the next delivery is a new reminder.
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 30))
	clock.Set(remindAt(10, 30))
	wantDue(t, "marker", nextDue(t, w, "marker"), uid(1), remindAt(10, 30), false)
}

// failingStore is a memStore whose Apply fails while failing is set, signalling each failure.
type failingStore struct {
	*memStore
	failing atomic.Bool
	failed  chan struct{}
}

func (f *failingStore) Apply(ctx context.Context, m Mutation) (Stamps, error) {
	if f.failing.Load() {
		select {
		case f.failed <- struct{}{}:
		default:
		}
		return nil, errors.New("disk full")
	}
	return f.memStore.Apply(ctx, m)
}

func TestSchedulerStoreFailureRetries(t *testing.T) {
	store := &failingStore{memStore: newMemStore(openTasks(1)...), failed: make(chan struct{}, 1)}
	s, clock := schedulerFixture(t, store)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	w := watchDue(t, s)

	store.failing.Store(true)
	clock.Set(remindAt(10, 0))
	select {
	case <-store.failed:
	case <-time.After(5 * time.Second):
		t.Fatal("the scheduler never tried to consume the due reminder")
	}
	select {
	case d := <-w:
		t.Fatalf("delivered %v although the store failed", d)
	default:
	}
	s.mu.Lock()
	assertReminders(t, s, store.memStore, map[domain.ID]time.Time{uid(1): remindAt(10, 0)})
	s.mu.Unlock()

	store.failing.Store(false)
	wantDue(t, "after the store recovers", nextDue(t, w, "retry"), uid(1), remindAt(10, 0), false)
}

func TestSchedulerStopsWithLastWatcher(t *testing.T) {
	s := newService(t, newMemStore())
	ctx1, cancel1 := context.WithCancel(context.Background())
	ctx2, cancel2 := context.WithCancel(context.Background())
	first := s.WatchReminders(ctx1)
	second := s.WatchReminders(ctx2)
	s.mu.Lock()
	done, kick := s.remindersDone, s.reminderKick
	s.mu.Unlock()
	if done == nil {
		t.Fatal("no scheduler while watched")
	}

	cancel1()
	waitDueClosed(t, first)
	select {
	case <-done:
		t.Fatal("scheduler stopped while a watcher is left")
	default:
	}

	cancel2()
	waitDueClosed(t, second)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("scheduler still running after the last watcher left")
	}

	s.mu.Lock()
	if s.reminderKick != nil {
		t.Error("kick channel kept after the scheduler stopped")
	}
	s.mu.Unlock()

	// A new watcher starts a new scheduler, with its own kick channel (a stopping one can't take
	// its kicks).
	watchDue(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.remindersDone == nil || s.remindersDone == done {
		t.Error("no new scheduler for a new watcher")
	}
	if s.reminderKick == nil || s.reminderKick == kick {
		t.Error("no new kick channel for a new scheduler")
	}
}

// waitDueClosed waits until ch is closed, discarding any reminder left in it.
func waitDueClosed(t *testing.T, ch <-chan DueReminder) {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("channel not closed after cancel")
		}
	}
}
