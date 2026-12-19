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

// Package sqlite is the SQLite implementation of core.Store. It is the only package that
// imports the SQLite driver. See docs/adr/0002-local-sqlite-store.md.
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	driver "modernc.org/sqlite" // registers the "sqlite" driver
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Store persists tasks in a single SQLite file.
type Store struct {
	db    *sql.DB
	clock core.Clock
	// mu guards hlc, the replica's clock, adopted after every committed write. Apply has one
	// serialised writer (core.Store), but a later remote merge must not race it.
	mu  sync.Mutex
	hlc domain.HLC
}

var _ core.Store = (*Store)(nil)

// Option configures a Store.
type Option func(*Store)

// WithClock sets the wall clock the replica's hybrid logical clock reads (default
// core.SystemClock).
func WithClock(c core.Clock) Option { return func(s *Store) { s.clock = c } }

// Open opens (creating if needed) the database at path and applies pending migrations.
func Open(ctx context.Context, path string, opts ...Option) (*Store, error) {
	q := url.Values{}
	for _, p := range []string{"journal_mode(WAL)", "synchronous(NORMAL)", "foreign_keys(1)", "busy_timeout(5000)"} {
		q.Add("_pragma", p)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// One connection: the core is the single writer, and SQLite serialises writes anyway.
	db.SetMaxOpenConns(1)
	s := &Store{db: db, clock: core.SystemClock{}}
	for _, o := range opts {
		o(s)
	}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.loadReplica(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// seeds are the Go steps of migrations, run after the version's SQL in its transaction, with the
// store clock's current time. A shipped seed is frozen like its SQL (see seed0007).
var seeds = map[int]func(ctx context.Context, tx *sql.Tx, now time.Time) error{
	7: seed0007,
}

// migrate applies every migrations/NNNN_*.sql file whose number is above user_version, each
// with its Go seed step, if any, in one transaction.
func (s *Store) migrate(ctx context.Context) error {
	var current int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		name := strings.TrimPrefix(f, "migrations/")
		version, err := strconv.Atoi(strings.SplitN(name, "_", 2)[0])
		if err != nil {
			return fmt.Errorf("migration %s: bad name: %w", name, err)
		}
		if version <= current {
			continue
		}
		body, err := migrations.ReadFile(f)
		if err != nil {
			return err
		}
		if err := s.inTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(body)); err != nil {
				return err
			}
			if seed := seeds[version]; seed != nil {
				if err := seed(ctx, tx, s.clock.Now()); err != nil {
					return err
				}
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version))
			return err
		}); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}

// taskColumns are the tasks columns the store reads and writes.
const taskColumns = `id, parent_id, day, rank, title, notes, priority, phase, postpone_count,
	created_at, updated_at, completed_at, collapsed, completed_with_parent, series_id, status_note,
	reopen_phase`

