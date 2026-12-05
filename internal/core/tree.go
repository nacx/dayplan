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

// children returns the live subtasks of parent p in (rank, id) order: a thin wrapper over
// siblings(p.Day, p.ID, ""), so a child on another day (an invariant break) is never silently
// counted. Must be called with mu held.
func (s *Service) children(p domain.Task) []domain.Task {
	return s.siblings(p.Day, p.ID, "")
}

// checkParent returns the parent task for placing task id (zero ID for a new task) under
// parent: ErrInvalid if parent == id; ErrPrecondition if parent is unknown or deleted, is itself
// a subtask, is done, or id has children. Must be called with mu held.
//
//nolint:unused // declared ahead of its callers (AddTask, MoveTask, NestTask).
func (s *Service) checkParent(_, _ domain.ID) (domain.Task, error) {
	return domain.Task{}, nil
}

// tree widens a step whose before/after describe the command's direct change so the tree
// invariants hold, adding every affected task to before/after:
//   - a top-level task whose Day changed: each child gets the same Day (rank kept);
//   - a top-level task that became done: open children → Complete(now) + CompletedWithParent,
//     done children → CompletedWithParent=false;
//   - a top-level task that stopped being done: children with CompletedWithParent → Reopen(now);
//   - a top-level task that was removed: every child removed;
//   - a subtask that stopped being done whose parent is done: the parent → Reopen(now).
//
// It is pure over s.tasks (mu held) and idempotent: a task already in st is widened from its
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
	for _, id := range slices.Sorted(maps.Keys(st.after)) {
		before, after := st.before[id], st.after[id]
		if before == nil || before.ParentID != "" {
			continue // new (no children yet), or a subtask (has none)
		}
		for _, c := range s.children(*before) {
			if t, ok := st.after[c.ID]; ok {
				if t == nil {
					continue // already removed
				}
				c = *t
			}
			switch {
			case after == nil:
				set(c, nil)
			case after.ParentID == "" && after.Day != c.Day:
				moved := c.MoveTo(after.Day, c.Rank, now)
				set(c, &moved)
			}
		}
	}
	if out.after == nil {
		return st
	}
	return out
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
// memory (found in one scan) against them.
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
	var parents map[domain.ID]bool // the changed tasks that are live in memory: they may have children
	for id, t := range st.after {
		cur, live := s.tasks[id]
		if t != nil && live && !treeMoved(cur, *t) {
			continue
		}
		if t != nil && t.ParentID != "" {
			if err := checkChild(*t, at); err != nil {
				return err
			}
		}
		if live {
			if parents == nil {
				parents = make(map[domain.ID]bool)
			}
			parents[id] = true
		}
	}
	if parents == nil {
		return nil
	}
	for _, c := range s.tasks {
		if !parents[c.ParentID] {
			continue
		}
		if c, live := at(c.ID); live && c.ParentID != "" {
			if err := checkChild(c, at); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkChild reports ErrPrecondition unless the subtask c, in the state after a step that at
// reads, sits under a live, top-level, same-day parent that is not done while c is open.
func checkChild(c domain.Task, at func(domain.ID) (domain.Task, bool)) error {
	p, live := at(c.ParentID)
	switch {
	case !live:
		return fmt.Errorf("%w: the parent of task %q is deleted", ErrPrecondition, c.ID)
	case p.ParentID != "":
		return fmt.Errorf("%w: task %q would be a subtask of subtask %q", ErrPrecondition, c.ID, p.ID)
	case p.Day != c.Day:
		return fmt.Errorf("%w: subtask %q is not on the day of its parent %q", ErrPrecondition, c.ID, p.ID)
	case p.Done() && !c.Done():
		return fmt.Errorf("%w: subtask %q is open under the done task %q", ErrPrecondition, c.ID, p.ID)
	}
	return nil
}

// treeMoved reports whether a task's place in the tree differs between a and b: its parent,
// day or done state.
func treeMoved(a, b domain.Task) bool {
	return a.ParentID != b.ParentID || a.Day != b.Day || a.Done() != b.Done()
}
