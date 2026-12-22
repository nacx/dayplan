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
	"reflect"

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

// dayWatcher is one WatchDay subscriber: dirty (buffer 1) wakes its builder goroutine, which
// sends to out (buffer 1) with latest-value semantics.
type dayWatcher struct {
	dirty chan struct{}
	out   chan DayView
}

// WatchDay implements Planner. Each watcher's own goroutine builds the view when a commit or the
// day watcher marks it dirty and sends it only when it changed apart from Revision, replacing an
// unread one: a slow reader gets the latest view, and a write never pays for building views. The
// zero day follows today; a fixed day stays, and is rebuilt at the rollover too (today decides
// what carries over).
func (s *Service) WatchDay(ctx context.Context, day domain.Day) <-chan DayView {
	w := &dayWatcher{dirty: make(chan struct{}, 1), out: make(chan DayView, 1)}
	// build returns the view as of now. Must be called with mu held.
	build := func() DayView {
		today := domain.DayOf(s.clock.Now())
		if day.IsZero() {
			return s.dayView(today, today)
		}
		return s.dayView(day, today)
	}
	s.mu.Lock()
	today := domain.DayOf(s.clock.Now())
	last := build()
	w.out <- last // primed: the watch is live from here
	s.daySubs[w] = struct{}{}
	s.startDayWatcher(today)
	s.mu.Unlock()
	go func() {
		defer close(w.out)
		for {
			select {
			case <-ctx.Done():
				s.mu.Lock()
				delete(s.daySubs, w)
				s.stopIdleDayWatcher()
				s.mu.Unlock()
				return
			case <-w.dirty:
				s.mu.Lock()
				v := build()
				s.mu.Unlock()
				if sameDayView(v, last) {
					continue
				}
				last = v
				select {
				case <-w.out:
				default:
				}
				w.out <- v // can't block: this goroutine is the only sender and the buffer is empty
			}
		}
	}()
	return w.out
}

// notifyDay marks every day view watcher dirty, without blocking. Must be called with mu held.
func (s *Service) notifyDay() {
	for w := range s.daySubs {
		select {
		case w.dirty <- struct{}{}:
		default: // already dirty
		}
	}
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

// errUnimplemented marks a contract whose behaviour a later slice adds.
var errUnimplemented = errors.New("not implemented")

// WatchDays implements Planner.
func (s *Service) WatchDays(_ context.Context, _ domain.Day, _ int) (<-chan DaysView, error) {
	return nil, errUnimplemented
}

// WatchDayCounts implements Planner.
func (s *Service) WatchDayCounts(_ context.Context, _ domain.Day, _ int) (<-chan DayCountsView, error) {
	return nil, errUnimplemented
}
