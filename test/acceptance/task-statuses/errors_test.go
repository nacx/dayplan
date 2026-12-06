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

package taskstatuses_test

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-4: SetPhase with UNSPECIFIED or a value outside the enum, or an empty or invalid client or task id, is invalid-argument; on an unknown or deleted task it is not-found; nothing changes.
func TestAC4_InvalidRequests(t *testing.T) {
	c := harness.NewClient(t)
	live := harness.Add(t, c, seed, "Live", nil)
	deleted := harness.Add(t, c, seed, "Deleted", nil)
	harness.Remove(t, c, seed, deleted.GetId())

	tests := []struct {
		name string
		req  *dayplanv1.SetPhaseRequest
		want connect.Code
	}{
		{"unspecified phase", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: live.GetId(), Phase: dayplanv1.Phase_PHASE_UNSPECIFIED}, connect.CodeInvalidArgument},
		{"phase outside the enum", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: live.GetId(), Phase: dayplanv1.Phase(7)}, connect.CodeInvalidArgument},
		{"negative phase", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: live.GetId(), Phase: dayplanv1.Phase(-1)}, connect.CodeInvalidArgument},
		{"empty client_id", &dayplanv1.SetPhaseRequest{TaskId: live.GetId(), Phase: review}, connect.CodeInvalidArgument},
		{"over-long client_id", &dayplanv1.SetPhaseRequest{ClientId: strings.Repeat("c", 65), TaskId: live.GetId(), Phase: review}, connect.CodeInvalidArgument},
		{"malformed task id", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: "not-a-uuid", Phase: review}, connect.CodeInvalidArgument},
		{"empty task id", &dayplanv1.SetPhaseRequest{ClientId: client, Phase: review}, connect.CodeInvalidArgument},
		{"unknown task id", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: uuid.NewString(), Phase: review}, connect.CodeNotFound},
		{"deleted task id", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: deleted.GetId(), Phase: review}, connect.CodeNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := harness.TodayList(t, c)
			_, err := c.SetPhase(context.Background(), connect.NewRequest(tt.req))
			harness.WantCode(t, tt.name, err, tt.want)
			if after := harness.TodayList(t, c); !after.Equal(before) {
				t.Errorf("the failed call changed the snapshot:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
}
