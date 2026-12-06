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

	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-8: every successful nest, un-nest and re-parenting move is one undo step: undo puts the
// task's parent, position and day back as before, and redo as after.
func TestAC8_NestUnnestAndReparentAreUndoable(t *testing.T) {
	// Fixture (by seed): today A (S1, S2), B, C; carried-over P from yesterday.
	type ids struct{ a, s1, s2, b, c, p string }
	tests := []struct {
		name string
		do   func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids)
	}{
		{"nest C under A", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids) {
			t.Helper()
			harness.Nest(t, c, client, x.c, x.a)
		}},
		{"nest C under carried-over P", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids) {
			t.Helper()
			harness.Nest(t, c, client, x.c, x.p)
		}},
		{"unnest S1", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids) {
			t.Helper()
			harness.Unnest(t, c, client, x.s1)
		}},
		{"move S1 under B", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids) {
			t.Helper()
			move(t, c, moveReq{client: client, id: x.s1, parent: under(x.b)})
		}},
		{"move S2 under carried-over P", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids) {
			t.Helper()
			move(t, c, moveReq{client: client, id: x.s2, parent: under(x.p)})
		}},
		{"move S2 to the top level between B and C", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids) {
			t.Helper()
			move(t, c, moveReq{client: client, id: x.s2, parent: under(""), after: x.b, before: x.c})
		}},
		{"move C under A before S2", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, x ids) {
			t.Helper()
			move(t, c, moveReq{client: client, id: x.c, parent: under(x.a), after: x.s1, before: x.s2})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			var x ids
			x.p = harness.Add(t, c, seed, "P", harness.DayOffset(-1)).GetId()
			x.a = harness.Add(t, c, seed, "A", nil).GetId()
			x.b = harness.Add(t, c, seed, "B", nil).GetId()
			x.c = harness.Add(t, c, seed, "C", nil).GetId()
			x.s1 = harness.AddSub(t, c, seed, "S1", x.a, "").GetId()
			x.s2 = harness.AddSub(t, c, seed, "S2", x.a, "").GetId()

			wantFixture(t, c, map[string][]string{x.a: {"S1", "S2"}})
			before := harness.All(t, c)
			tt.do(t, c, x)
			after := harness.All(t, c)
			if shapesEqual(after, before) {
				t.Fatal("the command changed no task's parent, position or day")
			}

			harness.Undo(t, c, client)
			wantShape(t, "after undo", harness.All(t, c), before)
			harness.Redo(t, c, client)
			wantShape(t, "after redo", harness.All(t, c), after)
		})
	}
}

// shapesEqual reports whether every task has the same place in a and b.
func shapesEqual(a, b harness.Snapshot) bool {
	sa, sb := shape(a), shape(b)
	if len(sa) != len(sb) {
		return false
	}
	for id, p := range sa {
		if sb[id] != p {
			return false
		}
	}
	return true
}
