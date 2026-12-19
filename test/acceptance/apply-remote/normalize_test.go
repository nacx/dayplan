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

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// shared returns two replicas that both hold top-level tasks with the given titles on today,
// created on the first, and the tasks' IDs.
func shared(t *testing.T, titles ...string) (r1, r2 *harness.Replica, ids []string) {
	t.Helper()
	r1, r2 = newReplica(t), newReplica(t)
	for _, title := range titles {
		ids = append(ids, harness.Add(t, r1.Client(), seed, title, nil).GetId())
	}
	share(t, r1, r2)
	return r1, r2, ids
}

// later moves r's clock a minute past harness.Now, so its next writes are newer than every write
// made at harness.Now.
func later(r *harness.Replica) { r.Clock.Set(harness.Now.Add(time.Minute)) }

// positionStamp returns the stamp of the pending position write of task id in r's outbox.
func positionStamp(t *testing.T, r *harness.Replica, id string) domain.Stamp {
	t.Helper()
	return writeOf(t, "position", harness.Outbox(t, r.Store()), domain.EntityTask, id, domain.GroupPosition).Stamp
}

// AC-18: R1 nests A under B while R2 nests B under A; once exchanged, on both replicas the task
// whose position stamp is newer shows top-level and the other nested under it. The stored
// parents are unchanged and no outbox entry is written.
func TestAC18_SubtaskCycleNormalizesTheSameEverywhere(t *testing.T) {
	for _, aNewer := range []bool{true, false} {
		t.Run(fmt.Sprintf("A's nesting newer=%v", aNewer), func(t *testing.T) {
			r1, r2, ids := shared(t, "A", "B")
			a, b := ids[0], ids[1]
			if aNewer {
				later(r1)
			} else {
				later(r2)
			}
			harness.Nest(t, r1.Client(), client, a, b)
			harness.Nest(t, r2.Client(), client, b, a)
			if got := positionStamp(t, r1, a).Compare(positionStamp(t, r2, b)) > 0; got != aNewer {
				t.Fatalf("fixture: A's position stamp newer = %v, want %v", got, aNewer)
			}
			o1, o2 := harness.Outbox(t, r1.Store()), harness.Outbox(t, r2.Store())

			exchangeAll(t, r1, r2)

			top, nested := b, a
			if aNewer {
				top, nested = a, b
			}
			for i, r := range []*harness.Replica{r1, r2} {
				what := fmt.Sprintf("R%d", i+1)
				tasks := view(t, r.Client())
				wantParent(t, what, tasks, top, "")
				wantParent(t, what, tasks, nested, top)
				regs := harness.Registers(t, r.Stack)
				for id, parent := range map[string]string{a: b, b: a} {
					w, ok := register(regs, domain.EntityTask, id, domain.GroupPosition)
					if !ok {
						t.Errorf("%s: no stored position of %s", what, id)
					} else if got := harness.GroupValue(t, w)["parent"]; got != parent {
						t.Errorf("%s: stored parent of %s is %v, want %s (unchanged)", what, id, got, parent)
					}
				}
			}
			wantSameWrites(t, "R1's outbox", harness.Outbox(t, r1.Store()), o1)
			wantSameWrites(t, "R2's outbox", harness.Outbox(t, r2.Store()), o2)
			wantSameWrites(t, "registers: R2 vs R1", harness.Registers(t, r2.Stack), harness.Registers(t, r1.Stack))
		})
	}
}

// AC-19: R1 nests A under B while R2 nests B under C; once exchanged, on both replicas the newer
// of the two nestings is ignored (that task shows top-level) and the older holds.
func TestAC19_SecondLevelNormalizes(t *testing.T) {
	for _, aNewer := range []bool{true, false} {
		t.Run(fmt.Sprintf("A's nesting newer=%v", aNewer), func(t *testing.T) {
			r1, r2, ids := shared(t, "A", "B", "C")
			a, b, c := ids[0], ids[1], ids[2]
			if aNewer {
				later(r1)
			} else {
				later(r2)
			}
			harness.Nest(t, r1.Client(), client, a, b)
			harness.Nest(t, r2.Client(), client, b, c)
			if got := positionStamp(t, r1, a).Compare(positionStamp(t, r2, b)) > 0; got != aNewer {
				t.Fatalf("fixture: A's position stamp newer = %v, want %v", got, aNewer)
			}

			exchangeAll(t, r1, r2)

			want := map[string]string{a: "", b: c, c: ""} // A's nesting ignored, B under C holds
			if !aNewer {
				want = map[string]string{a: b, b: "", c: ""} // B's nesting ignored, A under B holds
			}
			for i, r := range []*harness.Replica{r1, r2} {
				tasks := view(t, r.Client())
				for id, parent := range want {
					wantParent(t, fmt.Sprintf("R%d", i+1), tasks, id, parent)
				}
			}
		})
	}
}

