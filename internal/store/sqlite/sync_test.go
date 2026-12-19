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
	"maps"
	"math"
	"path/filepath"
	"slices"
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

// openSync opens a temporary store on a settable clock at syncNow.
func openSync(t *testing.T) (*Store, *testutil.Settable, string) {
	t.Helper()
	clock := testutil.NewSettable(syncNow)
	path := filepath.Join(t.TempDir(), "dayplan.db")
	s, err := Open(context.Background(), path, WithClock(clock))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, clock, path
}

func syncTask(id domain.ID) domain.Task {
	return domain.Task{
		ID: id, Day: domain.NewDay(2026, 12, 19), Rank: "V", Title: string(id),
		CreatedAt: time.UnixMilli(1000), UpdatedAt: time.UnixMilli(1000),
	}
}

func apply(t *testing.T, s *Store, m core.Mutation) {
	t.Helper()
	if _, err := s.Apply(context.Background(), m); err != nil {
		t.Fatal(err)
	}
}

func ackAll(t *testing.T, s *Store) {
	t.Helper()
	if err := s.AckOutbox(context.Background(), ^uint64(0)); err != nil {
		t.Fatal(err)
	}
}

func groupsOf(ws []core.GroupWrite) []domain.Group {
	var out []domain.Group
	for _, w := range ws {
		out = append(out, w.Group)
	}
	return out
}

func TestApplyRecordsTaskGroups(t *testing.T) {
	s, _, _ := openSync(t)
	a := syncTask("a")
	apply(t, s, core.Mutation{Insert: []domain.Task{a}})
	ws := outbox(t, s)
	if len(ws) != 8 {
		t.Fatalf("insert recorded %v, want all 8 task groups", groupsOf(ws))
	}
	for i, w := range ws {
		if i > 0 && w.Stamp.Compare(ws[i-1].Stamp) <= 0 {
			t.Errorf("stamps not increasing: %+v after %+v", w.Stamp, ws[i-1].Stamp)
		}
	}
	ackAll(t, s)

	tests := []struct {
		name string
		m    core.Mutation
		want []domain.Group
	}{
		{"unchanged upsert records nothing", core.Mutation{Upsert: []domain.Task{a}}, nil},
		{"updated_at alone records nothing", core.Mutation{Upsert: []domain.Task{func() domain.Task {
			x := a
			x.UpdatedAt = time.UnixMilli(5000)
			return x
		}()}}, nil},
		{"title and priority", core.Mutation{Upsert: []domain.Task{func() domain.Task {
			x := a
			x.Title, x.Priority = "new", domain.PriorityHigh
			return x
		}()}}, []domain.Group{domain.GroupPriority, domain.GroupTitle}},
		{"remove is alive=false", core.Mutation{Remove: []domain.ID{"a"}}, []domain.Group{domain.GroupAlive}},
		{"removing again records nothing", core.Mutation{Remove: []domain.ID{"a"}}, nil},
		{"remove of an unknown task records nothing", core.Mutation{Remove: []domain.ID{"zz"}}, nil},
		{"upsert of a deleted row is alive=true", core.Mutation{Upsert: []domain.Task{func() domain.Task {
			x := a
			x.Title, x.Priority = "new", domain.PriorityHigh
			return x
		}()}}, []domain.Group{domain.GroupAlive}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apply(t, s, tt.m)
			ws := outbox(t, s)
			if got := groupsOf(ws); !slices.Equal(got, tt.want) {
				t.Errorf("recorded %v, want %v", got, tt.want)
			}
			ackAll(t, s)
		})
	}
}

// AC-18 (store level): a failed transaction records nothing and leaves the clock where it was.
func TestApplyFailureRecordsNothing(t *testing.T) {
	s, _, _ := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	ackAll(t, s)
	last := s.hlc.Last()
	_, err := s.Apply(context.Background(), core.Mutation{
		Upsert: []domain.Task{func() domain.Task { x := syncTask("a"); x.Title = "changed"; return x }()},
		Insert: []domain.Task{syncTask("a")},
	})
	if !errors.Is(err, core.ErrConflict) {
		t.Fatalf("Apply = %v, want ErrConflict", err)
	}
	if ws := outbox(t, s); len(ws) != 0 {
		t.Errorf("failed Apply recorded %v", groupsOf(ws))
	}
	if s.hlc.Last() != last {
		t.Errorf("clock moved from %+v to %+v on a failed Apply", last, s.hlc.Last())
	}
	var stamps int
	if err := s.db.QueryRow("SELECT count(*) FROM sync_stamps WHERE grp = 'title' AND wall > ?", last.Wall).Scan(&stamps); err != nil || stamps != 0 {
		t.Errorf("stamps written by a failed Apply: %d, %v", stamps, err)
	}
}

