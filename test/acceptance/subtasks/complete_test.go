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

package subtasks_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// cascadeFixture is P with subtasks S1 (done, by seed) and S2, S3 (open).
type cascadeFixture struct{ p, s1, s2, s3 string }

func newCascadeFixture(t *testing.T, c dayplanv1connect.PlannerServiceClient) cascadeFixture {
	t.Helper()
	p := harness.Add(t, c, seed, "P", nil).GetId()
	f := cascadeFixture{
		p:  p,
		s1: harness.AddSub(t, c, seed, "S1", p, "").GetId(),
		s2: harness.AddSub(t, c, seed, "S2", p, "").GetId(),
		s3: harness.AddSub(t, c, seed, "S3", p, "").GetId(),
	}
	harness.Complete(t, c, seed, f.s1)
	return f
}

// AC-14: completing P also completes its open subtasks S2, S3 and leaves the already-done S1
// as it was; one undo reopens P, S2, S3 and leaves S1 done.
func TestAC14_CompletingAParentCascades(t *testing.T) {
	c := harness.NewClient(t)
	f := newCascadeFixture(t, c)
	s1Before := harness.All(t, c).Task(t, f.s1)

	res := harness.Complete(t, c, client, f.p)
	for _, id := range []string{f.p, f.s2, f.s3} {
		if got := mustUpserted(t, "response", res, id); got.GetPhase() != dayplanv1.Phase_PHASE_DONE {
			t.Errorf("response: %q phase %s, want done", got.GetTitle(), got.GetPhase())
		}
	}
	s := harness.All(t, c)
	wantDone(t, "after completing P", s, true, f.p, f.s1, f.s2, f.s3)
	for _, id := range []string{f.s2, f.s3} {
		if task := s.Task(t, id); !task.GetCompletedWithParent() {
			t.Errorf("after completing P: %q completed_with_parent = false, want true", task.GetTitle())
		}
	}
	s1 := s.Task(t, f.s1)
	if s1.GetCompletedWithParent() {
		t.Error("after completing P: S1 (done before) completed_with_parent = true, want false")
	}
	if !proto.Equal(s1.GetCompletedAt(), s1Before.GetCompletedAt()) {
		t.Errorf("after completing P: S1 completed_at = %v, want unchanged %v", s1.GetCompletedAt(), s1Before.GetCompletedAt())
	}

	harness.Undo(t, c, client)
	s = harness.All(t, c)
	wantDone(t, "after one undo", s, false, f.p, f.s2, f.s3)
	wantDone(t, "after one undo", s, true, f.s1)
}

// AC-15: reopening P (not by undo) after AC-14's completion reopens P, S2, S3 and leaves S1 done,
// as one undo step.
func TestAC15_ReopeningAParentReopensWhatTheCascadeCompleted(t *testing.T) {
	c := harness.NewClient(t)
	f := newCascadeFixture(t, c)
	harness.Complete(t, c, client, f.p)

	res := harness.Uncomplete(t, c, client, f.p)
	for _, id := range []string{f.p, f.s2, f.s3} {
		mustUpserted(t, "response", res, id)
	}
	s := harness.All(t, c)
	wantDone(t, "after reopening P", s, false, f.p, f.s2, f.s3)
	wantDone(t, "after reopening P", s, true, f.s1)

	harness.Undo(t, c, client)
	wantDone(t, "after one undo of the reopen", harness.All(t, c), true, f.p, f.s1, f.s2, f.s3)
}

// AC-16: completing the last open subtask S2 completes only S2; P stays open.
func TestAC16_CompletingTheLastSubtaskLeavesTheParentOpen(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "P", nil).GetId()
	s1 := harness.AddSub(t, c, seed, "S1", p, "").GetId()
	s2 := harness.AddSub(t, c, seed, "S2", p, "").GetId()
	harness.Complete(t, c, seed, s1)

	harness.Complete(t, c, client, s2)
	s := harness.All(t, c)
	wantParent(t, "after completing S2", s, s1, p)
	wantParent(t, "after completing S2", s, s2, p)
	wantDone(t, "after completing S2", s, true, s1, s2)
	wantDone(t, "after completing S2", s, false, p)
}

// AC-17: reopening S1 of a done P with done S1, S2 also reopens P (only P); one undo makes S1
// and P done again.
func TestAC17_ReopeningASubtaskReopensADoneParent(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "P", nil).GetId()
	s1 := harness.AddSub(t, c, seed, "S1", p, "").GetId()
	s2 := harness.AddSub(t, c, seed, "S2", p, "").GetId()
	harness.Complete(t, c, seed, s1)
	harness.Complete(t, c, seed, s2)
	harness.Complete(t, c, seed, p)

	res := harness.Uncomplete(t, c, client, s1)
	mustUpserted(t, "response", res, p)
	s := harness.All(t, c)
	wantDone(t, "after reopening S1", s, false, s1, p)
	wantDone(t, "after reopening S1", s, true, s2)

	harness.Undo(t, c, client)
	wantDone(t, "after one undo", harness.All(t, c), true, p, s1, s2)
}
