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
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// The subtask tree: one level of nesting, a subtask on its parent's day, and no open subtask
// under a done parent. Commands describe only their direct change; apply widens it with tree
// and checks the result with checkTree. See docs/adr/0019-subtasks.md.

// children returns the live subtasks of parent p in (rank, id) order, from the subtasks index.
// Must be called with mu held.
func (s *Service) children(p domain.Task) []domain.Task {
	ids := s.subtasks[p.ID]
	if len(ids) == 0 {
		return nil
	}
	cs := make([]domain.Task, 0, len(ids))
	for id := range ids {
		cs = append(cs, s.tasks[id])
	}
	sortTasks(cs)
	return cs
}

// put stores the live task t in memory, keeping the subtasks index in step (it leaves its old
// parent's set and joins its new one) and the deleted index (it is live again). Must be called
// with mu held.
func (s *Service) put(t domain.Task) {
	delete(s.deleted, t.ID)
	if old, ok := s.tasks[t.ID]; ok {
		if old.ParentID == t.ParentID {
			s.tasks[t.ID] = t
			return
		}
		s.unindex(old)
	}
	s.tasks[t.ID] = t
	if t.ParentID == "" {
		return
	}
	ids := s.subtasks[t.ParentID]
	if ids == nil {
		ids = make(map[domain.ID]struct{})
		s.subtasks[t.ParentID] = ids
	}
	ids[t.ID] = struct{}{}
}

// remove forgets the task id, live no more, drops it from the subtasks index and records it as
// deleted. Must be called with mu held.
func (s *Service) remove(id domain.ID) {
	if old, ok := s.tasks[id]; ok {
		s.unindex(old)
		delete(s.tasks, id)
		s.deleted[id] = old.CreatedAt
	}
}

// unindex drops t from its parent's set in the subtasks index, and the set once it is empty.
// Must be called with mu held.
func (s *Service) unindex(t domain.Task) {
	if t.ParentID == "" {
		return
	}
	ids := s.subtasks[t.ParentID]
	delete(ids, t.ID)
	if len(ids) == 0 {
		delete(s.subtasks, t.ParentID)
	}
}

// checkParent returns the parent task for placing task id (zero ID for a new task) under
// parent: ErrInvalid if parent == id; ErrPrecondition if parent is unknown or deleted, is itself
// a subtask, is done, or id has children. Must be called with mu held.
func (s *Service) checkParent(id, parent domain.ID) (domain.Task, error) {
	if parent == id {
		return domain.Task{}, fmt.Errorf("%w: task %q can't be its own parent", ErrInvalid, id)
	}
	p, ok := s.tasks[parent]
	switch {
	case !ok:
		return domain.Task{}, fmt.Errorf("%w: parent %q is unknown or deleted", ErrPrecondition, parent)
	case p.ParentID != "":
		return domain.Task{}, fmt.Errorf("%w: parent %q is a subtask", ErrPrecondition, parent)
	case p.Done():
		return domain.Task{}, fmt.Errorf("%w: parent %q is done", ErrPrecondition, parent)
	case len(s.subtasks[id]) > 0:
		return domain.Task{}, fmt.Errorf("%w: task %q has subtasks", ErrPrecondition, id)
	}
	return p, nil
}

// tree widens a step whose before/after describe the command's direct change so the tree
// invariants hold, adding every affected task to before/after:
//   - a top-level task whose Day changed: each child gets the same Day (rank kept);
//   - a top-level task that became done: open children → Complete(now) + CompletedWithParent,
//     done children → CompletedWithParent=false;
//   - a top-level task that stopped being done: children with CompletedWithParent → Reopen(now),
//     unless it reopens because one of its subtasks did (the rule below);
//   - a top-level task that was removed: every child removed;
//   - a subtask that stopped being done whose parent is done: the parent → Reopen(now).
//
// It is pure over s.tasks and s.subtasks (mu held) and idempotent: a task already in st is widened from its
// state in st. apply calls it when record is set (every command), so commands only describe
// their direct change; Undo and Redo apply recorded steps as they are. The step's maps are
// copied before they are widened, never edited.
func (s *Service) tree(st step, now time.Time) step {
	var out step
	// set records the after state of a task st doesn't change directly, copying st's maps first.
	set := func(c domain.Task, after *domain.Task) {
		if out.after == nil {
			out = st
			out.before, out.after = maps.Clone(st.before), maps.Clone(st.after)
		}
		if _, ok := out.before[c.ID]; !ok {
			out.before[c.ID] = &c
		}
		out.after[c.ID] = after
	}
	ids := slices.Sorted(maps.Keys(st.after))
	for _, id := range ids {
		before, after := st.before[id], st.after[id]
		if before == nil || before.ParentID != "" {
			continue // new (no children yet), or a subtask (has none)
		}
		completed := after != nil && !before.Done() && after.Done()
		reopened := after != nil && before.Done() && !after.Done() && !subtaskReopened(st, id)
		for _, c := range s.children(*before) {
			a, inStep := st.after[c.ID]
			if inStep {
				if a == nil {
					continue // already removed
				}
				c = *a
			}
			if after == nil {
				set(c, nil)
				continue
			}
			t := c
			if after.ParentID == "" && after.Day != t.Day {
				t = t.MoveTo(after.Day, t.Rank, now)
			}
			switch {
			case completed && !t.Done():
				t = t.Complete(now)
				t.CompletedWithParent = true
			case completed && t.CompletedWithParent && !inStep:
				t.CompletedWithParent = false // done before the parent: its reopen keeps it done
			case reopened && t.Done() && t.CompletedWithParent:
				t = t.Reopen(now)
			}
			if t != c {
				set(c, &t)
			}
		}
	}
	for _, id := range ids {
		before, after := st.before[id], st.after[id]
		if before == nil || after == nil || after.ParentID == "" || !before.Done() || after.Done() {
			continue
		}
		cur := st // the parent's state after st, as widened so far
		if out.after != nil {
			cur = out
		}
		p, live := s.tasks[after.ParentID]
		if t, inStep := cur.after[after.ParentID]; inStep {
			if live = t != nil; live {
				p = *t
			}
		}
		if live && p.Done() {
			reopened := p.Reopen(now)
			set(p, &reopened)
		}
	}
	if out.after == nil {
		return st
	}
	return out
}

