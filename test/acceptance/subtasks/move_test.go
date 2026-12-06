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

// AC-9: moving a carried-over parent P into today moves its subtasks to today too, in their
// order, and one undo returns all three to the earlier day.
func TestAC9_SubtasksKeepTheirParentsDayOnMoves(t *testing.T) {
	c := harness.NewClient(t)
	yesterday := harness.DayOffset(-1)
	p := harness.Add(t, c, seed, "P", yesterday)
	s1 := harness.AddSub(t, c, seed, "S1", p.GetId(), "")
	s2 := harness.AddSub(t, c, seed, "S2", p.GetId(), "")
	a := harness.Add(t, c, seed, "A", nil)
	before := harness.All(t, c)

	res := move(t, c, moveReq{client: client, id: p.GetId(), day: harness.Today, after: a.GetId()})
	for _, id := range []string{p.GetId(), s1.GetId(), s2.GetId()} {
		if got := mustUpserted(t, "response", res, id); harness.DayKey(got.GetDay()) != harness.DayKey(harness.Today) {
			t.Errorf("response: %q is on %s, want today", got.GetTitle(), harness.DayKey(got.GetDay()))
		}
	}
	s := harness.All(t, c)
	for _, id := range []string{p.GetId(), s1.GetId(), s2.GetId()} {
		wantDay(t, "after the move", s, id, harness.Today)
	}
	wantChildren(t, "after the move", s, p, "S1", "S2")
	wantTop(t, "after the move", c, "A", "P")

	harness.Undo(t, c, client)
	s = harness.All(t, c)
	for _, id := range []string{p.GetId(), s1.GetId(), s2.GetId()} {
		wantDay(t, "after one undo", s, id, yesterday)
	}
	wantChildren(t, "after one undo", s, p, "S1", "S2")
	wantShape(t, "after one undo", s, before)
}

// AC-11: moving S3 between S1 and S2 with explicit neighbours reorders A's subtasks to S1, S3,
// S2 and leaves the top-level order alone; an unset parent keeps the subtask under A.
func TestAC11_ReorderAmongSiblings(t *testing.T) {
	for _, tt := range []struct {
		name   string
		parent bool // send parent_task_id = A explicitly
	}{
		{"parent unset (keeps the current parent)", false},
		{"parent given", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			a := harness.Add(t, c, seed, "A", nil)
			harness.Add(t, c, seed, "B", nil)
			s1 := harness.AddSub(t, c, seed, "S1", a.GetId(), "")
			s2 := harness.AddSub(t, c, seed, "S2", a.GetId(), "")
			s3 := harness.AddSub(t, c, seed, "S3", a.GetId(), "")

			m := moveReq{client: client, id: s3.GetId(), after: s1.GetId(), before: s2.GetId()}
			if tt.parent {
				m.parent = under(a.GetId())
			}
			res := move(t, c, m)
			if got := res.GetTask(); got.GetParentId() != a.GetId() {
				t.Errorf("response: S3 has parent %q, want A", got.GetParentId())
			}
			s := harness.All(t, c)
			wantParent(t, "after the move", s, s3.GetId(), a.GetId())
			wantChildren(t, "after the move", s, a, "S1", "S3", "S2")
			wantTop(t, "after the move", c, "A", "B")
		})
	}
}

// AC-12: moving S1 under B, or to the top level between A and B, re-parents it there with the
// right day, and one undo puts it back under A.
func TestAC12_ReparentByMove(t *testing.T) {
	tests := []struct {
		name string
		bDay int // B's day, as an offset from today
		// target builds the move of S1 from the ids of A and B.
		target func(a, b string) moveReq
		// want checks the result.
		want func(t *testing.T, s harness.Snapshot, a, b, s1 string)
		// top is today's top-level order after the move, when the case pins it.
		top []string
	}{
		{
			name: "under B", bDay: 0,
			target: func(_, b string) moveReq { return moveReq{parent: under(b)} },
			want: func(t *testing.T, s harness.Snapshot, _, b, s1 string) {
				t.Helper()
				wantParent(t, "after the move", s, s1, b)
				wantDay(t, "after the move", s, s1, harness.Today)
			},
		},
		{
			name: "under a carried-over B", bDay: -1,
			target: func(_, b string) moveReq { return moveReq{parent: under(b)} },
			want: func(t *testing.T, s harness.Snapshot, _, b, s1 string) {
				t.Helper()
				wantParent(t, "after the move", s, s1, b)
				wantDay(t, "after the move", s, s1, harness.DayOffset(-1))
			},
		},
		{
			name: "to the top level between A and B", bDay: 0,
			target: func(a, b string) moveReq { return moveReq{parent: under(""), after: a, before: b} },
			want: func(t *testing.T, s harness.Snapshot, _, _, s1 string) {
				t.Helper()
				wantParent(t, "after the move", s, s1, "")
				wantDay(t, "after the move", s, s1, harness.Today)
			},
			top: []string{"A", "S1", "B"},
		},
		{
			name: "to the top level on another day", bDay: 0,
			target: func(_, _ string) moveReq { return moveReq{parent: under(""), day: harness.DayOffset(2)} },
			want: func(t *testing.T, s harness.Snapshot, _, _, s1 string) {
				t.Helper()
				wantParent(t, "after the move", s, s1, "")
				wantDay(t, "after the move", s, s1, harness.DayOffset(2))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			a := harness.Add(t, c, seed, "A", nil)
			b := harness.Add(t, c, seed, "B", harness.DayOffset(tt.bDay))
			s1 := harness.AddSub(t, c, seed, "S1", a.GetId(), "")
			before := harness.All(t, c)

			m := tt.target(a.GetId(), b.GetId())
			m.client, m.id = client, s1.GetId()
			move(t, c, m)
			s := harness.All(t, c)
			tt.want(t, s, a.GetId(), b.GetId(), s1.GetId())
			wantChildren(t, "after the move", s, a)
			if tt.top != nil {
				wantTop(t, "after the move", c, tt.top...)
			}

			harness.Undo(t, c, client)
			s = harness.All(t, c)
			wantShape(t, "after one undo", s, before)
			wantChildren(t, "after one undo", s, a, "S1")
		})
	}
}