// AC-19 (store level): stamps keep increasing across a reopen with the wall clock set back.
func TestClockPersistsAcrossReopen(t *testing.T) {
	ctx := context.Background()
	s, clock, path := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	ws := outbox(t, s)
	high := ws[len(ws)-1].Stamp
	_ = s.Close()

	clock.Set(syncNow.Add(-time.Hour))
	s, err := Open(ctx, path, WithClock(clock))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ackAll(t, s)
	x := syncTask("a")
	x.Title = "later"
	apply(t, s, core.Mutation{Upsert: []domain.Task{x}})
	ws = outbox(t, s)
	if len(ws) != 1 || ws[0].Stamp.Compare(high) <= 0 {
		t.Errorf("after reopen with the clock back: %+v, want one write after %+v", ws, high)
	}
}

// AC-16 (store level): a write replacing a pending entry after it was read survives the ack.
func TestAckKeepsLaterReplacement(t *testing.T) {
	s, _, _ := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a"), syncTask("b")}})
	read := outbox(t, s)
	upTo := read[len(read)-1].Seq
	x := syncTask("a")
	x.Title = "again"
	apply(t, s, core.Mutation{Upsert: []domain.Task{x}})
	if err := s.AckOutbox(context.Background(), upTo); err != nil {
		t.Fatal(err)
	}
	ws := outbox(t, s)
	if len(ws) != 1 || ws[0].ID != "a" || ws[0].Group != domain.GroupTitle || ws[0].Seq <= upTo ||
		string(ws[0].Value) != `{"title":"again"}` {
		t.Errorf("after ack: %+v, want only a's new title above seq %d", ws, upTo)
	}
}

func linkRows(t *testing.T, s *Store) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM task_links").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func valuesOf(ws []core.GroupWrite) []string {
	var out []string
	for _, w := range ws {
		out = append(out, string(w.Entity)+" "+w.ID+" "+string(w.Group)+" "+string(w.Value))
	}
	return out
}

// AC-9–11 (store level): unlink leaves a tombstone row; relinking the pair the other way round
// updates that row; removing nothing or a tombstone again records nothing.
func TestLinkTombstones(t *testing.T) {
	s, _, _ := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a"), syncTask("b")}})
	ackAll(t, s)
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	ba := domain.Link{Prereq: "b", Dependent: "a", Kind: domain.LinkDependsOn}
	pair := []domain.Pair{ab.Pair()}

	tests := []struct {
		name  string
		m     core.Mutation
		want  []string
		links int
	}{
		{
			"link",
			core.Mutation{LinkUpsert: []domain.Link{ab}},
			[]string{`link a/b link {"present":true,"kind":"blocks","prereq":"a"}`},
			1,
		},
		{"relink unchanged records nothing", core.Mutation{LinkRemove: pair, LinkUpsert: []domain.Link{ab}}, nil, 1},
		{
			"unlink",
			core.Mutation{LinkRemove: pair},
			[]string{`link a/b link {"present":false,"kind":"blocks","prereq":"a"}`},
			0,
		},
		{"unlink again records nothing", core.Mutation{LinkRemove: pair}, nil, 0},
		{"unlink a pair never linked records nothing", core.Mutation{LinkRemove: []domain.Pair{domain.PairOf("a", "zz")}}, nil, 0},
		{
			"relink the other way round",
			core.Mutation{LinkUpsert: []domain.Link{ba}},
			[]string{`link a/b link {"present":true,"kind":"depends_on","prereq":"b"}`},
			1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apply(t, s, tt.m)
			if got := valuesOf(outbox(t, s)); !slices.Equal(got, tt.want) {
				t.Errorf("recorded %q, want %q", got, tt.want)
			}
			if got := len(loadLinks(t, s)); got != tt.links {
				t.Errorf("LoadLinks has %d links, want %d", got, tt.links)
			}
			if n := linkRows(t, s); n != 1 {
				t.Errorf("task_links rows = %d, want the pair's single row", n)
			}
			ackAll(t, s)
		})
	}
	if got := loadLinks(t, s); got[ab.Pair()] != ba {
		t.Errorf("LoadLinks = %v, want %v", got, ba)
	}
}

