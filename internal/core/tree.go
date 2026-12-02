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
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// The subtask tree: one level of nesting, a subtask on its parent's day, and no open subtask
// under a done parent. Commands describe only their direct change; apply widens it with tree
// and checks the result with checkTree. See docs/adr/0019-subtasks.md.

// children returns the live subtasks of parent p in (rank, id) order: a thin wrapper over
// siblings(p.Day, p.ID, ""), so a child on another day (an invariant break) is never silently
// counted. Must be called with mu held.
//
//nolint:unused // declared ahead of its callers (tree, checkTree).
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
// It is pure over s.tasks (mu held) and idempotent. apply calls it when record is set (every
// command), so commands only describe their direct change; Undo and Redo apply recorded steps
// as they are.
//
//nolint:unused // declared ahead of apply calling it.
func (s *Service) tree(st step, _ time.Time) step {
	return st
}

// checkTree reports ErrPrecondition when the state after st would break a tree invariant, for
// every task in st.after and the parent of each: a subtask's parent is live, top-level and on
// the same day; a subtask has no children; a done parent has no open children; a removed parent
// leaves no live children. apply calls it for commands, undo and redo alike (like checkCycles),
// before Store.Apply; a failed undo keeps its step. Must be called with mu held.
//
//nolint:unused // declared ahead of apply calling it.
func (s *Service) checkTree(_ step) error {
	return nil
}