// AC-20: R1 deletes P (or moves it to another day) while R2 adds subtask D under P; once
// exchanged, D shows top-level on its own day on both replicas.
func TestAC20_ParentNotLiveOrOnAnotherDayIsIgnored(t *testing.T) {
	for _, tt := range []struct {
		name string
		do   func(t *testing.T, c dayplanv1connect.PlannerServiceClient, p string)
	}{
		{"deleted", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, p string) { harness.Remove(t, c, client, p) }},
		{"moved", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, p string) {
			harness.Move(t, c, client, p, harness.DayOffset(1), "", "")
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r1, r2, ids := shared(t, "P")
			p := ids[0]
			sub := harness.AddSub(t, r1.Client(), seed, "C", p, "").GetId()
			share(t, r1, r2)

			tt.do(t, r1.Client(), p)
			d := harness.AddSub(t, r2.Client(), client, "D", p, "").GetId()
			exchangeAll(t, r1, r2)

			for i, r := range []*harness.Replica{r1, r2} {
				what := fmt.Sprintf("R%d", i+1)
				tasks := view(t, r.Client())
				wantParent(t, what, tasks, d, "")
				harness.WantDay(t, what+": D", mustFind(t, what, tasks, d), harness.Today)
				if tt.name == "moved" {
					harness.WantDay(t, what+": P", mustFind(t, what, tasks, p), harness.DayOffset(1))
					wantParent(t, what, tasks, sub, p)
				} else if find(tasks, p) != nil {
					t.Errorf("%s: the deleted parent is visible", what)
				}
			}
		})
	}
}

// link is a Blocks link as a test expects it: prereq blocks dependent.
type link struct{ prereq, dependent string }

// wantBlocksLinks fails the test unless the tasks ids show exactly the Blocks links of kept (and
// no other link among them), and each is blocked exactly when a kept link makes it a dependent
// (every task is open).
func wantBlocksLinks(t *testing.T, what string, tasks []*dayplanv1.Task, ids []string, kept []link) {
	t.Helper()
	want := map[string]map[string]dayplanv1.LinkRole{}
	blocked := map[string]bool{}
	for _, id := range ids {
		want[id] = map[string]dayplanv1.LinkRole{}
	}
	for _, l := range kept {
		want[l.prereq][l.dependent] = dayplanv1.LinkRole_LINK_ROLE_BLOCKS
		want[l.dependent][l.prereq] = dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY
		blocked[l.dependent] = true
	}
	for _, id := range ids {
		task := mustFind(t, what, tasks, id)
		harness.WantLinks(t, what, task, want[id])
		harness.WantBlocked(t, what, task, blocked[id])
	}
	if blocksCycle(tasks) {
		t.Errorf("%s: the Blocks links shown close a cycle", what)
	}
}

// linkStamp returns the stamp of the pending link write of the pair of l in r's outbox.
func linkStamp(t *testing.T, r *harness.Replica, l link) domain.Stamp {
	t.Helper()
	pair := domain.PairID(domain.PairOf(domain.ID(l.prereq), domain.ID(l.dependent)))
	return writeOf(t, "link", harness.Outbox(t, r.Store()), domain.EntityLink, pair, domain.GroupLink).Stamp
}

