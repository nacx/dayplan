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

package dependencies_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: linking B as blocked by A blocks B, and the link shows on both tasks.
func TestAC1_HardLinkBlocks(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "Buy paint", nil)
	b := add(t, c, "Paint the wall", nil)

	res := link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)

	// The response carries both ends in their new state.
	wantLinks(t, "response", mustUpserted(t, "response", res, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
	wantBlocked(t, "response", mustUpserted(t, "response", res, a.GetId()), false)
	wantLinks(t, "response", mustUpserted(t, "response", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	wantBlocked(t, "response", mustUpserted(t, "response", res, b.GetId()), true)

	// And so does a read.
	s := all(t, c)
	if s.revision != res.GetRevision() {
		t.Errorf("snapshot revision = %d, want the link's %d", s.revision, res.GetRevision())
	}
	wantLinks(t, "read", s.task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
	wantBlocked(t, "read", s.task(t, a.GetId()), false)
	wantLinks(t, "read", s.task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	wantBlocked(t, "read", s.task(t, b.GetId()), true)
}

// AC-3: linking B as depends on A shows the link on both tasks and doesn't block B.
func TestAC3_SoftLinkIsInformational(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "Draft the plan", nil)
	b := add(t, c, "Review the plan", nil)

	res := link(t, c, clientA, b.GetId(), a.GetId(), dependsOn)

	wantLinks(t, "response", mustUpserted(t, "response", res, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleNeededBy})
	wantLinks(t, "response", mustUpserted(t, "response", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleDependsOn})
	wantBlocked(t, "response", mustUpserted(t, "response", res, b.GetId()), false)

	s := all(t, c)
	wantLinks(t, "read", s.task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleNeededBy})
	wantBlocked(t, "read", s.task(t, a.GetId()), false)
	wantLinks(t, "read", s.task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleDependsOn})
	wantBlocked(t, "read", s.task(t, b.GetId()), false)
}

// AC-4: linking a task to itself fails with InvalidArgument and no link exists.
func TestAC4_SelfLinkRejected(t *testing.T) {
	c := harness.NewClient(t)
	x := add(t, c, "Write tests", nil)
	y := add(t, c, "Ship it", nil)
	before := all(t, c)

	for _, kind := range []dayplanv1.LinkKind{blockedBy, dependsOn} {
		_, err := linkErr(c, clientA, x.GetId(), x.GetId(), kind)
		wantCode(t, "self-link "+kind.String(), err, connect.CodeInvalidArgument)
	}
	// The spec's API rule for the same RPC: a missing (unspecified) kind is InvalidArgument too.
	_, err := linkErr(c, clientA, y.GetId(), x.GetId(), dayplanv1.LinkKind_LINK_KIND_UNSPECIFIED)
	wantCode(t, "unspecified kind", err, connect.CodeInvalidArgument)

	after := all(t, c)
	if !after.equal(before) {
		t.Errorf("rejected links changed the planner: revision %d → %d", before.revision, after.revision)
	}
	wantLinks(t, "after", after.task(t, x.GetId()), noLinks)
	wantLinks(t, "after", after.task(t, y.GetId()), noLinks)
}

// AC-5: a hard link that would close a cycle fails with FailedPrecondition and changes nothing;
// the same pair as a soft link succeeds.
func TestAC5_CycleRejected(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "Design", nil)
	b := add(t, c, "Build", nil)
	cc := add(t, c, "Release", nil)
	link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)  // A blocks B
	link(t, c, clientA, cc.GetId(), b.GetId(), blockedBy) // B blocks C
	before := all(t, c)

	_, err := linkErr(c, clientA, a.GetId(), cc.GetId(), blockedBy) // C blocks A: A → B → C → A
	wantCode(t, "A blocked by C", err, connect.CodeFailedPrecondition)
	if after := all(t, c); !after.equal(before) {
		t.Errorf("a rejected cycle changed the planner: revision %d → %d", before.revision, after.revision)
	}

	link(t, c, clientA, a.GetId(), cc.GetId(), dependsOn)
	s := all(t, c)
	wantLinks(t, "after soft link", s.task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks, cc.GetId(): roleDependsOn})
	wantBlocked(t, "after soft link", s.task(t, a.GetId()), false)
	wantLinks(t, "after soft link", s.task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy, cc.GetId(): roleBlocks})
	wantLinks(t, "after soft link", s.task(t, cc.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlockedBy, a.GetId(): roleNeededBy})
}