// subtaskReopened reports whether st reopens a subtask of the task parent: a done subtask that
// is no longer done after st.
func subtaskReopened(st step, parent domain.ID) bool {
	for id, t := range st.after {
		if b := st.before[id]; t != nil && b != nil && t.ParentID == parent && b.Done() && !t.Done() {
			return true
		}
	}
	return false
}

// checkTree reports ErrPrecondition when the state after st would break a tree invariant, for
// every task in st.after and the parent of each: a subtask's parent is live, top-level and on
// the same day; a subtask has no children; a done parent has no open children; a removed parent
// leaves no live children. apply calls it for commands, undo and redo alike (like checkCycles),
// before Store.Apply; a failed undo keeps its step. Must be called with mu held.
//
// The tree holds before st, so only the tasks whose liveness, parent, day or done state st
// changes (compared with memory, which an undo may not match) can break it: the ones that are
// subtasks after st are checked against their parent, and the live children of the ones in
// memory (from the subtasks index) against them.
func (s *Service) checkTree(st step) error {
	// at returns the state of task id after st, and whether it is live then.
	at := func(id domain.ID) (domain.Task, bool) {
		if t, ok := st.after[id]; ok {
			if t == nil {
				return domain.Task{}, false
			}
			return *t, true
		}
		t, ok := s.tasks[id]
		return t, ok
	}
	// merged reports whether subtask c is open under its done parent in memory already: a
	// violation a merge left (docs/adr/0033-remote-merge-and-effective-state.md) never fails a
	// step that didn't create it.
	merged := func(c domain.Task) bool {
		cur, ok := s.tasks[c.ID]
		p, pok := s.tasks[c.ParentID]
		return ok && pok && cur.ParentID == c.ParentID && p.Done() && !cur.Done()
	}
	var parents map[domain.ID]bool // the changed tasks that are live in memory and have children
	for id, t := range st.after {
		cur, live := s.tasks[id]
		if t != nil && live && !treeMoved(cur, *t) {
			continue
		}
		if t != nil && t.ParentID != "" {
			if err := checkChild(*t, at, merged); err != nil {
				return err
			}
		}
		if live && len(s.subtasks[id]) > 0 {
			if parents == nil {
				parents = make(map[domain.ID]bool)
			}
			parents[id] = true
		}
	}
	if parents == nil {
		return nil
	}
	for id := range parents {
		for c := range s.subtasks[id] {
			if c, live := at(c); live && c.ParentID != "" {
				if err := checkChild(c, at, merged); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// checkChild reports ErrPrecondition unless the subtask c, in the state after a step that at
// reads, sits under a live, top-level, same-day parent that is not done while c is open. An open
// subtask under a done parent passes when merged reports the pair is so in memory already.
func checkChild(c domain.Task, at func(domain.ID) (domain.Task, bool), merged func(domain.Task) bool) error {
	p, live := at(c.ParentID)
	switch {
	case !live:
		return fmt.Errorf("%w: the parent of task %q is deleted", ErrPrecondition, c.ID)
	case p.ParentID != "":
		return fmt.Errorf("%w: task %q would be a subtask of subtask %q", ErrPrecondition, c.ID, p.ID)
	case p.Day != c.Day:
		return fmt.Errorf("%w: subtask %q is not on the day of its parent %q", ErrPrecondition, c.ID, p.ID)
	case p.Done() && !c.Done() && !merged(c):
		return fmt.Errorf("%w: subtask %q is open under the done task %q", ErrPrecondition, c.ID, p.ID)
	}
	return nil
}

// treeMoved reports whether a task's place in the tree differs between a and b: its parent,
// day or done state.
func treeMoved(a, b domain.Task) bool {
	return a.ParentID != b.ParentID || a.Day != b.Day || a.Done() != b.Done()
}
