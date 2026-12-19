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
	"path/filepath"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// syncNow is the wall clock of the sync store tests.
var syncNow = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

// outbox reads every pending group write of s.
func outbox(t *testing.T, s *Store) []core.GroupWrite {
	t.Helper()
	ws, err := s.Outbox(context.Background(), 10_000)
	if err != nil {
		t.Fatal(err)
	}
	return ws
}

// groupKey names a group write in test failures and maps.
type groupKey struct {
	e  domain.Entity
	id string
	g  domain.Group
}

func byGroup(ws []core.GroupWrite) map[groupKey]core.GroupWrite {
	out := map[groupKey]core.GroupWrite{}
	for _, w := range ws {
		out[groupKey{w.Entity, w.ID, w.Group}] = w
	}
	return out
}

func replicaOf(t *testing.T, s *Store) string {
	t.Helper()
	var r string
	if err := s.db.QueryRow("SELECT replica FROM sync_replica").Scan(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

// seedV6 creates a database at schema 6 holding a live parent and subtask, a soft-deleted task,
// a link, a series and a reminder (of the deleted task, kept for undo).
func seedV6(t *testing.T, path string) {
	t.Helper()
	openAtVersion(t, path, 6)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, q := range []string{
		`INSERT INTO tasks (id, parent_id, day, rank, title, notes, priority, phase, postpone_count, created_at,
			updated_at, completed_at, deleted_at, collapsed, completed_with_parent, series_id, status_note, reopen_phase)
		VALUES
		('p', NULL, '2026-12-01', 'V', 'parent', 'n', 3, 1, 2, 1000, 2000, NULL, NULL, 1, 0, 's', '', 0),
		('c', 'p', '2026-12-01', 'V', 'child', '', 0, 2, 0, 1000, 3000, 3000, NULL, 0, 1, NULL, 'ok', 1),
		('g', NULL, '2026-12-02', 'l', 'gone', '', 0, 0, 0, 1500, 1500, NULL, 4000, 0, 0, NULL, '', 0)`,
		`INSERT INTO task_links (from_id, to_id, kind) VALUES ('p', 'g', 'blocks')`,
		`INSERT INTO series (id, cadence, weekdays, n, day_of_month, anchor_day, open_id)
			VALUES ('s', 1, 0, 0, 0, '2026-12-01', 'p')`,
		`INSERT INTO reminders (task_id, remind_at) VALUES ('g', 5000)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

// AC-20: an existing database upgrades in place: same data, a replica, and every group of every
// entity (soft-deleted tasks as alive=false) queued from that replica; reopening adds nothing.
func TestMigrationSeedsOutbox(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	seedV6(t, path)
	s, err := Open(ctx, path, WithClock(testutil.Fixed(syncNow)))
	if err != nil {
		t.Fatal(err)
	}

	tasks, err := s.Load(ctx)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("Load = %d tasks, %v; want p and c", len(tasks), err)
	}
	if got := loadLinks(t, s); len(got) != 1 {
		t.Errorf("links = %v, want p→g", got)
	}
	if got := loadSeries(t, s); len(got) != 1 || got["s"].Open != "p" {
		t.Errorf("series = %v, want s open at p", got)
	}
	if got := loadReminders(t, s); len(got) != 1 || !got["g"].Equal(time.UnixMilli(5000)) {
		t.Errorf("reminders = %v, want g at 5000", got)
	}

	replica := replicaOf(t, s)
	ws := outbox(t, s)
	if want := 3*8 + 1 + 3 + 1; len(ws) != want {
		t.Fatalf("outbox holds %d writes, want %d (3 tasks × 8 groups, a link, 3 series groups, a reminder)", len(ws), want)
	}
	got := byGroup(ws)
	seen := map[domain.Stamp]bool{}
	for _, w := range ws {
		if w.Stamp.Replica != replica || w.Version != domain.GroupSchemaV1 {
			t.Errorf("%s %s %s: replica %q version %d, want %q and %d", w.Entity, w.ID, w.Group,
				w.Stamp.Replica, w.Version, replica, domain.GroupSchemaV1)
		}
		if w.Stamp.Wall != syncNow.UnixMilli() || seen[w.Stamp] {
			t.Errorf("%s %s %s: stamp %+v not a fresh stamp at the migration's time", w.Entity, w.ID, w.Group, w.Stamp)
		}
		seen[w.Stamp] = true
	}
	for _, c := range []struct {
		k    groupKey
		want string
	}{
		{groupKey{domain.EntityTask, "g", domain.GroupAlive}, `{"alive":false,"created_at":1500}`},
		{groupKey{domain.EntityTask, "p", domain.GroupAlive}, `{"alive":true,"created_at":1000}`},
		{groupKey{domain.EntityTask, "c", domain.GroupPosition}, `{"day":"2026-12-01","parent":"p","rank":"V","postpone_count":0}`},
		{groupKey{domain.EntityTask, "c", domain.GroupStatus}, `{"phase":2,"completed_at":3000,"completed_with_parent":true,"reopen_phase":1,"status_note":"ok"}`},
		{groupKey{domain.EntityTask, "p", domain.GroupSeries}, `{"series":"s"}`},
		{groupKey{domain.EntityLink, "g/p", domain.GroupLink}, `{"present":true,"kind":"blocks","prereq":"p"}`},
		{groupKey{domain.EntitySeries, "s", domain.GroupOpen}, `{"open":"p"}`},
		{groupKey{domain.EntityReminder, "g", domain.GroupReminder}, `{"present":true,"at":5000}`},
	} {
		if string(got[c.k].Value) != c.want {
			t.Errorf("%v = %s, want %s", c.k, got[c.k].Value, c.want)
		}
	}
	// The stamps table holds the same stamps.
	var stamps int
	if err := s.db.QueryRow("SELECT count(*) FROM sync_stamps").Scan(&stamps); err != nil || stamps != len(ws) {
		t.Errorf("sync_stamps rows = %d, %v; want %d", stamps, err, len(ws))
	}
	_ = s.Close()

	s, err = Open(ctx, path, WithClock(testutil.Fixed(syncNow.Add(time.Hour))))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if r := replicaOf(t, s); r != replica {
		t.Errorf("replica after reopen = %q, want %q", r, replica)
	}
	if again := outbox(t, s); len(again) != len(ws) {
		t.Errorf("reopening changed the outbox: %d writes, want %d", len(again), len(ws))
	}
}

// AC-21: a failed upgrade leaves the database at the previous schema with its data, and the next
// open retries it.
func TestMigrationIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	seedV6(t, path)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	// A table in the way makes 0007 fail after its first statements.
	if _, err := db.Exec("CREATE TABLE sync_outbox (x INTEGER)"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	if s, err := Open(ctx, path); err == nil {
		_ = s.Close()
		t.Fatal("Open succeeded over a conflicting table")
	}
	db, err = sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	var version, replicaTables, tasks, present int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 6 {
		t.Errorf("user_version = %d, %v; want 6", version, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name = 'sync_replica'").Scan(&replicaTables); err != nil || replicaTables != 0 {
		t.Errorf("sync_replica tables = %d, %v; want 0 (rolled back)", replicaTables, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM pragma_table_info('task_links') WHERE name = 'present'").Scan(&present); err != nil || present != 0 {
		t.Errorf("task_links.present columns = %d, %v; want 0 (rolled back)", present, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM tasks").Scan(&tasks); err != nil || tasks != 3 {
		t.Errorf("tasks = %d, %v; want 3", tasks, err)
	}
	if _, err := db.Exec("DROP TABLE sync_outbox"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	defer func() { _ = s.Close() }()
	if ws := outbox(t, s); len(ws) != 29 {
		t.Errorf("outbox after the retry holds %d writes, want 29", len(ws))
	}
}

// A new database gets a replica, an empty outbox, and a different replica from any other.
func TestNewDatabaseReplica(t *testing.T) {
	a, _ := openTemp(t)
	b, _ := openTemp(t)
	ra, rb := replicaOf(t, a), replicaOf(t, b)
	if ra == "" || ra == rb {
		t.Errorf("replicas %q and %q, want two distinct IDs", ra, rb)
	}
	if ws := outbox(t, a); len(ws) != 0 {
		t.Errorf("new database outbox = %+v, want empty", ws)
	}
}

func TestOutboxLimitMustBePositive(t *testing.T) {
	s, _ := openTemp(t)
	for _, limit := range []int{0, -1} {
		if _, err := s.Outbox(context.Background(), limit); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("Outbox(%d) error = %v, want ErrInvalid", limit, err)
		}
	}
}
