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

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

func openTemp(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path
}

func TestRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, path := openTemp(t)
	ts := time.UnixMilli(time.Now().UnixMilli())
	parent := domain.Task{
		ID: "p", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "parent", Notes: "n",
		Priority: domain.PriorityHigh, Phase: domain.PhaseDone, PostponeCount: 2,
		CreatedAt: ts, UpdatedAt: ts, CompletedAt: ts, SeriesID: "s",
		StatusNote: "legal sign-off", ReopenPhase: domain.PhaseBlocked,
	}
	child := domain.Task{
		ID: "c", ParentID: "p", Day: parent.Day, Rank: "V", Title: "child", Phase: domain.PhaseDone,
		CreatedAt: ts, UpdatedAt: ts, CompletedAt: ts,
	}
	gone := domain.Task{ID: "g", Day: parent.Day, Rank: "l", Title: "gone", CreatedAt: ts, UpdatedAt: ts}

	if _, err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{parent, child, gone}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"g"}}); err != nil {
		t.Fatal(err)
	}
	// The upsert of an existing row updates both flags, the series id, the status note and the
	// reopen phase too.
	child.Title, child.CompletedWithParent, child.SeriesID = "renamed", true, "s2"
	child.StatusNote, child.ReopenPhase = "Ana's review", domain.PhaseWaitingReview
	parent.Collapsed, parent.SeriesID, parent.StatusNote = true, "", ""
	if _, err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{parent, child}}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	// Reopen to check persistence and that migrations are idempotent.
	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	got, err := s2.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[domain.ID]domain.Task{}
	for _, tk := range got {
		byID[tk.ID] = tk
	}
	if len(byID) != 2 {
		t.Fatalf("loaded %d tasks, want 2: %+v", len(byID), got)
	}
	if !equalTask(byID["p"], parent) || !equalTask(byID["c"], child) {
		t.Errorf("round trip mismatch:\n got %+v\n     %+v\nwant %+v\n     %+v", byID["p"], byID["c"], parent, child)
	}
}

func TestPhaseRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	ts := time.UnixMilli(1)
	want := map[domain.ID]domain.Phase{
		"todo": domain.PhaseTodo, "doing": domain.PhaseDoing, "feedback": domain.PhaseWaitingFeedback,
		"review": domain.PhaseWaitingReview, "follow-up": domain.PhaseFollowUp, "blocked": domain.PhaseBlocked,
	}
	var tasks []domain.Task
	for id, p := range want {
		tasks = append(tasks, domain.Task{ID: id, Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: string(id), Phase: p, CreatedAt: ts, UpdatedAt: ts})
	}
	if _, err := s.Apply(ctx, core.Mutation{Insert: tasks}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("loaded %d tasks, want %d", len(got), len(want))
	}
	for _, tk := range got {
		if tk.Phase != want[tk.ID] {
			t.Errorf("%s: phase = %d, want %d", tk.ID, tk.Phase, want[tk.ID])
		}
	}
}

func TestLoadRejectsUnknownPhase(t *testing.T) {
	for _, phase := range []int{-1, int(domain.PhaseBlocked) + 1} {
		t.Run(fmt.Sprint(phase), func(t *testing.T) {
			ctx := context.Background()
			s, _ := openTemp(t)
			seedTasks(t, s, "a")
			// Simulate a phase written by a newer version, or a corrupt row.
			if _, err := s.db.ExecContext(ctx, "UPDATE tasks SET phase = ? WHERE id = 'a'", phase); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Load(ctx); err == nil {
				t.Errorf("Load with phase %d succeeded", phase)
			}
		})
	}
}

func TestLoadRejectsInvalidReopenPhase(t *testing.T) {
	for _, phase := range []int{-1, int(domain.PhaseDone), int(domain.PhaseBlocked) + 1} {
		t.Run(fmt.Sprint(phase), func(t *testing.T) {
			ctx := context.Background()
			s, _ := openTemp(t)
			seedTasks(t, s, "a")
			// A reopen phase is never done, and never outside the enum.
			if _, err := s.db.ExecContext(ctx, "UPDATE tasks SET reopen_phase = ? WHERE id = 'a'", phase); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Load(ctx); err == nil {
				t.Errorf("Load with reopen phase %d succeeded", phase)
			}
		})
	}
}

