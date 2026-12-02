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

package dragreorder_test

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// everything reads every task the tests create: carried-over (yesterday) to tomorrow.
func everything(t *testing.T, c dayplanv1connect.PlannerServiceClient) harness.Snapshot {
	t.Helper()
	return harness.SnapshotRange(t, c, harness.DayOffset(-1), harness.DayOffset(1), 0)
}

// AC-10: a move of an unknown or deleted task is not-found; a malformed request is
// invalid-argument; neighbours that don't fit the stored order are failed-precondition; and in
// every case nothing changes.
func TestAC10_MoveErrorsChangeNothing(t *testing.T) {
	c := harness.NewClient(t)
	// Today: A, B, C, E. Carried over: X (yesterday). Tomorrow: Y. Deleted: D (today).
	x := harness.Add(t, c, clientB, "X", harness.DayOffset(-1)).GetId()
	ts := addTasks(t, c, "A", "B", "C", "E")
	a, b, cc, e := ts[0].GetId(), ts[1].GetId(), ts[2].GetId(), ts[3].GetId()
	y := harness.Add(t, c, clientB, "Y", harness.DayOffset(1)).GetId()
	d := harness.Add(t, c, clientB, "D", nil).GetId()
	harness.Remove(t, c, clientB, d)
	unknown := uuid.NewString()

	tests := []struct {
		name string
		req  moveReq
		want connect.Code
	}{
		// The moved task.
		{"unknown task", moveReq{client: clientA, id: unknown, after: a, before: b}, connect.CodeNotFound},
		{"deleted task", moveReq{client: clientA, id: d, after: a, before: b}, connect.CodeNotFound},

		// Malformed requests, independent of the stored state.
		{"missing client_id", moveReq{id: cc, after: a, before: b}, connect.CodeInvalidArgument},
		{"over-long client_id", moveReq{client: strings.Repeat("c", 65), id: cc, after: a, before: b}, connect.CodeInvalidArgument},
		{"malformed task id", moveReq{client: clientA, id: "not-a-uuid", after: a, before: b}, connect.CodeInvalidArgument},
		{"missing task id", moveReq{client: clientA, after: a, before: b}, connect.CodeInvalidArgument},
		{"malformed after id", moveReq{client: clientA, id: cc, after: "not-a-uuid", before: a}, connect.CodeInvalidArgument},
		{"malformed before id", moveReq{client: clientA, id: cc, before: "not-a-uuid"}, connect.CodeInvalidArgument},
		{"after is the task itself", moveReq{client: clientA, id: cc, after: cc, before: e}, connect.CodeInvalidArgument},
		{"before is the task itself", moveReq{client: clientA, id: cc, after: b, before: cc}, connect.CodeInvalidArgument},
		{"after equals before", moveReq{client: clientA, id: cc, after: a, before: a}, connect.CodeInvalidArgument},
		{"impossible date", moveReq{client: clientA, id: cc, after: a, before: b, day: &date.Date{Year: 2026, Month: 2, Day: 30}}, connect.CodeInvalidArgument},
		{"out-of-range month", moveReq{client: clientA, id: cc, after: a, before: b, day: &date.Date{Year: 2026, Month: 13, Day: 1}}, connect.CodeInvalidArgument},
		{"zero date", moveReq{client: clientA, id: cc, after: a, before: b, day: &date.Date{}}, connect.CodeInvalidArgument},
		{"over-long move_session", moveReq{client: clientA, id: cc, after: a, before: b, session: strings.Repeat("s", 65)}, connect.CodeInvalidArgument},

		// Neighbours that don't fit the stored order (stale for the client).
		{"unknown after", moveReq{client: clientA, id: cc, after: unknown}, connect.CodeFailedPrecondition},
		{"unknown before", moveReq{client: clientA, id: cc, before: unknown}, connect.CodeFailedPrecondition},
		{"deleted after", moveReq{client: clientA, id: cc, after: d}, connect.CodeFailedPrecondition},
		{"deleted before", moveReq{client: clientA, id: cc, before: d}, connect.CodeFailedPrecondition},
		{"neighbours not adjacent", moveReq{client: clientA, id: e, after: a, before: cc}, connect.CodeFailedPrecondition},
		{"neighbours reversed", moveReq{client: clientA, id: cc, after: b, before: a}, connect.CodeFailedPrecondition},
		{"after without before is not the last", moveReq{client: clientA, id: cc, after: a}, connect.CodeFailedPrecondition},
		{"before without after is not the first", moveReq{client: clientA, id: cc, before: b}, connect.CodeFailedPrecondition},
		{"no neighbours on a day with other tasks", moveReq{client: clientA, id: cc}, connect.CodeFailedPrecondition},
		{"neighbour on an earlier day", moveReq{client: clientA, id: cc, after: x, before: a}, connect.CodeFailedPrecondition},
		{"neighbour on a later day", moveReq{client: clientA, id: cc, after: y}, connect.CodeFailedPrecondition},
		{"neighbours not on the target day", moveReq{client: clientA, id: cc, day: harness.DayOffset(1), after: a, before: b}, connect.CodeFailedPrecondition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := everything(t, c)
			_, err := tt.req.call(c)
			if got := connect.CodeOf(err); err == nil || got != tt.want {
				t.Errorf("code = %v (%v), want %v", got, err, tt.want)
			}
			if after := everything(t, c); !after.Equal(before) {
				t.Errorf("the failed call changed the snapshot:\nbefore %v\nafter  %v", before, after)
			}
		})
	}

	t.Run("failed moves record no undo step", func(t *testing.T) {
		before := everything(t, c)
		if u := harness.Undo(t, c, clientA); u.GetRevision() != before.Revision || len(u.GetUpserted()) != 0 {
			t.Errorf("undo after failed moves = %v, want nothing undone at revision %d", u, before.Revision)
		}
	})
}

// AC-10: a client moving against a stale view (another client changed the order or deleted a
// neighbour since it read it) gets failed-precondition, and nothing changes.
func TestAC10_StaleNeighboursFailPrecondition(t *testing.T) {
	ctx := context.Background()
	stale := []struct {
		name   string
		change func(t *testing.T, c dayplanv1connect.PlannerServiceClient, a, b, z string)
	}{
		{"a task inserted between the neighbours", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, a, _, _ string) {
			t.Helper()
			if _, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: clientB, Title: "N", AfterTaskId: a})); err != nil {
				t.Fatalf("AddTask after A: %v", err)
			}
		}},
		{"a neighbour moved away", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, a, _, z string) {
			t.Helper()
			move(t, c, moveReq{client: clientB, id: a, after: z})
		}},
		{"a neighbour deleted", func(t *testing.T, c dayplanv1connect.PlannerServiceClient, _, b, _ string) {
			t.Helper()
			harness.Remove(t, c, clientB, b)
		}},
	}
	for _, tt := range stale {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			ts := addTasks(t, c, "A", "B", "C", "Z")
			a, b, z := ts[0].GetId(), ts[1].GetId(), ts[3].GetId()
			// clientA's view is A, B, C, Z; another client changes it before the move arrives.
			tt.change(t, c, a, b, z)
			before := harness.TodayList(t, c)

			_, err := moveReq{client: clientA, id: z, after: a, before: b}.call(c)

			if got := connect.CodeOf(err); err == nil || got != connect.CodeFailedPrecondition {
				t.Errorf("code = %v (%v), want %v", got, err, connect.CodeFailedPrecondition)
			}
			if after := harness.TodayList(t, c); !after.Equal(before) {
				t.Errorf("the failed call changed the snapshot:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
}
