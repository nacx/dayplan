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

// viewWatcher is a registered view-stream subscriber (WatchDay, WatchDays, WatchDayCounts): a
// commit or the day rollover marks it dirty. markDirty must not block. Called with mu held.
type viewWatcher interface{ markDirty() }

// watcher is one view-stream subscriber: dirty (buffer 1) wakes its builder goroutine, which sends
// to out (buffer 1) with latest-value semantics.
type watcher[V any] struct {
	dirty chan struct{}
	out   chan V
}

func (w *watcher[V]) markDirty() {
	select {
	case w.dirty <- struct{}{}:
	default: // already dirty
	}
}

// watchView streams the views build returns (ADRs 0039, 0044): it primes build() under mu,
// registers the watcher in s.viewSubs and starts the day watcher, then rebuilds in its own
// goroutine whenever a commit or the rollover marks it dirty, sending only when !same(v, last)
// and replacing an unread value: a slow reader gets the latest view, and a write never pays for
// building views. When ctx is done it unregisters, stops an idle day watcher and closes the
// channel. build must be called with mu held.
func watchView[V any](ctx context.Context, s *Service, build func() V, same func(a, b V) bool) <-chan V {
	w := &watcher[V]{dirty: make(chan struct{}, 1), out: make(chan V, 1)}
	s.mu.Lock()
	today := domain.DayOf(s.clock.Now())
	last := build()
	w.out <- last // primed: the watch is live from here
	s.viewSubs[w] = struct{}{}
	s.startDayWatcher(today)
	s.mu.Unlock()
	go func() {
		defer close(w.out)
		for {
			select {
			case <-ctx.Done():
				s.mu.Lock()
				delete(s.viewSubs, w)
				s.stopIdleDayWatcher()
				s.mu.Unlock()
				return
			case <-w.dirty:
				s.mu.Lock()
				v := build()
				s.mu.Unlock()
				if same(v, last) {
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

// notifyDay marks every view watcher dirty, without blocking. Must be called with mu held.
func (s *Service) notifyDay() {
	for w := range s.viewSubs {
		w.markDirty()
	}
}
