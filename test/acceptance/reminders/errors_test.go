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

package reminders_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// unknownID is a well-formed task ID no task has.
const unknownID = "00000000-0000-4000-8000-000000000000"

// AC-1 (negative paths): setting a reminder on an unknown or deleted task is not found; a
// malformed task ID or client ID is invalid.
func TestAC1_SetReminderErrors(t *testing.T) {
	c := harness.NewClient(t)
	deleted := harness.Add(t, c, clientA, "Deleted", nil)
	harness.Remove(t, c, clientA, deleted.GetId())
	live := harness.Add(t, c, clientA, "Live", nil)
	when := timestamppb.New(at(0, 15, 0))

	cases := []struct {
		name, client, id string
		want             connect.Code
	}{
		{"unknown task", clientA, unknownID, connect.CodeNotFound},
		{"deleted task", clientA, deleted.GetId(), connect.CodeNotFound},
		{"malformed task ID", clientA, "not-a-uuid", connect.CodeInvalidArgument},
		{"empty client ID", "", live.GetId(), connect.CodeInvalidArgument},
	}
	for _, tc := range cases {
		_, err := setReminderErr(c, tc.client, tc.id, when)
		harness.WantCode(t, tc.name, err, tc.want)
	}
	wantReminder(t, "live task after the failures", harness.All(t, c).Task(t, live.GetId()), time.Time{})
}

// AC-3 (negative paths): clearing the reminder of an unknown or deleted task is not found; a
// malformed task ID or client ID is invalid.
func TestAC3_ClearReminderErrors(t *testing.T) {
	c := harness.NewClient(t)
	deleted := harness.Add(t, c, clientA, "Deleted", nil)
	harness.SetReminder(t, c, clientA, deleted.GetId(), at(0, 15, 0))
	harness.Remove(t, c, clientA, deleted.GetId())
	live := harness.Add(t, c, clientA, "Live", nil)
	harness.SetReminder(t, c, clientA, live.GetId(), at(0, 15, 0))

	cases := []struct {
		name, client, id string
		want             connect.Code
	}{
		{"unknown task", clientA, unknownID, connect.CodeNotFound},
		{"deleted task", clientA, deleted.GetId(), connect.CodeNotFound},
		{"malformed task ID", clientA, "not-a-uuid", connect.CodeInvalidArgument},
		{"empty client ID", "", live.GetId(), connect.CodeInvalidArgument},
	}
	for _, tc := range cases {
		_, err := clearReminderErr(c, tc.client, tc.id)
		harness.WantCode(t, tc.name, err, tc.want)
	}
	wantReminder(t, "live task after the failures", harness.All(t, c).Task(t, live.GetId()), at(0, 15, 0))
}