func TestUndeleteByUpsert(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	tk := domain.Task{ID: "x", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "x", CreatedAt: time.UnixMilli(1), UpdatedAt: time.UnixMilli(1)}
	for _, m := range []core.Mutation{{Upsert: []domain.Task{tk}}, {Remove: []domain.ID{"x"}}, {Upsert: []domain.Task{tk}}} {
		if _, err := s.Apply(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Load(ctx)
	if err != nil || len(got) != 1 {
		t.Fatalf("Load = %v, %v; want the restored task", got, err)
	}
}

func TestInsertConflicts(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	ts := time.UnixMilli(1)
	live := domain.Task{ID: "live", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "live", CreatedAt: ts, UpdatedAt: ts}
	gone := domain.Task{ID: "gone", Day: live.Day, Rank: "l", Title: "gone", CreatedAt: ts, UpdatedAt: ts}
	if _, err := s.Apply(ctx, core.Mutation{Insert: []domain.Task{live, gone}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"gone"}}); err != nil {
		t.Fatal(err)
	}

	fresh := domain.Task{ID: "fresh", Day: live.Day, Rank: "d", Title: "fresh", CreatedAt: ts, UpdatedAt: ts}
	for _, dup := range []domain.Task{live, gone} {
		dup.Title = "duplicate"
		// The conflict rolls back the whole mutation, including the valid insert and upsert.
		renamed := live
		renamed.Title = "renamed"
		_, err := s.Apply(ctx, core.Mutation{Insert: []domain.Task{fresh, dup}, Upsert: []domain.Task{renamed}})
		if !errors.Is(err, core.ErrConflict) {
			t.Fatalf("Insert(%s) err = %v, want ErrConflict", dup.ID, err)
		}
		got, err := s.Load(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || !equalTask(got[0], live) {
			t.Errorf("after the conflict on %s: Load = %+v, want only the unchanged live task", dup.ID, got)
		}
	}
}

func TestDeleteThenUpsertRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	ts := time.UnixMilli(time.Now().UnixMilli())
	tk := domain.Task{
		ID: "x", ParentID: "", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "x", Notes: "notes",
		Priority: domain.PriorityMedium, Phase: domain.PhaseDone, SeriesID: "s",
		PostponeCount: 3, CreatedAt: ts.Add(-time.Hour), UpdatedAt: ts, CompletedAt: ts,
	}
	for _, m := range []core.Mutation{{Insert: []domain.Task{tk}}, {Remove: []domain.ID{"x"}}, {Upsert: []domain.Task{tk}}} {
		if _, err := s.Apply(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !equalTask(got[0], tk) {
		t.Errorf("Load = %+v, want %+v", got, tk)
	}
}

// seedTasks stores live tasks with the given IDs.
func seedTasks(t *testing.T, s *Store, ids ...domain.ID) {
	t.Helper()
	ts := time.UnixMilli(1)
	var tasks []domain.Task
	for _, id := range ids {
		tasks = append(tasks, domain.Task{ID: id, Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: string(id), CreatedAt: ts, UpdatedAt: ts})
	}
	if _, err := s.Apply(context.Background(), core.Mutation{Insert: tasks}); err != nil {
		t.Fatal(err)
	}
}

// loadLinks returns the stored links keyed by pair.
func loadLinks(t *testing.T, s *Store) map[domain.Pair]domain.Link {
	t.Helper()
	links, err := s.LoadLinks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[domain.Pair]domain.Link{}
	for _, l := range links {
		if _, dup := out[l.Pair()]; dup {
			t.Fatalf("two links on pair %v: %+v", l.Pair(), links)
		}
		out[l.Pair()] = l
	}
	return out
}

func TestLinksRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, path := openTemp(t)
	seedTasks(t, s, "a", "b", "c")
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	cb := domain.Link{Prereq: "c", Dependent: "b", Kind: domain.LinkDependsOn}
	if _, err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{ab, cb}}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	got := loadLinks(t, s2)
	if len(got) != 2 || got[ab.Pair()] != ab || got[cb.Pair()] != cb {
		t.Errorf("LoadLinks = %+v, want %+v and %+v", got, ab, cb)
	}

	// Removing is by pair, whatever the order; removing an absent link is not an error.
	if _, err := s2.Apply(ctx, core.Mutation{LinkRemove: []domain.Pair{domain.PairOf("b", "a"), domain.PairOf("a", "c")}}); err != nil {
		t.Fatal(err)
	}
	if got := loadLinks(t, s2); len(got) != 1 || got[cb.Pair()] != cb {
		t.Errorf("after remove: LoadLinks = %+v, want only %+v", got, cb)
	}
}

func TestLinkUpsertReplacesPair(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	ba := domain.Link{Prereq: "b", Dependent: "a", Kind: domain.LinkDependsOn}
	for _, l := range []domain.Link{ab, ba} {
		if _, err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{l}}); err != nil {
			t.Fatal(err)
		}
		if got := loadLinks(t, s); len(got) != 1 || got[l.Pair()] != l {
			t.Errorf("after upsert %+v: LoadLinks = %+v", l, got)
		}
	}

	// Removes run before upserts, so a mutation can remove and recreate the same pair.
	if _, err := s.Apply(ctx, core.Mutation{LinkRemove: []domain.Pair{ab.Pair()}, LinkUpsert: []domain.Link{ab}}); err != nil {
		t.Fatal(err)
	}
	if got := loadLinks(t, s); len(got) != 1 || got[ab.Pair()] != ab {
		t.Errorf("after remove+upsert: LoadLinks = %+v, want %+v", got, ab)
	}
}

