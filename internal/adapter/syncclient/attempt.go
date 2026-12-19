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

package syncclient

import (
	"context"
	"sync"

	"github.com/nacx/dayplan/internal/core"
)

// The client is the core's Syncer: late reminders wait for one of its passes
// (docs/adr/0037-late-reminder-hold.md).
var _ core.Syncer = (*Client)(nil)

// Paired implements core.Syncer: it reads the stored pairing, so it works before Start (a
// reminder found late at launch is held too). A failed read reports false.
func (c *Client) Paired(ctx context.Context) bool {
	st, err := c.store.SyncState(ctx)
	return err == nil && st.Paired
}

// Attempt implements core.Syncer. It never blocks: it registers a waiter for the first pass
// that starts after the call, and asks the loop for a pass now, even during a backoff wait.
// The core calls it with its lock held, so it takes only the waiters' leaf lock.
func (c *Client) Attempt(ctx context.Context) <-chan struct{} {
	st, err := c.store.SyncState(ctx)
	if err != nil || !st.Paired || st.Progress.Unauthorized {
		return closed()
	}
	ch := c.attempts.wait()
	select {
	case c.attempt <- struct{}{}:
	default:
	}
	return ch
}

// attempts numbers the client's passes and releases the waiters of the hold
// (docs/adr/0037-late-reminder-hold.md). Its lock is a leaf: never held across a call.
type attempts struct {
	mu      sync.Mutex
	started uint64 // passes started so far
	waiters []attemptWaiter
}

// attemptWaiter waits for the first pass numbered above after.
type attemptWaiter struct {
	after uint64
	ch    chan struct{}
}

// wait registers a waiter for a pass that starts after now.
func (a *attempts) wait() <-chan struct{} {
	a.mu.Lock()
	defer a.mu.Unlock()
	ch := make(chan struct{})
	a.waiters = append(a.waiters, attemptWaiter{after: a.started, ch: ch})
	return ch
}

// start numbers a pass that starts now.
func (a *attempts) start() uint64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.started++
	return a.started
}

// finish releases the waiters registered before pass n started: it finished, with any outcome
// but a cancellation (which the caller doesn't report).
func (a *attempts) finish(n uint64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	kept := a.waiters[:0]
	for _, w := range a.waiters {
		if w.after < n {
			close(w.ch)
		} else {
			kept = append(kept, w)
		}
	}
	clear(a.waiters[len(kept):])
	a.waiters = kept
}

// releaseAll releases every waiter: no pass can follow (unpaired, or not authorized). Stopping
// the client never calls it: the core's HoldMax ends those waits instead, so a shutdown can't
// deliver a reminder to a watcher that is going away.
func (a *attempts) releaseAll() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, w := range a.waiters {
		close(w.ch)
	}
	a.waiters = nil
}

// closed returns a closed channel.
func closed() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}
