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

package harness_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// A task added before a restart is still there afterwards, read through the new client, and an
// open Watch stream doesn't keep the old server from closing.
func TestStackRestartKeepsTheDatabase(t *testing.T) {
	stack := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	old := stack.Client()
	task := harness.Add(t, old, "client-a", "Task", nil)
	harness.Watch(t, old)

	c := stack.Restart(t)

	if c != stack.Client() {
		t.Error("Restart: the returned client is not Client()")
	}
	res, err := c.GetSnapshot(context.Background(), connect.NewRequest(&dayplanv1.GetSnapshotRequest{From: harness.Today, To: harness.Today}))
	if err != nil {
		t.Fatalf("Snapshot after restart: %v", err)
	}
	var found bool
	for _, got := range res.Msg.GetTasks() {
		if got.GetId() == task.GetId() && got.GetTitle() == "Task" {
			found = true
		}
	}
	if !found {
		t.Errorf("task %s missing after restart: %v", task.GetId(), res.Msg.GetTasks())
	}
}
