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

package syncstore_test

import (
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: every outbox entry written before and after a restart carries the same replica ID, and two
// separately created databases have different replica IDs.
func TestAC1_ReplicaIDIsStableAndUnique(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	first := harness.Add(t, c, seed, "Before the restart", nil)
	before := pending(t, st)
	if len(matching(before, domain.EntityTask, first.GetId(), "")) == 0 {
		t.Fatalf("first session: no pending writes of the new task (outbox %s)", describe(before))
	}
	replica := wantReplica(t, "first session", before, "")

	c = st.Restart(t)
	second := harness.Add(t, c, seed, "After the restart", nil)
	both := pending(t, st)
	if len(matching(both, domain.EntityTask, first.GetId(), "")) == 0 || len(matching(both, domain.EntityTask, second.GetId(), "")) == 0 {
		t.Fatalf("after the restart: want pending writes of both sessions' tasks (outbox %s)", describe(both))
	}
	wantReplica(t, "both sessions", both, replica)

	other, _ := newStack(t)
	harness.Add(t, other.Client(), seed, "Another database", nil)
	otherReplica := wantReplica(t, "another database", pending(t, other), "")
	if otherReplica == replica {
		t.Errorf("two separately created databases share the replica ID %q", replica)
	}
}

// AC-19: a stamp taken after the database is reopened with the wall clock set before the last
// stamp's wall time, and after the clock steps back again while running, is greater than every
// earlier stamp.
func TestAC19_StampsIncreaseAcrossRestartsAndClockStepsBack(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	st := harness.NewStack(t, clock)
	c := st.Client()
	task := harness.Add(t, c, seed, "Draft", nil)
	harness.SetTitle(t, c, seed, task.GetId(), "Draft v2")
	earlier := drain(t, st)
	if len(earlier) == 0 {
		t.Fatal("fixture: no writes recorded before the restart")
	}
	last := earlier[0].Stamp
	for _, w := range earlier {
		if w.Stamp.Compare(last) > 0 {
			last = w.Stamp
		}
	}
	if last.Wall < harness.Now.UnixMilli() {
		t.Fatalf("fixture: last stamp wall %d is before the clock (%d)", last.Wall, harness.Now.UnixMilli())
	}

	// Reopened with the wall clock two hours before the last stamp.
	clock.Set(time.UnixMilli(last.Wall).Add(-2 * time.Hour))
	c = st.Restart(t)
	harness.SetTitle(t, c, client, task.GetId(), "Draft v3")
	ws := pending(t, st)
	wantKeys(t, "edit after the restart", ws, taskKeys(task.GetId(), domain.GroupTitle)...)
	w := mustWrite(t, "edit after the restart", ws, domain.EntityTask, task.GetId(), domain.GroupTitle)
	wantNewer(t, "edit after the restart", w, earlier)
	earlier = append(earlier, w)
	harness.AckAll(t, st.Store())

	// The clock steps back again while running.
	clock.Set(time.UnixMilli(last.Wall).Add(-3 * time.Hour))
	harness.SetTitle(t, c, client, task.GetId(), "Draft v4")
	ws = pending(t, st)
	w = mustWrite(t, "edit after the clock stepped back", ws, domain.EntityTask, task.GetId(), domain.GroupTitle)
	wantNewer(t, "edit after the clock stepped back", w, earlier)
}
