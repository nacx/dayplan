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
	"errors"

	"github.com/nacx/dayplan/internal/domain"
)

// TaskView is the view of one task for a detail screen, as of Revision (ADR 0045).
type TaskView struct {
	// Revision is the revision of the latest change the view includes.
	Revision uint64
	// Deleted is set when the task doesn't exist or is deleted; every field but Revision is then
	// zero. A revive (undo, sync merge) sends the task again.
	Deleted bool
	// Task is the task, with its notes body.
	Task domain.Task
	// Relations are its links, blocked state and reminder (as in a Snapshot); the series is in
	// Series.
	Relations Relations
	// BlockedByPrerequisite is set when a Blocks prerequisite is unfinished, whatever the task's
	// own phase.
	BlockedByPrerequisite bool
	// Subtasks are every live subtask, completed ones included, by (rank, id), as WatchDay's
	// DayTask (HasNotes set; the API leaves their notes out); empty on a subtask.
	Subtasks []DayTask
	// Related are the live tasks at the other end of the task's links, any day, one per distinct
	// task, in Relations.Links order (the API leaves their notes out).
	Related []domain.Task
	// Series are the live series of the task and of the related tasks, each once.
	Series []domain.Series
}

// errNotImplemented marks a contract stub (ADR 0045, slice 0).
var errNotImplemented = errors.New("not implemented")

// WatchTask implements Planner.
func (s *Service) WatchTask(_ context.Context, _ string) (<-chan TaskView, error) {
	return nil, errNotImplemented
}
