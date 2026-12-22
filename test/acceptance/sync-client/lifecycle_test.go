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

package syncclient_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-19: with the worker unreachable for 30 s, a client on the default backoff tries at most 8
// times, each gap at least the previous one (give or take the ±20 % jitter) starting from about
// 1 s, and records the last error once.
//
// The schedule only depends on the ratio of the window to the backoff, so the client runs the
// default backoff sped up backoffScale times over a window as much shorter: the same attempts,
// in a quarter of the time. The default floor and ceiling themselves are unit-tested
// (syncclient's TestBackoffDefaultSchedule).
func TestAC19_BackoffWhileOffline(t *testing.T) {
	t.Parallel() // a 7.5 s window
	const backoffScale = 4
	floor := syncclient.DefaultBackoffFloor / backoffScale
	window := 30 * time.Second / backoffScale
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now, syncclient.WithBackoff(floor, syncclient.DefaultBackoffCeiling/backoffScale))
	d.Pair(t, st, setupCode(t, st))
	st.Proxy().Cut()

	start := time.Now()
	d.Start()
	var (
		attempts []time.Time // the first connection of each attempt
		seen     int
		errorMs  = map[int64]bool{}
	)
	const jitter = 0.2
	// Connections this close together are one attempt: half the shortest gap between two.
	burst := time.Duration(float64(floor) * (1 - jitter) / 2)
	for time.Since(start) < window {
		d.Clock.Set(harness.Now.Add(time.Since(start))) // status times move, so a re-recorded error shows
		if n := st.Proxy().Attempts(); n > seen {
			now := time.Now()
			if len(attempts) == 0 || now.Sub(attempts[len(attempts)-1]) > burst {
				attempts = append(attempts, now)
			}
			seen = n
		}
		if s := d.Status(); s.LastError != "" {
			errorMs[s.LastErrorMs] = true
		}
		time.Sleep(10 * time.Millisecond)
	}
	d.Stop()

	t.Logf("attempts at %v after the start", offsets(start, attempts))
	if len(attempts) > 8 {
		t.Errorf("%d attempts in %s, want at most 8", len(attempts), window)
	}
	if len(attempts) < 3 {
		t.Fatalf("%d attempts in %s, want retries (%s, %s, %s … apart)", len(attempts), window, floor, 2*floor, 4*floor)
	}
	for i := 1; i < len(attempts); i++ {
		gap := attempts[i].Sub(attempts[i-1])
		if i == 1 {
			if least := time.Duration(float64(floor) * (1 - jitter) * 0.9); gap < least {
				t.Errorf("the first retry came %s after the first attempt, want about %s (at least %s)", gap, floor, least)
			}
			continue
		}
		prev := attempts[i-1].Sub(attempts[i-2])
		if least := time.Duration(float64(prev) * (1 - jitter) / (1 + jitter)); gap < least {
			t.Errorf("gap %d is %s after a gap of %s: want it at least as long, give or take the jitter (≥ %s)", i, gap, prev, least)
		}
	}
	if len(errorMs) != 1 {
		t.Errorf("the last error was recorded at %d different times, want once for the failure streak", len(errorMs))
	}
}

// offsets renders times as durations since start.
func offsets(start time.Time, ts []time.Time) []time.Duration {
	out := make([]time.Duration, len(ts))
	for i, ts := range ts {
		out[i] = ts.Sub(start).Round(time.Millisecond)
	}
	return out
}

