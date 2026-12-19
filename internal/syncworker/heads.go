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

package syncworker

import "sync"

// heads fans the head seq out to Watch streams as a latest value: each watcher has a buffer-1
// channel that is drained before each send, so a slow watcher never blocks a Push and always
// ends up with the newest head (the pattern of core's WatchPendingCount).
type heads struct {
	mu       sync.Mutex
	watchers map[chan uint64]struct{}
}

// watch registers a watcher; the returned func unregisters it.
func (h *heads) watch() (<-chan uint64, func()) {
	ch := make(chan uint64, 1)
	h.mu.Lock()
	if h.watchers == nil {
		h.watchers = make(map[chan uint64]struct{})
	}
	h.watchers[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.watchers, ch)
		h.mu.Unlock()
	}
}

// publish replaces every watcher's pending head with head.
func (h *heads) publish(head uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.watchers {
		select {
		case <-ch:
		default:
		}
		ch <- head
	}
}
