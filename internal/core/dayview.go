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
	"slices"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// MaxDayViewTasks bounds one day view: top-level tasks and their subtasks together. A view that
// would exceed it keeps whole top-level entries in order and reports the rest in Omitted
// (docs/adr/0039-android-day-views-and-zone.md).
const MaxDayViewTasks = 2000

// DayView is the content of one day's view (the Today screen) for Day, as of Revision.
type DayView struct {
	// Day is the day the view is for: the requested day, or the local today.
	Day domain.Day
	// Revision is the revision of the latest change the view includes.
	Revision uint64
	// Tasks are the day's top-level tasks (domain.Task.ShownOn(Day, today): carry-over only into
	// today) in (day, rank, id) order, capped by MaxDayViewTasks.
	Tasks []DayTask
	// Omitted is the number of top-level tasks the cap left out (from the end of the order).
	Omitted int
	// Counts splits every top-level task of the day (the cap aside), completed ones included.
	Counts DayCounts
	// Series are the live series of the top-level tasks in Tasks, each once.
	Series []domain.Series
}

// MaxDaysViewDays bounds WatchDays (a week); MaxDayCountsDays bounds WatchDayCounts (a six-week
// month grid).
const (
	MaxDaysViewDays  = 7
	MaxDayCountsDays = 42
)

// DaysView is the view of consecutive days from From, as of Revision (ADR 0044): Days[i] is
// exactly the DayView WatchDay gives for From+i (carry-over only into today), each with its own
// cap, and its Revision equals Revision.
type DaysView struct {
	// From is the first day.
	From domain.Day
	// Revision is the revision of the latest change the views include.
	Revision uint64
	// Days are the views of From, From+1, …, in order.
	Days []DayView
	// Counts counts every top-level task shown on any of the days once: a task carried into
	// today isn't counted again for its own day.
	Counts DayCounts
}

// DayCountsView is the counts of consecutive days from From, as of Revision: Counts[i] equals the
// Counts of the view of From+i.
type DayCountsView struct {
	// From is the first day.
	From domain.Day
	// Revision is the revision of the latest change the counts include.
	Revision uint64
	// Counts are the counts of From, From+1, …, in order.
	Counts []DayCounts
}