// AC-12–14 (store level): reminders and series are tombstoned with their last values, revived
// by an upsert, and skipped by the loads.
func TestReminderAndSeriesTombstones(t *testing.T) {
	ctx := context.Background()
	s, _, path := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	ackAll(t, s)
	r := domain.Reminder{Task: "a", At: time.UnixMilli(60_000)}
	sr := domain.Series{ID: "s", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Anchor: domain.NewDay(2026, 12, 19), Open: "a"}

	apply(t, s, core.Mutation{ReminderUpsert: []domain.Reminder{r}, SeriesUpsert: []domain.Series{sr}})
	if got := len(outbox(t, s)); got != 4 {
		t.Errorf("set reminder + series recorded %d writes, want 4", got)
	}
	ackAll(t, s)
	apply(t, s, core.Mutation{ReminderRemove: []domain.ID{"a"}, SeriesRemove: []domain.ID{"s"}})
	want := []string{
		`series s present {"present":false}`,
		`reminder a reminder {"present":false,"at":60000}`,
	}
	if got := valuesOf(outbox(t, s)); !slices.Equal(got, want) {
		t.Errorf("tombstones recorded %q, want %q", got, want)
	}
	ackAll(t, s)
	apply(t, s, core.Mutation{ReminderRemove: []domain.ID{"a", "zz"}, SeriesRemove: []domain.ID{"s", "zz"}})
	if got := outbox(t, s); len(got) != 0 {
		t.Errorf("removing tombstones or unknown rows recorded %q", valuesOf(got))
	}
	_ = s.Close()

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if got := loadReminders(t, s); len(got) != 0 {
		t.Errorf("LoadReminders after restart = %v, want none", got)
	}
	if got := loadSeries(t, s); len(got) != 0 {
		t.Errorf("LoadSeries after restart = %v, want none", got)
	}
	apply(t, s, core.Mutation{ReminderUpsert: []domain.Reminder{r}, SeriesUpsert: []domain.Series{sr}})
	if got := loadReminders(t, s); !got["a"].Equal(r.At) {
		t.Errorf("revived reminder = %v", got)
	}
	if got := loadSeries(t, s); got["s"] != sr {
		t.Errorf("revived series = %v", got)
	}
	want = []string{`series s present {"present":true}`, `reminder a reminder {"present":true,"at":60000}`}
	if got := valuesOf(outbox(t, s)); !slices.Equal(got, want) {
		t.Errorf("revival recorded %q, want %q", got, want)
	}
}

// AC-18 (store level): a write that fails after its group writes were recorded (here, saving the
// clock) rolls them back and leaves the in-memory clock where it was.
func TestApplyFailureAfterRecording(t *testing.T) {
	s, _, _ := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	ackAll(t, s)
	if _, err := s.db.Exec(`CREATE TRIGGER fail_clock BEFORE UPDATE ON sync_replica
		BEGIN SELECT RAISE(ABORT, 'clock write failed'); END`); err != nil {
		t.Fatal(err)
	}
	last := s.hlc.Last()
	x := syncTask("a")
	x.Title = "changed"
	if _, err := s.Apply(context.Background(), core.Mutation{Upsert: []domain.Task{x}}); err == nil {
		t.Fatal("Apply succeeded with a failing clock write")
	}
	if ws := outbox(t, s); len(ws) != 0 {
		t.Errorf("failed Apply left %q in the outbox", valuesOf(ws))
	}
	if s.hlc.Last() != last {
		t.Errorf("clock moved from %+v to %+v on a failed Apply", last, s.hlc.Last())
	}
	var title string
	if err := s.db.QueryRow("SELECT title FROM tasks WHERE id = 'a'").Scan(&title); err != nil || title != "a" {
		t.Errorf("title = %q, %v; want the old one", title, err)
	}
	var stamps int
	if err := s.db.QueryRow("SELECT count(*) FROM sync_stamps WHERE grp = 'title' AND (wall > ? OR (wall = ? AND counter > ?))",
		last.Wall, last.Wall, int64(last.Counter)).Scan(&stamps); err != nil || stamps != 0 {
		t.Errorf("stamps written by a failed Apply: %d, %v", stamps, err)
	}
}

