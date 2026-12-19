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
	"fmt"
	"slices"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// seriesIndex is the in-memory index of every stored series. A task repeats while the series
// its SeriesID names is in byID (active); a stopped series' row is gone, and its tasks keep their
// SeriesID and read as plain tasks.
type seriesIndex struct {
	byID map[domain.ID]domain.Series
	// lastOpen is the open occurrence of each series when its row was removed (a stop, or the
	// undo of a first set). Nothing generates while the row is gone, so it stays accurate, and
	// keepOpen restores it when the row comes back.
	lastOpen map[domain.ID]domain.ID
	// used holds every series ID seen in a row or in a task's SeriesID, so a client-chosen ID is
	// never given to a second series.
	used map[domain.ID]struct{}
}

// newSeriesIndex returns an index holding series, with the series IDs of tasks marked used.
func newSeriesIndex(series []domain.Series, tasks []domain.Task) seriesIndex {
	x := seriesIndex{
		byID:     make(map[domain.ID]domain.Series, len(series)),
		lastOpen: make(map[domain.ID]domain.ID),
		used:     make(map[domain.ID]struct{}, len(series)),
	}
	for _, s := range series {
		x.set(s)
	}
	for _, t := range tasks {
		x.use(t.SeriesID)
	}
	return x
}

// active returns the active series with the given id; false for "" or a stopped series.
func (x seriesIndex) active(id domain.ID) (domain.Series, bool) {
	if id == "" {
		return domain.Series{}, false
	}
	s, ok := x.byID[id]
	return s, ok
}

// set stores s, replacing the row with the same ID.
func (x seriesIndex) set(s domain.Series) {
	x.byID[s.ID] = s
	delete(x.lastOpen, s.ID)
	x.use(s.ID)
}

// remove deletes the series with the given id, remembering its open occurrence in lastOpen; an
// absent row is not an error.
func (x seriesIndex) remove(id domain.ID) {
	if s, ok := x.byID[id]; ok {
		x.lastOpen[id] = s.Open
		delete(x.byID, id)
	}
}

// use marks a series ID used; "" is ignored.
func (x seriesIndex) use(id domain.ID) {
	if id != "" {
		x.used[id] = struct{}{}
	}
}

// open returns the open occurrence of the series with the given id: its row's, or the one it had
// when its row was removed; false for a series that is neither stored nor removed.
func (x seriesIndex) open(id domain.ID) (domain.ID, bool) {
	if s, ok := x.byID[id]; ok {
		return s.Open, true
	}
	open, ok := x.lastOpen[id]
	return open, ok
}

// isUsed reports whether a series ever had the given id.
func (x seriesIndex) isUsed(id domain.ID) bool {
	_, ok := x.used[id]
	return ok
}

// seriesChange returns the step of the series with the given id going from before to after (nil
// = no row). It holds no task states and is of kind stepOther, so it never coalesces.
func seriesChange(id domain.ID, before, after *domain.Series) step {
	return step{
		seriesBefore: map[domain.ID]*domain.Series{id: before},
		seriesAfter:  map[domain.ID]*domain.Series{id: after},
	}
}

