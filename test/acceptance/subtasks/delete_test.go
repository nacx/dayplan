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
	"slices"
	"testing"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-18: deleting P deletes P, S1 and S2; one undo restores all three with their parent, order
// and day.
func TestAC18_DeletingAParentDeletesItsSubtasks(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "P", nil)
	s1 := harness.AddSub(t, c, seed, "S1", p.GetId(), "").GetId()
	s2 := harness.AddSub(t, c, seed, "S2", p.GetId(), "").GetId()
	q := harness.Add(t, c, seed, "Q", nil).GetId()
	before := harness.All(t, c)

	res := harness.Remove(t, c, client, p.GetId())
	got := slices.Clone(res.GetRemovedIds())
	want := []string{p.GetId(), s1, s2}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("response removed_ids = %v, want P, S1, S2 %v", got, want)
	}
	s := harness.All(t, c)
	for _, id := range want {
		if task := s.Find(id); task != nil {
			t.Errorf("after delete: %q still read", task.GetTitle())
		}
	}
	if s.Find(q) == nil {
		t.Error("after delete: unrelated Q gone")
	}

	harness.Undo(t, c, client)
	s = harness.All(t, c)
	wantShape(t, "after one undo", s, before)
	wantChildren(t, "after one undo", s, p, "S1", "S2")
}

// AC-19: deleting subtask S1 deletes only S1; P and S2 remain and S2 is P's only subtask.
func TestAC19_DeletingASubtaskDeletesOnlyIt(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "P", nil)
	s1 := harness.AddSub(t, c, seed, "S1", p.GetId(), "").GetId()
	s2 := harness.AddSub(t, c, seed, "S2", p.GetId(), "").GetId()

	res := harness.Remove(t, c, client, s1)
	if got := res.GetRemovedIds(); !slices.Equal(got, []string{s1}) {
		t.Errorf("response removed_ids = %v, want just S1 %v", got, s1)
	}
	s := harness.All(t, c)
	if s.Find(s1) != nil {
		t.Error("after delete: S1 still read")
	}
	s.Task(t, p.GetId())
	wantParent(t, "after delete", s, s2, p.GetId())
	wantChildren(t, "after delete", s, p, "S2")
}
