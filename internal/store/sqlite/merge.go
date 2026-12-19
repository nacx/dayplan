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
	"cmp"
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

// requiredV1 are the groups an entity needs before it gets a row: a task needs a day, a rank and
// a title, a series a rule. Links and reminders have one group, so they never wait.
var requiredV1 = map[domain.Entity][]domain.Group{
	domain.EntityTask:   {domain.GroupAlive, domain.GroupPosition, domain.GroupTitle},
	domain.EntitySeries: {domain.GroupPresent, domain.GroupRule},
}

// Merge implements core.Store (docs/adr/0033-remote-merge-and-effective-state.md). For each write
// in order it compares the write's stamp with the register's: a strictly newer write replaces the
// stamp and goes onto the entity's row, or into sync_held when the row can't hold it (an unknown
// entity or group, a schema version above 1, or an entity that isn't complete yet). It then gives
// a row to every entity whose required groups have all arrived, applying every held schema-1
// group of it. It never writes the outbox. The clock receives every stamp (capped) and is adopted
// only once the transaction commits.
func (s *Store) Merge(ctx context.Context, ws []core.GroupWrite) (core.Merged, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := &merger{now: s.clock.Now(), clock: s.hlc, changed: map[core.EntityRef]bool{}, pending: map[core.EntityRef]bool{}}
	m.res.Stamps = core.Stamps{}
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		m.tx = tx
		for _, w := range ws {
			if err := m.merge(ctx, w); err != nil {
				return err
			}
		}
		for _, ref := range slices.SortedFunc(maps.Keys(m.pending), compareRefs) {
			if err := m.materialise(ctx, ref); err != nil {
				return err
			}
		}
		if err := m.result(ctx); err != nil {
			return err
		}
		if m.clock == s.hlc {
			return nil
		}
		last := m.clock.Last()
		_, err := tx.ExecContext(ctx, "UPDATE sync_replica SET wall = ?, counter = ? WHERE id = 1", last.Wall, int64(last.Counter))
		return err
	})
	if err != nil {
		return core.Merged{}, fmt.Errorf("merge: %w", err)
	}
	s.hlc = m.clock
	return m.res, nil
}

// merger is one Merge's transaction state.
type merger struct {
	tx    *sql.Tx
	now   time.Time
	clock domain.HLC
	// changed are the entities with a changed register; pending those that got a held
	// schema-1 group and may now be complete.
	changed, pending map[core.EntityRef]bool
	res              core.Merged
}

// merge merges one write.
func (m *merger) merge(ctx context.Context, w core.GroupWrite) error {
	m.clock = m.clock.Receive(w.Stamp, m.now)
	m.res.Received++
	cur, ok, err := stampOf(ctx, m.tx, w.Entity, w.ID, w.Group)
	if err != nil {
		return err
	}
	if ok && w.Stamp.Compare(cur) <= 0 {
		m.res.Ignored++
		return nil
	}
	m.res.Won++
	key := core.GroupKey{Entity: w.Entity, ID: w.ID, Group: w.Group}
	ref := core.EntityRef{Entity: w.Entity, ID: w.ID}
	m.res.Stamps[key] = w.Stamp
	m.changed[ref] = true
	if err := putStamp(ctx, m.tx, w.Entity, w.ID, w.Group, w.Stamp); err != nil {
		return err
	}
	if w.Version != domain.GroupSchemaV1 || !domain.KnownGroup(w.Entity, w.Group) {
		m.res.Held++
		return hold(ctx, m.tx, w)
	}
	wrote, err := m.write(ctx, w)
	if err != nil || wrote {
		return err
	}
	m.res.Held++
	m.pending[ref] = true
	return hold(ctx, m.tx, w)
}