func TestSelfLinkRejected(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	ok := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	self := domain.Link{Prereq: "a", Dependent: "a", Kind: domain.LinkBlocks}
	if _, err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{ok, self}}); err == nil {
		t.Fatal("Apply with a self link succeeded")
	}
	// The whole mutation is rolled back.
	if got := loadLinks(t, s); len(got) != 0 {
		t.Errorf("LoadLinks = %+v, want none", got)
	}
}

func TestLinksKeptAcrossSoftDelete(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	if _, err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{ab}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"a"}}); err != nil {
		t.Fatal(err)
	}
	if got := loadLinks(t, s); len(got) != 1 || got[ab.Pair()] != ab {
		t.Errorf("after deleting a: LoadLinks = %+v, want %+v", got, ab)
	}
}

func TestLoadLinksUnknownKind(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	if _, err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{{Prereq: "a", Dependent: "b"}}}); err == nil {
		t.Error("Apply with an invalid link kind succeeded")
	}
	// Bypass the CHECK constraint to simulate a kind written by a newer version.
	if _, err := s.db.ExecContext(ctx, "PRAGMA ignore_check_constraints = ON"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "INSERT INTO task_links (from_id, to_id, kind) VALUES ('a', 'b', 'later')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadLinks(ctx); err == nil {
		t.Error("LoadLinks with an unknown kind succeeded")
	}
}

