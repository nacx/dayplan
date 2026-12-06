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
	a := harness.Add(t, c, clientA, "Buy paint", nil)
	b := harness.Add(t, c, clientA, "Paint the wall", nil)

	res := harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)

	// The response carries both ends in their new state.
	wantLinks(t, "response", mustUpserted(t, "response", res, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
	harness.WantBlocked(t, "response", mustUpserted(t, "response", res, a.GetId()), false)
	wantLinks(t, "response", mustUpserted(t, "response", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	harness.WantBlocked(t, "response", mustUpserted(t, "response", res, b.GetId()), true)

	// And so does a read.
	s := all(t, c)
	if s.Revision != res.GetRevision() {
		t.Errorf("snapshot revision = %d, want the link's %d", s.Revision, res.GetRevision())
	}
	wantLinks(t, "read", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
	harness.WantBlocked(t, "read", s.Task(t, a.GetId()), false)
	wantLinks(t, "read", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	harness.WantBlocked(t, "read", s.Task(t, b.GetId()), true)
}

// AC-3: linking B as depends on A shows the link on both tasks and doesn't block B.
func TestAC3_SoftLinkIsInformational(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Draft the plan", nil)
	b := harness.Add(t, c, clientA, "Review the plan", nil)

	res := harness.Link(t, c, clientA, b.GetId(), a.GetId(), dependsOn)

	wantLinks(t, "response", mustUpserted(t, "response", res, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleNeededBy})
	wantLinks(t, "response", mustUpserted(t, "response", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleDependsOn})
	harness.WantBlocked(t, "response", mustUpserted(t, "response", res, b.GetId()), false)

	s := all(t, c)
	wantLinks(t, "read", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleNeededBy})
	harness.WantBlocked(t, "read", s.Task(t, a.GetId()), false)
	wantLinks(t, "read", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleDependsOn})
	harness.WantBlocked(t, "read", s.Task(t, b.GetId()), false)
}

// AC-4: linking a task to itself fails with InvalidArgument and no link exists.
func TestAC4_SelfLinkRejected(t *testing.T) {
	c := harness.NewClient(t)
	x := harness.Add(t, c, clientA, "Write tests", nil)
	y := harness.Add(t, c, clientA, "Ship it", nil)
	before := all(t, c)

	for _, kind := range []dayplanv1.LinkKind{blockedBy, dependsOn} {
		_, err := harness.LinkErr(c, clientA, x.GetId(), x.GetId(), kind)
		harness.WantCode(t, "self-link "+kind.String(), err, connect.CodeInvalidArgument)
	}
	// The spec's API rule for the same RPC: a missing (unspecified) kind is InvalidArgument too.
	_, err := harness.LinkErr(c, clientA, y.GetId(), x.GetId(), dayplanv1.LinkKind_LINK_KIND_UNSPECIFIED)
	harness.WantCode(t, "unspecified kind", err, connect.CodeInvalidArgument)

	after := all(t, c)
	if !after.Equal(before.Snapshot) {
		t.Errorf("rejected links changed the planner: revision %d → %d", before.Revision, after.Revision)
	}
	wantLinks(t, "after", after.Task(t, x.GetId()), noLinks)
	wantLinks(t, "after", after.Task(t, y.GetId()), noLinks)
}

// AC-5: a hard link that would close a cycle fails with FailedPrecondition and changes nothing;
// the same pair as a soft link succeeds.
func TestAC5_CycleRejected(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Design", nil)
	b := harness.Add(t, c, clientA, "Build", nil)
	cc := harness.Add(t, c, clientA, "Release", nil)
	harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)  // A blocks B
	harness.Link(t, c, clientA, cc.GetId(), b.GetId(), blockedBy) // B blocks C
	before := all(t, c)

	_, err := harness.LinkErr(c, clientA, a.GetId(), cc.GetId(), blockedBy) // C blocks A: A → B → C → A
	harness.WantCode(t, "A blocked by C", err, connect.CodeFailedPrecondition)
	if after := all(t, c); !after.Equal(before.Snapshot) {
		t.Errorf("a rejected cycle changed the planner: revision %d → %d", before.Revision, after.Revision)
	}

	harness.Link(t, c, clientA, a.GetId(), cc.GetId(), dependsOn)
	s := all(t, c)
	wantLinks(t, "after soft link", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks, cc.GetId(): roleDependsOn})
	harness.WantBlocked(t, "after soft link", s.Task(t, a.GetId()), false)
	wantLinks(t, "after soft link", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy, cc.GetId(): roleBlocks})
	wantLinks(t, "after soft link", s.Task(t, cc.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlockedBy, a.GetId(): roleNeededBy})
}

