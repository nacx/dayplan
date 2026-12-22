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
	"fmt"
	"slices"

	"github.com/nacx/dayplan/internal/domain"
)

// DropTask implements Planner (ADR 0043): it reads the drop with the landing rule of the view of
// cmd.Day (resolveDrop, a port of the Mac's ui/src/lib/order.ts planMove) and runs the move path.
func (s *Service) DropTask(ctx context.Context, cmd DropTask) (Result, error) {
	if err := validDrop(cmd); err != nil {
		return Result{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	mv, ok, err := s.resolveDrop(old, cmd, domain.DayOf(s.clock.Now()))
	if err != nil {
		return Result{}, err
	}
	if !ok { // already there
		return s.result(old, s.revision), nil
	}
	mv.Client = cmd.Client
	return s.moveLocked(ctx, old, mv)
}

// validDrop makes DropTask's stateless checks (ErrInvalid).
func validDrop(cmd DropTask) error {
	if err := validClient(cmd.Client); err != nil {
		return err
	}
	if cmd.Day.IsZero() {
		return fmt.Errorf("%w: the view's day is required", ErrInvalid)
	}
	if !canonicalUUID(cmd.ID) {
		return fmt.Errorf("%w: task id %q is not a canonical UUID", ErrInvalid, cmd.ID)
	}
	for _, n := range []domain.ID{cmd.Above, cmd.Below, cmd.Parent} {
		switch {
		case n == "":
		case !canonicalUUID(n):
			return fmt.Errorf("%w: row %q is not a canonical UUID", ErrInvalid, n)
		case n == cmd.ID:
			return fmt.Errorf("%w: task %q can't be dropped next to or under itself", ErrInvalid, n)
		}
	}
	switch {
	case cmd.Above != "" && cmd.Above == cmd.Below:
		return fmt.Errorf("%w: the rows above and below must differ", ErrInvalid)
	case cmd.Parent != "" && (cmd.Above == cmd.Parent || cmd.Below == cmd.Parent):
		return fmt.Errorf("%w: a row can't be the parent", ErrInvalid)
	}
	return nil
}

// at says where in its target day a task lands: right after a row of that day, or at one end.
type at int

const (
	atBetween at = iota
	atFirst
	atLast
)

// resolveDrop reads drop cmd of task old in the view of cmd.Day, when the local date is today,
// into the MoveTask that lands it (ADRs 0043, 0044). It dispatches, in order: a parent → order.ts
// underParent; no row and no parent → appendDrop (planAppend); a task the view shows → a literal
// port of order.ts planMove and land over the core's orders (the view's top-level order
// (ShownOn), each day's full top-level order and each parent's subtasks); any other task (dragged
// from another day's view) → cellDrop (planCellDrop). ok is false when the task is already there.
// Every other case the ports can't place is ErrPrecondition: a completed task outside the view, a
// row or parent that isn't in the drop's list. Must be called with mu held.
func (s *Service) resolveDrop(old domain.Task, cmd DropTask, today domain.Day) (mv MoveTask, ok bool, err error) {
	top := old
	if old.ParentID != "" {
		if top, err = s.get(old.ParentID); err != nil {
			return MoveTask{}, false, err
		}
	}
	shown := top.ShownOn(cmd.Day, today)
	if !shown && old.Done() && (cmd.Parent != "" || cmd.Above != "" || cmd.Below != "") {
		// A completed task never changes day by a drop (ADR 0020): order.ts planCellDrop's null.
		return MoveTask{}, false, fmt.Errorf("%w: completed task %q is not in the view of %s", ErrPrecondition, old.ID, cmd.Day)
	}
	var order []domain.Task // the view's top-level order
	for _, t := range s.tasks {
		if t.ParentID == "" && t.ShownOn(cmd.Day, today) {
			order = append(order, t)
		}
	}
	sortTasks(order)
	inOrder := func(id domain.ID) (domain.Task, bool) {
		i := slices.IndexFunc(order, func(t domain.Task) bool { return t.ID == id })
		if i < 0 {
			return domain.Task{}, false
		}
		return order[i], true
	}
	switch {
	case cmd.Parent != "":
		p, found := inOrder(cmd.Parent)
		if !found {
			return MoveTask{}, false, fmt.Errorf("%w: parent %q is not a top-level task of the view of %s", ErrPrecondition, cmd.Parent, cmd.Day)
		}
		return s.underParent(old, cmd, p)
	case cmd.Above == "" && cmd.Below == "":
		return s.appendDrop(old, cmd.Day)
	}
	var above, below *domain.Task
	for _, r := range []struct {
		id  domain.ID
		dst **domain.Task
	}{{cmd.Above, &above}, {cmd.Below, &below}} {
		if r.id == "" {
			continue
		}
		t, found := inOrder(r.id)
		if !found || t.ID == old.ID {
			return MoveTask{}, false, fmt.Errorf("%w: row %q is not a top-level task of the view of %s", ErrPrecondition, r.id, cmd.Day)
		}
		*r.dst = &t
	}
	point := above
	if point == nil {
		point = below
	}
	if point == nil { // the lookups leave none: a guard, as planMove's
		return MoveTask{}, false, fmt.Errorf("%w: no row around the drop", ErrPrecondition)
	}
	if !shown {
		return s.cellDrop(old, cmd.Day, above, below, point)
	}
	own, home := cmd.Day, old.Day
	in := func(t *domain.Task, d domain.Day) bool { return t != nil && t.Day == d }
	var day domain.Day
	var where at
	// A completed task never changes day by a move (ADR 0020): it only reorders within its own.
	adopts := home == own || !old.Done()
	switch {
	case adopts && (in(above, own) || in(below, own)):
		// In the day's own section or at its boundary: a task of another day adopts the viewed day.
		day, where = own, atBetween
	case home == own:
		// A task of the day dropped into another day's block: the nearest end of its own section.
		day, where = own, nearestEnd(point.Day, own)
	case in(above, home) || in(below, home):
		// Among tasks of its own (other) day: it keeps that day.
		day, where = home, atBetween
	default:
		// Among tasks of yet other days: the nearest end of its own day's group.
		day, where = home, nearestEnd(point.Day, home)
	}
	return s.land(old, day, where, above, below)
}

// cellDrop is order.ts planCellDrop for an open task old that the view of own doesn't show
// (dragged from another day's view; resolveDrop refused a completed one): it lands on own, between
// above and below when either is one of own's own tasks, else at the end of own's tasks nearest
// to point's group (today's carried-over block, the block of tasks completed on own). At the top
// level: a subtask leaves its parent, and a parent takes its subtasks along (the move path). Must
// be called with mu held.
func (s *Service) cellDrop(old domain.Task, own domain.Day, above, below, point *domain.Task) (MoveTask, bool, error) {
	where := atBetween
	if (above == nil || above.Day != own) && (below == nil || below.Day != own) {
		where = nearestEnd(point.Day, own)
	}
	return s.land(old, own, where, above, below)
}

// appendDrop is order.ts planAppend: old last among day's top-level tasks, at the top level (a
// subtask leaves its parent); ok is false when it is already there. It adds the guard the Mac
// keeps in its drag layer (dnd.ts, ADR 0020): a completed task is never appended to a day other
// than its own (ErrPrecondition). Must be called with mu held.
func (s *Service) appendDrop(old domain.Task, day domain.Day) (MoveTask, bool, error) {
	if old.Done() && day != old.Day {
		return MoveTask{}, false, fmt.Errorf("%w: completed task %q can't move to %s", ErrPrecondition, old.ID, day)
	}
	return s.land(old, day, atLast, nil, nil)
}

// nearestEnd is the end of group g nearest to a row of day d: first when d is earlier.
func nearestEnd(d, g domain.Day) at {
	if d.Before(g) {
		return atFirst
	}
	return atLast
}

// land is order.ts land: the MoveTask for old landing on day at where, between the view's rows above
// and below. The neighbours come from day's full top-level order, so hidden rows stay together and
// the task sits right after the visible row it was dropped below. ok is false when it is already
// there. Must be called with mu held.
func (s *Service) land(old domain.Task, day domain.Day, where at, above, below *domain.Task) (MoveTask, bool, error) {
	full := s.siblings(day, "", "")
	group := slices.DeleteFunc(slices.Clone(full), func(t domain.Task) bool { return t.ID == old.ID })
	index := func(id domain.ID) int { return slices.IndexFunc(group, func(t domain.Task) bool { return t.ID == id }) }
	after := -1
	switch {
	case where == atLast:
		after = len(group) - 1
	case where == atBetween && above != nil && above.Day == day:
		after = index(above.ID)
	case where == atBetween && below != nil:
		if i := index(below.ID); i >= 0 {
			after = i - 1
		}
	}
	var afterID, beforeID domain.ID
	if after >= 0 {
		afterID = group[after].ID
	}
	if after+1 < len(group) {
		beforeID = group[after+1].ID
	}
	if day == old.Day && old.ParentID == "" {
		if i := slices.IndexFunc(full, func(t domain.Task) bool { return t.ID == old.ID }); i >= 0 &&
			neighbour(full, i-1) == afterID && neighbour(full, i+1) == beforeID {
			return MoveTask{}, false, nil
		}
	}
	top := domain.ID("")
	return MoveTask{ID: old.ID, Day: day, After: afterID, Before: beforeID, Parent: &top}, true, nil
}

// underParent is order.ts underParent: the landing among the subtasks of p (all of them, hidden ones
// included), on p's day: right after cmd.Above, else right before cmd.Below, else last. A named row
// that isn't one of p's subtasks is ErrPrecondition; ok is false when old already sits there. The
// move path's checkParent refuses a nest the Mac refuses. Must be called with mu held.
func (s *Service) underParent(old domain.Task, cmd DropTask, p domain.Task) (MoveTask, bool, error) {
	all := s.children(p)
	group := slices.DeleteFunc(slices.Clone(all), func(t domain.Task) bool { return t.ID == old.ID })
	index := func(id domain.ID) int { return slices.IndexFunc(group, func(t domain.Task) bool { return t.ID == id }) }
	for _, n := range []domain.ID{cmd.Above, cmd.Below} {
		if n != "" && index(n) < 0 {
			return MoveTask{}, false, fmt.Errorf("%w: row %q is not a subtask of %q", ErrPrecondition, n, p.ID)
		}
	}
	after := len(group) - 1
	switch {
	case cmd.Above != "":
		after = index(cmd.Above)
	case cmd.Below != "":
		after = index(cmd.Below) - 1
	}
	var afterID, beforeID domain.ID
	if after >= 0 {
		afterID = group[after].ID
	}
	if after+1 < len(group) {
		beforeID = group[after+1].ID
	}
	if old.ParentID == p.ID {
		if i := slices.IndexFunc(all, func(t domain.Task) bool { return t.ID == old.ID }); i >= 0 &&
			neighbour(all, i-1) == afterID && neighbour(all, i+1) == beforeID {
			return MoveTask{}, false, nil
		}
	}
	return MoveTask{ID: old.ID, After: afterID, Before: beforeID, Parent: &p.ID}, true, nil
}

// neighbour is the ID of ts[i], or "" past either end.
func neighbour(ts []domain.Task, i int) domain.ID {
	if i < 0 || i >= len(ts) {
		return ""
	}
	return ts[i].ID
}