// loadReminders returns the stored reminders keyed by task.
func loadReminders(t *testing.T, s *Store) map[domain.ID]time.Time {
	t.Helper()
	rs, err := s.LoadReminders(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[domain.ID]time.Time{}
	for _, r := range rs {
		if _, dup := out[r.Task]; dup {
			t.Fatalf("two reminders for %s: %+v", r.Task, rs)
		}
		out[r.Task] = r.At
	}
	return out
}

func TestRemindersRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, path := openTemp(t)
	seedTasks(t, s, "a", "b", "c")
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	if _, err := s.Apply(ctx, core.Mutation{ReminderUpsert: []domain.Reminder{{Task: "a", At: at}, {Task: "b", At: at.Add(time.Hour)}}}); err != nil {
		t.Fatal(err)
	}
	// Replace a's, delete b's task (soft), and remove c's (absent: not an error).
	if _, err := s.Apply(ctx, core.Mutation{
		Remove:         []domain.ID{"b"},
		ReminderUpsert: []domain.Reminder{{Task: "a", At: at.Add(2 * time.Hour)}},
		ReminderRemove: []domain.ID{"c"},
	}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	got := loadReminders(t, s2)
	if len(got) != 2 || !got["a"].Equal(at.Add(2*time.Hour)) || !got["b"].Equal(at.Add(time.Hour)) {
		t.Errorf("LoadReminders = %v, want a at %v and the deleted task b at %v", got, at.Add(2*time.Hour), at.Add(time.Hour))
	}

	if _, err := s2.Apply(ctx, core.Mutation{ReminderRemove: []domain.ID{"a"}}); err != nil {
		t.Fatal(err)
	}
	if got := loadReminders(t, s2); len(got) != 1 || !got["b"].Equal(at.Add(time.Hour)) {
		t.Errorf("after remove: LoadReminders = %v, want only b", got)
	}

	// Removes run before upserts, so a mutation can remove and set the same task's reminder.
	if _, err := s2.Apply(ctx, core.Mutation{ReminderRemove: []domain.ID{"b"}, ReminderUpsert: []domain.Reminder{{Task: "b", At: at}}}); err != nil {
		t.Fatal(err)
	}
	if got := loadReminders(t, s2); len(got) != 1 || !got["b"].Equal(at) {
		t.Errorf("after remove+upsert: LoadReminders = %v, want b at %v", got, at)
	}
}

func TestReminderRollsBackWithMutation(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a")
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	dup := domain.Task{ID: "a", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "dup", CreatedAt: at, UpdatedAt: at}
	_, err := s.Apply(ctx, core.Mutation{Insert: []domain.Task{dup}, ReminderUpsert: []domain.Reminder{{Task: "a", At: at}}})
	if !errors.Is(err, core.ErrConflict) {
		t.Fatalf("Apply err = %v, want ErrConflict", err)
	}
	if got := loadReminders(t, s); len(got) != 0 {
		t.Errorf("LoadReminders = %v, want none after the rolled-back mutation", got)
	}
}

func equalTask(a, b domain.Task) bool {
	return a.ID == b.ID && a.ParentID == b.ParentID && a.Day == b.Day && a.Rank == b.Rank &&
		a.Title == b.Title && a.Notes == b.Notes && a.Priority == b.Priority && a.Phase == b.Phase &&
		a.PostponeCount == b.PostponeCount && a.SeriesID == b.SeriesID &&
		a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt) && a.CompletedAt.Equal(b.CompletedAt) &&
		a.Collapsed == b.Collapsed && a.CompletedWithParent == b.CompletedWithParent &&
		a.StatusNote == b.StatusNote && a.ReopenPhase == b.ReopenPhase
}

