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
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/nacx/dayplan/internal/domain"
)

// seed0007 is migration 0007's Go step (ADR 0032): it creates this install's replica and stamps
// and queues every existing group (soft-deleted tasks as alive=false), so the first sync publishes
// the whole state. It runs right after 0007's SQL, so it always sees schema 7.
//
// It is frozen like a shipped SQL migration: it reads with its own column lists for schema 7 and
// writes its own statements (never taskColumns, scanTask or the recorder, which follow later
// schemas), and encodes with the frozen schema-1 functions. Never edit it; a later migration that
// needs Go adds its own step.
func seed0007(ctx context.Context, tx *sql.Tx, now time.Time) error {
	s := seeder0007{tx: tx, clock: domain.NewHLC(uuid.NewString(), domain.Stamp{}), now: now}
	steps := []func(context.Context) error{s.tasks, s.links, s.series, s.reminders}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}
	last := s.clock.Last()
	_, err := tx.ExecContext(ctx, "INSERT INTO sync_replica (id, replica, wall, counter) VALUES (1, ?, ?, ?)",
		last.Replica, last.Wall, int64(last.Counter))
	return err
}

type seeder0007 struct {
	tx    *sql.Tx
	clock domain.HLC
	now   time.Time
}

// record stamps every group of one entity, in group order, and queues it.
func (s *seeder0007) record(ctx context.Context, e domain.Entity, id string, groups map[domain.Group][]byte) error {
	for _, g := range slices.Sorted(maps.Keys(groups)) {
		var st domain.Stamp
		s.clock, st = s.clock.Tick(s.now)
		if _, err := s.tx.ExecContext(ctx, `INSERT INTO sync_stamps (entity, entity_id, grp, wall, counter, replica)
			VALUES (?, ?, ?, ?, ?, ?)`, string(e), id, string(g), st.Wall, int64(st.Counter), st.Replica); err != nil {
			return fmt.Errorf("seed stamp %s %s %s: %w", e, id, g, err)
		}
		if _, err := s.tx.ExecContext(ctx, `INSERT INTO sync_outbox (entity, entity_id, grp, value, version, wall, counter, replica)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, string(e), id, string(g), string(groups[g]), domain.GroupSchemaV1,
			st.Wall, int64(st.Counter), st.Replica); err != nil {
			return fmt.Errorf("seed outbox %s %s %s: %w", e, id, g, err)
		}
	}
	return nil
}

func (s *seeder0007) tasks(ctx context.Context) error {
	rows, err := s.tx.QueryContext(ctx, `SELECT id, parent_id, day, rank, title, notes, priority, phase,
		postpone_count, created_at, completed_at, deleted_at, collapsed, completed_with_parent, series_id,
		status_note, reopen_phase FROM tasks ORDER BY id`)
	if err != nil {
		return fmt.Errorf("seed tasks: %w", err)
	}
	type row struct {
		t     domain.Task
		alive bool
	}
	var all []row
	for rows.Next() {
		var (
			t                       domain.Task
			id, day                 string
			parent, series          sql.NullString
			created                 int64
			completed, deleted      sql.NullInt64
			priority, phase, reopen int64
		)
		if err := rows.Scan(&id, &parent, &day, &t.Rank, &t.Title, &t.Notes, &priority, &phase,
			&t.PostponeCount, &created, &completed, &deleted, &t.Collapsed, &t.CompletedWithParent, &series,
			&t.StatusNote, &reopen); err != nil {
			_ = rows.Close()
			return fmt.Errorf("seed tasks: %w", err)
		}
		if t.Day, err = domain.ParseDay(day); err != nil {
			_ = rows.Close()
			return fmt.Errorf("seed task %s: %w", id, err)
		}
		t.ID, t.ParentID, t.SeriesID = domain.ID(id), domain.ID(parent.String), domain.ID(series.String)
		t.Priority, t.Phase, t.ReopenPhase = domain.Priority(priority), domain.Phase(phase), domain.Phase(reopen) //nolint:gosec // CHECK-bounded columns
		t.CreatedAt = time.UnixMilli(created)
		if completed.Valid {
			t.CompletedAt = time.UnixMilli(completed.Int64)
		}
		all = append(all, row{t, !deleted.Valid})
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("seed tasks: %w", err)
	}
	for _, r := range all {
		if err := s.record(ctx, domain.EntityTask, string(r.t.ID), domain.TaskGroupsV1(r.t, r.alive)); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder0007) links(ctx context.Context) error {
	rows, err := s.tx.QueryContext(ctx, "SELECT from_id, to_id, kind FROM task_links ORDER BY min(from_id, to_id), max(from_id, to_id)")
	if err != nil {
		return fmt.Errorf("seed links: %w", err)
	}
	kinds := map[string]domain.LinkKind{"blocks": domain.LinkBlocks, "depends_on": domain.LinkDependsOn}
	var all []domain.Link
	for rows.Next() {
		var from, to, kind string
		if err := rows.Scan(&from, &to, &kind); err != nil {
			_ = rows.Close()
			return fmt.Errorf("seed links: %w", err)
		}
		all = append(all, domain.Link{Prereq: domain.ID(from), Dependent: domain.ID(to), Kind: kinds[kind]})
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("seed links: %w", err)
	}
	for _, l := range all {
		if err := s.record(ctx, domain.EntityLink, domain.PairID(l.Pair()), domain.LinkGroupsV1(l, true)); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder0007) series(ctx context.Context) error {
	rows, err := s.tx.QueryContext(ctx, "SELECT id, cadence, weekdays, n, day_of_month, anchor_day, open_id FROM series ORDER BY id")
	if err != nil {
		return fmt.Errorf("seed series: %w", err)
	}
	var all []domain.Series
	for rows.Next() {
		var (
			sr                               domain.Series
			id, anchor, open                 string
			cadence, weekdays, n, dayOfMonth int64
		)
		if err := rows.Scan(&id, &cadence, &weekdays, &n, &dayOfMonth, &anchor, &open); err != nil {
			_ = rows.Close()
			return fmt.Errorf("seed series: %w", err)
		}
		if sr.Anchor, err = domain.ParseDay(anchor); err != nil {
			_ = rows.Close()
			return fmt.Errorf("seed series %s: %w", id, err)
		}
		sr.ID, sr.Open = domain.ID(id), domain.ID(open)
		sr.Rule = domain.Rule{
			Cadence: domain.Cadence(cadence), Weekdays: domain.WeekdaySet(weekdays), //nolint:gosec // CHECK-bounded columns
			N: int(n), DayOfMonth: int(dayOfMonth),
		}
		all = append(all, sr)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("seed series: %w", err)
	}
	for _, sr := range all {
		if err := s.record(ctx, domain.EntitySeries, string(sr.ID), domain.SeriesGroupsV1(sr, true)); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder0007) reminders(ctx context.Context) error {
	rows, err := s.tx.QueryContext(ctx, "SELECT task_id, remind_at FROM reminders ORDER BY task_id")
	if err != nil {
		return fmt.Errorf("seed reminders: %w", err)
	}
	var all []domain.Reminder
	for rows.Next() {
		var (
			id string
			at int64
		)
		if err := rows.Scan(&id, &at); err != nil {
			_ = rows.Close()
			return fmt.Errorf("seed reminders: %w", err)
		}
		all = append(all, domain.Reminder{Task: domain.ID(id), At: time.UnixMilli(at)})
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("seed reminders: %w", err)
	}
	for _, r := range all {
		if err := s.record(ctx, domain.EntityReminder, string(r.Task), domain.ReminderGroupsV1(r, true)); err != nil {
			return err
		}
	}
	return nil
}
