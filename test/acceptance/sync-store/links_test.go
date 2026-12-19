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

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Link kinds (read from the dependent) and roles (read from the task carrying the link).
const (
	blockedBy = dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY
	dependsOn = dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON

	roleBlockedBy = dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY
	roleBlocks    = dayplanv1.LinkRole_LINK_ROLE_BLOCKS
	roleDependsOn = dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON
	roleNeededBy  = dayplanv1.LinkRole_LINK_ROLE_NEEDED_BY
)

// noLinks is the expected link set of a task without live links.
var noLinks = map[string]dayplanv1.LinkRole{}

// AC-9: unlinking removes the link from the API and records one link write for the pair with
// present = false; after a restart the API still reports no link.
func TestAC9_UnlinkIsATombstone(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	a := harness.Add(t, c, seed, "Design", nil)
	b := harness.Add(t, c, seed, "Build", nil)
	harness.Link(t, c, seed, b.GetId(), a.GetId(), blockedBy) // A blocks B
	s := harness.All(t, c)
	harness.WantLinks(t, "fixture", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	drain(t, st)

	harness.Unlink(t, c, client, a.GetId(), b.GetId())

	s = harness.All(t, c)
	harness.WantLinks(t, "after unlink", s.Task(t, a.GetId()), noLinks)
	harness.WantLinks(t, "after unlink", s.Task(t, b.GetId()), noLinks)
	ws := pending(t, st)
	id := pairID(a.GetId(), b.GetId())
	wantKeys(t, "after unlink", ws, key{domain.EntityLink, id, domain.GroupLink})
	wantField(t, "after unlink", mustWrite(t, "after unlink", ws, domain.EntityLink, id, domain.GroupLink), "present", false)

	c = st.Restart(t)
	s = harness.All(t, c)
	harness.WantLinks(t, "after the restart", s.Task(t, a.GetId()), noLinks)
	harness.WantLinks(t, "after the restart", s.Task(t, b.GetId()), noLinks)
}

// AC-10: linking an unlinked pair again, in the opposite direction and with another kind, makes
// the API report the new link and leaves one pending link write with present = true and the new
// kind and direction.
func TestAC10_RelinkingATombstonedPair(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	a := harness.Add(t, c, seed, "Design", nil)
	b := harness.Add(t, c, seed, "Build", nil)
	harness.Link(t, c, seed, b.GetId(), a.GetId(), blockedBy) // A blocks B
	harness.Unlink(t, c, seed, a.GetId(), b.GetId())

	harness.Link(t, c, client, a.GetId(), b.GetId(), dependsOn) // A depends on B

	s := harness.All(t, c)
	harness.WantLinks(t, "after relinking", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleDependsOn})
	harness.WantLinks(t, "after relinking", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleNeededBy})
	ws := pending(t, st)
	id := pairID(a.GetId(), b.GetId())
	if got := matching(ws, domain.EntityLink, "", ""); len(got) != 1 {
		t.Errorf("after relinking: %d pending link writes, want 1 (outbox %s)", len(got), describe(ws))
	}
	w := mustWrite(t, "after relinking", ws, domain.EntityLink, id, domain.GroupLink)
	wantValue(t, "after relinking", w, linkValue(true, "depends_on", b.GetId()))

	c = st.Restart(t)
	harness.WantLinks(t, "after the restart", harness.All(t, c).Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleDependsOn})
}

// AC-11: the link entity is the unordered pair: linking A to B and then B to A never leaves two
// pending link writes for {A, B}, and the entity ID is the same whichever task is named first.
// (The store's reversed orientation of one link row is a store unit test.)
func TestAC11_LinkEntityIsTheUnorderedPair(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	a := harness.Add(t, c, seed, "Design", nil)
	b := harness.Add(t, c, seed, "Build", nil)
	if pairID(a.GetId(), b.GetId()) != pairID(b.GetId(), a.GetId()) {
		t.Fatalf("the pair ID depends on the order: %s vs %s", pairID(a.GetId(), b.GetId()), pairID(b.GetId(), a.GetId()))
	}
	drain(t, st)

	harness.Link(t, c, client, a.GetId(), b.GetId(), blockedBy) // B blocks A
	ws := pending(t, st)
	links := matching(ws, domain.EntityLink, "", "")
	if len(links) != 1 {
		t.Fatalf("after linking A to B: %d pending link writes, want 1 (outbox %s)", len(links), describe(ws))
	}
	first := links[0]
	if first.ID != pairID(a.GetId(), b.GetId()) || first.Group != domain.GroupLink {
		t.Errorf("after linking A to B: %s, want %s", keyOf(first), key{domain.EntityLink, pairID(a.GetId(), b.GetId()), domain.GroupLink})
	}
	wantValue(t, "after linking A to B", first, linkValue(true, "blocks", b.GetId()))

	harness.Link(t, c, client, b.GetId(), a.GetId(), blockedBy) // A blocks B: the same pair, the other way
	s := harness.All(t, c)
	harness.WantLinks(t, "after linking B to A", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
	harness.WantLinks(t, "after linking B to A", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	ws = pending(t, st)
	links = matching(ws, domain.EntityLink, "", "")
	if len(links) != 1 {
		t.Fatalf("after linking B to A: %d pending link writes, want 1 (outbox %s)", len(links), describe(ws))
	}
	if links[0].ID != first.ID {
		t.Errorf("after linking B to A: entity ID %q, want the same as A to B (%q)", links[0].ID, first.ID)
	}
	wantValue(t, "after linking B to A", links[0], linkValue(true, "blocks", a.GetId()))
	if links[0].Seq <= first.Seq {
		t.Errorf("after linking B to A: seq %d, want above the replaced write's %d", links[0].Seq, first.Seq)
	}

	// Acknowledged in between, the next write of the pair still has the same entity ID.
	drain(t, st)
	harness.Unlink(t, c, client, b.GetId(), a.GetId())
	wantKeys(t, "after unlinking B from A", pending(t, st), key{domain.EntityLink, first.ID, domain.GroupLink})
}
