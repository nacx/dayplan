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
	"slices"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// AC-12: a phone paired with a Mac hub whose address changed (its link address and last working
// address no longer answer) finds it through NSD by the hub's fingerprint at the new address,
// syncs, and the next attempt uses that address first, without browsing.
func TestAC12_DiscoveryFindsAMovedHub(t *testing.T) {
	t.Parallel()
	if bridge.NsdServiceType != synchub.ServiceType || bridge.NsdTXTFingerprint != synchub.TXTFingerprint {
		t.Errorf("the bridge browses %q for TXT %q, the hub advertises %q with %q",
			bridge.NsdServiceType, bridge.NsdTXTFingerprint, synchub.ServiceType, synchub.TXTFingerprint)
	}
	bus := syncfake.NewBus()
	m := harness.NewMac(t, bus, harness.Now)
	becomeHub(t, m)
	fp := macStatus(t, m).GetHub().GetFingerprint()
	nsd := &fakeNSD{bus: bus}
	c := openWith(t, dbPath(t), nsd)
	join(t, c, macLink(t, m))
	if err := c.SyncOnce(); err != nil {
		t.Fatalf("the first pass, at the link's address: %v", err)
	}
	if n := nsd.started(); n != 0 {
		t.Errorf("the phone browsed %d times while the hub's address answered", n)
	}

	moveHub(t, m)
	macDay := day(harness.Now, 0)
	harness.Add(t, m.Stack.Client(), me, "After the move", macDay)
	eventually(t, soon, "the phone syncs the moved hub's task", func() bool {
		return c.SyncOnce() == nil && hasTitle(on(t, c, macDay), "After the move")
	})
	calls := nsd.recorded()
	if len(calls) == 0 || slices.ContainsFunc(calls, func(c nsdCall) bool { return c.fingerprint != fp }) {
		t.Errorf("the phone browsed for %v, want only the hub's fingerprint %s", calls, fp)
	}

	n := nsd.started()
	harness.Add(t, m.Stack.Client(), me, "Next attempt", macDay)
	eventually(t, soon, "the next attempt syncs", func() bool {
		return c.SyncOnce() == nil && hasTitle(on(t, c, macDay), "Next attempt")
	})
	if got := nsd.started(); got != n {
		t.Errorf("the next attempts browsed %d times: the advertised address isn't used first", got-n)
	}
}

// AC-13: a phone paired with worker A, whose addresses don't answer, while only worker B (another
// fingerprint, the same service type and instance name) is advertised, sends B no request, even
// when the browser hands it B's address, and goes offline.
func TestAC13_DiscoveryIgnoresOtherWorkers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		lie  bool // the browser answers B's address whatever the fingerprint
	}{
		{"matching browser", false},
		{"lying browser", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := harness.NewSyncStack(t), harness.NewSyncStack(t)
			bus := syncfake.NewBus()
			stop, err := bus.Advertise(t.Context(), synchub.Service{
				Instance: "Studio Mac", Port: port(t, b.URL()),
				TXT: map[string]string{synchub.TXTVersion: synchub.AdvertVersion, synchub.TXTWorkerID: b.Worker().ID(), synchub.TXTFingerprint: b.Worker().Fingerprint()},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(stop)
			nsd := &fakeNSD{bus: bus}
			if tc.lie {
				nsd.answer(hostPort(t, b.URL()))
			}
			c := openWith(t, dbPath(t), nsd)
			join(t, c, setupLink(t, a))
			if err := c.SyncOnce(); err != nil {
				t.Fatalf("the first pass with A: %v", err)
			}

			a.Proxy().Cut()
			if err := c.SyncOnce(); err == nil {
				t.Error("a pass with A unreachable succeeded")
			}
			calls := nsd.recorded()
			if len(calls) == 0 {
				t.Error("the phone never browsed for A")
			}
			for _, call := range calls {
				if call.fingerprint != a.Worker().Fingerprint() {
					t.Errorf("the phone browsed for fingerprint %s, want A's %s", call.fingerprint, a.Worker().Fingerprint())
				}
			}
			if n := workerCalls(b); n != 0 {
				t.Errorf("worker B received %d requests from the phone paired with A", n)
			}
			if s := syncStatus(t, c); s.GetState() != dayplanv1.SyncState_SYNC_STATE_OFFLINE {
				t.Errorf("sync state %v, want offline", s.GetState())
			}
		})
	}
}

