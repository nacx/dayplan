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

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/core"
)

// isClosed reports whether ch is closed, without waiting.
func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestAttemptsReleaseOnlyLaterPasses(t *testing.T) {
	var a attempts
	inFlight := a.start()
	ch := a.wait()
	a.finish(inFlight)
	if isClosed(ch) {
		t.Fatal("a pass in flight when the waiter registered released it")
	}
	next := a.start()
	later := a.wait() // registered while the next pass runs
	a.finish(next)
	if !isClosed(ch) {
		t.Error("the next pass didn't release the waiter")
	}
	if isClosed(later) {
		t.Error("a waiter registered during the pass was released by it")
	}
	a.releaseAll()
	if !isClosed(later) {
		t.Error("releaseAll left a waiter")
	}
}

func TestPairedReadsTheStoreBeforeStart(t *testing.T) {
	paired := New(&fakeReplica{}, pairedStore(core.Pairing{DeviceID: "dev", URLs: []string{"https://127.0.0.1:1"}}))
	if !paired.Paired(context.Background()) {
		t.Error("a stored pairing: Paired = false before Start")
	}
	if New(&fakeReplica{}, &fakeStore{}).Paired(context.Background()) {
		t.Error("no pairing: Paired = true")
	}
}

func TestAttemptClosedWhenNoPassCanFollow(t *testing.T) {
	unauthorized := pairedStore(core.Pairing{DeviceID: "dev", URLs: []string{"https://127.0.0.1:1"}})
	unauthorized.st.Progress.Unauthorized = true
	for name, store := range map[string]*fakeStore{"unpaired": {}, "unauthorized": unauthorized} {
		if !isClosed(New(&fakeReplica{}, store).Attempt(context.Background())) {
			t.Errorf("%s: Attempt isn't closed at once", name)
		}
	}
}

func TestAttemptReleasedByAPassWithAnyOutcome(t *testing.T) {
	for name, push := range map[string]func(*syncv1.PushRequest) error{
		"success": nil,
		"worker error": func(*syncv1.PushRequest) error {
			return connect.NewError(connect.CodeInternal, errors.New("boom"))
		},
		"unauthorized": func(*syncv1.PushRequest) error {
			return connect.NewError(connect.CodeUnauthenticated, nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := &fakeWorker{push: push}
			store := pairedStore(serve(t, w))
			store.add(titleWrite(testReplica, 1))
			c := New(&fakeReplica{}, store, WithBackoff(time.Hour, time.Hour))
			ch := c.Attempt(context.Background())
			c.Start()
			t.Cleanup(c.Stop)
			select {
			case <-ch:
			case <-time.After(waitFor):
				t.Fatal("the attempt wasn't released by the pass")
			}
		})
	}
}

func TestAttemptEndsABackoffWait(t *testing.T) {
	w := &fakeWorker{push: func(*syncv1.PushRequest) error {
		return connect.NewError(connect.CodeUnavailable, errors.New("down"))
	}}
	store := pairedStore(serve(t, w))
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store, WithPoll(time.Hour), WithBackoff(time.Hour, time.Hour))
	c.Start()
	t.Cleanup(c.Stop)
	eventually(t, "the failed pass", func() bool { p, _, _ := w.counts(); return p == 1 })
	// Waiting an hour to retry; Attempt runs a pass now.
	ch := c.Attempt(context.Background())
	select {
	case <-ch:
	case <-time.After(waitFor):
		t.Fatal("Attempt didn't run a pass during the backoff wait")
	}
	if p, _, _ := w.counts(); p != 2 {
		t.Errorf("%d pushes, want 2", p)
	}
}

func TestStopDoesNotReleaseAnAttempt(t *testing.T) {
	w := &fakeWorker{block: make(chan struct{})}
	store := pairedStore(serve(t, w))
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store, WithBackoff(time.Hour, time.Hour))
	c.Start()
	eventually(t, "a pass in flight", func() bool {
		c.attempts.mu.Lock()
		defer c.attempts.mu.Unlock()
		return c.attempts.started == 1
	})
	ch := c.Attempt(context.Background())
	c.Stop() // cancels the pass in flight; the attempt's pass never runs
	if isClosed(ch) {
		t.Error("stopping the client released the attempt")
	}
}
