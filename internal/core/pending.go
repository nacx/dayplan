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
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// PendingCount implements Planner.
func (s *Service) PendingCount(context.Context) (int, error) {
	today := domain.DayOf(s.clock.Now())
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.countPending(today), nil
}

// countPending returns how many tasks are pending on today. Callers hold mu.
func (s *Service) countPending(today domain.Day) int {
	n := 0
	for _, t := range s.tasks {
		if t.Pending(today) {
			n++
		}
	}
	return n
}

// WatchPendingCount implements Planner. Every registration recounts: the first one because
// pending goes stale while nobody watches, a later one through notifyPending, so a count that
// changed (e.g. a midnight the day watcher hasn't seen yet) also reaches the existing watchers.
// The first watcher starts the day watcher and the last one stops it.
func (s *Service) WatchPendingCount(ctx context.Context) <-chan int {
	ch := make(chan int, 1)
	today := domain.DayOf(s.clock.Now())
	s.mu.Lock()
	if len(s.pendingSubs) == 0 {
		s.pending = s.countPending(today)
		s.pendingDay = today
	} else {
		s.notifyPending()
	}
	s.pendingSubs[ch] = struct{}{}
	ch <- s.pending // primed: the watch is live from here
	s.startDayWatcher(today)
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.pendingSubs, ch)
		close(ch)
		s.stopIdleDayWatcher()
	}()
	return ch
}

// startDayWatcher starts the day watcher unless it runs (today is the day it starts from). The
// pending count and the day view watchers share it. Must be called with mu held.
func (s *Service) startDayWatcher(today domain.Day) {
	if s.stopDay != nil {
		return
	}
	s.watchedDay = today
	dayCtx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.stopDay, s.dayDone = stop, done
	go func() {
		defer close(done)
		s.watchDay(dayCtx)
	}()
}

// stopIdleDayWatcher stops the day watcher when nobody watches the pending count or a day view.
// Must be called with mu held.
func (s *Service) stopIdleDayWatcher() {
	if len(s.pendingSubs) > 0 || len(s.viewSubs) > 0 || s.stopDay == nil {
		return
	}
	s.stopDay()
	s.stopDay, s.dayDone = nil, nil
}

// notifyPending recounts the pending tasks for the clock's current day and, if the count
// changed, sends it to every watcher with latest-value semantics: a full channel is drained
// first, so a slow watcher is never blocked on nor dropped. It returns at once when nobody
// watches. Must be called with mu held.
func (s *Service) notifyPending() {
	if len(s.pendingSubs) == 0 {
		return
	}
	today := domain.DayOf(s.clock.Now())
	n := s.countPending(today)
	s.pendingDay = today // always, so a same-count rollover doesn't re-trigger the day check
	if n == s.pending {
		return
	}
	s.pending = n
	for ch := range s.pendingSubs {
		select {
		case <-ch:
		default:
		}
		ch <- n // can't block: every send happens under mu and the buffer was just emptied
	}
}

// watchDay re-checks the day at the next local midnight, and at least every dayCheck, until
// ctx is done. When the day has changed (watchedDay, its own record, so a day view watched
// alone is notified once per rollover) it notifies the pending and day view watchers.
func (s *Service) watchDay(ctx context.Context) {
	for {
		if !waitFor(ctx, min(untilNextLocalMidnight(s.clock.Now()), s.dayCheck), nil) {
			return
		}
		s.mu.Lock()
		if day := domain.DayOf(s.clock.Now()); ctx.Err() == nil && day != s.watchedDay {
			s.watchedDay = day
			s.notifyPending()
			s.notifyDay()
		}
		s.mu.Unlock()
	}
}

// untilNextLocalMidnight returns the time from now to the start of the next day in now's
// location. time.Date normalises the day, so days of 23 or 25 hours (DST) are handled.
func untilNextLocalMidnight(now time.Time) time.Duration {
	y, m, d := now.Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, now.Location()).Sub(now)
}