// AC-21: Blocks links made on different replicas that close a cycle once exchanged: on both
// replicas the newest link of the cycle is absent from every read, the rest are present, and the
// blocked states follow the remaining links.
//
// Two tasks: "A blocks B" and "B blocks A" are writes to the same register (the link of the pair),
// so they never form a cycle: the newer write wins like any group (spec, Merge per group), and
// both replicas show that link only.
func TestAC21_BlocksLinkCycleNormalizes(t *testing.T) {
	t.Run("two tasks", func(t *testing.T) {
		r1, r2, ids := shared(t, "A", "B")
		a, b := ids[0], ids[1]
		later(r2)
		harness.Link(t, r1.Client(), client, b, a, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
		harness.Link(t, r2.Client(), client, a, b, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
		ab, ba := link{a, b}, link{b, a}
		want := ab
		if linkStamp(t, r2, ba).Compare(linkStamp(t, r1, ab)) > 0 {
			want = ba
		}

		exchangeAll(t, r1, r2)

		for i, r := range []*harness.Replica{r1, r2} {
			wantBlocksLinks(t, fmt.Sprintf("R%d", i+1), view(t, r.Client()), ids, []link{want})
		}
	})

	for _, r2Newest := range []bool{true, false} {
		t.Run(fmt.Sprintf("three tasks, R2's link newest=%v", r2Newest), func(t *testing.T) {
			r1, r2, ids := shared(t, "A", "B", "C")
			a, b, c := ids[0], ids[1], ids[2]
			if r2Newest {
				later(r2)
			} else {
				later(r1)
			}
			ab, ca, bc := link{a, b}, link{c, a}, link{b, c}
			harness.Link(t, r1.Client(), client, ab.dependent, ab.prereq, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
			harness.Link(t, r1.Client(), client, ca.dependent, ca.prereq, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
			harness.Link(t, r2.Client(), client, bc.dependent, bc.prereq, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
			stamps := map[link]domain.Stamp{ab: linkStamp(t, r1, ab), ca: linkStamp(t, r1, ca), bc: linkStamp(t, r2, bc)}
			newest := ab
			for l, s := range stamps {
				if s.Compare(stamps[newest]) > 0 {
					newest = l
				}
			}
			if (newest == bc) != r2Newest {
				t.Fatalf("fixture: the newest link is %v, want R2's = %v", newest, r2Newest)
			}
			var kept []link
			for _, l := range []link{ab, ca, bc} {
				if l != newest {
					kept = append(kept, l)
				}
			}

			exchangeAll(t, r1, r2)

			for i, r := range []*harness.Replica{r1, r2} {
				wantBlocksLinks(t, fmt.Sprintf("R%d", i+1), view(t, r.Client()), ids, kept)
			}
		})
	}
}

// Two hand-built remote tasks with the same day, parent and rank; tieLo sorts first by ID.
const (
	tieLo = "11111111-1111-4111-8111-111111111111"
	tieHi = "ffffffff-ffff-4fff-8fff-ffffffffffff"
)

// tieWrites returns the required groups (alive, position, title) of a remote task id on today at
// rank "V", stamped s.
func tieWrites(id, title string, s domain.Stamp) []core.GroupWrite {
	return []core.GroupWrite{
		aliveWrite(id, true, harness.Now, s),
		positionWrite(id, today, "", "V", s),
		titleWrite(id, title, s),
	}
}

// AC-22: two tasks on the same day and parent with equal ranks after a merge are listed by ID on
// every replica, whatever order they arrived in.
func TestAC22_RankTiesSortByID(t *testing.T) {
	r1, r2 := newReplica(t), newReplica(t)
	hi, lo := tieWrites(tieHi, "Hi", stampAt(time.Minute)), tieWrites(tieLo, "Lo", stampAt(2*time.Minute))
	apply(t, r1, hi...)
	apply(t, r1, lo...)
	apply(t, r2, lo...)
	apply(t, r2, hi...)

	for i, r := range []*harness.Replica{r1, r2} {
		harness.WantIDs(t, fmt.Sprintf("R%d", i+1), harness.TaskIDs(view(t, r.Client())), []string{tieLo, tieHi})
	}
}

// AC-25: a replica in normalized states (a subtask cycle, a parent deleted elsewhere, a Blocks
// cycle, a rank tie) reads the same after a restart, and its registers and outbox are unchanged.
func TestAC25_EffectiveStateIsStableAcrossRestartsAndNeverWritten(t *testing.T) {
	r1, r2, ids := shared(t, "A", "B", "C", "D", "E", "P")
	a, b, c, d, e, p := ids[0], ids[1], ids[2], ids[3], ids[4], ids[5]
	harness.AddSub(t, r1.Client(), seed, "P's subtask", p, "")
	share(t, r1, r2)

	harness.Nest(t, r1.Client(), client, a, b)
	harness.Nest(t, r2.Client(), client, b, a)
	harness.Remove(t, r1.Client(), client, p)
	orphan := harness.AddSub(t, r2.Client(), client, "Orphan", p, "").GetId()
	harness.Link(t, r1.Client(), client, d, c, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.Link(t, r1.Client(), client, c, e, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.Link(t, r2.Client(), client, e, d, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	for _, r := range []*harness.Replica{r1, r2} {
		apply(t, r, tieWrites(tieHi, "Hi", stampAt(time.Minute))...)
		apply(t, r, tieWrites(tieLo, "Lo", stampAt(time.Minute))...)
	}
	exchangeAll(t, r1, r2)

	for i, r := range []*harness.Replica{r1, r2} {
		what := fmt.Sprintf("R%d", i+1)
		tasks := view(t, r.Client())
		// The fixture is normalized: one nesting of the cycle is ignored, the orphan is top-level,
		// one link of the cycle is absent.
		if pa, pb := mustFind(t, what, tasks, a).GetParentId(), mustFind(t, what, tasks, b).GetParentId(); (pa == "") == (pb == "") {
			t.Fatalf("%s fixture: A's parent %q and B's %q, want exactly one top-level", what, pa, pb)
		}
		wantParent(t, what+" fixture", tasks, orphan, "")
		if blocksCycle(tasks) {
			t.Fatalf("%s fixture: the Blocks links shown close a cycle", what)
		}
		regs, outbox := harness.Registers(t, r.Stack), harness.Outbox(t, r.Store())

		cl := r.Restart(t)

		wantSameView(t, what+": reads after a restart", view(t, cl), tasks)
		wantSameWrites(t, what+": registers after a restart", harness.Registers(t, r.Stack), regs)
		wantSameWrites(t, what+": outbox after a restart", harness.Outbox(t, r.Store()), outbox)
	}
}