// SetRecurrence implements Planner. A new series is anchored on the task's day with the task as
// its open occurrence; a rule change writes only the series row, anchored on the day of its open
// occurrence. Either is one undo step.
func (s *Service) SetRecurrence(ctx context.Context, cmd SetRecurrence) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if !cmd.Rule.Valid() {
		return Result{}, fmt.Errorf("%w: invalid recurrence rule %+v", ErrInvalid, cmd.Rule)
	}
	if cmd.SeriesID != "" && !canonicalUUID(cmd.SeriesID) {
		return Result{}, fmt.Errorf("%w: series id %q is not a canonical UUID", ErrInvalid, cmd.SeriesID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if old.ParentID != "" {
		return Result{}, fmt.Errorf("%w: task %q is a subtask", ErrPrecondition, old.ID)
	}
	if cur, ok := s.series.active(old.SeriesID); ok {
		if cur.Rule == cmd.Rule {
			return s.result(old, s.revision), nil
		}
		changed := cur
		changed.Rule, changed.Anchor = cmd.Rule, old.Day
		if open, ok := s.tasks[cur.Open]; ok {
			changed.Anchor = open.Day
		}
		ev, err := s.apply(ctx, cmd.Client, seriesChange(cur.ID, &cur, &changed), true)
		if err != nil {
			return Result{}, fmt.Errorf("persist series: %w", err)
		}
		return s.applied(old, ev), nil
	}
	if old.Done() {
		return Result{}, fmt.Errorf("%w: task %q is done and not in a repeating series", ErrPrecondition, old.ID)
	}
	id := cmd.SeriesID
	switch {
	case id == "":
		id = s.newID()
	case s.series.isUsed(id):
		return Result{}, fmt.Errorf("%w: series %q", ErrConflict, id)
	}
	created := domain.Series{ID: id, Rule: cmd.Rule, Anchor: old.Day, Open: old.ID}
	t := old
	t.SeriesID, t.UpdatedAt = id, s.clock.Now()
	st := change(t.ID, &old, &t)
	st.seriesBefore = map[domain.ID]*domain.Series{id: nil}
	st.seriesAfter = map[domain.ID]*domain.Series{id: &created}
	ev, err := s.apply(ctx, cmd.Client, st, true)
	if err != nil {
		return Result{}, fmt.Errorf("persist series: %w", err)
	}
	return s.applied(t, ev), nil
}

// StopRecurrence implements Planner. It removes the series row only: its tasks keep their
// SeriesID, so the event carries the removal and no task, and undo is one row upsert.
func (s *Service) StopRecurrence(ctx context.Context, cmd StopRecurrence) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	cur, ok := s.series.active(old.SeriesID)
	if !ok {
		return s.result(old, s.revision), nil
	}
	ev, err := s.apply(ctx, cmd.Client, seriesChange(cur.ID, &cur, nil), true)
	if err != nil {
		return Result{}, fmt.Errorf("persist series: %w", err)
	}
	return s.applied(old, ev), nil
}

// generate returns st, a CompleteTask or DeleteTask step of the task t (its state before the
// step), with the next occurrence of t's series added when t is the top-level open occurrence of
// an active series: a copy of t (Task.Occurrence) last on the series' next cadence day after both
// t's day and today, with copies of t's live subtasks (reopened, same ranks), each new (before
// nil, so apply inserts it, undo soft-deletes it and redo brings it back with the same id); copies
// of t's live outgoing links (the ones t is blocked by or depends on; its subtasks' links and the
// links where t is the prerequisite stay where they are), new as well; and the series' open
// pointer moved to it, with both rows recorded so keepOpen restores them as they are. Any other
// task, or a series with no cadence day left by domain.LastDay, leaves st as it is. Undo and Redo
// never call it: they replay the step. Must be called with mu held.
func (s *Service) generate(st step, t domain.Task, now time.Time) (step, error) {
	ser, ok := s.series.active(t.SeriesID)
	if !ok || ser.Open != t.ID || t.ParentID != "" {
		return st, nil
	}
	day := ser.Next(t.Day, domain.DayOf(now))
	if day.IsZero() {
		return st, nil // no cadence day left before domain.LastDay
	}
	rank, err := domain.RankBetween(s.lastRank(day, ""), "")
	if err != nil {
		return step{}, fmt.Errorf("%w: rank the next occurrence last on %s: %w", ErrPrecondition, day, err)
	}
	next := t.Occurrence(s.occurrenceID(domain.OccurrenceID(ser.ID, t.ID)), "", day, rank, now)
	st = s.generated(st, next)
	for _, c := range s.children(t) {
		copied := c.Occurrence(s.occurrenceID(domain.SubtaskOccurrenceID(next.ID, c.ID)), next.ID, day, c.Rank, now)
		st = s.generated(st, copied)
	}
	for _, l := range s.links.live(t.ID, s.isLive) {
		if l.Dependent != t.ID {
			continue // t is the prerequisite: the link stays on t
		}
		if st.linksBefore == nil {
			st.linksBefore = make(map[domain.Pair]*domain.Link)
			st.linksAfter = make(map[domain.Pair]*domain.Link)
		}
		copied := domain.Link{Prereq: l.Prereq, Dependent: next.ID, Kind: l.Kind}
		// A revived occurrence may still have a stored link on the pair: undo restores it.
		var stored *domain.Link
		if old, ok := s.links.get(copied.Pair()); ok {
			stored = &old
		}
		st.linksBefore[copied.Pair()], st.linksAfter[copied.Pair()] = stored, &copied
	}
	moved := ser
	moved.Open = next.ID
	st.seriesBefore = map[domain.ID]*domain.Series{ser.ID: &ser}
	st.seriesAfter = map[domain.ID]*domain.Series{ser.ID: &moved}
	return s.reviveLinks(st), nil
}

