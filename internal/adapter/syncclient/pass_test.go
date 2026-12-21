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
	"testing"
	"time"
)

// Two SyncOnce calls never run passes at once: the second waits for the first.
func TestPassesNeverOverlap(t *testing.T) {
	w := &fakeWorker{block: make(chan struct{})}
	p := serve(t, w)
	store := pairedStore(p)
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store)
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- c.SyncOnce(context.Background()) }()
	}
	eventually(t, "the first push", func() bool { n, _ := w.arrivals(); return n == 1 })
	time.Sleep(50 * time.Millisecond)
	if n, _ := w.arrivals(); n != 1 {
		t.Fatalf("%d pushes arrived while the first pass ran, want 1", n)
	}
	close(w.block)
	for range 2 {
		if err := <-errs; err != nil {
			t.Errorf("SyncOnce = %v", err)
		}
	}
	if _, peak := w.arrivals(); peak != 1 {
		t.Errorf("%d pushes in flight at once, want 1", peak)
	}
}

// Start cancels a SyncOnce in flight, and the loop's first pass starts at once instead of
// waiting for it.
func TestStartTakesOverFromSyncOnce(t *testing.T) {
	w := &fakeWorker{block: make(chan struct{})}
	defer close(w.block)
	p := serve(t, w)
	store := pairedStore(p)
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store, WithPoll(fastPoll))
	once := make(chan error, 1)
	go func() { once <- c.SyncOnce(context.Background()) }()
	eventually(t, "the SyncOnce push", func() bool { n, _ := w.arrivals(); return n == 1 })
	start := time.Now()
	c.Start()
	t.Cleanup(c.Stop)
	select {
	case err := <-once:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("SyncOnce after Start = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("SyncOnce still running a second after Start")
	}
	eventually(t, "the loop's push", func() bool { n, _ := w.arrivals(); return n == 2 })
	if d := time.Since(start); d > time.Second {
		t.Errorf("the loop's first pass started %v after Start, want under 1 s", d)
	}
}

// Stop keeps its bound while the loop waits for another pass to end.
func TestStopWhileTheLoopWaitsForAPass(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	store := pairedStore(p)
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store, WithPoll(fastPoll))
	c.sem <- struct{}{} // a pass in flight elsewhere
	c.Start()
	time.Sleep(50 * time.Millisecond)
	if n, _ := w.arrivals(); n != 0 {
		t.Fatalf("the loop pushed while another pass held the token: %d", n)
	}
	start := time.Now()
	c.Stop()
	if d := time.Since(start); d > time.Second {
		t.Errorf("Stop took %v, want under 1 s", d)
	}
	<-c.sem
}

// Hold ends a pass in flight and lets none start until release, which resumes the loop: the
// controller unpairs under it, so an unpaired device sends nothing more.
func TestHoldStopsEveryRequestUntilRelease(t *testing.T) {
	w := &fakeWorker{block: make(chan struct{})}
	defer close(w.block)
	store := pairedStore(serve(t, w))
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store, WithPoll(fastPoll))
	c.Start()
	defer c.Stop()
	entered := func() int {
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.entered
	}
	deadline := time.Now().Add(5 * time.Second)
	for entered() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the loop never pushed")
		}
		time.Sleep(5 * time.Millisecond)
	}
	start := time.Now()
	release, err := c.Hold(context.Background())
	if err != nil {
		t.Fatalf("Hold: %v", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Hold took %v with a pass blocked in Push", d)
	}
	held := entered()
	store.add(titleWrite(testReplica, 2)) // a change that would trigger a pass
	c.Kick()
	// The loop is stopped while held: a SyncOnce waits for the token until its deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := c.SyncOnce(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("SyncOnce while held = %v, want context.DeadlineExceeded", err)
	}
	if n := entered() - held; n != 0 {
		t.Errorf("%d pushes while held, want none", n)
	}
	release()
	deadline = time.Now().Add(5 * time.Second)
	for entered() == held {
		if time.Now().After(deadline) {
			t.Fatal("the loop didn't resume after release")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// A SyncOnce waiting for another pass gives up when its context does.
func TestSyncOnceWaitHonoursItsDeadline(t *testing.T) {
	w := &fakeWorker{}
	store := pairedStore(serve(t, w))
	c := New(&fakeReplica{}, store)
	c.sem <- struct{}{}
	defer func() { <-c.sem }()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := c.SyncOnce(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("SyncOnce = %v, want context.DeadlineExceeded", err)
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("SyncOnce returned after %v", d)
	}
}
