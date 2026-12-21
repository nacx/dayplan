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
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/core"
)

// stopWait bounds how long Stop waits for the loop to return.
const stopWait = time.Second

// syncOrigin prefixes the origin of changes merged from other replicas (core.SyncClient):
// they wrote nothing to the outbox, so they need no push.
var syncOrigin = string(core.SyncClient(""))

// Start begins continuous syncing in the background: it follows the stored pairing, pushes
// shortly after local changes, keeps a Watch stream open and retries with backoff. It is
// idempotent.
func (c *Client) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		return
	}
	for id, cancelOnce := range c.onces {
		cancelOnce() // the loop takes over from a SyncOnce in flight
		delete(c.onces, id)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.running, c.cancel, c.done = true, cancel, done
	go func() {
		defer close(done)
		c.loop(ctx)
	}()
}

// Stop ends continuous syncing and returns within a second; work in flight is cancelled and
// retried on the next start (pushing and applying again is harmless).
func (c *Client) Stop() {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return
	}
	cancel, done := c.cancel, c.done
	c.running, c.cancel, c.done = false, nil, nil
	c.mu.Unlock()
	cancel()
	select {
	case <-done:
	case <-time.After(stopWait):
		c.cfg.logger.Warn("sync: stopping took longer than a second")
	}
}

// Hold stops every sync request until release: it stops the loop (ending its session and Watch
// stream), cancels a SyncOnce in flight, and waits for the pass token, so no pass is running or
// can start. release returns the token and restarts the loop if it was running; a pass after it
// reads the pairing afresh. The controller holds the client while it unpairs, so an unpaired
// device sends nothing more (a pass in flight would otherwise finish with the old pairing). An
// error (ctx done while a pass was ending) leaves the client as it was.
func (c *Client) Hold(ctx context.Context) (release func(), err error) {
	c.mu.Lock()
	running := c.running
	for id, cancelOnce := range c.onces {
		cancelOnce()
		delete(c.onces, id)
	}
	c.mu.Unlock()
	if running {
		c.Stop()
	}
	token, err := c.acquire(ctx)
	if err != nil {
		if running {
			c.Start()
		}
		return nil, err
	}
	return func() {
		token()
		if running {
			c.Start()
		}
	}, nil
}

// active is the loop's state for the current pairing.
type active struct {
	s        *session
	deviceID string
	cancel   context.CancelFunc
	ctx      context.Context
	parked   bool // unauthorized: no requests until a new pairing
	cursor   int64
	watching bool
}

// watchEvent is what the Watch goroutine reports: a head seq, or the stream's end.
type watchEvent struct {
	s     *session
	head  uint64
	ended bool
	err   error
}

