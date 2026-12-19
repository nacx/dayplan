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

// active is the loop's state for the current pairing.
type active struct {
	s        *session
	deviceID string
	cancel   context.CancelFunc
	ctx      context.Context
	parked   bool // unauthorized: no requests until a new pairing
	cursor   int64
	head     uint64 // the worker's head as Watch last reported it, 0 if unknown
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
		watchAt  = time.NewTimer(time.Hour) // reopen Watch
		back     = newBackoff(c.cfg.backoffMin, c.cfg.backoffMax)
		watchBk  = newBackoff(c.cfg.backoffMin, c.cfg.backoffMax)
		waiting  bool // a retry is scheduled: hold syncing until it fires
	)
	defer poll.Stop()
	stopTimer(debounce)
	stopTimer(retry)
	stopTimer(watchAt)
	end := func() {
		if cur != nil {
			cur.cancel()
			cur = nil
		}
	}
	defer end()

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
			if cur != nil {
				c.cfg.logger.Info("sync stopped: unpaired")
				end()
			}
			return
		case cur == nil || cur.deviceID != st.Pairing.DeviceID:
			end()
			sctx, cancel := context.WithCancel(ctx)
			cur = &active{s: newSession(st.Pairing), deviceID: st.Pairing.DeviceID, ctx: sctx, cancel: cancel}
			c.mu.Lock()
			c.url = cur.s.url()
			c.mu.Unlock()
			c.cfg.logger.Info("sync started", "worker", st.Pairing.URLs[0], "device", st.Pairing.DeviceID)
			back.reset()
			watchBk.reset()
			waiting, needSync = false, true
		}
		cur.parked = st.Progress.Unauthorized
		cur.cursor = st.Progress.Cursor
		if cur.parked {
			return
		}
		if n, err := c.store.PendingWrites(ctx); err == nil && n > 0 {
			needSync = true
		}
		if !cur.watching && !waiting {
			c.startWatch(cur, watch)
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
		case <-watchAt.C:
			if cur != nil && !cur.parked && !cur.watching {
				c.startWatch(cur, watch)
			}
		case ev := <-watch:
			if cur == nil || ev.s != cur.s {
				continue // a stream of an ended pairing
			}
			if !ev.ended {
				watchBk.reset()
				cur.head = ev.head
				if ev.head != uint64(max(cur.cursor, 0)) {
					needSync = true // new records, or a worker behind the cursor (the pass resets it)
				}
				continue
			}
			cur.watching = false
			switch classify(ev.err) {
			case classCanceled:
			case classUnauthorized:
				_ = c.record(ctx, cur.s, c.progress(ctx), ev.err)
				cur.parked = true
			default:
				watchAt.Reset(watchBk.delay())
			}
		}
	}
}

// progress is the stored progress of the current pairing.
func (c *Client) progress(ctx context.Context) core.SyncProgress {
	st, err := c.store.SyncState(ctx)
	if err != nil {
		return core.SyncProgress{}
	}
	return st.Progress
}

// runPass runs one pass for cur and schedules a retry on failure.
func (c *Client) runPass(cur *active, back *backoff, retry *time.Timer, waiting *bool) {
	prog := c.progress(cur.ctx)
	err := c.pass(cur.ctx, cur.s, prog, cur.head)
	cur.cursor = c.progress(cur.ctx).Cursor
	switch {
	case err == nil:
		back.reset()
	case classify(err) == classCanceled:
	case classify(err) == classUnauthorized:
		cur.parked = true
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
			if err == nil {
				defer func() { _ = stream.Close() }()
				for stream.Receive() {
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
				return errSilent
			}
			return err
		})
		select {
		case out <- watchEvent{s: s, ended: true, err: err}:
		case <-ctx.Done():
		}
	}()
}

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