// reviveLinks returns st with every stored link of a task it brings back (st.revive) that would
// close a cycle of live Blocks links unlinked: the revived links are taken in pair order and each
// is added to the state after st unless it closes a cycle, so generation never fails on a link
// another client added while the occurrence was deleted
// (docs/adr/0033-remote-merge-and-effective-state.md). Must be called with mu held.
func (s *Service) reviveLinks(st step) step {
	var pairs []domain.Pair
	for id := range st.revive {
		for p := range s.links.byTask[id] {
			if _, written := st.linksAfter[p]; !written {
				pairs = append(pairs, p)
			}
		}
	}
	if len(pairs) == 0 {
		return st
	}
	slices.SortFunc(pairs, comparePairs)
	pairs = slices.Compact(pairs)
	if st.linksAfter == nil {
		st.linksBefore = make(map[domain.Pair]*domain.Link)
		st.linksAfter = make(map[domain.Pair]*domain.Link)
	}
	// Start with every revived link out, then put them back one by one.
	for _, p := range pairs {
		l, _ := s.links.get(p)
		st.linksBefore[p], st.linksAfter[p] = &l, nil
	}
	closes := s.closesAfter(st)
	for _, p := range pairs {
		l := *st.linksBefore[p]
		st.linksAfter[p] = &l
		if closes(p) {
			st.linksAfter[p] = nil // unlinked: written as not present
			continue
		}
		delete(st.linksBefore, p) // unchanged: not part of the step
		delete(st.linksAfter, p)
	}
	return st
}

// occurrenceID returns the ID of a task generate creates whose derived ID is derived
// (domain.OccurrenceID, domain.SubtaskOccurrenceID): derived itself, used before or not (a
// deleted task that held it is brought back, see generated), or a fresh random ID when a live
// task already holds it, which is never touched (docs/adr/0029-sync-model.md). Must be called
// with mu held.
func (s *Service) occurrenceID(derived domain.ID) domain.ID {
	if _, live := s.tasks[derived]; live {
		return s.newID()
	}
	return derived
}

// generated returns st with the generated task t added as new (before nil, so undo soft-deletes
// it and redo brings it back with the same ID). When a deleted task holds t's ID, t brings it
// back: it keeps that task's creation time and is marked in st.revive, so apply upserts it.
// Must be called with mu held.
func (s *Service) generated(st step, t domain.Task) step {
	if created, ok := s.deleted[t.ID]; ok {
		t.CreatedAt = created
		if st.revive == nil {
			st.revive = make(map[domain.ID]bool)
		}
		st.revive[t.ID] = true
	}
	st.before[t.ID], st.after[t.ID] = nil, &t
	return st
}

// keepOpen returns st with the current open occurrence of each series copied onto its after
// rows, so undo and redo of a step that doesn't move a series' open pointer (setting, changing or
// stopping a rule) never restore a stale one after another client's generation. A series whose
// row is gone takes the open occurrence it had when it was removed (seriesIndex.lastOpen). A step
// that moves the pointer (a generation) restores it as recorded. Like keepView, changed rows are
// copied, never edited. Must be called with mu held.
func (s *Service) keepOpen(st step) step {
	if len(st.seriesAfter) == 0 {
		return st
	}
	after := make(map[domain.ID]*domain.Series, len(st.seriesAfter))
	for id, ser := range st.seriesAfter {
		if before := st.seriesBefore[id]; ser != nil && (before == nil || before.Open == ser.Open) {
			open, ok := s.series.open(id)
			if ok && open != ser.Open {
				kept := *ser
				kept.Open = open
				ser = &kept
			}
		}
		after[id] = ser
	}
	st.seriesAfter = after
	return st
}

// seriesDiff returns the rows of m that create a series or change its rule or anchor, and the IDs
// of the active series m removes, against the index before m is applied. A change of the open
// occurrence alone isn't listed: the API doesn't expose it. Must be called with mu held.
func (s *Service) seriesDiff(m Mutation) (changed []domain.Series, removed []domain.ID) {
	for _, ser := range m.SeriesUpsert {
		if cur, ok := s.series.byID[ser.ID]; !ok || cur.Rule != ser.Rule || cur.Anchor != ser.Anchor {
			changed = append(changed, ser)
		}
	}
	for _, id := range m.SeriesRemove {
		if _, ok := s.series.byID[id]; ok {
			removed = append(removed, id)
		}
	}
	return changed, removed
}