// loop is continuous syncing until ctx ends.
func (c *Client) loop(ctx context.Context) {
	var (
		cur      *active
		events   <-chan core.ChangeEvent
		watch    = make(chan watchEvent)
		poll     = time.NewTicker(c.cfg.poll)
		debounce = time.NewTimer(time.Hour)
		retry    = time.NewTimer(time.Hour)
		// One backoff paces every retry, passes and Watch alike: a dropped stream schedules a
		// pass, and Watch is (re)opened only after a pass succeeds, so an outage sees one
		// attempt per delay.
		back    = newBackoff(c.cfg.backoffMin, c.cfg.backoffMax)
		waiting bool // a retry is scheduled: hold syncing until it fires
	)
	defer poll.Stop()
	stopTimer(debounce)
	stopTimer(retry)
	end := func() {
		if cur != nil {
			cur.cancel()
			cur = nil
		}
	}
	defer func() {
		if cur != nil {
			c.cfg.logger.Info("sync stopped", "worker", cur.s.url())
		}
		end()
	}()

	needSync := false
	reconcile := func() {
		if events == nil {
			events = c.replica.Subscribe(ctx)
		}
		st, err := c.store.SyncState(ctx)
		if err != nil {
			c.cfg.logger.Warn("sync: read the pairing", "error", err)
			return
		}
		switch {
		case !st.Paired:
			c.attempts.releaseAll()
			if cur != nil {
				c.cfg.logger.Info("sync stopped: unpaired")
				end()
			}
			return
		case cur == nil || cur.deviceID != st.Pairing.DeviceID || !slices.Equal(cur.s.pairing.URLs, st.Pairing.URLs):
			// A new pairing, or the same one at other URLs (a hub that moved to another port).
			end()
			sctx, cancel := context.WithCancel(ctx)
			cur = &active{s: newSession(st.Pairing, st.Progress.LastURL, c.cfg.discoverer, c.cfg.logger), deviceID: st.Pairing.DeviceID, ctx: sctx, cancel: cancel}
			c.mu.Lock()
			c.url = cur.s.url()
			c.mu.Unlock()
			c.cfg.logger.Info("sync started", "worker", st.Pairing.URLs[0], "device", st.Pairing.DeviceID)
			back.reset()
			stopTimer(retry)
			waiting, needSync = false, true
		}
		cur.parked = st.Progress.Unauthorized
		cur.cursor = st.Progress.Cursor
		if cur.parked {
			c.attempts.releaseAll()
			return
		}
		if n, err := c.store.PendingWrites(ctx); err == nil && n > 0 {
			needSync = true
		}
	}

	reconcile()
	for {
		if needSync && cur != nil && !cur.parked && !waiting {
			needSync = false
			c.runPass(cur, back, retry, &waiting)
			if ctx.Err() != nil {
				return
			}
			if cur != nil && !cur.parked && !cur.watching && !waiting {
				c.startWatch(cur, watch)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-poll.C:
			reconcile()
		case <-c.kick:
			reconcile()
			needSync = true
		case <-c.attempt:
			// A late reminder waits for a pass (Attempt): run one now, even during a backoff
			// wait. The backoff's next delay is kept.
			reconcile()
			stopTimer(retry)
			waiting, needSync = false, true
		case ev, ok := <-events:
			if !ok {
				events = nil // dropped as a slow subscriber: resubscribe at the next tick
				needSync = true
				continue
			}
			if !strings.HasPrefix(string(ev.Origin), syncOrigin) {
				debounce.Reset(c.cfg.debounce)
			}
		case <-debounce.C:
			needSync = true
		case <-retry.C:
			waiting, needSync = false, true
		case ev := <-watch:
			if cur == nil || ev.s != cur.s {
				continue // a stream of an ended pairing
			}
			if !ev.ended {
				if ev.head > uint64(max(cur.cursor, 0)) {
					needSync = true // new records
				}
				continue
			}
			cur.watching = false
			switch classify(ev.err) {
			case classCanceled:
			case classUnauthorized:
				if prog, err := c.progress(ctx); err == nil {
					_ = c.record(ctx, cur.s, prog, ev.err)
				}
				cur.parked = true
				c.attempts.releaseAll()
			default:
				if !waiting {
					waiting = true
					retry.Reset(back.delay())
				}
			}
		}
	}
}

// progress is the stored progress of the current pairing. A failed read is returned, never
// zero progress, which a pass would save over the real one.
func (c *Client) progress(ctx context.Context) (core.SyncProgress, error) {
	st, err := c.store.SyncState(ctx)
	if err != nil {
		return core.SyncProgress{}, err
	}
	return st.Progress, nil
}

// runPass runs one pass for cur and schedules a retry on failure.
func (c *Client) runPass(cur *active, back *backoff, retry *time.Timer, waiting *bool) {
	release, err := c.acquire(cur.ctx)
	if err != nil {
		return // stopping or a new pairing: nothing ran
	}
	defer release()
	prog, err := c.progress(cur.ctx)
	if err == nil {
		err = c.pass(cur.ctx, cur.s, prog)
		if p, perr := c.progress(cur.ctx); perr == nil {
			cur.cursor = p.Cursor
		}
	} else {
		c.cfg.logger.Warn("sync: read the progress", "error", err)
	}
	switch {
	case err == nil:
		back.reset()
	case classify(err) == classCanceled:
	case classify(err) == classUnauthorized:
		cur.parked = true
		c.attempts.releaseAll()
		cur.cancel() // ends the Watch stream; a new pairing starts a new session
	default:
		*waiting = true
		retry.Reset(back.delay())
	}
}

// startWatch opens a Watch stream for cur in the background; it reports heads and its end.
func (c *Client) startWatch(cur *active, out chan<- watchEvent) {
	cur.watching = true
	s, ctx, watchdog := cur.s, cur.ctx, c.cfg.watchdog
	go func() {
		err := s.call(ctx, 0, func(ctx context.Context, sc syncv1connect.SyncServiceClient) error {
			// The watchdog ends a stream that stays silent past a few heartbeats (a connection
			// that died during sleep), so it is reopened instead of waiting on TCP.
			wctx, cancel := context.WithCancel(ctx)
			defer cancel()
			var silent atomic.Bool
			dog := time.AfterFunc(watchdog, func() { silent.Store(true); cancel() })
			defer dog.Stop()
			stream, err := sc.Watch(wctx, connect.NewRequest(&syncv1.WatchRequest{}))
			received := false
			if err == nil {
				defer func() { _ = stream.Close() }()
				for stream.Receive() {
					received = true
					dog.Reset(watchdog)
					select {
					case out <- watchEvent{s: s, head: stream.Msg().GetHeadSeq()}:
					case <-ctx.Done():
						return ctx.Err()
					}
				}
				err = stream.Err()
			}
			if silent.Load() && ctx.Err() == nil {
				err = errSilent
			}
			if received && err != nil {
				// This worker answered: the loop retries the stream with its backoff, never
				// another address within the same call.
				return fmt.Errorf("%w: %w", errDropped, err)
			}
			return err
		})
		select {
		case out <- watchEvent{s: s, ended: true, err: err}:
		case <-ctx.Done():
		}
	}()
}

// errDropped wraps the end of a Watch stream that had answered.
var errDropped = errors.New("watch stream dropped")

// errSilent ends a Watch stream that sent nothing for longer than the watchdog allows.
var errSilent = errors.New("watch stream silent")

// stopTimer stops t and drains it.
func stopTimer(t *time.Timer) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
}