// AC-20: when a running desktop's device is revoked, within 35 s status reports not authorized,
// the client sends no further requests over the next 30 s, local edits still succeed and stay
// pending, and the pairing stays; after `dayplan sync pair` with a new code the pending edits
// reach the other desktop. The test client retries and polls far faster than the default one, so
// it watches for requests over the quiet window instead of 30 s (see quiet).
func TestAC20_RevokedDeviceStops(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t, syncworker.WithHeartbeat(50*time.Millisecond))
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	before := harness.Add(t, a.Stack.Client(), me, "before the revocation", nil).GetId()
	pairAll(t, st, a, b)
	a.Start() // B stays stopped, so every request the worker counts is A's
	eventually(t, 10*time.Second, "A synced and opened Watch", func() bool {
		return workerHas(t, st, a, before) && st.Calls("Watch") >= 1
	})

	device := syncState(t, a).Pairing.DeviceID
	if err := st.Worker().Revoke(context.Background(), device); err != nil {
		t.Fatalf("Revoke(%s): %v", device, err)
	}
	eventually(t, 35*time.Second, "A's status says not authorized", func() bool {
		return a.Status().State == syncclient.StateUnauthorized
	})
	requests := calls(st)
	pending := harness.Add(t, a.Stack.Client(), me, "while revoked", nil).GetId()

	time.Sleep(quiet)
	if n := calls(st); n != requests {
		t.Errorf("A sent %d requests in the %s after it was not authorized, want none", n-requests, quiet)
	}
	if s := a.Status(); s.State != syncclient.StateUnauthorized || s.Pending == 0 {
		t.Errorf("A's status: state %v with %d pending, want not authorized with the edit pending", s.State, s.Pending)
	}
	if !pendingFor(t, a, pending) {
		t.Error("the edit made while not authorized is not pending")
	}
	stored := syncState(t, a)
	if !stored.Paired || stored.Pairing.DeviceID != device || !stored.Progress.Unauthorized {
		t.Errorf("stored state %+v, want the pairing kept and marked unauthorized", stored)
	}

	a.Pair(t, st, pairingCode(t, st))
	eventually(t, 15*time.Second, "the pending edit reaches B", func() bool {
		if err := b.SyncOnce(); err != nil {
			t.Fatalf("B: SyncOnce: %v", err)
		}
		return find(t, b, pending) != nil
	})
}

// pendingFor reports whether d's outbox holds a write of entity id.
func pendingFor(t testing.TB, d *harness.Desktop, id string) bool {
	t.Helper()
	for _, w := range harness.Outbox(t, d.Store()) {
		if w.ID == id {
			return true
		}
	}
	return false
}

// AC-21: with the app running unpaired (making no requests), `dayplan sync pair` in another
// process makes it sync within 5 s (the worker has its tasks); `dayplan sync unpair` then makes it
// stop sending requests within 5 s, even when it has local edits and the worker new records.
func TestAC21_LivePairingPickup(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	ids := []string{
		harness.Add(t, d.Stack.Client(), me, "one", nil).GetId(),
		harness.Add(t, d.Stack.Client(), me, "two", nil).GetId(),
	}
	d.Start()
	time.Sleep(500 * time.Millisecond)
	if n := calls(st); n != 0 {
		t.Fatalf("the unpaired app sent %d requests, want none", n)
	}

	d.Pair(t, st, setupCode(t, st))
	eventually(t, 5*time.Second, "the worker has the app's tasks", func() bool {
		return workerHas(t, st, d, ids[0]) && workerHas(t, st, d, ids[1])
	})

	if r := harness.RunSync(t, d.Path(), "", "unpair"); r.Code != 0 {
		t.Fatalf("dayplan sync unpair: exit %d\nstderr: %s", r.Code, r.Stderr)
	}
	eventually(t, 5*time.Second, "the app stops syncing", func() bool {
		return strings.Contains(d.Logs(), "sync stopped: unpaired")
	})
	harness.SyncPush(t, rawClient(t, st), taskRecord(newReplicaID(), domain.GroupTitle, newReplicaID(), 0, titleValue(t, "from elsewhere")))
	requests := calls(st)
	harness.Add(t, d.Stack.Client(), me, "after unpairing", nil)
	time.Sleep(quiet)
	if n := calls(st); n != requests {
		t.Errorf("the app sent %d requests in the %s after it was unpaired, want none", n-requests, quiet)
	}
	if s := d.Status(); s.State != syncclient.StateUnpaired {
		t.Errorf("status state %v after unpairing, want unpaired", s.State)
	}
}

