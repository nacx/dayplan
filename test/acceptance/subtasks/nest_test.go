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

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: nesting B under the previous task A makes B A's last subtask, on A's day, and leaves A
// alone at the top level.
func TestAC1_NestUnderThePreviousTask(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, seed, "A", nil)
	b := harness.Add(t, c, seed, "B", nil)

	res := harness.Nest(t, c, client, b.GetId(), a.GetId())
	if got := res.GetTask(); got.GetId() != b.GetId() || got.GetParentId() != a.GetId() {
		t.Errorf("response task = %v, want B under A", got)
	}
	if got := mustUpserted(t, "response", res, b.GetId()); got.GetParentId() != a.GetId() {
		t.Errorf("response upserted B has parent %q, want A", got.GetParentId())
	}
	s := harness.All(t, c)
	wantParent(t, "after nest", s, b.GetId(), a.GetId())
	wantChildren(t, "after nest", s, a, "B")
	wantDay(t, "after nest", s, b.GetId(), harness.Today)
	wantTop(t, "after nest", c, "A")

	t.Run("lands after the existing subtasks", func(t *testing.T) {
		c := harness.NewClient(t)
		a := harness.Add(t, c, seed, "A", nil)
		b := harness.Add(t, c, seed, "B", nil)
		harness.AddSub(t, c, seed, "S1", a.GetId(), "")
		harness.AddSub(t, c, seed, "S2", a.GetId(), "")

		harness.Nest(t, c, client, b.GetId(), a.GetId())
		wantChildren(t, "after nest", harness.All(t, c), a, "S1", "S2", "B")
		wantTop(t, "after nest", c, "A")
	})

	t.Run("expands a collapsed parent", func(t *testing.T) {
		c := harness.NewClient(t)
		a := harness.Add(t, c, seed, "A", nil)
		b := harness.Add(t, c, seed, "B", nil)
		harness.AddSub(t, c, seed, "S1", a.GetId(), "")
		harness.SetCollapsed(t, c, seed, a.GetId(), true)

		res := harness.Nest(t, c, client, b.GetId(), a.GetId())
		if got := mustUpserted(t, "response", res, a.GetId()); got.GetCollapsed() {
			t.Error("response: parent A still collapsed, want expanded")
		}
		if harness.All(t, c).Task(t, a.GetId()).GetCollapsed() {
			t.Error("read: parent A still collapsed, want expanded")
		}
	})
}

// AC-2: un-nesting S2 makes it top-level directly after its parent A (before B), and A keeps S1,
// S3 in order.
func TestAC2_UnnestLandsAfterTheParent(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, seed, "A", nil)
	harness.Add(t, c, seed, "B", nil)
	harness.AddSub(t, c, seed, "S1", a.GetId(), "")
	s2 := harness.AddSub(t, c, seed, "S2", a.GetId(), "")
	harness.AddSub(t, c, seed, "S3", a.GetId(), "")

	res := harness.Unnest(t, c, client, s2.GetId())
	if got := res.GetTask(); got.GetId() != s2.GetId() || got.GetParentId() != "" {
		t.Errorf("response task = %v, want S2 at the top level", got)
	}
	s := harness.All(t, c)
	wantParent(t, "after unnest", s, s2.GetId(), "")
	wantDay(t, "after unnest", s, s2.GetId(), harness.Today)
	wantChildren(t, "after unnest", s, a, "S1", "S3")
	wantTop(t, "after unnest", c, "A", "S2", "B")
}

// AC-6: creating a task after S1 as a subtask of A places it between S1 and S2, on A's day.
func TestAC6_CreateASiblingSubtask(t *testing.T) {
	for _, tt := range []struct {
		name string
		day  int // A's day, as an offset from today
	}{
		{"parent today", 0},
		{"parent on another day", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			day := harness.DayOffset(tt.day)
			a := harness.Add(t, c, seed, "A", day)
			s1 := harness.AddSub(t, c, seed, "S1", a.GetId(), "")
			harness.AddSub(t, c, seed, "S2", a.GetId(), "")

			n := harness.AddSub(t, c, client, "new", a.GetId(), s1.GetId())
			if n.GetParentId() != a.GetId() {
				t.Errorf("response: new task has parent %q, want A", n.GetParentId())
			}
			s := harness.All(t, c)
			wantChildren(t, "after add", s, a, "S1", "new", "S2")
			wantDay(t, "after add", s, n.GetId(), day)
		})
	}
}

// AC-7: creating a task as a subtask of A, which has none, makes it A's only subtask, on A's day.
func TestAC7_CreateAFirstSubtask(t *testing.T) {
	for _, tt := range []struct {
		name string
		day  int // A's day, as an offset from today
	}{
		{"parent today", 0},
		{"carried-over parent", -1},
		{"parent on a later day", 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			day := harness.DayOffset(tt.day)
			a := harness.Add(t, c, seed, "A", day)

			n := harness.AddSub(t, c, client, "only", a.GetId(), "")
			s := harness.All(t, c)
			wantParent(t, "after add", s, n.GetId(), a.GetId())
			wantChildren(t, "after add", s, a, "only")
			wantDay(t, "after add", s, n.GetId(), day)
		})
	}
}

// AC-10: nesting B under a carried-over parent P gives B P's (earlier) day, and un-nesting B
// keeps that day.
func TestAC10_NestingAdoptsTheParentsDay(t *testing.T) {
	c := harness.NewClient(t)
	yesterday := harness.DayOffset(-1)
	p := harness.Add(t, c, seed, "P", yesterday)
	b := harness.Add(t, c, seed, "B", nil)

	harness.Nest(t, c, client, b.GetId(), p.GetId())
	s := harness.All(t, c)
	wantParent(t, "after nest", s, b.GetId(), p.GetId())
	wantDay(t, "after nest", s, b.GetId(), yesterday)

	harness.Unnest(t, c, client, b.GetId())
	s = harness.All(t, c)
	wantParent(t, "after unnest", s, b.GetId(), "")
	wantDay(t, "after unnest", s, b.GetId(), yesterday)
	wantTop(t, "after unnest", c, "P", "B")
}
