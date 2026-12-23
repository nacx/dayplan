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
	"reflect"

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
	// RelatedRelations are Related's relations, index for index (a related task's links and
	// blocked state, as a Snapshot gives them).
	RelatedRelations []Relations
	// Series are the live series of the task and of the related tasks, each once.
	Series []domain.Series
}

// WatchTask implements Planner on watchView: each watcher's own goroutine rebuilds the view when
// a commit marks it dirty and sends it only when it changed apart from Revision (ADR 0045).
func (s *Service) WatchTask(ctx context.Context, id string) (<-chan TaskView, error) {
	if !canonicalUUID(domain.ID(id)) {
		return nil, fmt.Errorf("%w: task id %q is not a UUID", ErrInvalid, id)
	}
	build := func() TaskView { return s.taskView(domain.ID(id)) }
	return watchView(ctx, s, build, sameTaskView), nil
}

// sameTaskView reports whether a and b show the same, whatever their revisions.
func sameTaskView(a, b TaskView) bool {
	a.Revision, b.Revision = 0, 0
	return reflect.DeepEqual(a, b)
}

// taskView builds the view of task id: Deleted when it isn't live, else the task with its
// relations, its subtasks as a day view gives them, the other ends of its links and the series of
// all of them. Must be called with mu held.
func (s *Service) taskView(id domain.ID) TaskView {
	t, ok := s.tasks[id]
	if !ok {
		return TaskView{Revision: s.revision, Deleted: true}
	}
	dt := s.dayTask(t, false)
	v := TaskView{
		Revision:              s.revision,
		Task:                  t,
		Relations:             dt.Relations,
		BlockedByPrerequisite: dt.BlockedByPrerequisite,
		Subtasks:              dt.Subtasks,
	}
	// A pair of tasks has at most one link, so each other end shows once.
	for _, ref := range dt.Relations.Links {
		v.Related = append(v.Related, s.tasks[ref.Other])
		v.RelatedRelations = append(v.RelatedRelations, s.relations(ref.Other))
	}
	v.Series = s.seriesOf(append([]domain.Task{t}, v.Related...))
	return v
}