// AC-22: Stop on a client with a push in flight returns within 1 s; after Start again, and with a
// new client on the same database, the desktops still converge with nothing lost or duplicated.
func TestAC22_StopIsPromptAndSafe(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	backlog(t, a, 200, 200, 60_000)
	pairAll(t, st, a, b)

	a.Start()
	eventually(t, 30*time.Second, "a Push reaches the worker", func() bool { return st.Calls("Push") >= 1 })
	start := time.Now()
	a.Stop()
	if took := time.Since(start); took > time.Second {
		t.Errorf("Stop returned after %s, want within 1 s", took)
	}
	if n, _ := outboxSize(t, a); n == 0 {
		t.Fatal("fixture: the whole backlog was pushed before Stop, so no push was in flight")
	}

	pushes := st.Calls("Push")
	a.Start()
	eventually(t, 30*time.Second, "the restarted client pushes again", func() bool { return st.Calls("Push") > pushes })
	a.Restart(t) // a new client on the same database, started again
	b.Start()
	waitConverged(t, 60*time.Second, a, b)
	eventually(t, 30*time.Second, "A's outbox drains", func() bool { return allSent(t, a) })
	wantWorkerHoldsAll(t, st, a)
	if na, nb := len(harness.All(t, a.Stack.Client()).Tasks), len(harness.All(t, b.Stack.Client()).Tasks); na != 200 || nb != 200 {
		t.Errorf("A has %d tasks and B %d, want the 200 of the backlog on each", na, nb)
	}
}

// AC-23: SyncOnce on a paired desktop with pending writes and records waiting on the worker
// returns nil with the outbox empty and every waiting record applied; with the worker unreachable
// it returns an error that status records. Unpaired it returns ErrNotPaired, and while continuous
// syncing runs, ErrRunning.
func TestAC23_SyncOnce(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	if err := a.SyncOnce(); !errors.Is(err, syncclient.ErrNotPaired) {
		t.Errorf("SyncOnce unpaired = %v, want ErrNotPaired", err)
	}
	pairAll(t, st, a, b)
	waiting := harness.Add(t, b.Stack.Client(), me, "waiting on the worker", nil).GetId()
	if err := b.SyncOnce(); err != nil {
		t.Fatalf("B: SyncOnce: %v", err)
	}
	harness.Add(t, a.Stack.Client(), me, "pending on A", nil)
	if n, _ := outboxSize(t, a); n == 0 {
		t.Fatal("fixture: A has no pending writes")
	}

	if err := a.SyncOnce(); err != nil {
		t.Fatalf("A: SyncOnce: %v", err)
	}
	if n, _ := outboxSize(t, a); n != 0 || a.Status().Pending != 0 {
		t.Errorf("after SyncOnce A has %d pending writes (status %d), want none", n, a.Status().Pending)
	}
	if find(t, a, waiting) == nil {
		t.Error("after SyncOnce A lacks the record that was waiting on the worker")
	}
	if s := a.Status(); s.LastSuccessMs == 0 || s.LastError != "" {
		t.Errorf("status after a successful SyncOnce: last success %d, last error %q", s.LastSuccessMs, s.LastError)
	}

	a.Start()
	if err := a.SyncOnce(); !errors.Is(err, syncclient.ErrRunning) {
		t.Errorf("SyncOnce while running = %v, want ErrRunning", err)
	}
	a.Stop()

	st.Proxy().Cut()
	a.Clock.Set(harness.Now.Add(time.Minute))
	harness.Add(t, a.Stack.Client(), me, "offline", nil)
	err := a.SyncOnce()
	if err == nil {
		t.Fatal("SyncOnce with the worker unreachable returned nil")
	}
	if s := a.Status(); s.LastError == "" || s.LastErrorMs == 0 || s.State != syncclient.StateOffline {
		t.Errorf("status after a failed SyncOnce: state %v, last error %q at %d, want offline with the error", s.State, s.LastError, s.LastErrorMs)
	}
	if stored := syncState(t, a).Progress; stored.LastError == "" {
		t.Errorf("the failure (%v) isn't stored: %+v", err, stored)
	}
}