// AC-6: at most one link joins two tasks; linking a linked pair with another kind or direction
// replaces the link.
func TestAC6_OneLinkPerPairReplace(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Book flights", nil)
	b := harness.Add(t, c, clientA, "Book hotel", nil)
	harness.Link(t, c, clientA, b.GetId(), a.GetId(), dependsOn) // B depends on A

	// Another kind: B blocked by A replaces it.
	res := harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	wantLinks(t, "replace kind (response)", mustUpserted(t, "replace kind", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	s := all(t, c)
	wantLinks(t, "replace kind", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
	wantLinks(t, "replace kind", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	harness.WantBlocked(t, "replace kind", s.Task(t, b.GetId()), true)

	// Another direction: A depends on B replaces it (no cycle: the old link is gone).
	res = harness.Link(t, c, clientA, a.GetId(), b.GetId(), dependsOn)
	wantLinks(t, "replace direction (response)", mustUpserted(t, "replace direction", res, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleNeededBy})
	s = all(t, c)
	wantLinks(t, "replace direction", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleDependsOn})
	wantLinks(t, "replace direction", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleNeededBy})
	harness.WantBlocked(t, "replace direction", s.Task(t, a.GetId()), false)
	harness.WantBlocked(t, "replace direction", s.Task(t, b.GetId()), false)
}

// AC-7: making an existing link again, or removing a link that doesn't exist, succeeds and
// changes nothing, and records no undo step.
func TestAC7_IdempotentLinkAndUnlink(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Get keys", nil)
	b := harness.Add(t, c, clientA, "Open office", nil)
	other := harness.Add(t, c, clientA, "Water plants", nil)
	first := harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	before := all(t, c)

	again := harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)
	if again.GetRevision() != first.GetRevision() {
		t.Errorf("same link again: revision %d, want unchanged %d", again.GetRevision(), first.GetRevision())
	}
	if n := len(again.GetUpserted()); n != 0 {
		t.Errorf("same link again: %d upserted tasks, want none", n)
	}
	if after := all(t, c); !after.Equal(before.Snapshot) {
		t.Errorf("same link again changed the planner: revision %d → %d", before.Revision, after.Revision)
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
	if after := all(t, c); !after.Equal(before.Snapshot) {
		t.Errorf("unlink of a missing link changed the planner: revision %d → %d", before.Revision, after.Revision)
	}

	// No step was recorded by the no-ops: one Undo reverts the original link.
	harness.Undo(t, c, clientA)
	s := all(t, c)
	wantLinks(t, "after one undo", s.Task(t, b.GetId()), noLinks)
	harness.WantBlocked(t, "after one undo", s.Task(t, b.GetId()), false)
	wantLinks(t, "after one undo", s.Task(t, a.GetId()), noLinks)
}

// AC-8: removing a link removes it from both tasks and unblocks the dependent.
func TestAC8_Unlink(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Sign contract", nil)
	b := harness.Add(t, c, clientA, "Start project", nil)
	linked := harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)

	// Either end can name the pair.
	res := unlink(t, c, clientA, a.GetId(), b.GetId())
	if res.GetRevision() <= linked.GetRevision() {
		t.Errorf("unlink: revision %d, want past %d", res.GetRevision(), linked.GetRevision())
	}
	wantLinks(t, "response", mustUpserted(t, "response", res, a.GetId()), noLinks)
	wantLinks(t, "response", mustUpserted(t, "response", res, b.GetId()), noLinks)
	harness.WantBlocked(t, "response", mustUpserted(t, "response", res, b.GetId()), false)

	s := all(t, c)
	wantLinks(t, "read", s.Task(t, a.GetId()), noLinks)
	wantLinks(t, "read", s.Task(t, b.GetId()), noLinks)
	harness.WantBlocked(t, "read", s.Task(t, b.GetId()), false)
}

// AC-11: a link naming an unknown or deleted task fails with NotFound and no link exists.
func TestAC11_UnknownOrDeletedTaskRejected(t *testing.T) {
	c := harness.NewClient(t)
	live := harness.Add(t, c, clientA, "Live task", nil)
	deleted := harness.Add(t, c, clientA, "Deleted task", nil)
	harness.Remove(t, c, clientA, deleted.GetId())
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
			_, err := harness.LinkErr(c, clientB, tt.dependent, tt.prereq, kind)
			harness.WantCode(t, tt.name+" "+kind.String(), err, connect.CodeNotFound)
		}
	}

	after := all(t, c)
	if !after.Equal(before.Snapshot) {
		t.Errorf("rejected links changed the planner: revision %d → %d", before.Revision, after.Revision)
	}
	wantLinks(t, "after", after.Task(t, live.GetId()), noLinks)

	// No link to the deleted task was stored either: bringing it back shows none.
	harness.Undo(t, c, clientA)
	s := all(t, c)
	wantLinks(t, "after undoing the delete", s.Task(t, deleted.GetId()), noLinks)
	wantLinks(t, "after undoing the delete", s.Task(t, live.GetId()), noLinks)
	harness.WantBlocked(t, "after undoing the delete", s.Task(t, live.GetId()), false)
}
