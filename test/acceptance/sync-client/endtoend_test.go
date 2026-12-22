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
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-25: with the built dayplan-sync binary on a temporary data dir, desktop A pairs with the
// printed setup code, a pairing code is created for B with A's token, B pairs with it, both edit,
// and they converge.
func TestAC25_StandaloneBinary(t *testing.T) {
	s := startCLI(t)
	code := s.setupCode(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	shared := harness.Add(t, a.Stack.Client(), me, "on A before pairing", nil).GetId()
	harness.Add(t, b.Stack.Client(), me, "on B before pairing", nil)

	wantPairedLine(t, pair(t, a, "", []string{s.URL}, s.Fingerprint, "--code", code))
	token := syncState(t, a).Pairing.Token
	forB := harness.SyncCreatePairingCode(t, harness.SyncClient(s.URL, s.Fingerprint, token)).GetCode()
	wantPairedLine(t, pair(t, b, "", []string{s.URL}, s.Fingerprint, "--code", forB))
	syncUntilQuiet(t, a, b)

	harness.SetTitle(t, a.Stack.Client(), me, shared, "edited on A")
	harness.Add(t, b.Stack.Client(), me, "added on B", nil)
	syncUntilQuiet(t, a, b)
	wantConverged(t, a, b)
	if got, want := titles(t, a), []string{"added on B", "edited on A", "on B before pairing"}; !slices.Equal(got, want) {
		t.Errorf("titles %v, want %v", got, want)
	}
}

// The property test's size (DAYPLAN_PROP_N / DAYPLAN_PROP_SEED override it: harness.PropConfig).
const (
	propDefaultN = 12 // ~0.9 s per history under -race on an M-series Mac (~11 s); the spec asks at least 6 in about 30 s
	propSteps    = 40 // local commands per history
)

// AC-26: 2–3 desktops with skewed clocks run apply-remote's random edit histories, syncing through
// the real worker over pinned HTTPS at random points, with random offline periods (the proxy cut)
// and client restarts; once all are back online and have synced until quiet, they have converged
// (identical registers and effective state), and every state seen was valid. Writes move only
// between Steps (SyncOnce), so the history's checks never race a running client. A failure
// prints its seed.
func TestAC26_RandomHistoriesConvergeOverTheNetwork(t *testing.T) {
	t.Parallel() // CPU-heavy, no timing bounds
	base, n := harness.PropConfig(t, propDefaultN)
	for i := range n {
		seed := base + uint64(i) //nolint:gosec // i < n, a small positive count
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) { runNetworkHistory(t, seed) })
	}
}

func runNetworkHistory(t *testing.T, seed uint64) {
	st := harness.NewSyncStack(t)
	var ds []*harness.Desktop
	h := harness.NewHistory(t, seed, func(at time.Time) *harness.Replica {
		d := harness.NewDesktop(t, at)
		ds = append(ds, d)
		return d.Replica
	})
	pairAll(t, st, ds...)

	offline := false
	for range propSteps {
		h.Step()
		switch roll := h.Rng.IntN(100); {
		case roll < 35:
			i := h.Rng.IntN(len(ds))
			err := ds[i].SyncOnce()
			switch {
			case offline && err == nil:
				h.Fatalf("desktop %d: SyncOnce succeeded with the worker unreachable", i)
			case !offline && err != nil:
				h.Fatalf("desktop %d: SyncOnce: %v", i, err)
			}
			h.Logf("desktop %d: sync (offline %v)", i, offline)
			h.Check(i, fmt.Sprintf("desktop %d after a sync", i))
		case roll < 45:
			offline = !offline
			if offline {
				st.Proxy().Cut()
			} else {
				st.Proxy().Restore()
			}
			h.Logf("worker reachable: %v", !offline)
		case roll < 52:
			i := h.Rng.IntN(len(ds))
			ds[i].Restart(t)
			h.Logf("desktop %d: restart", i)
		}
	}
	if offline {
		st.Proxy().Restore()
	}
	for round := 0; ; round++ {
		if round == maxRounds {
			h.Fatalf("an outbox is not empty after %d sync rounds", maxRounds)
		}
		for _, i := range h.Rng.Perm(len(ds)) {
			if err := ds[i].SyncOnce(); err != nil {
				h.Fatalf("round %d: desktop %d: SyncOnce: %v", round, i, err)
			}
			h.Check(i, fmt.Sprintf("desktop %d after sync round %d", i, round))
		}
		if round > 0 && allSent(t, ds...) {
			break
		}
	}
	h.Converged()
}
