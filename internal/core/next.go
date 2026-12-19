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
)

// WatchNextReminder implements Planner. Like WatchPendingCount (docs/adr/0016-pending-count-and-background-lifetime.md),
// it is a latest-value stream: a buffer-1 channel primed with the current value, refreshed by
// notifyNext wherever the reminder scheduler is kicked. The value doesn't depend on the clock,
// so it needs no watcher goroutine.
func (s *Service) WatchNextReminder(ctx context.Context) <-chan time.Time {
	ch := make(chan time.Time, 1)
	s.mu.Lock()
	if len(s.nextSubs) == 0 {
		s.next, _ = s.earliestReminder(false)
	}
	s.nextSubs[ch] = struct{}{}
	ch <- s.next // primed: the watch is live from here
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.nextSubs, ch)
		close(ch)
	}()
	return ch
}

// notifyNext recomputes the earliest active reminder and, if it changed, sends it to every
// watcher with latest-value semantics: a full channel is drained first, so a slow watcher is
// never blocked on nor dropped. It returns at once when nobody watches. Must be called with mu
// held, after every change to reminders or tasks (next to kickReminders).
func (s *Service) notifyNext() {
	if len(s.nextSubs) == 0 {
		return
	}
	next, _ := s.earliestReminder(false)
	if next.Equal(s.next) {
		return
	}
	s.next = next
	for ch := range s.nextSubs {
		select {
		case <-ch:
		default:
		}
		ch <- next // can't block: every send happens under mu and the buffer was just emptied
	}
}