// write puts a schema-1 value on its entity's row, and reports false when the entity has no row
// yet (the caller holds the value).
func (m *merger) write(ctx context.Context, w core.GroupWrite) (bool, error) {
	switch w.Entity {
	case domain.EntityTask:
		t, deleted, ok, err := readTask(ctx, m.tx, domain.ID(w.ID))
		if err != nil || !ok {
			return false, err
		}
		if t, deleted, err = applyTaskGroup(t, deleted, w, m.now); err != nil {
			return false, err
		}
		return true, errors.Join(putTask(ctx, m.tx, t, deleted, m.now), unhold(ctx, m.tx, w))
	case domain.EntitySeries:
		sr, present, ok, err := readSeries(ctx, m.tx, domain.ID(w.ID))
		if err != nil || !ok {
			return false, err
		}
		if sr, present, err = applySeriesGroup(sr, present, w); err != nil {
			return false, err
		}
		return true, errors.Join(putSeries(ctx, m.tx, sr, present), unhold(ctx, m.tx, w))
	case domain.EntityLink:
		l, present, err := domain.DecodeLinkV1(w.ID, w.Value)
		if err != nil {
			return false, err
		}
		return true, errors.Join(putLink(ctx, m.tx, l, present), unhold(ctx, m.tx, w))
	case domain.EntityReminder:
		r, present, err := domain.DecodeReminderV1(domain.ID(w.ID), w.Value)
		if err != nil {
			return false, err
		}
		_, err = m.tx.ExecContext(ctx, `INSERT INTO reminders (task_id, remind_at, present) VALUES (?, ?, ?)
			ON CONFLICT (task_id) DO UPDATE SET remind_at = excluded.remind_at, present = excluded.present`,
			string(r.Task), r.At.UnixMilli(), present)
		return true, errors.Join(err, unhold(ctx, m.tx, w))
	}
	return false, fmt.Errorf("merge %s %s: unknown entity", w.Entity, w.ID)
}

// materialise gives ref a row once every group it requires is held at schema 1, applying every
// held schema-1 group of it and releasing those rows.
func (m *merger) materialise(ctx context.Context, ref core.EntityRef) error {
	held, err := heldV1(ctx, m.tx, ref)
	if err != nil {
		return err
	}
	for _, g := range requiredV1[ref.Entity] {
		if _, ok := held[g]; !ok {
			return nil
		}
	}
	switch ref.Entity {
	case domain.EntityTask:
		t, deleted := domain.Task{ID: domain.ID(ref.ID)}, sql.NullInt64{}
		for _, g := range slices.Sorted(maps.Keys(held)) {
			w := core.GroupWrite{Entity: ref.Entity, ID: ref.ID, Group: g, Value: held[g], Version: domain.GroupSchemaV1}
			if t, deleted, err = applyTaskGroup(t, deleted, w, m.now); err != nil {
				return err
			}
		}
		if err := putTask(ctx, m.tx, t, deleted, m.now); err != nil {
			return err
		}
	case domain.EntitySeries:
		sr, present := domain.Series{ID: domain.ID(ref.ID)}, false
		for _, g := range slices.Sorted(maps.Keys(held)) {
			w := core.GroupWrite{Entity: ref.Entity, ID: ref.ID, Group: g, Value: held[g], Version: domain.GroupSchemaV1}
			if sr, present, err = applySeriesGroup(sr, present, w); err != nil {
				return err
			}
		}
		if err := putSeries(ctx, m.tx, sr, present); err != nil {
			return err
		}
	default:
		return nil
	}
	_, err = m.tx.ExecContext(ctx, "DELETE FROM sync_held WHERE entity = ? AND entity_id = ? AND version = 1",
		string(ref.Entity), ref.ID)
	return err
}

// result fills m.res with the current rows of every changed entity that has one, the position
// and link stamps the core orders normalization by, and the changed entities.
func (m *merger) result(ctx context.Context) error {
	refs := slices.SortedFunc(maps.Keys(m.changed), compareRefs)
	m.res.Changed = refs
	mu := &m.res.Mutation
	for _, ref := range refs {
		switch ref.Entity {
		case domain.EntityTask:
			t, deleted, ok, err := readTask(ctx, m.tx, domain.ID(ref.ID))
			if err != nil || !ok {
				if err != nil {
					return err
				}
				continue
			}
			if deleted.Valid {
				mu.Remove = append(mu.Remove, t.ID)
				if m.res.DeletedTasks == nil {
					m.res.DeletedTasks = map[domain.ID]domain.Task{}
				}
				m.res.DeletedTasks[t.ID] = t
			} else {
				mu.Upsert = append(mu.Upsert, t)
			}
			if err := m.addStamp(ctx, ref, domain.GroupPosition); err != nil {
				return err
			}
		case domain.EntityLink:
			lo, hi, _ := strings.Cut(ref.ID, "/")
			p := domain.Pair{Lo: domain.ID(lo), Hi: domain.ID(hi)}
			l, present, ok, err := readLink(ctx, m.tx, p)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			if present {
				mu.LinkUpsert = append(mu.LinkUpsert, l)
			} else {
				mu.LinkRemove = append(mu.LinkRemove, p)
			}
			if err := m.addStamp(ctx, ref, domain.GroupLink); err != nil {
				return err
			}
		case domain.EntityReminder:
			var (
				at      int64
				present bool
			)
			err := m.tx.QueryRowContext(ctx, "SELECT remind_at, present FROM reminders WHERE task_id = ?", ref.ID).Scan(&at, &present)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return fmt.Errorf("read reminder %s: %w", ref.ID, err)
			}
			if present {
				mu.ReminderUpsert = append(mu.ReminderUpsert, domain.Reminder{Task: domain.ID(ref.ID), At: time.UnixMilli(at)})
			} else {
				mu.ReminderRemove = append(mu.ReminderRemove, domain.ID(ref.ID))
			}
		case domain.EntitySeries:
			sr, present, ok, err := readSeries(ctx, m.tx, domain.ID(ref.ID))
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			if present {
				mu.SeriesUpsert = append(mu.SeriesUpsert, sr)
			} else {
				mu.SeriesRemove = append(mu.SeriesRemove, sr.ID)
			}
		}
	}
	return nil
}

