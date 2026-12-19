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
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// loadReplica reads this install's replica and clock state into s.hlc.
func (s *Store) loadReplica(ctx context.Context) error {
	var (
		replica       string
		wall, counter int64
	)
	if err := s.db.QueryRowContext(ctx, "SELECT replica, wall, counter FROM sync_replica WHERE id = 1").
		Scan(&replica, &wall, &counter); err != nil {
		return fmt.Errorf("load replica: %w", err)
	}
	if counter < 0 || counter > math.MaxUint32 {
		return fmt.Errorf("load replica: invalid clock counter %d", counter)
	}
	s.hlc = domain.NewHLC(replica, domain.Stamp{Wall: wall, Counter: uint32(counter)})
	return nil
}

// recorder records the group writes of one transaction: a stamp per changed group and its
// pending outbox entry. Its clock is adopted by the Store only after the transaction commits.
type recorder struct {
	tx      *sql.Tx
	clock   domain.HLC
	now     time.Time
	written bool
	// stamps are the stamps recorded so far, by register.
	stamps core.Stamps
}

// changed records every group of after whose value differs from before's (all of them when
// before is nil), in group order, with the current value schema.
func (r *recorder) changed(ctx context.Context, e domain.Entity, id string, before, after map[domain.Group][]byte) error {
	for _, g := range slices.Sorted(maps.Keys(after)) {
		if prev, ok := before[g]; ok && bytes.Equal(prev, after[g]) {
			continue
		}
		if err := r.record(ctx, e, id, g, after[g]); err != nil {
			return err
		}
	}
	return nil
}

// record stamps one group write above the group's stored stamp (a local write always wins over
// the value it replaces) and replaces its pending outbox entry.
func (r *recorder) record(ctx context.Context, e domain.Entity, id string, g domain.Group, value []byte) error {
	floor, _, err := stampOf(ctx, r.tx, e, id, g)
	if err != nil {
		return err
	}
	clock, st := r.clock.TickAbove(r.now, floor)
	if !domain.ValidStamp(st) {
		// Another device wrote this register at the very limit of the stamp range: a stamp above
		// it would be rejected by every peer, so the write is refused (ADR 0033).
		return fmt.Errorf("%w: %s %s %s was written by another device with a time past year 9999; it can't be changed",
			core.ErrPrecondition, e, id, g)
	}
	r.clock = clock
	r.written = true
	if r.stamps == nil {
		r.stamps = core.Stamps{}
	}
	r.stamps[core.GroupKey{Entity: e, ID: id, Group: g}] = st
	// The row holds the newer local value now: a held one (a newer schema's) is replaced.
	if err := unholdKey(ctx, r.tx, e, id, g); err != nil {
		return err
	}
	if err := putStamp(ctx, r.tx, e, id, g, st); err != nil {
		return err
	}
	if _, err := r.tx.ExecContext(ctx, `INSERT OR REPLACE INTO sync_outbox
		(entity, entity_id, grp, value, version, wall, counter, replica) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		string(e), id, string(g), string(value), domain.GroupSchemaV1, st.Wall, int64(st.Counter), st.Replica); err != nil {
		return fmt.Errorf("outbox %s %s %s: %w", e, id, g, err)
	}
	return nil
}

// stampOf returns the stored stamp of the register (e, id, g), and whether it has one.
func stampOf(ctx context.Context, tx *sql.Tx, e domain.Entity, id string, g domain.Group) (domain.Stamp, bool, error) {
	var (
		st      domain.Stamp
		counter int64
	)
	err := tx.QueryRowContext(ctx, `SELECT wall, counter, replica FROM sync_stamps
		WHERE entity = ? AND entity_id = ? AND grp = ?`, string(e), id, string(g)).Scan(&st.Wall, &counter, &st.Replica)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Stamp{}, false, nil
	}
	if err != nil {
		return domain.Stamp{}, false, fmt.Errorf("read stamp %s %s %s: %w", e, id, g, err)
	}
	if counter < 0 || counter > math.MaxUint32 {
		return domain.Stamp{}, false, fmt.Errorf("read stamp %s %s %s: invalid counter %d", e, id, g, counter)
	}
	st.Counter = uint32(counter)
	return st, true, nil
}

// putStamp stores st as the stamp of the register (e, id, g), replacing any earlier one.
func putStamp(ctx context.Context, tx *sql.Tx, e domain.Entity, id string, g domain.Group, st domain.Stamp) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO sync_stamps (entity, entity_id, grp, wall, counter, replica)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (entity, entity_id, grp) DO UPDATE SET
			wall = excluded.wall, counter = excluded.counter, replica = excluded.replica`,
		string(e), id, string(g), st.Wall, int64(st.Counter), st.Replica); err != nil {
		return fmt.Errorf("stamp %s %s %s: %w", e, id, g, err)
	}
	return nil
}