// openAtVersion creates a database at path with the migrations up to version applied, their Go
// seed steps included, the way a build of that schema left it.
func openAtVersion(t *testing.T, path string, version int) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	for i, f := range files[:version] {
		body, err := migrations.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(body)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if seed := seeds[i+1]; seed != nil {
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			if err := seed(context.Background(), tx, time.Now()); err != nil {
				t.Fatalf("%s seed: %v", f, err)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		t.Fatal(err)
	}
}

// AC-17: a database at the previous schema (0004, with reminders), with a snoozed task, a postpone
// count and a reminder, keeps every task, its other fields and its reminder through migration
// 0005; the snooze column is gone.
func TestMigrationDropsSnooze(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	openAtVersion(t, path, 4)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO tasks (id, parent_id, day, rank, title, notes, priority, phase,
		snoozed_until_day, postpone_count, created_at, updated_at, completed_at, deleted_at, collapsed, completed_with_parent)
		VALUES
		('p', NULL, '2026-12-01', 'V', 'snoozed', 'n', 3, 1, '2026-12-03', 2, 1000, 2000, NULL, NULL, 1, 0),
		('c', 'p', '2026-12-01', 'V', 'child', '', 0, 2, NULL, 0, 1000, 3000, 3000, NULL, 0, 1),
		('g', NULL, '2026-12-02', 'l', 'gone', '', 0, 0, NULL, 0, 1000, 1000, NULL, 4000, 0, 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO reminders (task_id, remind_at) VALUES ('p', 5000)"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	got, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[domain.ID]domain.Task{
		"p": {
			ID: "p", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "snoozed", Notes: "n",
			Priority: domain.PriorityHigh, Phase: domain.PhaseDoing, PostponeCount: 2,
			CreatedAt: time.UnixMilli(1000), UpdatedAt: time.UnixMilli(2000), Collapsed: true,
		},
		"c": {
			ID: "c", ParentID: "p", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "child",
			Phase: domain.PhaseDone, CreatedAt: time.UnixMilli(1000), UpdatedAt: time.UnixMilli(3000),
			CompletedAt: time.UnixMilli(3000), CompletedWithParent: true,
		},
	}
	if len(got) != len(want) {
		t.Fatalf("loaded %d tasks, want %d: %+v", len(got), len(want), got)
	}
	for _, tk := range got {
		if !equalTask(tk, want[tk.ID]) {
			t.Errorf("task %s = %+v, want %+v", tk.ID, tk, want[tk.ID])
		}
	}
	// The soft-deleted task is still stored.
	var deleted int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM tasks WHERE id = 'g' AND deleted_at = 4000").Scan(&deleted); err != nil || deleted != 1 {
		t.Errorf("soft-deleted task: count = %d, %v; want 1", deleted, err)
	}
	var snooze int
	if err := s.db.QueryRowContext(ctx,
		"SELECT count(*) FROM pragma_table_info('tasks') WHERE name = 'snoozed_until_day'").Scan(&snooze); err != nil || snooze != 0 {
		t.Errorf("snoozed_until_day columns = %d, %v; want 0", snooze, err)
	}
	if series, err := s.LoadSeries(ctx); err != nil || len(series) != 0 {
		t.Errorf("LoadSeries = %+v, %v; want none", series, err)
	}
	if got := loadReminders(t, s); len(got) != 1 || !got["p"].Equal(time.UnixMilli(5000)) {
		t.Errorf("LoadReminders = %v, want p at 5000 ms", got)
	}
}