// addStamp adds the stored stamp of ref's group g to the result.
func (m *merger) addStamp(ctx context.Context, ref core.EntityRef, g domain.Group) error {
	st, ok, err := stampOf(ctx, m.tx, ref.Entity, ref.ID, g)
	if err == nil && ok {
		m.res.Stamps[core.GroupKey{Entity: ref.Entity, ID: ref.ID, Group: g}] = st
	}
	return err
}

func compareRefs(a, b core.EntityRef) int {
	return cmp.Or(cmp.Compare(a.Entity, b.Entity), cmp.Compare(a.ID, b.ID))
}

// applyTaskGroup sets the schema-1 group of w on t; deleted is the task's deleted_at, which an
// alive value sets (keeping an earlier delete time) or clears.
func applyTaskGroup(t domain.Task, deleted sql.NullInt64, w core.GroupWrite, now time.Time) (domain.Task, sql.NullInt64, error) {
	if w.Group != domain.GroupAlive {
		t, err := domain.ApplyTaskGroupV1(t, w.Group, w.Value)
		return t, deleted, err
	}
	alive, created, err := domain.DecodeAliveV1(w.Value)
	if err != nil {
		return t, deleted, err
	}
	t.CreatedAt = created
	switch {
	case alive:
		deleted = sql.NullInt64{}
	case !deleted.Valid:
		deleted = sql.NullInt64{Int64: now.UnixMilli(), Valid: true}
	}
	return t, deleted, nil
}

// applySeriesGroup sets the schema-1 group of w on sr and its present flag.
func applySeriesGroup(sr domain.Series, present bool, w core.GroupWrite) (domain.Series, bool, error) {
	if w.Group == domain.GroupPresent {
		p, err := domain.DecodePresentV1(w.Value)
		return sr, p, err
	}
	sr, err := domain.ApplySeriesGroupV1(sr, w.Group, w.Value)
	return sr, present, err
}