// Load implements core.Store.
func (s *Store) Load(ctx context.Context) ([]domain.Task, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+taskColumns+" FROM tasks WHERE deleted_at IS NULL")
	if err != nil {
		return nil, fmt.Errorf("load tasks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []domain.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// LoadLinks implements core.Store. It returns every stored link, including links of
// soft-deleted tasks.
func (s *Store) LoadLinks(ctx context.Context) ([]domain.Link, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT from_id, to_id, kind FROM task_links WHERE present = 1")
	if err != nil {
		return nil, fmt.Errorf("load links: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []domain.Link
	for rows.Next() {
		var from, to, kind string
		if err := rows.Scan(&from, &to, &kind); err != nil {
			return nil, fmt.Errorf("scan link: %w", err)
		}
		k, ok := linkKinds[kind]
		if !ok {
			return nil, fmt.Errorf("link %s→%s: unknown kind %q", from, to, kind)
		}
		out = append(out, domain.Link{Prereq: domain.ID(from), Dependent: domain.ID(to), Kind: k})
	}
	return out, rows.Err()
}

// LoadReminders implements core.Store. It returns every stored reminder, including reminders
// of soft-deleted tasks.
func (s *Store) LoadReminders(ctx context.Context) ([]domain.Reminder, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT task_id, remind_at FROM reminders WHERE present = 1")
	if err != nil {
		return nil, fmt.Errorf("load reminders: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []domain.Reminder
	for rows.Next() {
		var (
			id string
			at int64
		)
		if err := rows.Scan(&id, &at); err != nil {
			return nil, fmt.Errorf("scan reminder: %w", err)
		}
		out = append(out, domain.Reminder{Task: domain.ID(id), At: time.UnixMilli(at)})
	}
	return out, rows.Err()
}

// LoadDeleted implements core.Store: the creation time of every soft-deleted task.
func (s *Store) LoadDeleted(ctx context.Context) (map[domain.ID]time.Time, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, created_at FROM tasks WHERE deleted_at IS NOT NULL")
	if err != nil {
		return nil, fmt.Errorf("load deleted tasks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := make(map[domain.ID]time.Time)
	for rows.Next() {
		var (
			id      string
			created int64
		)
		if err := rows.Scan(&id, &created); err != nil {
			return nil, fmt.Errorf("scan deleted task: %w", err)
		}
		out[domain.ID(id)] = time.UnixMilli(created)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load deleted tasks: %w", err)
	}
	return out, nil
}

const seriesColumns = "id, cadence, weekdays, n, day_of_month, anchor_day, open_id"

// LoadSeries implements core.Store.
func (s *Store) LoadSeries(ctx context.Context) ([]domain.Series, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+seriesColumns+" FROM series WHERE present = 1")
	if err != nil {
		return nil, fmt.Errorf("load series: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []domain.Series
	for rows.Next() {
		sr, err := scanSeries(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sr)
	}
	return out, rows.Err()
}

// linkKinds maps the task_links.kind column to domain link kinds.
var linkKinds = map[string]domain.LinkKind{"blocks": domain.LinkBlocks, "depends_on": domain.LinkDependsOn}

// linkKindColumn returns the task_links.kind value of k.
func linkKindColumn(k domain.LinkKind) (string, error) {
	for col, kind := range linkKinds {
		if kind == k {
			return col, nil
		}
	}
	return "", fmt.Errorf("unknown link kind %d", k)
}

// pairIs selects the task_links row of an unordered pair (Lo, Hi): there is at most one.
const pairIs = "min(from_id, to_id) = ? AND max(from_id, to_id) = ?"

// Apply implements core.Store.
//
// Apply records the mutation's group writes in the same transaction (ADR 0032): it reads every
// entity the mutation touches before and after writing it, and records each group whose value
// changed, so the net effect counts and an unchanged save records nothing. The replica's clock
// is adopted only once the transaction commits. It returns the stamps it recorded.
func (s *Store) Apply(ctx context.Context, m core.Mutation) (core.Stamps, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := &recorder{clock: s.hlc, now: s.clock.Now()}
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		rec.tx = tx
		refs := touched(m)
		before := make([]map[domain.Group][]byte, len(refs))
		for i, r := range refs {
			var err error
			if before[i], err = r.groups(ctx, tx); err != nil {
				return err
			}
		}
		if err := s.write(ctx, tx, m); err != nil {
			return err
		}
		for i, r := range refs {
			after, err := r.groups(ctx, tx)
			if err != nil {
				return err
			}
			if after == nil {
				continue // a remove of something that was never stored
			}
			if err := rec.changed(ctx, r.entity, r.id, before[i], after); err != nil {
				return err
			}
		}
		return rec.saveClock(ctx)
	})
	if err != nil {
		return nil, err
	}
	s.hlc = rec.clock
	return nil, nil
}

// write applies m's rows in tx.
func (*Store) write(ctx context.Context, tx *sql.Tx, m core.Mutation) error {
	for _, t := range m.Insert {
		// A plain INSERT: any existing row, even a soft-deleted one, is a conflict.
		if _, err := tx.ExecContext(ctx, `INSERT INTO tasks (`+taskColumns+`, deleted_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL)`, taskArgs(t)...,
		); err != nil {
			if isPrimaryKeyViolation(err) {
				return fmt.Errorf("insert task %s: %w", t.ID, core.ErrConflict)
			}
			return fmt.Errorf("insert task %s: %w", t.ID, err)
		}
	}
	for _, t := range m.Upsert {
		if _, err := tx.ExecContext(ctx, `INSERT INTO tasks (`+taskColumns+`, deleted_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL)
			ON CONFLICT (id) DO UPDATE SET
				parent_id = excluded.parent_id, day = excluded.day, rank = excluded.rank,
				title = excluded.title, notes = excluded.notes, priority = excluded.priority,
				phase = excluded.phase, postpone_count = excluded.postpone_count,
				updated_at = excluded.updated_at, completed_at = excluded.completed_at,
				collapsed = excluded.collapsed, completed_with_parent = excluded.completed_with_parent,
				series_id = excluded.series_id, status_note = excluded.status_note,
				reopen_phase = excluded.reopen_phase, deleted_at = NULL`, taskArgs(t)...,
		); err != nil {
			return fmt.Errorf("upsert task %s: %w", t.ID, err)
		}
	}
	now := time.Now().UnixMilli()
	for _, id := range m.Remove {
		if _, err := tx.ExecContext(ctx, "UPDATE tasks SET deleted_at = ? WHERE id = ?", now, string(id)); err != nil {
			return fmt.Errorf("delete task %s: %w", id, err)
		}
	}
	for _, p := range m.LinkRemove {
		if _, err := tx.ExecContext(ctx, "UPDATE task_links SET present = 0 WHERE "+pairIs,
			string(p.Lo), string(p.Hi)); err != nil {
			return fmt.Errorf("unlink %s %s: %w", p.Lo, p.Hi, err)
		}
	}
	for _, l := range m.LinkUpsert {
		kind, err := linkKindColumn(l.Kind)
		if err != nil {
			return fmt.Errorf("link %s→%s: %w", l.Prereq, l.Dependent, err)
		}
		// A pair keeps one row: relinking it (in any direction) updates its tombstone in place.
		p := l.Pair()
		res, err := tx.ExecContext(ctx, "UPDATE task_links SET from_id = ?, to_id = ?, kind = ?, present = 1 WHERE "+pairIs,
			string(l.Prereq), string(l.Dependent), kind, string(p.Lo), string(p.Hi))
		if err != nil {
			return fmt.Errorf("link %s→%s: %w", l.Prereq, l.Dependent, err)
		}
		if n, err := res.RowsAffected(); err != nil || n > 0 {
			if err != nil {
				return fmt.Errorf("link %s→%s: %w", l.Prereq, l.Dependent, err)
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO task_links (from_id, to_id, kind) VALUES (?, ?, ?)",
			string(l.Prereq), string(l.Dependent), kind); err != nil {
			return fmt.Errorf("link %s→%s: %w", l.Prereq, l.Dependent, err)
		}
	}
	for _, id := range m.ReminderRemove {
		if _, err := tx.ExecContext(ctx, "UPDATE reminders SET present = 0 WHERE task_id = ?", string(id)); err != nil {
			return fmt.Errorf("clear reminder of %s: %w", id, err)
		}
	}
	for _, r := range m.ReminderUpsert {
		if _, err := tx.ExecContext(ctx, `INSERT INTO reminders (task_id, remind_at) VALUES (?, ?)
			ON CONFLICT (task_id) DO UPDATE SET remind_at = excluded.remind_at, present = 1`,
			string(r.Task), r.At.UnixMilli()); err != nil {
			return fmt.Errorf("set reminder of %s: %w", r.Task, err)
		}
	}
	for _, id := range m.SeriesRemove {
		if _, err := tx.ExecContext(ctx, "UPDATE series SET present = 0 WHERE id = ?", string(id)); err != nil {
			return fmt.Errorf("remove series %s: %w", id, err)
		}
	}
	for _, sr := range m.SeriesUpsert {
		if _, err := tx.ExecContext(ctx, `INSERT INTO series (`+seriesColumns+`)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				cadence = excluded.cadence, weekdays = excluded.weekdays, n = excluded.n,
				day_of_month = excluded.day_of_month, anchor_day = excluded.anchor_day,
				open_id = excluded.open_id, present = 1`,
			string(sr.ID), int(sr.Rule.Cadence), int(sr.Rule.Weekdays), sr.Rule.N, sr.Rule.DayOfMonth,
			sr.Anchor.String(), string(sr.Open),
		); err != nil {
			return fmt.Errorf("upsert series %s: %w", sr.ID, err)
		}
	}
	return nil
}

func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// taskArgs returns the values of t for the taskColumns, in order.
func taskArgs(t domain.Task) []any {
	return []any{
		string(t.ID), nullString(string(t.ParentID)), t.Day.String(), t.Rank, t.Title, t.Notes,
		int(t.Priority), int(t.Phase), t.PostponeCount,
		t.CreatedAt.UnixMilli(), t.UpdatedAt.UnixMilli(), nullTime(t.CompletedAt),
		t.Collapsed, t.CompletedWithParent, nullString(string(t.SeriesID)), t.StatusNote,
		int(t.ReopenPhase),
	}
}

// isPrimaryKeyViolation reports whether err is SQLite rejecting a duplicate primary key.
func isPrimaryKeyViolation(err error) bool {
	var serr *driver.Error
	return errors.As(err, &serr) && serr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY
}

// scanTask scans the taskColumns of rows, then any extra columns into extra.
func scanTask(rows *sql.Rows, extra ...any) (domain.Task, error) {
	var (
		t                            domain.Task
		id, day                      string
		parent, series               sql.NullString
		created, updated             int64
		completed                    sql.NullInt64
		priority, phase, reopen, ppc int
	)
	dest := []any{
		&id, &parent, &day, &t.Rank, &t.Title, &t.Notes, &priority, &phase,
		&ppc, &created, &updated, &completed, &t.Collapsed, &t.CompletedWithParent, &series,
		&t.StatusNote, &reopen,
	}
	if err := rows.Scan(append(dest, extra...)...); err != nil {
		return domain.Task{}, fmt.Errorf("scan task: %w", err)
	}
	var err error
	if t.Day, err = domain.ParseDay(day); err != nil {
		return domain.Task{}, fmt.Errorf("task %s: %w", id, err)
	}
	if priority < int(domain.PriorityNone) || priority > int(domain.PriorityHigh) ||
		phase < int(domain.PhaseTodo) || phase > int(domain.PhaseBlocked) {
		return domain.Task{}, fmt.Errorf("task %s: invalid priority %d or phase %d", id, priority, phase)
	}
	if reopen < int(domain.PhaseTodo) || reopen > int(domain.PhaseBlocked) || reopen == int(domain.PhaseDone) {
		return domain.Task{}, fmt.Errorf("task %s: invalid reopen phase %d", id, reopen)
	}
	t.ID, t.ParentID, t.SeriesID = domain.ID(id), domain.ID(parent.String), domain.ID(series.String)
	t.Priority, t.Phase, t.PostponeCount = domain.Priority(priority), domain.Phase(phase), ppc //nolint:gosec // range checked above
	t.ReopenPhase = domain.Phase(reopen)                                                       //nolint:gosec // range checked above
	t.CreatedAt, t.UpdatedAt = time.UnixMilli(created), time.UnixMilli(updated)
	if completed.Valid {
		t.CompletedAt = time.UnixMilli(completed.Int64)
	}
	return t, nil
}

// scanSeries scans the seriesColumns of rows, then any extra columns into extra.
func scanSeries(rows *sql.Rows, extra ...any) (domain.Series, error) {
	var (
		sr                               domain.Series
		id, anchor, open                 string
		cadence, weekdays, n, dayOfMonth int64
	)
	if err := rows.Scan(append([]any{&id, &cadence, &weekdays, &n, &dayOfMonth, &anchor, &open}, extra...)...); err != nil {
		return domain.Series{}, fmt.Errorf("scan series: %w", err)
	}
	var err error
	if sr.Anchor, err = domain.ParseDay(anchor); err != nil {
		return domain.Series{}, fmt.Errorf("series %s: %w", id, err)
	}
	// The CHECK constraints hold these bounds; check them anyway before narrowing.
	if cadence < int64(domain.CadenceDaily) || cadence > int64(domain.CadenceMonthly) ||
		weekdays < 0 || weekdays > 127 || n < 0 || n > 365 || dayOfMonth < 0 || dayOfMonth > 31 {
		return domain.Series{}, fmt.Errorf("series %s: invalid rule (cadence %d, weekdays %d, n %d, day of month %d)",
			id, cadence, weekdays, n, dayOfMonth)
	}
	sr.ID, sr.Open = domain.ID(id), domain.ID(open)
	sr.Rule = domain.Rule{
		Cadence:    domain.Cadence(cadence),     //nolint:gosec // range checked above
		Weekdays:   domain.WeekdaySet(weekdays), //nolint:gosec // range checked above
		N:          int(n),
		DayOfMonth: int(dayOfMonth),
	}
	return sr, nil
}

func nullString(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }

func nullTime(t time.Time) sql.NullInt64 {
	if t.IsZero() {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: t.UnixMilli(), Valid: true}
}
