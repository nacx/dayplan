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

package syncservice_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// heartbeat is the Watch heartbeat the tests run with, standing in for the 30 s default.
const heartbeat = 20 * time.Millisecond

// recvUntil receives Watch messages until one satisfies done and returns it.
func recvUntil(t *testing.T, s *connect.ServerStreamForClient[syncv1.WatchResponse], done func(*syncv1.WatchResponse) bool) *syncv1.WatchResponse {
	t.Helper()
	for {
		if m := harness.SyncRecv(t, s); done(m) {
			return m
		}
	}
}

// AC-14: Watch opens with the current head, then sends the new head when another device pushes;
// no message carries records.
func TestAC14_WatchSignalsWaitingRecords(t *testing.T) {
	// The default heartbeat (30 s) is never reached here: every message is news.
	st := harness.NewSyncStack(t)
	_, tokA := st.Register(t, "laptop")
	_, tokB := st.Register(t, "phone")
	laptop, phone := st.Client(tokA), st.Client(tokB)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	empty := harness.SyncWatch(ctx, t, phone)
	if m := harness.SyncRecv(t, empty); m.GetHeadSeq() != 0 || m.GetHeartbeat() {
		t.Errorf("opening message on an empty worker = head %d, heartbeat %v; want 0, false", m.GetHeadSeq(), m.GetHeartbeat())
	}

	head := harness.SyncPush(t, laptop, rec("t1", "title", wall, 0, "replica-a", "a"), rec("t2", "title", wall, 0, "replica-a", "b"))
	w := harness.SyncWatch(ctx, t, phone)
	if m := harness.SyncRecv(t, w); m.GetHeadSeq() != head || m.GetHeartbeat() {
		t.Errorf("opening message = head %d, heartbeat %v; want %d, false", m.GetHeadSeq(), m.GetHeartbeat(), head)
	}

	harness.SyncPush(t, laptop, rec("t3", "title", wall, 0, "replica-a", "c"))
	last := harness.SyncPush(t, laptop, rec("t4", "title", wall, 0, "replica-a", "d"))
	for name, s := range map[string]*connect.ServerStreamForClient[syncv1.WatchResponse]{"Watch opened empty": empty, "Watch": w} {
		prev := uint64(0)
		recvUntil(t, s, func(m *syncv1.WatchResponse) bool {
			if m.GetHeartbeat() {
				t.Errorf("%s: heartbeat before the default interval", name)
			}
			if m.GetHeadSeq() < prev || m.GetHeadSeq() > last {
				t.Errorf("%s: head %d after %d, want increasing up to %d", name, m.GetHeadSeq(), prev, last)
			}
			prev = m.GetHeadSeq()
			return m.GetHeadSeq() == last
		})
	}
}

// AC-15: an open Watch with no new records delivers heartbeats carrying the current head.
func TestAC15_WatchHeartbeats(t *testing.T) {
	if syncworker.DefaultHeartbeat != 30*time.Second {
		t.Errorf("DefaultHeartbeat = %s, want 30s", syncworker.DefaultHeartbeat)
	}
	st, c := relay(t, syncworker.WithHeartbeat(heartbeat))
	head := harness.SyncPush(t, c, rec("t1", "title", wall, 0, "replica-a", "a"))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, token := st.Register(t, "phone")
	w := harness.SyncWatch(ctx, t, st.Client(token))
	harness.SyncRecv(t, w)

	if m := recvUntil(t, w, (*syncv1.WatchResponse).GetHeartbeat); m.GetHeadSeq() != head {
		t.Errorf("heartbeat head = %d, want %d", m.GetHeadSeq(), head)
	}

	// After a push, heartbeats carry the new head.
	next := harness.SyncPush(t, c, rec("t2", "title", wall, 0, "replica-a", "b"))
	recvUntil(t, w, func(m *syncv1.WatchResponse) bool { return m.GetHeartbeat() && m.GetHeadSeq() == next })
}