// A local write to a group whose stored stamp is far ahead (another replica's wrong clock) is
// stamped above it, Apply returns the stamps it recorded, and the clock stays capped.
func TestApplyStampsAboveStoredStamp(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	a := syncTask("a")
	apply(t, s, core.Mutation{Insert: []domain.Task{a}})
	far := domain.Stamp{Wall: syncNow.Add(2 * 365 * 24 * time.Hour).UnixMilli(), Counter: 3, Replica: "zzzz"}
	if err := s.inTx(ctx, func(tx *sql.Tx) error {
		return putStamp(ctx, tx, domain.EntityTask, "a", domain.GroupTitle, far)
	}); err != nil {
		t.Fatal(err)
	}
	ackAll(t, s)

	a.Title, a.Notes = "renamed", "notes"
	stamps, err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{a}})
	if err != nil {
		t.Fatal(err)
	}
	ws := byGroup(outbox(t, s))
	title, notes := ws[groupKey{domain.EntityTask, "a", domain.GroupTitle}], ws[groupKey{domain.EntityTask, "a", domain.GroupNotes}]
	if title.Stamp.Compare(far) <= 0 {
		t.Errorf("title stamped %+v, want above the stored %+v", title.Stamp, far)
	}
	if limit := syncNow.Add(domain.MaxSkew).UnixMilli(); notes.Stamp.Wall > limit {
		t.Errorf("notes stamped at wall %d, past the clock cap %d", notes.Stamp.Wall, limit)
	}
	want := core.Stamps{
		{Entity: domain.EntityTask, ID: "a", Group: domain.GroupTitle}: title.Stamp,
		{Entity: domain.EntityTask, ID: "a", Group: domain.GroupNotes}: notes.Stamp,
	}
	if !maps.Equal(stamps, want) {
		t.Errorf("Apply returned %v, want %v", stamps, want)
	}
	if last := s.LastStamp(); last.Wall > syncNow.Add(domain.MaxSkew).UnixMilli() {
		t.Errorf("clock moved to %+v, past the cap", last)
	}
}

// A delete records the store clock's time, not the system's.
func TestDeleteUsesStoreClock(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	apply(t, s, core.Mutation{Remove: []domain.ID{"a"}})
	var deleted int64
	if err := s.db.QueryRowContext(ctx, "SELECT deleted_at FROM tasks WHERE id = 'a'").Scan(&deleted); err != nil {
		t.Fatal(err)
	}
	if deleted != syncNow.UnixMilli() {
		t.Errorf("deleted_at = %d, want the store clock's %d", deleted, syncNow.UnixMilli())
	}
}

// A register another device wrote at the very limit of the stamp range can't be changed locally:
// any stamp above it would be invalid for every peer, so the write is refused whole (review r2).
func TestApplyRefusesStampPastTheLimit(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	a := syncTask("a")
	apply(t, s, core.Mutation{Insert: []domain.Task{a}})
	top := domain.Stamp{Wall: domain.MaxStampWall, Counter: math.MaxUint32, Replica: "zzzz"}
	if err := s.inTx(ctx, func(tx *sql.Tx) error {
		return putStamp(ctx, tx, domain.EntityTask, "a", domain.GroupTitle, top)
	}); err != nil {
		t.Fatal(err)
	}
	ackAll(t, s)
	clock := s.LastStamp()
	renamed := a
	renamed.Title, renamed.Notes = "renamed", "notes"
	if _, err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{renamed}}); !errors.Is(err, core.ErrPrecondition) {
		t.Fatalf("Apply = %v, want ErrPrecondition", err)
	}
	if ws := outbox(t, s); len(ws) != 0 {
		t.Errorf("a refused write queued %v", groupsOf(ws))
	}
	if s.LastStamp() != clock {
		t.Errorf("clock moved to %+v, want %+v", s.LastStamp(), clock)
	}
	var title string
	if err := s.db.QueryRow("SELECT title FROM tasks WHERE id = 'a'").Scan(&title); err != nil || title != a.Title {
		t.Errorf("title %q (%v), want the stored %q", title, err, a.Title)
	}
	// One step below the limit still leaves room: the write goes through with a valid stamp.
	below := top
	below.Counter--
	if err := s.inTx(ctx, func(tx *sql.Tx) error {
		return putStamp(ctx, tx, domain.EntityTask, "a", domain.GroupTitle, below)
	}); err != nil {
		t.Fatal(err)
	}
	stamps, err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{renamed}})
	if err != nil {
		t.Fatal(err)
	}
	if st := stamps[core.GroupKey{Entity: domain.EntityTask, ID: "a", Group: domain.GroupTitle}]; !domain.ValidStamp(st) || st.Compare(below) <= 0 {
		t.Errorf("title stamped %+v, want valid and above %+v", st, below)
	}
}