// seriesOf returns the active series of tasks plus extra, each once, sorted by ID. Must be called
// with mu held.
func (s *Service) seriesOf(tasks []domain.Task, extra ...domain.Series) []domain.Series {
	out := slices.Clone(extra)
	for _, t := range tasks {
		if ser, ok := s.series.active(t.SeriesID); ok {
			out = append(out, ser)
		}
	}
	if len(out) == 0 {
		return nil
	}
	slices.SortFunc(out, func(a, b domain.Series) int { return cmp.Compare(a.ID, b.ID) })
	return slices.CompactFunc(out, func(a, b domain.Series) bool { return a.ID == b.ID })
}

// checkSeries fails with ErrPrecondition if applying st would make a task of an active series a
// subtask, or leave the open occurrence of a series st writes a deleted task, a subtask or a task
// of another series (another client set a new rule on it while the series was stopped). A series
// is active after st when st writes its row, or else when it is active now. The tasks st changes
// are checked (each carries its SeriesID), which covers NestTask, MoveTask with a parent, and an
// undo or redo across another client's change. A step that makes a series active again (an undo
// of a stop, a redo of a first set) also scans that series' live members: it fails if another
// client nested one while the series was stopped, so a subtask never carries an active series. It
// reads the state after st virtually, changing nothing. Must be called with mu held.
func (s *Service) checkSeries(st step) error {
	active := func(id domain.ID) bool {
		if ser, ok := st.seriesAfter[id]; ok {
			return ser != nil
		}
		_, ok := s.series.active(id)
		return ok
	}
	// A violation a merge left in memory never fails a step that didn't create it
	// (docs/adr/0033-remote-merge-and-effective-state.md): each rule is judged per task or series.
	for id, t := range st.after {
		if t != nil && t.ParentID != "" && t.SeriesID != "" && active(t.SeriesID) {
			if cur, ok := s.tasks[id]; ok && cur.ParentID != "" && cur.SeriesID == t.SeriesID && seriesActive(s.series, t.SeriesID) {
				continue
			}
			return fmt.Errorf("%w: task %q of a repeating series can't be a subtask", ErrPrecondition, id)
		}
	}
	for id, ser := range st.seriesAfter {
		if ser == nil {
			continue
		}
		open, live := s.tasks[ser.Open]
		if t, ok := st.after[ser.Open]; ok {
			live = t != nil
			if live {
				open = *t
			}
		}
		err := openViolation(id, ser.Open, open, live)
		if err != nil {
			if cur, ok := s.series.active(id); ok {
				now, nowLive := s.tasks[cur.Open]
				if openViolation(id, cur.Open, now, nowLive) != nil {
					err = nil
				}
			}
		}
		if err != nil {
			return err
		}
		if _, ok := s.series.active(id); !ok {
			if err := s.checkMembers(st, id); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkMembers fails with ErrPrecondition if a live task of series id is a subtask after st (st's
// state of a task it changes, else the current one). checkSeries calls it only for a series st
// makes active again, so the scan stays off every other step. Must be called with mu held.
func (s *Service) checkMembers(st step, id domain.ID) error {
	nested := func(tid domain.ID, t domain.Task) error {
		if t.SeriesID == id && t.ParentID != "" {
			return fmt.Errorf("%w: task %q of series %q is a subtask", ErrPrecondition, tid, id)
		}
		return nil
	}
	for tid, t := range s.tasks {
		if _, ok := st.after[tid]; ok {
			continue
		}
		if err := nested(tid, t); err != nil {
			return err
		}
	}
	for tid, t := range st.after {
		if t != nil {
			if err := nested(tid, *t); err != nil {
				return err
			}
		}
	}
	return nil
}

// openViolation reports ErrPrecondition when the open occurrence open (task id openID, live or
// not) of series id breaks a series rule: it must be live, top-level and in series id.
func openViolation(id, openID domain.ID, open domain.Task, live bool) error {
	switch {
	case !live:
		return fmt.Errorf("%w: the open occurrence %q of series %q is deleted", ErrPrecondition, openID, id)
	case open.ParentID != "":
		return fmt.Errorf("%w: the open occurrence %q of series %q is a subtask", ErrPrecondition, openID, id)
	case open.SeriesID != id:
		return fmt.Errorf("%w: the open occurrence %q of series %q repeats in series %q",
			ErrPrecondition, openID, id, open.SeriesID)
	}
	return nil
}

// seriesActive reports whether series id is active in x.
func seriesActive(x seriesIndex, id domain.ID) bool {
	_, ok := x.active(id)
	return ok
}