// AC-6: at most one link joins two tasks; linking a linked pair with another kind or direction
// replaces the link.
func TestAC6_OneLinkPerPairReplace(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "Book flights", nil)
	b := add(t, c, "Book hotel", nil)
	link(t, c, clientA, b.GetId(), a.GetId(), dependsOn) // B depends on A

	// Another kind: B blocked by A replaces it.
	res := link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	wantLinks(t, "replace kind (response)", mustUpserted(t, "replace kind", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	s := all(t, c)
	wantLinks(t, "replace kind", s.task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
	wantLinks(t, "replace kind", s.task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	wantBlocked(t, "replace kind", s.task(t, b.GetId()), true)

	// Another direction: A depends on B replaces it (no cycle: the old link is gone).
	res = link(t, c, clientA, a.GetId(), b.GetId(), dependsOn)
	wantLinks(t, "replace direction (response)", mustUpserted(t, "replace direction", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleNeededBy})
	s = all(t, c)
	wantLinks(t, "replace direction", s.task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleDependsOn})
	wantLinks(t, "replace direction", s.task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleNeededBy})
	wantBlocked(t, "replace direction", s.task(t, a.GetId()), false)
	wantBlocked(t, "replace direction", s.task(t, b.GetId()), false)
}

// AC-7: making an existing link again, or removing a link that doesn't exist, succeeds and
// changes nothing, and records no undo step.
func TestAC7_IdempotentLinkAndUnlink(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "Get keys", nil)
	b := add(t, c, "Open office", nil)
	other := add(t, c, "Water plants", nil)
	first := link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	before := all(t, c)

	again := link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	if again.GetRevision() != first.GetRevision() {
		t.Errorf("same link again: revision %d, want unchanged %d", again.GetRevision(), first.GetRevision())
	}
	if n := len(again.GetUpserted()); n != 0 {
		t.Errorf("same link again: %d upserted tasks, want none", n)
	}
	if after := all(t, c); !after.equal(before) {
		t.Errorf("same link again changed the planner: revision %d → %d", before.revision, after.revision)
	}

	for _, pair := range [][2]string{{a.GetId(), other.GetId()}, {other.GetId(), b.GetId()}} {
		res := unlink(t, c, clientA, pair[0], pair[1])
		if res.GetRevision() != first.GetRevision() {
			t.Errorf("unlink of a missing link: revision %d, want unchanged %d", res.GetRevision(), first.GetRevision())
		}
		if n := len(res.GetUpserted()); n != 0 {
			t.Errorf("unlink of a missing link: %d upserted tasks, want none", n)
		}
	}
	if after := all(t, c); !after.equal(before) {
		t.Errorf("unlink of a missing link changed the planner: revision %d → %d", before.revision, after.revision)
	}

	// No step was recorded by the no-ops: one Undo reverts the original link.
	undo(t, c, clientA)
	s := all(t, c)
	wantLinks(t, "after one undo", s.task(t, b.GetId()), noLinks)
	wantBlocked(t, "after one undo", s.task(t, b.GetId()), false)
	wantLinks(t, "after one undo", s.task(t, a.GetId()), noLinks)
}

// AC-8: removing a link removes it from both tasks and unblocks the dependent.
func TestAC8_Unlink(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "Sign contract", nil)
	b := add(t, c, "Start project", nil)
	linked := link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)

	// Either end can name the pair.
	res := unlink(t, c, clientA, a.GetId(), b.GetId())
	if res.GetRevision() <= linked.GetRevision() {
		t.Errorf("unlink: revision %d, want past %d", res.GetRevision(), linked.GetRevision())
	}
	wantLinks(t, "response", mustUpserted(t, "response", res, a.GetId()), noLinks)
	wantLinks(t, "response", mustUpserted(t, "response", res, b.GetId()), noLinks)
	wantBlocked(t, "response", mustUpserted(t, "response", res, b.GetId()), false)

	s := all(t, c)
	wantLinks(t, "read", s.task(t, a.GetId()), noLinks)
	wantLinks(t, "read", s.task(t, b.GetId()), noLinks)
	wantBlocked(t, "read", s.task(t, b.GetId()), false)
}

// AC-11: a link naming an unknown or deleted task fails with NotFound and no link exists.
func TestAC11_UnknownOrDeletedTaskRejected(t *testing.T) {
	c := harness.NewClient(t)
	live := add(t, c, "Live task", nil)
	deleted := add(t, c, "Deleted task", nil)
	remove(t, c, clientA, deleted.GetId())
	unknown := uuid.NewString()
	before := all(t, c)

	tests := []struct {
		name              string
		dependent, prereq string
	}{
		{"unknown dependent", unknown, live.GetId()},
		{"unknown prerequisite", live.GetId(), unknown},
		{"deleted dependent", deleted.GetId(), live.GetId()},
		{"deleted prerequisite", live.GetId(), deleted.GetId()},
	}
	for _, tt := range tests {
		for _, kind := range []dayplanv1.LinkKind{blockedBy, dependsOn} {
			_, err := linkErr(c, clientB, tt.dependent, tt.prereq, kind)
			wantCode(t, tt.name+" "+kind.String(), err, connect.CodeNotFound)
		}
	}

	after := all(t, c)
	if !after.equal(before) {
		t.Errorf("rejected links changed the planner: revision %d → %d", before.revision, after.revision)
	}
	wantLinks(t, "after", after.task(t, live.GetId()), noLinks)

	// No link to the deleted task was stored either: bringing it back shows none.
	undo(t, c, clientA)
	s := all(t, c)
	wantLinks(t, "after undoing the delete", s.task(t, deleted.GetId()), noLinks)
	wantLinks(t, "after undoing the delete", s.task(t, live.GetId()), noLinks)
	wantBlocked(t, "after undoing the delete", s.task(t, live.GetId()), false)
}
