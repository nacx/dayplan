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

package priority_test

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-7: SetPriority on an unknown or deleted task is not-found; an undefined or omitted priority, a missing client_id or a malformed id is invalid-argument; nothing changes.
func TestAC7_InvalidRequestsAreRejected(t *testing.T) {
	ctx := context.Background()
	c := harness.NewClient(t)
	live := harness.Add(t, c, clientA, "Live", nil)
	deleted := harness.Add(t, c, clientA, "Deleted", nil)
	harness.Remove(t, c, clientA, deleted.GetId())

	call := func(req *dayplanv1.SetPriorityRequest) func() error {
		return func() error {
			_, err := c.SetPriority(ctx, connect.NewRequest(req))
			return err
		}
	}

	tests := []struct {
		name string
		call func() error
		want connect.Code
	}{
		{"unknown id", call(&dayplanv1.SetPriorityRequest{ClientId: clientA, TaskId: uuid.NewString(), Priority: high.Enum()}), connect.CodeNotFound},
		{"deleted id", call(&dayplanv1.SetPriorityRequest{ClientId: clientA, TaskId: deleted.GetId(), Priority: high.Enum()}), connect.CodeNotFound},
		{"malformed id", call(&dayplanv1.SetPriorityRequest{ClientId: clientA, TaskId: "not-a-uuid", Priority: high.Enum()}), connect.CodeInvalidArgument},
		{"empty id", call(&dayplanv1.SetPriorityRequest{ClientId: clientA, Priority: high.Enum()}), connect.CodeInvalidArgument},
		{"empty client_id", call(&dayplanv1.SetPriorityRequest{TaskId: live.GetId(), Priority: high.Enum()}), connect.CodeInvalidArgument},
		{"over-long client_id", call(&dayplanv1.SetPriorityRequest{ClientId: strings.Repeat("c", 65), TaskId: live.GetId(), Priority: high.Enum()}), connect.CodeInvalidArgument},
		{"priority outside the enum", call(&dayplanv1.SetPriorityRequest{ClientId: clientA, TaskId: live.GetId(), Priority: dayplanv1.Priority(7).Enum()}), connect.CodeInvalidArgument},
		{"negative priority", call(&dayplanv1.SetPriorityRequest{ClientId: clientA, TaskId: live.GetId(), Priority: dayplanv1.Priority(-1).Enum()}), connect.CodeInvalidArgument},
		{"priority omitted", call(&dayplanv1.SetPriorityRequest{ClientId: clientA, TaskId: live.GetId()}), connect.CodeInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := harness.TodayList(t, c)
			err := tt.call()
			if got := connect.CodeOf(err); err == nil || got != tt.want {
				t.Errorf("code = %v (%v), want %v", got, err, tt.want)
			}
			if after := harness.TodayList(t, c); !after.Equal(before) {
				t.Errorf("the failed call changed the snapshot:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
}
