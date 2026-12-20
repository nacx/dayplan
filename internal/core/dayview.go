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

	"github.com/nacx/dayplan/internal/domain"
)

// MaxDayViewTasks bounds one day view: top-level tasks and their subtasks together. A view that
// would exceed it keeps whole top-level entries in order and reports the rest in Omitted
// (docs/adr/0039-android-day-views-and-zone.md).
const MaxDayViewTasks = 2000

// DayView is the content of one day's view (the Today screen) for Day, as of Revision.
type DayView struct {
	// Day is the local day the view is for.
	Day domain.Day
	// Revision is the revision of the latest change the view includes.
	Revision uint64
	// Tasks are the day's top-level tasks (domain.Task.InRange(Day, Day)) in (day, rank, id)
	// order, capped by MaxDayViewTasks.
	Tasks []DayTask
	// Omitted is the number of top-level tasks the cap left out (from the end of the order).
	Omitted int
	// Counts splits every top-level task of the day (the cap aside), completed ones included.
	Counts DayCounts
	// Series are the live series of the top-level tasks in Tasks, each once.
	Series []domain.Series
}

// DayTask is one task of a day view with what the screen shows about it.
type DayTask struct {
	Task domain.Task
	// Relations are the task's links, blocked state and reminder, as in a Snapshot.
	Relations Relations
	// CarriedOver is set when the task is planned for a day before the view's day; a subtask's
	// equals its parent's.
	CarriedOver bool
	// BlockedByPrerequisite is set when a Blocks prerequisite is unfinished, whatever the task's
	// own phase.
	BlockedByPrerequisite bool
	// HasNotes is set when the task has notes (the API's view leaves the notes body out).
	HasNotes bool
	// Subtasks are every live subtask, completed ones included, by (rank, id); empty on subtasks.
	Subtasks []DayTask
}

// DayCounts splits a day view's top-level tasks by phase.
type DayCounts struct {
	// Open counts To do, Waiting for feedback, Waiting for review, Needs follow-up and Blocked.
	Open int
	// InProgress counts Doing.
	InProgress int
	// Done counts Done.
	Done int
}

// WatchDay implements Planner.
func (s *Service) WatchDay(_ context.Context) <-chan DayView {
	ch := make(chan DayView)
	close(ch) // contract stub
	return ch
}