// saveClock persists the clock if the transaction stamped anything.
func (r *recorder) saveClock(ctx context.Context) error {
	if !r.written {
		return nil
	}
	last := r.clock.Last()
	if _, err := r.tx.ExecContext(ctx, "UPDATE sync_replica SET wall = ?, counter = ? WHERE id = 1",
		last.Wall, int64(last.Counter)); err != nil {
		return fmt.Errorf("save clock: %w", err)
	}
	return nil
}

// Outbox implements core.Store.
func (s *Store) Outbox(ctx context.Context, limit int) ([]core.GroupWrite, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("outbox limit %d: %w", limit, core.ErrInvalid)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT seq, entity, entity_id, grp, value, version, wall, counter, replica
		FROM sync_outbox ORDER BY seq LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("read outbox: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []core.GroupWrite
	for rows.Next() {
		var (
			w                    core.GroupWrite
			seq, counter         int64
			entity, group, value string
		)
		if err := rows.Scan(&seq, &entity, &w.ID, &group, &value, &w.Version, &w.Stamp.Wall, &counter,
			&w.Stamp.Replica); err != nil {
			return nil, fmt.Errorf("scan outbox: %w", err)
		}
		if seq < 0 || counter < 0 || counter > math.MaxUint32 {
			return nil, fmt.Errorf("outbox row %d: invalid counter %d", seq, counter)
		}
		w.Seq, w.Stamp.Counter = uint64(seq), uint32(counter)
		w.Entity, w.Group, w.Value = domain.Entity(entity), domain.Group(group), []byte(value)
		out = append(out, w)
	}
	return out, rows.Err()
}

// AckOutbox implements core.Store.
func (s *Store) AckOutbox(ctx context.Context, upTo uint64) error {
	if upTo > math.MaxInt64 {
		upTo = math.MaxInt64
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sync_outbox WHERE seq <= ?", int64(upTo)); err != nil {
		return fmt.Errorf("ack outbox: %w", err)
	}
	return nil
}

// taskGroups returns the groups of task id as stored in tx, or nil if there is no such row.
func taskGroups(ctx context.Context, tx *sql.Tx, id domain.ID) (map[domain.Group][]byte, error) {
	rows, err := tx.QueryContext(ctx, "SELECT "+taskColumns+", deleted_at FROM tasks WHERE id = ?", string(id))
	if err != nil {
		return nil, fmt.Errorf("read task %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var deleted sql.NullInt64
	t, err := scanTask(rows, &deleted)
	if err != nil {
		return nil, err
	}
	return domain.TaskGroupsV1(t, !deleted.Valid), nil
}

// entityRef is an entity a mutation touches, with how to read its groups in a transaction.
type entityRef struct {
	entity domain.Entity
	id     string
	groups func(context.Context, *sql.Tx) (map[domain.Group][]byte, error)
}

// touched returns every entity m writes, once each, ordered by entity type (tasks, links,
// series, reminders) then ID: the order their group writes are stamped in.
func touched(m core.Mutation) []entityRef {
	var refs []entityRef
	tasks := slices.Concat(m.Remove)
	for _, t := range slices.Concat(m.Insert, m.Upsert) {
		tasks = append(tasks, t.ID)
	}
	for _, id := range sortedUnique(tasks) {
		refs = append(refs, entityRef{domain.EntityTask, string(id), func(ctx context.Context, tx *sql.Tx) (map[domain.Group][]byte, error) {
			return taskGroups(ctx, tx, id)
		}})
	}
	pairs := slices.Concat(m.LinkRemove)
	for _, l := range m.LinkUpsert {
		pairs = append(pairs, l.Pair())
	}
	slices.SortFunc(pairs, func(a, b domain.Pair) int { return strings.Compare(domain.PairID(a), domain.PairID(b)) })
	for _, p := range slices.Compact(pairs) {
		refs = append(refs, entityRef{domain.EntityLink, domain.PairID(p), func(ctx context.Context, tx *sql.Tx) (map[domain.Group][]byte, error) {
			return linkGroups(ctx, tx, p)
		}})
	}
	series := slices.Concat(m.SeriesRemove)
	for _, sr := range m.SeriesUpsert {
		series = append(series, sr.ID)
	}
	for _, id := range sortedUnique(series) {
		refs = append(refs, entityRef{domain.EntitySeries, string(id), func(ctx context.Context, tx *sql.Tx) (map[domain.Group][]byte, error) {
			return seriesGroups(ctx, tx, id)
		}})
	}
	reminders := slices.Concat(m.ReminderRemove)
	for _, r := range m.ReminderUpsert {
		reminders = append(reminders, r.Task)
	}
	for _, id := range sortedUnique(reminders) {
		refs = append(refs, entityRef{domain.EntityReminder, string(id), func(ctx context.Context, tx *sql.Tx) (map[domain.Group][]byte, error) {
			return reminderGroups(ctx, tx, id)
		}})
	}
	return refs
}

func sortedUnique(ids []domain.ID) []domain.ID {
	slices.Sort(ids)
	return slices.Compact(ids)
}

// linkGroups returns the group of the link row on p as stored in tx, or nil if there is none.
func linkGroups(ctx context.Context, tx *sql.Tx, p domain.Pair) (map[domain.Group][]byte, error) {
	var (
		from, to, kind string
		present        bool
	)
	err := tx.QueryRowContext(ctx, "SELECT from_id, to_id, kind, present FROM task_links WHERE "+pairIs,
		string(p.Lo), string(p.Hi)).Scan(&from, &to, &kind, &present)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read link %s: %w", domain.PairID(p), err)
	}
	k, ok := domain.ParseLinkKindV1(kind)
	if !ok {
		return nil, fmt.Errorf("link %s→%s: unknown kind %q", from, to, kind)
	}
	return domain.LinkGroupsV1(domain.Link{Prereq: domain.ID(from), Dependent: domain.ID(to), Kind: k}, present), nil
}

// seriesGroups returns the groups of series id as stored in tx, or nil if there is no such row.
func seriesGroups(ctx context.Context, tx *sql.Tx, id domain.ID) (map[domain.Group][]byte, error) {
	rows, err := tx.QueryContext(ctx, "SELECT "+seriesColumns+", present FROM series WHERE id = ?", string(id))
	if err != nil {
		return nil, fmt.Errorf("read series %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var present bool
	sr, err := scanSeries(rows, &present)
	if err != nil {
		return nil, err
	}
	return domain.SeriesGroupsV1(sr, present), nil
}

// reminderGroups returns the group of task id's reminder as stored in tx, or nil if it has none.
func reminderGroups(ctx context.Context, tx *sql.Tx, id domain.ID) (map[domain.Group][]byte, error) {
	var (
		at      int64
		present bool
	)
	err := tx.QueryRowContext(ctx, "SELECT remind_at, present FROM reminders WHERE task_id = ?", string(id)).Scan(&at, &present)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read reminder of %s: %w", id, err)
	}
	return domain.ReminderGroupsV1(domain.Reminder{Task: id, At: time.UnixMilli(at)}, present), nil
}
