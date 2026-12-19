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
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
)

const (
	fastPoll = 10 * time.Millisecond
	waitFor  = 5 * time.Second
)

// eventually fails the test unless cond holds within waitFor.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitFor)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// startClient starts a fast client on replica and store, stopped at cleanup.
func startClient(t *testing.T, r *fakeReplica, s *fakeStore, opts ...Option) *Client {
	t.Helper()
	c := New(r, s, append([]Option{WithPoll(fastPoll), WithDebounce(5 * time.Millisecond), WithBackoff(5*time.Millisecond, 50*time.Millisecond)}, opts...)...)
	c.Start()
	t.Cleanup(c.Stop)
	return c
}

// A local change is pushed shortly after it happens; a change merged from another replica is not.
func TestLoopPushesLocalChanges(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	store := pairedStore(p)
	replica := &fakeReplica{}
	c := startClient(t, replica, store, WithPoll(time.Hour)) // only the kick can push
	eventually(t, "the opening Watch", func() bool { _, _, n := w.counts(); return n == 1 })
	store.add(titleWrite(testReplica, 1))
	replica.Subscribe(context.Background()) // the client's subscription channel
	replica.events <- core.ChangeEvent{Revision: 1, Origin: core.SyncClient(otherA)}
	time.Sleep(50 * time.Millisecond)
	if n := len(w.stored()); n != 0 {
		t.Fatalf("a sync: event pushed %d records", n)
	}
	replica.events <- core.ChangeEvent{Revision: 2, Origin: "ui"}
	eventually(t, "the push of the local change", func() bool { return len(w.stored()) == 1 && len(store.pending()) == 0 })
	if st := c.Status(); st.State != StateSyncing || st.Pending != 0 {
		t.Errorf("Status = %+v", st)
	}
}

// The client follows the stored pairing: it starts when one appears and stops making requests
// when it goes away.
func TestLoopFollowsThePairing(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	store := &fakeStore{}
	store.add(titleWrite(testReplica, 1))
	startClient(t, &fakeReplica{}, store)
	time.Sleep(30 * time.Millisecond)
	if pushes, pulls, watches := w.counts(); pushes+pulls+watches != 0 {
		t.Fatalf("an unpaired client made requests: %d %d %d", pushes, pulls, watches)
	}
	store.mu.Lock()
	store.st = core.SyncState{Paired: true, Pairing: p}
	store.mu.Unlock()
	eventually(t, "the push after pairing", func() bool { return len(w.stored()) == 1 })
	store.mu.Lock()
	store.st = core.SyncState{}
	store.mu.Unlock()
	time.Sleep(3 * fastPoll)
	pushes, pulls, watches := w.counts()
	store.add(titleWrite(testReplica, 2))
	time.Sleep(10 * fastPoll)
	if p2, l2, w2 := w.counts(); p2 != pushes || l2 != pulls || w2 != watches {
		t.Errorf("requests after unpairing: %d→%d pushes, %d→%d pulls, %d→%d watches", pushes, p2, pulls, l2, watches, w2)
	}
}

// Records stored on the worker by another device are pulled when Watch reports them.
func TestLoopPullsOnWatch(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	replica := &fakeReplica{}
	startClient(t, replica, pairedStore(p), WithPoll(time.Hour))
	eventually(t, "the opening Watch", func() bool { _, _, n := w.counts(); return n == 1 })
	w.mu.Lock()
	r := seal(titleWrite(otherA, 1))
	r.Seq = 1
	w.records = append(w.records, r)
	w.mu.Unlock()
	eventually(t, "the pull after Watch", func() bool { return len(replica.applied()) == 1 })
}

// Stop returns within a second while a call is in flight, and SyncOnce refuses while running.
func TestStopIsPrompt(t *testing.T) {
	w := &fakeWorker{block: make(chan struct{})}
	defer close(w.block)
	p := serve(t, w)
	store := pairedStore(p)
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store, WithPoll(fastPoll))
	c.Start()
	c.Start() // idempotent
	if err := c.SyncOnce(context.Background()); !errors.Is(err, ErrRunning) {
		t.Errorf("SyncOnce while running = %v, want ErrRunning", err)
	}
	time.Sleep(30 * time.Millisecond) // the first pass is now blocked in Push
	start := time.Now()
	c.Stop()
	if d := time.Since(start); d > time.Second {
		t.Errorf("Stop took %v, want under 1 s", d)
	}
	if len(store.pending()) != 1 {
		t.Errorf("the cancelled push lost its write: %d pending", len(store.pending()))
	}
	c.Stop() // idempotent
}

// The client logs when a pass recovers from a failure streak and when Stop ends a paired loop.
func TestLoopLogsRecoveryAndStop(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	store := pairedStore(p)
	store.st.Progress = core.SyncProgress{LastError: "worker unreachable", LastErrorAt: time.UnixMilli(5000)}
	var logs syncBuffer
	c := New(&fakeReplica{}, store, WithPoll(fastPoll), WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	c.Start()
	eventually(t, "the recovery", func() bool { return strings.Contains(logs.String(), "sync recovered") })
	c.Stop()
	if out := logs.String(); !strings.Contains(out, `msg="sync stopped"`) || strings.Contains(out, "tok") {
		t.Errorf("logs = %q: want a stop line, and no token", out)
	}
}

// syncBuffer is a goroutine-safe log buffer.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