// DayTask is one task of a day view with what the screen shows about it.
type DayTask struct {
	Task domain.Task
	// Relations are the task's links, blocked state and reminder, as in a Snapshot.
	Relations Relations
	// CarriedOver is set in today's view when the task is planned for an earlier day (never in
	// the view of another day); a subtask's equals its parent's.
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

// WatchDay implements Planner on watchView: each watcher's own goroutine builds the view when a
// commit or the day watcher marks it dirty and sends it only when it changed apart from Revision.
// The zero day follows today; a fixed day stays, and is rebuilt at the rollover too (today
// decides what carries over).
func (s *Service) WatchDay(ctx context.Context, day domain.Day) <-chan DayView {
	// build returns the view as of now. Must be called with mu held.
	build := func() DayView {
		today := domain.DayOf(s.clock.Now())
		if day.IsZero() {
			return s.dayView(today, today)
		}
		return s.dayView(day, today)
	}
	return watchView(ctx, s, build, sameDayView)
}

// sameDayView reports whether a and b show the same, whatever their revisions.
func sameDayView(a, b DayView) bool {
	a.Revision, b.Revision = 0, 0
	return reflect.DeepEqual(a, b)
}

// dayView builds the view of day when the local date is today: its top-level tasks
// (ShownOn(day, today)) in (day, rank, id) order, each with every live subtask, capped by
// MaxDayViewTasks, and the counts over all of them. Must be called with mu held.
func (s *Service) dayView(day, today domain.Day) DayView {
	var top []domain.Task
	// ShownOn(day, today) is InRange(day, day) on today, the hot path: checked once, not per task.
	onToday := day == today
	for _, t := range s.tasks {
		if t.ParentID == "" && (onToday && t.InRange(day, day) || !onToday && t.ShownOn(day, today)) {
			top = append(top, t)
		}
	}
	return s.viewOf(day, today, top)
}

// viewOf builds the view of day from its top-level tasks top (any order): sorted, capped by
// MaxDayViewTasks, counted and with their series. Must be called with mu held.
func (s *Service) viewOf(day, today domain.Day, top []domain.Task) DayView {
	sortTasks(top)
	v := DayView{Day: day, Revision: s.revision}
	size := 0
	shown := make([]domain.Task, 0, len(top))
	for _, t := range top {
		v.Counts.add(t.Phase)
		if v.Omitted > 0 {
			v.Omitted++
			continue
		}
		dt := s.dayTask(t, day == today && t.Day.Before(day))
		if size+1+len(dt.Subtasks) > MaxDayViewTasks {
			v.Omitted = 1
			continue
		}
		size += 1 + len(dt.Subtasks)
		v.Tasks = append(v.Tasks, dt)
		shown = append(shown, t)
	}
	v.Series = s.seriesOf(shown)
	return v
}

// shownDays calls f with the index in [from, from+n) of every day whose view shows the top-level
// task t when the local date is today, each once: ShownOn can only hold on t's own day, its
// completion day and today, so the check is O(1) per task (ADR 0044).
func shownDays(t domain.Task, from domain.Day, n int, today domain.Day, f func(i int)) {
	cands := [3]domain.Day{t.Day, today, {}}
	if t.Done() && !t.CompletedAt.IsZero() {
		cands[2] = domain.DayOf(t.CompletedAt)
	}
	for k, d := range cands {
		if d.IsZero() || slices.Contains(cands[:k], d) {
			continue
		}
		if i := from.DaysUntil(d); i >= 0 && i < n && t.ShownOn(d, today) {
			f(i)
		}
	}
}

// daysView builds the views of n days from from in one pass over the tasks: each top-level task
// goes to every day it is shown on, then each day is built as dayView builds it. Counts counts
// each task shown on any of the days once. Must be called with mu held.
func (s *Service) daysView(from domain.Day, n int, today domain.Day) DaysView {
	tops := make([][]domain.Task, n)
	v := DaysView{From: from, Revision: s.revision, Days: make([]DayView, n)}
	for _, t := range s.tasks {
		if t.ParentID != "" {
			continue
		}
		counted := false
		shownDays(t, from, n, today, func(i int) {
			tops[i] = append(tops[i], t)
			if !counted {
				v.Counts.add(t.Phase)
				counted = true
			}
		})
	}
	for i := range n {
		v.Days[i] = s.viewOf(from.AddDays(i), today, tops[i])
	}
	return v
}

// daysCounts counts the views of n days from from in one pass, as daysView does. Must be called
// with mu held.
func (s *Service) daysCounts(from domain.Day, n int, today domain.Day) DayCountsView {
	v := DayCountsView{From: from, Revision: s.revision, Counts: make([]DayCounts, n)}
	for _, t := range s.tasks {
		if t.ParentID == "" {
			shownDays(t, from, n, today, func(i int) { v.Counts[i].add(t.Phase) })
		}
	}
	return v
}

// dayTask returns t as a task of a day view, with its subtasks when it is top-level. carried says
// whether t (or its parent) is planned before the view's day. Must be called with mu held.
func (s *Service) dayTask(t domain.Task, carried bool) DayTask {
	dt := DayTask{
		Task:                  t,
		Relations:             s.relations(t.ID),
		CarriedOver:           carried,
		BlockedByPrerequisite: domain.Blocked(t.ID, s.links.live(t.ID, s.isLive), func(p domain.ID) bool { return s.tasks[p].Done() }),
		HasNotes:              t.Notes != "",
	}
	if t.ParentID == "" {
		for _, c := range s.children(t) {
			dt.Subtasks = append(dt.Subtasks, s.dayTask(c, carried))
		}
	}
	return dt
}

// add counts a top-level task in phase p.
func (c *DayCounts) add(p domain.Phase) {
	switch p {
	case domain.PhaseDone:
		c.Done++
	case domain.PhaseDoing:
		c.InProgress++
	default:
		c.Open++
	}
}

// lastDay is the last day google.type.Date (and the API) can carry.
var lastDay = domain.NewDay(9999, time.December, 31)

// validPeriod checks a period's first day and length (ErrInvalid).
func validPeriod(from domain.Day, n, maxDays int) error {
	switch {
	case from.IsZero():
		return fmt.Errorf("%w: the first day is required", ErrInvalid)
	case n < 1 || n > maxDays:
		return fmt.Errorf("%w: %d days is outside 1..%d", ErrInvalid, n, maxDays)
	case from.AddDays(n - 1).After(lastDay):
		return fmt.Errorf("%w: the period ends after %s", ErrInvalid, lastDay)
	}
	return nil
}

// WatchDays implements Planner on watchView (ADR 0044): the views of n days from from, rebuilt
// in one pass when a commit or the rollover marks the watcher dirty.
func (s *Service) WatchDays(ctx context.Context, from domain.Day, n int) (<-chan DaysView, error) {
	if err := validPeriod(from, n, MaxDaysViewDays); err != nil {
		return nil, err
	}
	build := func() DaysView { return s.daysView(from, n, domain.DayOf(s.clock.Now())) }
	return watchView(ctx, s, build, sameDaysView), nil
}

// WatchDayCounts implements Planner on watchView: the counts of n days from from.
func (s *Service) WatchDayCounts(ctx context.Context, from domain.Day, n int) (<-chan DayCountsView, error) {
	if err := validPeriod(from, n, MaxDayCountsDays); err != nil {
		return nil, err
	}
	build := func() DayCountsView { return s.daysCounts(from, n, domain.DayOf(s.clock.Now())) }
	same := func(a, b DayCountsView) bool { return a.From == b.From && slices.Equal(a.Counts, b.Counts) }
	return watchView(ctx, s, build, same), nil
}

// sameDaysView reports whether a and b show the same, whatever their revisions (the period's and
// each day's).
func sameDaysView(a, b DaysView) bool {
	if a.From != b.From || a.Counts != b.Counts || len(a.Days) != len(b.Days) {
		return false
	}
	for i := range a.Days {
		if !sameDayView(a.Days[i], b.Days[i]) {
			return false
		}
	}
	return true
}
