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
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, Complete, Undo, TodayList, Watch, …) are in
// the harness.

// Client IDs used by the tests. Fixtures are made by clientB, so clientA starts with no history.
const (
	clientA = "client-a"
	clientB = "client-b"
)

// addTasks adds one task for today per title, in order, as clientB.
func addTasks(t *testing.T, c dayplanv1connect.PlannerServiceClient, titles ...string) []*dayplanv1.Task {
	t.Helper()
	out := make([]*dayplanv1.Task, 0, len(titles))
	for _, title := range titles {
		out = append(out, harness.Add(t, c, clientB, title, nil))
	}
	return out
}

// moveReq is a MoveTask request: id placed right after `after` and right before `before` (empty:
// first / last) on day (nil: the task's current day), in the move session `session` (empty: none).
type moveReq struct {
	client, id, after, before, session string
	day                                *date.Date
}

// call sends the request and returns the raw outcome.
func (m moveReq) call(c dayplanv1connect.PlannerServiceClient) (*dayplanv1.MoveTaskResponse, error) {
	res, err := c.MoveTask(context.Background(), connect.NewRequest(&dayplanv1.MoveTaskRequest{
		ClientId:     m.client,
		TaskId:       m.id,
		Day:          m.day,
		AfterTaskId:  m.after,
		BeforeTaskId: m.before,
		MoveSession:  m.session,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// move sends the request and fails the test on error.
func move(t *testing.T, c dayplanv1connect.PlannerServiceClient, m moveReq) *dayplanv1.MoveTaskResponse {
	t.Helper()
	res, err := m.call(c)
	if err != nil {
		t.Fatalf("MoveTask(%+v): %v", m, err)
	}
	return res
}

// wantOrder fails the test unless today's list reads want (by title), and returns the snapshot.
func wantOrder(t *testing.T, c dayplanv1connect.PlannerServiceClient, want ...string) harness.Snapshot {
	t.Helper()
	s := harness.TodayList(t, c)
	if got := s.Titles(); !slices.Equal(got, want) {
		t.Errorf("today's order = %v, want %v", got, want)
	}
	return s
}

// sameDay reports whether two dates are the same calendar day.
func sameDay(a, b *date.Date) bool {
	return a.GetYear() == b.GetYear() && a.GetMonth() == b.GetMonth() && a.GetDay() == b.GetDay()
}
