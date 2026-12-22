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

package androidsync_test

import (
	"context"
	"sync"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// phone is a bridge replica paired with a worker that a desktop replica already syncs with (the
// desktop pushes tasks with SyncOnce). The phone reaches the worker through its own relay, whose
// trace shows the phone's traffic alone.
type phone struct {
	*bridge.Core
	st      *harness.SyncStack
	desktop *harness.Desktop
	path    string
	tr      *trace
}

// pairedPhone returns a phone paired with a new worker by a pairing link.
func pairedPhone(t *testing.T) phone {
	t.Helper()
	st := harness.NewSyncStack(t)
	desktop := harness.NewDesktop(t, harness.Now)
	desktop.Pair(t, st, setupCode(t, st))
	tr := &trace{}
	r := newRelay(t, tr, "phone", hostPort(t, st.DirectURL()))
	path := dbPath(t)
	c := openWith(t, path, nil)
	join(t, c, linkTo(t, synclink.KindPair, st.Worker().Fingerprint(), pairingCode(t, st), r.addr()))
	return phone{Core: c, st: st, desktop: desktop, path: path, tr: tr}
}

// push adds a task titled title for today on the desktop and pushes it to the worker.
func push(t *testing.T, desktop *harness.Desktop, title string) *dayplanv1.Task {
	t.Helper()
	task := harness.Add(t, desktop.Stack.Client(), me, title, today())
	if err := desktop.SyncOnce(); err != nil {
		t.Fatalf("the desktop's sync pass: %v", err)
	}
	return task
}

// AC-18 (Go part): StopSync (the app leaving the foreground) returns within 5 s, after which no
// Watch stream stays open and no sync request is made: a change pushed by another replica isn't
// pulled until the next trigger.
func TestAC18_StopSyncEndsTheLiveConnection(t *testing.T) {
	t.Parallel()
	p := pairedPhone(t)
	p.StartSync()
	eventually(t, soon, "the loop syncs", func() bool { return synced(syncStatus(t, p.Core)) })
	eventually(t, soon, "the loop opens its Watch stream", func() bool { return p.st.Calls("Watch") > 0 })
	live := push(t, p.desktop, "While in the foreground")
	eventually(t, 5*time.Second, "the live loop pulls the desktop's task", func() bool {
		return find(on(t, p.Core, today()), live.GetId()) != nil
	})

	if took := timed(p.StopSync); took > 5*time.Second {
		t.Errorf("StopSync took %s, want at most 5 s", took)
	}
	time.Sleep(200 * time.Millisecond) // the stopped streams' last frames
	mark := p.tr.mark()
	later := push(t, p.desktop, "While in the background")
	time.Sleep(quiet) // a Watch stream still open would deliver the change and the phone would pull
	if sent := p.tr.servedSince(mark); len(sent) != 0 {
		t.Error("the phone sent the worker data after StopSync")
	}
	if find(on(t, p.Core, today()), later.GetId()) != nil {
		t.Error("the phone pulled a change after StopSync: a Watch stream stayed open")
	}

	if err := p.SyncNow(5000); err != nil {
		t.Fatalf("the next trigger's SyncNow: %v", err)
	}
	if find(on(t, p.Core, today()), later.GetId()) == nil {
		t.Error("the next trigger didn't pull the change")
	}
}

// AC-21 (Go part): SyncNow against a worker that hangs ends by its deadline (clamped to at least
// 1 s) with ErrSyncTimeoutMessage, and against one that doesn't answer ends early with an
// error; the sync status records the failure either way.
func TestAC21_SyncNowIsBoundedWhenOffline(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) (*bridge.Core, *relay) {
		t.Helper()
		st := harness.NewSyncStack(t)
		r := newRelay(t, &trace{}, "worker", hostPort(t, st.DirectURL()))
		c := open(t)
		join(t, c, setupLink(t, st, r.addr()))
		if err := c.SyncNow(5000); err != nil {
			t.Fatalf("fixture: SyncNow with the worker answering: %v", err)
		}
		return c, r
	}
	wantFailed := func(t *testing.T, c *bridge.Core) {
		t.Helper()
		eventually(t, 2*time.Second, "the status records the failure", func() bool {
			s := syncStatus(t, c)
			return s.GetState() == dayplanv1.SyncState_SYNC_STATE_OFFLINE && s.GetFailingSince() != nil
		})
	}

	t.Run("hanging worker", func(t *testing.T) {
		c, r := setup(t)
		r.set(hang)
		var err error
		took := timed(func() { err = c.SyncNow(2000) })
		wantErr(t, "SyncNow(2000) with the worker hanging", err, bridge.ErrSyncTimeoutMessage)
		if took < 1900*time.Millisecond || took > 2*time.Second+slack {
			t.Errorf("SyncNow(2000) returned after %s, want about 2 s", took)
		}
		wantFailed(t, c)
	})

	t.Run("timeout clamped to 1 s", func(t *testing.T) {
		c, r := setup(t)
		r.set(hang)
		var err error
		took := timed(func() { err = c.SyncNow(0) })
		wantErr(t, "SyncNow(0) with the worker hanging", err, bridge.ErrSyncTimeoutMessage)
		if took < 900*time.Millisecond || took > time.Second+slack {
			t.Errorf("SyncNow(0) returned after %s, want about 1 s (clamped)", took)
		}
	})

	t.Run("unreachable worker", func(t *testing.T) {
		c, r := setup(t)
		r.set(refuse)
		var err error
		took := timed(func() { err = c.SyncNow(60000) })
		if err == nil || err.Error() == bridge.ErrSyncTimeoutMessage {
			t.Errorf("SyncNow with the worker unreachable = %v, want the pass's own error", err)
		}
		if took > 10*time.Second {
			t.Errorf("SyncNow with the worker unreachable took %s", took)
		}
		wantFailed(t, c)
	})
}

