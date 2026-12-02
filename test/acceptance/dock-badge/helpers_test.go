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

package dockbadge_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
)

// Feature-specific helpers; the shared ones (Add, Complete, Undo, …) are in the harness.

// client is the client ID used by the tests.
const client = "client-a"

// pendingCount reads the current pending count with GetPendingCount.
func pendingCount(t *testing.T, c dayplanv1connect.PlannerServiceClient) int32 {
	t.Helper()
	res, err := c.GetPendingCount(context.Background(), connect.NewRequest(&dayplanv1.GetPendingCountRequest{}))
	if err != nil {
		t.Fatalf("GetPendingCount: %v", err)
	}
	return res.Msg.GetCount()
}

// countWatcher is an open WatchPendingCount stream.
type countWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchPendingCountResponse]
}

// watchCount opens a WatchPendingCount stream. The stream is bounded by a timeout, so a value
// that never arrives fails the test instead of hanging it.
func watchCount(t *testing.T, c dayplanv1connect.PlannerServiceClient) *countWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchPendingCount(ctx, connect.NewRequest(&dayplanv1.WatchPendingCountRequest{}))
	if err != nil {
		t.Fatalf("WatchPendingCount: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &countWatcher{stream: stream}
}

// next returns the next count on the stream.
func (w *countWatcher) next(t *testing.T, what string) int32 {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchPendingCount: no value %s: %v", what, w.stream.Err())
	}
	return w.stream.Msg().GetCount()
}