// readTask reads task id with its deleted_at, whether live or deleted.
func readTask(ctx context.Context, tx *sql.Tx, id domain.ID) (domain.Task, sql.NullInt64, bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT "+taskColumns+", deleted_at FROM tasks WHERE id = ?", string(id))
	if err != nil {
		return domain.Task{}, sql.NullInt64{}, false, fmt.Errorf("read task %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return domain.Task{}, sql.NullInt64{}, false, rows.Err()
	}
	var deleted sql.NullInt64
	t, err := scanTask(rows, &deleted)
	return t, deleted, err == nil, err
}

// putTask writes every column of t, with deleted_at, and updated_at = now (when this replica
// last changed the row).
func putTask(ctx context.Context, tx *sql.Tx, t domain.Task, deleted sql.NullInt64, now time.Time) error {
	t.UpdatedAt = now
	if _, err := tx.ExecContext(ctx, `INSERT INTO tasks (`+taskColumns+`, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			parent_id = excluded.parent_id, day = excluded.day, rank = excluded.rank,
			title = excluded.title, notes = excluded.notes, priority = excluded.priority,
			phase = excluded.phase, postpone_count = excluded.postpone_count,
			created_at = excluded.created_at, updated_at = excluded.updated_at,
			completed_at = excluded.completed_at, collapsed = excluded.collapsed,
			completed_with_parent = excluded.completed_with_parent, series_id = excluded.series_id,
			status_note = excluded.status_note, reopen_phase = excluded.reopen_phase,
			deleted_at = excluded.deleted_at`, append(taskArgs(t), deleted)...,
	); err != nil {
		return fmt.Errorf("merge task %s: %w", t.ID, err)
	}
	return nil
}

// readSeries reads series id with its present flag.
func readSeries(ctx context.Context, tx *sql.Tx, id domain.ID) (domain.Series, bool, bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT "+seriesColumns+", present FROM series WHERE id = ?", string(id))
	if err != nil {
		return domain.Series{}, false, false, fmt.Errorf("read series %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return domain.Series{}, false, false, rows.Err()
	}
	var present bool
	sr, err := scanSeries(rows, &present)
	return sr, present, err == nil, err
}

// putSeries writes every column of sr and its present flag.
func putSeries(ctx context.Context, tx *sql.Tx, sr domain.Series, present bool) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO series (`+seriesColumns+`, present)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			cadence = excluded.cadence, weekdays = excluded.weekdays, n = excluded.n,
			day_of_month = excluded.day_of_month, anchor_day = excluded.anchor_day,
			open_id = excluded.open_id, present = excluded.present`,
		string(sr.ID), int(sr.Rule.Cadence), int(sr.Rule.Weekdays), sr.Rule.N, sr.Rule.DayOfMonth,
		sr.Anchor.String(), string(sr.Open), present,
	); err != nil {
		return fmt.Errorf("merge series %s: %w", sr.ID, err)
	}
	return nil
}

// readLink reads the link row on p with its present flag.
func readLink(ctx context.Context, tx *sql.Tx, p domain.Pair) (domain.Link, bool, bool, error) {
	var (
		from, to, kind string
		present        bool
	)
	err := tx.QueryRowContext(ctx, "SELECT from_id, to_id, kind, present FROM task_links WHERE "+pairIs,
		string(p.Lo), string(p.Hi)).Scan(&from, &to, &kind, &present)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Link{}, false, false, nil
	}
	if err != nil {
		return domain.Link{}, false, false, fmt.Errorf("read link %s: %w", domain.PairID(p), err)
	}
	k, ok := domain.ParseLinkKindV1(kind)
	if !ok {
		return domain.Link{}, false, false, fmt.Errorf("link %s→%s: unknown kind %q", from, to, kind)
	}
	return domain.Link{Prereq: domain.ID(from), Dependent: domain.ID(to), Kind: k}, present, true, nil
}

// putLink writes the pair's one row: its direction, kind and present flag.
func putLink(ctx context.Context, tx *sql.Tx, l domain.Link, present bool) error {
	kind, err := linkKindColumn(l.Kind)
	if err != nil {
		return err
	}
	p := l.Pair()
	if _, err := tx.ExecContext(ctx, "DELETE FROM task_links WHERE "+pairIs, string(p.Lo), string(p.Hi)); err != nil {
		return fmt.Errorf("merge link %s: %w", domain.PairID(p), err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO task_links (from_id, to_id, kind, present) VALUES (?, ?, ?, ?)",
		string(l.Prereq), string(l.Dependent), kind, present); err != nil {
		return fmt.Errorf("merge link %s: %w", domain.PairID(p), err)
	}
	return nil
}

// hold keeps w's value in sync_held, replacing any held value of its register.
func hold(ctx context.Context, tx *sql.Tx, w core.GroupWrite) error {
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO sync_held (entity, entity_id, grp, value, version)
		VALUES (?, ?, ?, ?, ?)`, string(w.Entity), w.ID, string(w.Group), string(w.Value), w.Version); err != nil {
		return fmt.Errorf("hold %s %s %s: %w", w.Entity, w.ID, w.Group, err)
	}
	return nil
}

// unhold drops the held value of w's register: the row holds it now.
func unhold(ctx context.Context, tx *sql.Tx, w core.GroupWrite) error {
	return unholdKey(ctx, tx, w.Entity, w.ID, w.Group)
}

func unholdKey(ctx context.Context, tx *sql.Tx, e domain.Entity, id string, g domain.Group) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM sync_held WHERE entity = ? AND entity_id = ? AND grp = ?",
		string(e), id, string(g)); err != nil {
		return fmt.Errorf("release %s %s %s: %w", e, id, g, err)
	}
	return nil
}