// AC-22 (Go part): an unpaired phone (fresh, or unpaired after pairing) whose loop is started,
// left running and stopped makes no sync request and no NSD browse; SyncNow says not paired.
func TestAC22_UnpairedMeansNoNetwork(t *testing.T) {
	t.Parallel()
	t.Run("fresh", func(t *testing.T) {
		nsd := &fakeNSD{}
		c := openWith(t, dbPath(t), nsd)
		c.StartSync()
		add(t, c, "Local only", nil)
		time.Sleep(quiet) // no sync point: an unpaired loop has nothing to report
		c.StopSync()
		wantErr(t, "SyncNow while unpaired", c.SyncNow(1000), bridge.ErrNotPairedMessage)
		if n := nsd.started(); n != 0 {
			t.Errorf("an unpaired phone browsed %d times", n)
		}
	})

	t.Run("unpaired after pairing", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		nsd := &fakeNSD{}
		c := openWith(t, dbPath(t), nsd)
		join(t, c, setupLink(t, st))
		resetSync(t, c)
		calls := workerCalls(st)
		c.StartSync()
		add(t, c, "Local only", nil)
		time.Sleep(quiet)
		c.StopSync()
		wantErr(t, "SyncNow after unpairing", c.SyncNow(1000), bridge.ErrNotPairedMessage)
		if n := workerCalls(st) - calls; n != 0 {
			t.Errorf("the unpaired phone sent the worker %d requests", n)
		}
		if n := nsd.started(); n != 0 {
			t.Errorf("the unpaired phone browsed %d times", n)
		}
	})
}

// AC-25 (Go part): a phone revoked on the worker gets ErrUnauthorizedMessage from its next
// SyncNow, its status says unauthorized with attention, no trigger (SyncNow, SyncOnce,
// StartSync) makes another request, its tasks remain, and Pair again (ResetSync) returns it to
// unpaired with the tasks kept.
func TestAC25_RemovedFromSync(t *testing.T) {
	t.Parallel()
	p := pairedPhone(t)
	st, c := p.st, p.Core
	task := add(t, c, "Kept after removal", nil)
	if err := c.SyncNow(5000); err != nil {
		t.Fatalf("fixture: SyncNow before the revoke: %v", err)
	}
	if err := st.Worker().Revoke(context.Background(), deviceID(t, st, deviceName)); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	wantErr(t, "SyncNow after the revoke", c.SyncNow(5000), bridge.ErrUnauthorizedMessage)
	s := syncStatus(t, c)
	if s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNAUTHORIZED || !s.GetAttention() {
		t.Errorf("status %v with attention %v, want unauthorized with attention", s.GetState(), s.GetAttention())
	}

	calls := workerCalls(st)
	wantErr(t, "SyncNow once removed", c.SyncNow(5000), bridge.ErrUnauthorizedMessage)
	_ = c.SyncOnce()
	c.StartSync()
	add(t, c, "After removal", nil)
	time.Sleep(quiet) // a parked loop has nothing to report
	c.StopSync()
	if n := workerCalls(st) - calls; n != 0 {
		t.Errorf("the removed phone made %d sync requests", n)
	}
	if find(on(t, c, today()), task.GetId()) == nil {
		t.Error("the removed phone lost its task")
	}

	if s := resetSync(t, c); s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNPAIRED {
		t.Errorf("after Pair again the state is %v, want unpaired", s.GetState())
	}
	if find(on(t, c, today()), task.GetId()) == nil {
		t.Error("Pair again lost the phone's task")
	}
}

