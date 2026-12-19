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
	"fmt"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-12: after R1 applied a remote write stamped S (2 h ahead of R1's clock), R1's next edit of
// another task is stamped above S, and so is the next one after a restart.
func TestAC12_LocalWritesAfterAMergeStayCausal(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "Merged", nil)
	u := harness.Add(t, c, seed, "Edited", nil)
	harness.AckAll(t, r.Store())
	s := stampAt(2 * time.Hour)

	apply(t, r, titleWrite(tk.GetId(), "Merged remotely", s))
	if got := mustFind(t, "fixture", view(t, c), tk.GetId()).GetTitle(); got != "Merged remotely" {
		t.Fatalf("fixture: the remote write wasn't merged (title %q)", got)
	}

	for i, restart := range []bool{false, true} {
		what := "edit"
		if restart {
			what = "edit after a restart"
			c = r.Restart(t)
		}
		harness.AckAll(t, r.Store())
		harness.SetTitle(t, c, client, u.GetId(), fmt.Sprintf("Edited %d", i))
		w := writeOf(t, what, harness.Outbox(t, r.Store()), domain.EntityTask, u.GetId(), domain.GroupTitle)
		if w.Stamp.Compare(s) <= 0 {
			t.Errorf("%s: stamp %+v is not above the merged stamp %+v", what, w.Stamp, s)
		}
	}
}

// AC-13: a title write for T stamped 2 years ahead is stored with that exact stamp and shown by
// two replicas with different wall clocks. R1's next write to another task is stamped no later
// than its wall clock + 24 h; its next rename of T is stamped above the far-future stamp, and
// once exchanged both replicas show it.
func TestAC13_AFarFutureStampIsKeptAndTheClockIsCapped(t *testing.T) {
	r1 := newReplica(t)
	r3 := harness.NewReplica(t, harness.Now.Add(5*time.Hour))
	tk := harness.Add(t, r1.Client(), seed, "Now", nil)
	u := harness.Add(t, r1.Client(), seed, "Other", nil)
	share(t, r1, r3)
	far := titleWrite(tk.GetId(), "Future", domain.Stamp{Wall: harness.Now.AddDate(2, 0, 0).UnixMilli(), Replica: remote})

	for i, r := range []*harness.Replica{r1, r3} {
		what := fmt.Sprintf("R%d", 2*i+1)
		apply(t, r, far)
		wantRegister(t, what, r, far)
		if got := mustFind(t, what, view(t, r.Client()), tk.GetId()).GetTitle(); got != "Future" {
			t.Errorf("%s: title %q, want %q", what, got, "Future")
		}
	}

	harness.SetTitle(t, r1.Client(), client, u.GetId(), "Other edited")
	w := writeOf(t, "R1's write to another task", harness.Outbox(t, r1.Store()), domain.EntityTask, u.GetId(), domain.GroupTitle)
	if limit := r1.Clock.Now().Add(domain.MaxSkew).UnixMilli(); w.Stamp.Wall > limit {
		t.Errorf("R1's write to another task: stamp wall %d is past R1's wall clock + 24 h (%d)", w.Stamp.Wall, limit)
	}

	harness.SetTitle(t, r1.Client(), client, tk.GetId(), "Mine")
	w = writeOf(t, "R1's rename of T", harness.Outbox(t, r1.Store()), domain.EntityTask, tk.GetId(), domain.GroupTitle)
	if w.Stamp.Compare(far.Stamp) <= 0 {
		t.Errorf("R1's rename of T: stamp %+v is not above the far-future stamp %+v", w.Stamp, far.Stamp)
	}

	harness.Exchange(t, r1, r3)
	for i, r := range []*harness.Replica{r1, r3} {
		what := fmt.Sprintf("R%d after the exchange", 2*i+1)
		if got := mustFind(t, what, view(t, r.Client()), tk.GetId()).GetTitle(); got != "Mine" {
			t.Errorf("%s: title %q, want R1's rename %q", what, got, "Mine")
		}
	}
}