// heldV1 returns ref's held schema-1 values, by group.
func heldV1(ctx context.Context, tx *sql.Tx, ref core.EntityRef) (map[domain.Group][]byte, error) {
	rows, err := tx.QueryContext(ctx, "SELECT grp, value FROM sync_held WHERE entity = ? AND entity_id = ? AND version = 1",
		string(ref.Entity), ref.ID)
	if err != nil {
		return nil, fmt.Errorf("read held %s %s: %w", ref.Entity, ref.ID, err)
	}
	defer func() { _ = rows.Close() }()
	out := map[domain.Group][]byte{}
	for rows.Next() {
		var g, v string
		if err := rows.Scan(&g, &v); err != nil {
			return nil, fmt.Errorf("read held %s %s: %w", ref.Entity, ref.ID, err)
		}
		out[domain.Group(g)] = []byte(v)
	}
	return out, rows.Err()
}

// LoadStamps implements core.Store.
func (s *Store) LoadStamps(ctx context.Context, e domain.Entity, g domain.Group) (map[string]domain.Stamp, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT entity_id, wall, counter, replica FROM sync_stamps WHERE entity = ? AND grp = ?",
		string(e), string(g))
	if err != nil {
		return nil, fmt.Errorf("load stamps: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]domain.Stamp{}
	for rows.Next() {
		var (
			id      string
			st      domain.Stamp
			counter int64
		)
		if err := rows.Scan(&id, &st.Wall, &counter, &st.Replica); err != nil {
			return nil, fmt.Errorf("load stamps: %w", err)
		}
		if counter < 0 || counter > math.MaxUint32 {
			return nil, fmt.Errorf("load stamps: %s %s: invalid counter %d", e, id, counter)
		}
		st.Counter = uint32(counter)
		out[id] = st
	}
	return out, rows.Err()
}

// Registers returns every stored register (Seq 0), enumerated from sync_stamps: its value (the
// held row when one exists, else the value read from the entity's row), version and stamp, sorted
// by (entity, ID, group). Groups with no stamp (defaults) are not registers. Tests compare
// replicas with it.
func (s *Store) Registers(ctx context.Context) ([]core.GroupWrite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.GroupWrite
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		out, err = registers(ctx, tx)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("registers: %w", err)
	}
	return out, nil
}

// registers is Registers in tx; Pair re-enqueues them.
func registers(ctx context.Context, tx *sql.Tx) ([]core.GroupWrite, error) {
	var out []core.GroupWrite
	rows, err := tx.QueryContext(ctx, `SELECT st.entity, st.entity_id, st.grp, st.wall, st.counter, st.replica,
			h.value, h.version
		FROM sync_stamps st LEFT JOIN sync_held h USING (entity, entity_id, grp)
		ORDER BY st.entity, st.entity_id, st.grp`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var (
			w             core.GroupWrite
			entity, group string
			counter       int64
			value         sql.NullString
			version       sql.NullInt64
		)
		if err := rows.Scan(&entity, &w.ID, &group, &w.Stamp.Wall, &counter, &w.Stamp.Replica, &value, &version); err != nil {
			_ = rows.Close()
			return nil, err
		}
		w.Entity, w.Group, w.Stamp.Counter = domain.Entity(entity), domain.Group(group), uint32(counter) //nolint:gosec // CHECK (counter >= 0), stamped from uint32
		w.Version = domain.GroupSchemaV1
		if value.Valid {
			w.Value, w.Version = []byte(value.String), int(version.Int64)
		}
		out = append(out, w)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	groups := map[core.EntityRef]map[domain.Group][]byte{}
	for i, w := range out {
		if w.Value != nil {
			continue
		}
		ref := core.EntityRef{Entity: w.Entity, ID: w.ID}
		gs, ok := groups[ref]
		if !ok {
			if gs, err = rowGroups(ctx, tx, ref); err != nil {
				return nil, err
			}
			groups[ref] = gs
		}
		out[i].Value = gs[w.Group]
	}
	return out, nil
}

// rowGroups returns the groups of ref's row, or nil if it has none.
func rowGroups(ctx context.Context, tx *sql.Tx, ref core.EntityRef) (map[domain.Group][]byte, error) {
	switch ref.Entity {
	case domain.EntityTask:
		return taskGroups(ctx, tx, domain.ID(ref.ID))
	case domain.EntityLink:
		lo, hi, _ := strings.Cut(ref.ID, "/")
		return linkGroups(ctx, tx, domain.Pair{Lo: domain.ID(lo), Hi: domain.ID(hi)})
	case domain.EntitySeries:
		return seriesGroups(ctx, tx, domain.ID(ref.ID))
	case domain.EntityReminder:
		return reminderGroups(ctx, tx, domain.ID(ref.ID))
	}
	return nil, nil
}

// LastStamp returns the clock's latest stamp, issued or received.
func (s *Store) LastStamp() domain.Stamp {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hlc.Last()
}