// AC-26 (Go part): SyncNow while the live loop runs joins it and returns nil with the change the
// other replica pushed on the phone; without the loop it runs a pass that pulls the change and
// updates the last success; two presses at once both end without error.
func TestAC26_SyncNow(t *testing.T) {
	t.Parallel()
	p := pairedPhone(t)
	desktop, c := p.desktop, p.Core

	t.Run("while the loop runs", func(t *testing.T) {
		c.StartSync()
		defer c.StopSync()
		eventually(t, soon, "the loop syncs", func() bool { return synced(syncStatus(t, c)) })
		task := push(t, desktop, "Pushed before Sync now (live)")
		if err := c.SyncNow(5000); err != nil {
			t.Fatalf("SyncNow while the loop runs: %v", err)
		}
		if find(on(t, c, today()), task.GetId()) == nil {
			t.Error("after SyncNow returned the phone lacks the desktop's task")
		}
	})

	t.Run("without the loop", func(t *testing.T) {
		before := syncStatus(t, c).GetLastSuccessAt().AsTime()
		task := push(t, desktop, "Pushed before Sync now")
		if err := c.SyncNow(5000); err != nil {
			t.Fatalf("SyncNow: %v", err)
		}
		if find(on(t, c, today()), task.GetId()) == nil {
			t.Error("after SyncNow returned the phone lacks the desktop's task")
		}
		if s := syncStatus(t, c); !synced(s) || !s.GetLastSuccessAt().AsTime().After(before) {
			t.Errorf("after SyncNow the status is %v with last success %v, want syncing with a newer success than %v",
				s.GetState(), s.GetLastSuccessAt().AsTime(), before)
		}
	})

	t.Run("two presses at once", func(t *testing.T) {
		task := push(t, desktop, "Pushed before two presses")
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := range errs {
			wg.Go(func() { errs[i] = c.SyncNow(5000) })
		}
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Errorf("press %d: SyncNow = %v, want nil", i+1, err)
			}
		}
		if find(on(t, c, today()), task.GetId()) == nil {
			t.Error("after both presses the phone lacks the desktop's task")
		}
	})
}

// AC-27 (Go part): Unpair (ResetSync) on a paired phone with synced tasks returns it to unpaired
// without a key, keeps every task, makes no further request on any trigger, and forgets the
// pairing, token and key (the database holds none); syncing again needs a new link.
func TestAC27_UnpairKeepsTasks(t *testing.T) {
	t.Parallel()
	p := pairedPhone(t)
	st, desktop, c, path := p.st, p.desktop, p.Core, p.path
	remote := push(t, desktop, "Synced from the desktop")
	local := add(t, c, "Made on the phone", nil)
	if err := c.SyncNow(5000); err != nil {
		t.Fatalf("fixture: SyncNow: %v", err)
	}
	c.StartSync()
	eventually(t, soon, "the loop syncs", func() bool { return synced(syncStatus(t, c)) })
	eventually(t, soon, "the loop opens its Watch stream", func() bool { return st.Calls("Watch") > 0 })

	s := resetSync(t, c)
	if s.GetState() != dayplanv1.SyncState_SYNC_STATE_UNPAIRED || s.GetHasKey() {
		t.Errorf("after Unpair: state %v, has key %v; want unpaired without a key", s.GetState(), s.GetHasKey())
	}
	calls := workerCalls(st)
	wantErr(t, "SyncNow after Unpair", c.SyncNow(1000), bridge.ErrNotPairedMessage)
	add(t, c, "After unpairing", nil)
	time.Sleep(quiet) // the loop was running when the phone unpaired
	c.StopSync()
	if n := workerCalls(st) - calls; n != 0 {
		t.Errorf("the unpaired phone made %d sync requests", n)
	}
	tasks := on(t, c, today())
	for _, task := range []*dayplanv1.Task{remote, local} {
		if find(tasks, task.GetId()) == nil {
			t.Errorf("Unpair lost task %q", task.GetTitle())
		}
	}

	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	store, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open the phone's database: %v", err)
	}
	state, err := store.SyncState(context.Background())
	_ = store.Close()
	if err != nil {
		t.Fatalf("SyncState: %v", err)
	}
	if state.Paired || state.Pairing.Token != "" || len(state.Pairing.Key) != 0 || state.Pairing.Fingerprint != "" {
		t.Errorf("after Unpair the database keeps paired %v, a token %v, a key %v, a fingerprint %q",
			state.Paired, state.Pairing.Token != "", len(state.Pairing.Key) != 0, state.Pairing.Fingerprint)
	}

	again := openWith(t, path, nil)
	join(t, again, pairingLink(t, st))
	if err := again.SyncNow(5000); err != nil {
		t.Errorf("SyncNow after pairing again with a new link: %v", err)
	}
}