// AC-11: a database at the previous schema (0005), with a done task and an open one, opens with
// no status note and no recorded reopen phase, so the done task reopens to do.
func TestMigrationStatusNoteDefaults(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	openAtVersion(t, path, 5)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO tasks (id, parent_id, day, rank, title, notes, priority, phase,
		postpone_count, created_at, updated_at, completed_at, deleted_at, collapsed, completed_with_parent, series_id)
		VALUES
		('d', NULL, '2026-12-01', 'V', 'done', '', 0, 2, 0, 1000, 2000, 2000, NULL, 0, 0, NULL),
		('o', NULL, '2026-12-01', 'l', 'open', '', 0, 5, 0, 1000, 1000, NULL, NULL, 0, 0, NULL)`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	got, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[domain.ID]domain.Task{
		"d": {
			ID: "d", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "done", Phase: domain.PhaseDone,
			CreatedAt: time.UnixMilli(1000), UpdatedAt: time.UnixMilli(2000), CompletedAt: time.UnixMilli(2000),
		},
		"o": {
			ID: "o", Day: domain.NewDay(2026, 12, 1), Rank: "l", Title: "open", Phase: domain.PhaseFollowUp,
			CreatedAt: time.UnixMilli(1000), UpdatedAt: time.UnixMilli(1000),
		},
	}
	if len(got) != len(want) {
		t.Fatalf("loaded %d tasks, want %d: %+v", len(got), len(want), got)
	}
	for _, tk := range got {
		if !equalTask(tk, want[tk.ID]) {
			t.Errorf("task %s = %+v, want %+v", tk.ID, tk, want[tk.ID])
		}
		if tk.Done() {
			if p := tk.Reopen(time.UnixMilli(3000)).Phase; p != domain.PhaseTodo {
				t.Errorf("migrated done task %s reopens to phase %d, want to do", tk.ID, p)
			}
		}
	}
}

// loadSeries returns the stored series keyed by ID.
func loadSeries(t *testing.T, s *Store) map[domain.ID]domain.Series {
	t.Helper()
	series, err := s.LoadSeries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[domain.ID]domain.Series{}
	for _, sr := range series {
		out[sr.ID] = sr
	}
	return out
}

func TestSeriesRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, path := openTemp(t)
	anchor := domain.NewDay(2026, 12, 1)
	want := []domain.Series{
		{ID: "daily", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Anchor: anchor, Open: "a"},
		{ID: "weekdays", Rule: domain.Rule{Cadence: domain.CadenceWeekdays}, Anchor: anchor, Open: "b"},
		{ID: "weekly", Rule: domain.Rule{Cadence: domain.CadenceWeekly, Weekdays: 1<<time.Sunday | 1<<time.Saturday}, Anchor: anchor, Open: "c"},
		{ID: "days", Rule: domain.Rule{Cadence: domain.CadenceEveryNDays, N: 365}, Anchor: anchor, Open: "d"},
		{ID: "weeks", Rule: domain.Rule{Cadence: domain.CadenceEveryNWeeks, N: 52}, Anchor: anchor, Open: "e"},
		{ID: "monthly", Rule: domain.Rule{Cadence: domain.CadenceMonthly, DayOfMonth: 31}, Anchor: domain.NewDay(2027, 1, 31), Open: "f"},
	}
	if _, err := s.Apply(ctx, core.Mutation{SeriesUpsert: want}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	got := loadSeries(t, s2)
	if len(got) != len(want) {
		t.Fatalf("LoadSeries = %+v, want %+v", got, want)
	}
	for _, sr := range want {
		if got[sr.ID] != sr {
			t.Errorf("series %s = %+v, want %+v", sr.ID, got[sr.ID], sr)
		}
	}
}

func TestSeriesUpsertReplacesAndRemove(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	first := domain.Series{ID: "s", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Anchor: domain.NewDay(2026, 12, 1), Open: "a"}
	other := domain.Series{ID: "o", Rule: domain.Rule{Cadence: domain.CadenceWeekdays}, Anchor: domain.NewDay(2026, 12, 1), Open: "o"}
	if _, err := s.Apply(ctx, core.Mutation{SeriesUpsert: []domain.Series{first, other}}); err != nil {
		t.Fatal(err)
	}
	changed := domain.Series{ID: "s", Rule: domain.Rule{Cadence: domain.CadenceEveryNWeeks, N: 2}, Anchor: domain.NewDay(2026, 12, 8), Open: "b"}
	if _, err := s.Apply(ctx, core.Mutation{SeriesUpsert: []domain.Series{changed}}); err != nil {
		t.Fatal(err)
	}
	if got := loadSeries(t, s); len(got) != 2 || got["s"] != changed || got["o"] != other {
		t.Errorf("after upsert: LoadSeries = %+v, want %+v and %+v", got, changed, other)
	}

	// Removing an absent row is not an error.
	if _, err := s.Apply(ctx, core.Mutation{SeriesRemove: []domain.ID{"s", "absent"}}); err != nil {
		t.Fatal(err)
	}
	if got := loadSeries(t, s); len(got) != 1 || got["o"] != other {
		t.Errorf("after remove: LoadSeries = %+v, want only %+v", got, other)
	}

	// Removes run before upserts, so a mutation can remove and recreate the same row.
	if _, err := s.Apply(ctx, core.Mutation{SeriesRemove: []domain.ID{"s"}, SeriesUpsert: []domain.Series{first}}); err != nil {
		t.Fatal(err)
	}
	if got := loadSeries(t, s); len(got) != 2 || got["s"] != first {
		t.Errorf("after remove+upsert: LoadSeries = %+v, want %+v", got, first)
	}
}

func TestSeriesWriteRollsBack(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	ok := domain.Series{ID: "ok", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Anchor: domain.NewDay(2026, 12, 1), Open: "a"}
	bad := domain.Series{ID: "bad", Rule: domain.Rule{Cadence: domain.CadenceEveryNDays, N: 366}, Anchor: domain.NewDay(2026, 12, 1), Open: "b"}
	tk := domain.Task{ID: "a", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "a", SeriesID: "ok", CreatedAt: time.UnixMilli(1), UpdatedAt: time.UnixMilli(1)}
	if _, err := s.Apply(ctx, core.Mutation{Insert: []domain.Task{tk}, SeriesUpsert: []domain.Series{ok, bad}}); err == nil {
		t.Fatal("Apply with an out-of-range series succeeded")
	}
	if got := loadSeries(t, s); len(got) != 0 {
		t.Errorf("LoadSeries = %+v, want none", got)
	}
	if got, err := s.Load(ctx); err != nil || len(got) != 0 {
		t.Errorf("Load = %+v, %v; want none", got, err)
	}
}

func TestLoadSeriesOutOfRange(t *testing.T) {
	ctx := context.Background()
	// Bypass the CHECK constraints to simulate rows a newer version (or a bad write) left.
	for _, row := range []string{
		"(0, 0, 0, 0)", "(7, 0, 0, 0)", "(259, 0, 0, 0)", // 259 wraps to Daily as an int8
		"(3, 128, 0, 0)", "(3, -1, 0, 0)", "(4, 0, 366, 0)", "(4, 0, -1, 0)",
		"(6, 0, 0, 32)", "(6, 0, 0, -1)", "(6, 0, 0, 4294967297)",
	} {
		s, _ := openTemp(t)
		if _, err := s.db.ExecContext(ctx, "PRAGMA ignore_check_constraints = ON"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, "INSERT INTO series (id, anchor_day, open_id, cadence, weekdays, n, day_of_month) "+
			"VALUES ('s', '2026-12-01', 'a', "+strings.Trim(row, "()")+")"); err != nil {
			t.Fatal(err)
		}
		if got, err := s.LoadSeries(ctx); err == nil {
			t.Errorf("LoadSeries with %s = %+v, want an error", row, got)
		}
	}
}

// A child whose id sorts before its parent's is inserted in the same mutation as the parent
// (the core puts parents first).
func TestInsertChildSortingBeforeParent(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	ts := time.UnixMilli(1)
	parent := domain.Task{ID: "z", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "parent", SeriesID: "s", CreatedAt: ts, UpdatedAt: ts}
	child := domain.Task{ID: "a", ParentID: "z", Day: parent.Day, Rank: "V", Title: "child", CreatedAt: ts, UpdatedAt: ts}
	if _, err := s.Apply(ctx, core.Mutation{Insert: []domain.Task{parent, child}}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load(ctx)
	if err != nil || len(got) != 2 {
		t.Fatalf("Load = %+v, %v; want both tasks", got, err)
	}
}

func TestLoadDeleted(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	if _, err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"a"}}); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadDeleted(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got["a"].Equal(time.UnixMilli(1)) {
		t.Errorf("LoadDeleted = %v, want only a, created at %s", got, time.UnixMilli(1))
	}
	// Upserting a deleted task brings it back: it is no longer deleted.
	back := domain.Task{ID: "a", Day: domain.NewDay(2026, 12, 2), Rank: "V", Title: "a", CreatedAt: time.UnixMilli(5), UpdatedAt: time.UnixMilli(5)}
	if _, err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{back}}); err != nil {
		t.Fatal(err)
	}
	if got, err = s.LoadDeleted(ctx); err != nil || len(got) != 0 {
		t.Errorf("after the upsert: LoadDeleted = %v, %v; want none", got, err)
	}
}

// rowsOf returns every row of query as strings, for comparing tables across a migration.
func rowsOf(t *testing.T, db *sql.DB, query string) []string {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprint(vals...))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Migration 0008 rebuilds tasks, task_links and reminders without foreign keys and keeps every
// row and column, the indexes and the self-link trigger, and adds sync_held.
func TestMigration0008DropsForeignKeys(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	openAtVersion(t, path, 7)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO tasks (id, parent_id, day, rank, title, notes, priority, phase, postpone_count, created_at,
			updated_at, completed_at, deleted_at, collapsed, completed_with_parent, series_id, status_note, reopen_phase)
		VALUES ('p', NULL, '2026-12-19', 'V', 'Parent', 'n', 2, 2, 1, 10, 11, 12, NULL, 1, 0, 's', 'note', 1),
			('c', 'p', '2026-12-19', 'k', 'Child', '', 0, 2, 0, 20, 21, 22, NULL, 0, 1, NULL, '', 0),
			('g', NULL, '2026-12-18', 'm', 'Gone', '', 0, 0, 0, 30, 31, NULL, 32, 0, 0, NULL, '', 0)`,
		`INSERT INTO task_links (from_id, to_id, kind, present) VALUES ('p', 'g', 'blocks', 1), ('c', 'g', 'depends_on', 0)`,
		`INSERT INTO reminders (task_id, remind_at, present) VALUES ('p', 100, 1), ('g', 200, 0)`,
		`INSERT INTO series (id, cadence, weekdays, n, day_of_month, anchor_day, open_id, present)
		VALUES ('s', 1, 0, 0, 0, '2026-12-19', 'p', 1)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	queries := []string{
		`SELECT id, parent_id, day, rank, title, notes, priority, phase, postpone_count, created_at, updated_at,
			completed_at, deleted_at, collapsed, completed_with_parent, series_id, status_note, reopen_phase FROM tasks ORDER BY id`,
		`SELECT from_id, to_id, kind, present FROM task_links ORDER BY from_id`,
		`SELECT task_id, remind_at, present FROM reminders ORDER BY task_id`,
		`SELECT id, open_id, present FROM series`,
		`SELECT entity, entity_id, grp, wall, counter, replica FROM sync_stamps ORDER BY entity, entity_id, grp`,
		`SELECT seq, entity, entity_id, grp, value FROM sync_outbox ORDER BY seq`,
	}
	var before [][]string
	for _, q := range queries {
		before = append(before, rowsOf(t, db, q))
	}
	_ = db.Close()

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	for i, q := range queries {
		if got := rowsOf(t, s.db, q); !slices.Equal(got, before[i]) {
			t.Errorf("%s\n after 0008: %v\nbefore: %v", q, got, before[i])
		}
	}
	for _, table := range []string{"tasks", "task_links", "reminders"} {
		if fks := rowsOf(t, s.db, "SELECT * FROM pragma_foreign_key_list('"+table+"')"); len(fks) != 0 {
			t.Errorf("%s keeps foreign keys %v", table, fks)
		}
	}
	for _, name := range []string{"tasks_live_day", "task_links_pair", "task_links_no_self", "sync_held"} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name = ?", name).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s: %d in sqlite_master (%v), want 1", name, n, err)
		}
	}
	if _, err := s.db.Exec("INSERT INTO task_links (from_id, to_id, kind) VALUES ('x', 'x', 'blocks')"); err == nil {
		t.Error("a self link was stored after 0008")
	}
	if _, err := s.db.Exec("INSERT INTO task_links (from_id, to_id, kind) VALUES ('g', 'p', 'depends_on')"); err == nil {
		t.Error("a second link on the pair (p, g) was stored after 0008")
	}
	// A link to a task this replica doesn't have is now storable.
	if _, err := s.db.Exec("INSERT INTO task_links (from_id, to_id, kind) VALUES ('p', 'elsewhere', 'blocks')"); err != nil {
		t.Errorf("a link to an unknown task: %v", err)
	}
}