// AC-14: NSD browses only during an attempt that reaches it, for at most the 3 s window (each
// call is given at most that and an overrunning browser doesn't hold the attempt), stopping at
// the first match; never while unpaired, while the worker answers, or after the loop stopped.
func TestAC14_DiscoveryIsBoundedAndOnDemand(t *testing.T) {
	t.Parallel()
	t.Run("unpaired", func(t *testing.T) {
		t.Parallel()
		nsd := &fakeNSD{}
		c := openWith(t, dbPath(t), nsd)
		c.StartSync()
		time.Sleep(quiet) // no sync point: an unpaired loop has nothing to report
		c.StopSync()
		_ = c.SyncOnce()
		_ = c.SyncNow(1000)
		if n := nsd.started(); n != 0 {
			t.Errorf("an unpaired phone browsed %d times", n)
		}
	})

	t.Run("idle while the worker answers", func(t *testing.T) {
		t.Parallel()
		st := harness.NewSyncStack(t)
		nsd := &fakeNSD{}
		c := openWith(t, dbPath(t), nsd)
		join(t, c, setupLink(t, st))
		c.StartSync()
		t.Cleanup(c.StopSync)
		eventually(t, soon, "the loop syncs", func() bool { return synced(syncStatus(t, c)) })
		time.Sleep(quiet) // the live loop between attempts
		if n := nsd.started(); n != 0 {
			t.Errorf("the phone browsed %d times while its worker answered", n)
		}
	})

	t.Run("bounded by the window", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name    string
			overrun bool
		}{
			{"browser honours the timeout", false},
			{"browser overruns the timeout", true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				st := harness.NewSyncStack(t)
				nsd := &fakeNSD{hang: 4 * window, overrun: tc.overrun}
				c := openWith(t, dbPath(t), nsd)
				join(t, c, setupLink(t, st))
				st.Proxy().Cut()
				var err error
				took := timed(func() { err = c.SyncOnce() })
				if err == nil {
					t.Error("a pass with the worker unreachable succeeded")
				}
				if took > window+slack {
					t.Errorf("the failing attempt took %s, want at most the %s discovery window", took, window)
				}
				if nsd.started() == 0 {
					t.Fatal("the failing attempt never browsed")
				}
				if !tc.overrun {
					if n := nsd.inFlight(); n != 0 {
						t.Errorf("%d browses still run after the attempt ended", n)
					}
				}
				for _, call := range nsd.recorded() {
					if call.timeoutMs <= 0 || time.Duration(call.timeoutMs)*time.Millisecond > window {
						t.Errorf("a browse was given %d ms, want (0, %d]", call.timeoutMs, window.Milliseconds())
					}
				}
			})
		}
	})

	t.Run("stops at the first match", func(t *testing.T) {
		t.Parallel()
		st := harness.NewSyncStack(t)
		nsd := &fakeNSD{}
		c := openWith(t, dbPath(t), nsd)
		join(t, c, setupLink(t, st))
		st.Proxy().Cut()
		nsd.answer(hostPort(t, st.DirectURL()))
		if err := c.SyncOnce(); err != nil {
			t.Fatalf("a pass through the advertised address: %v", err)
		}
		if n := nsd.started(); n != 1 {
			t.Errorf("the attempt browsed %d times, want once: the first match ends browsing", n)
		}
	})

	t.Run("none after the loop stopped", func(t *testing.T) {
		t.Parallel()
		st := harness.NewSyncStack(t)
		nsd := &fakeNSD{}
		c := openWith(t, dbPath(t), nsd)
		join(t, c, setupLink(t, st))
		st.Proxy().Cut()
		c.StartSync()
		eventually(t, soon, "the failing loop browses", func() bool { return nsd.count() > 0 })
		c.StopSync()
		eventually(t, window+slack, "the browse in flight ends", func() bool { return nsd.inFlight() == 0 })
		n := nsd.started()
		time.Sleep(quiet) // the backoff a running loop would retry within
		if got := nsd.started(); got != n {
			t.Errorf("the phone browsed %d times after the loop stopped", got-n)
		}
	})
}

// AC-15: with every address answering, an attempt is served by the last working address; when
// that stops answering, by the NSD address; when NSD finds nothing, by the link's addresses in
// their order.
func TestAC15_AddressOrder(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	worker := hostPort(t, st.DirectURL())
	tr := &trace{}
	last, nsdAddr := newRelay(t, tr, "last", worker), newRelay(t, tr, "nsd", worker)
	first, second := newRelay(t, tr, "link 1", worker), newRelay(t, tr, "link 2", worker)
	nsd := &fakeNSD{}
	c := openWith(t, dbPath(t), nsd)
	join(t, c, setupLink(t, st, first.addr(), second.addr()))

	// The fixture: "last" becomes the last working address, found by NSD while the link's
	// addresses were down.
	first.set(refuse)
	second.set(refuse)
	nsd.answer(last.addr())
	if err := c.SyncOnce(); err != nil {
		t.Fatalf("fixture: a pass through the advertised address: %v", err)
	}
	nsd.answer(nsdAddr.addr())
	first.set(forward)
	second.set(forward)

	pass := func(what string) []string {
		t.Helper()
		mark := tr.mark()
		if err := c.SyncOnce(); err != nil {
			t.Fatalf("%s: the pass failed: %v", what, err)
		}
		return tr.servedSince(mark)
	}

	browsed := nsd.started()
	if got := pass("every address answers"); !slices.Equal(got, []string{"last"}) {
		t.Errorf("with every address answering the pass was served by %v, want the last working address", got)
	}
	if n := nsd.started() - browsed; n != 0 {
		t.Errorf("the phone browsed %d times while its last working address answered", n)
	}

	last.set(refuse)
	if got := pass("the last address is down"); !slices.Equal(got, []string{"nsd"}) {
		t.Errorf("with the last address down the pass was served by %v, want the NSD address", got)
	}

	nsdAddr.set(refuse)
	nsd.answer()
	if got := pass("NSD finds nothing"); !slices.Equal(got, []string{"link 1"}) {
		t.Errorf("with NSD finding nothing the pass was served by %v, want the link's first address", got)
	}

	first.set(refuse)
	if got := pass("the link's first address is down"); !slices.Equal(got, []string{"link 2"}) {
		t.Errorf("with the link's first address down the pass was served by %v, want its second", got)
	}
}
