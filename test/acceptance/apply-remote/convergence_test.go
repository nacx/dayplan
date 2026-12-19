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

package applyremote_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// The property test's size (DAYPLAN_PROP_N / DAYPLAN_PROP_SEED override it: harness.PropConfig).
const (
	propDefaultN  = 12 // ~0.6 s per history under -race on an M-series Mac: ~8 s in make test; raise with DAYPLAN_PROP_N
	propSteps     = 30 // local commands per history
	propMaxRounds = 10 // full exchange rounds before a history must be quiescent
)

// AC-27: 2–3 replicas run a random history of concurrent local commands (create, edit, move,
// nest, link and unlink, complete and reopen, delete, undo and redo, reminders, series, and the
// same occurrence completed on two replicas), exchanging outbox writes in random partitions,
// orders and duplicates, then until quiescent. Every replica ends with identical registers and an
// identical effective state (ignoring updated_at); every effective state seen is valid (depth ≤ 1,
// no parent cycle, parents live and on the same day, no Blocks cycle, a total order); after every
// local command, the parent and link writes it made are effective. Only schema-1 writes are
// generated (local commands write nothing else). A failure prints its seed.
func TestAC27_ConvergenceAndValidity(t *testing.T) {
	base, n := harness.PropConfig(t, propDefaultN)
	for i := range n {
		s := base + uint64(i)
		t.Run(fmt.Sprintf("seed=%d", s), func(t *testing.T) { runHistory(t, s) })
	}
}

func runHistory(t *testing.T, seed uint64) {
	h := &history{harness.NewHistory(t, seed, func(at time.Time) *harness.Replica { return harness.NewReplica(t, at) })}
	for range propSteps {
		h.Step()
		if h.Rng.IntN(100) < 35 {
			h.partial()
		}
	}
	h.quiesce()
	h.Converged()
}

// history is one run of the property test, exchanging outbox writes in process.
type history struct{ *harness.History }

// partial sends a random part of one replica's outbox to another, shuffled, with duplicates.
func (h *history) partial() {
	h.T.Helper()
	from, to := h.Rng.IntN(len(h.Replicas)), h.Rng.IntN(len(h.Replicas)-1)
	if to >= from {
		to++
	}
	var batch []core.GroupWrite
	for _, w := range harness.Outbox(h.T, h.Replicas[from].Store()) {
		if h.Rng.IntN(2) == 0 {
			batch = append(batch, w)
			if h.Rng.IntN(5) == 0 {
				batch = append(batch, w)
			}
		}
	}
	if len(batch) == 0 {
		return
	}
	h.Rng.Shuffle(len(batch), func(i, j int) { batch[i], batch[j] = batch[j], batch[i] })
	h.merge(from, to, batch)
}

// merge applies batch from replica from to replica to and checks the merged state is valid.
func (h *history) merge(from, to int, batch []core.GroupWrite) core.RemoteResult {
	h.T.Helper()
	res, err := h.Replicas[to].Planner().ApplyRemote(context.Background(), core.RemoteBatch{Source: h.Replicas[from].ID(), Writes: batch})
	if err != nil {
		h.Fatalf("merge %d writes from replica %d into %d: %v", len(batch), from, to, err)
	}
	h.Logf("merge %d writes from replica %d into %d: %d changed", len(batch), from, to, len(res.Changed))
	h.Check(to, fmt.Sprintf("replica %d after a merge from %d", to, from))
	return res
}

// quiesce exchanges every replica's whole outbox with every other, in random orders, until a
// round changes nothing.
func (h *history) quiesce() {
	h.T.Helper()
	for round := 0; ; round++ {
		if round == propMaxRounds {
			h.Fatalf("not quiescent after %d full exchange rounds", propMaxRounds)
		}
		changed := false
		for _, from := range h.Rng.Perm(len(h.Replicas)) {
			for _, to := range h.Rng.Perm(len(h.Replicas)) {
				if from == to {
					continue
				}
				batch := slices.Clone(harness.Outbox(h.T, h.Replicas[from].Store()))
				h.Rng.Shuffle(len(batch), func(i, j int) { batch[i], batch[j] = batch[j], batch[i] })
				if len(h.merge(from, to, batch).Changed) > 0 {
					changed = true
				}
			}
		}
		if !changed {
			return
		}
	}
}
