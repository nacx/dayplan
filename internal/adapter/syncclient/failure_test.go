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

package syncclient

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/core"
)

func TestBackoff(t *testing.T) {
	b := newBackoff(time.Second, 5*time.Minute)
	b.rand = func() float64 { return 0.5 } // no jitter
	var got []time.Duration
	for range 12 {
		got = append(got, b.delay())
	}
	want := []time.Duration{1, 2, 4, 8, 16, 32, 64, 128, 256, 300, 300, 300}
	for i := range want {
		if got[i] != want[i]*time.Second {
			t.Fatalf("delays = %v, want %v s", got, want)
		}
	}
	b.reset()
	if d := b.delay(); d != time.Second {
		t.Errorf("delay after reset = %v, want 1s", d)
	}
	for _, r := range []float64{0, 0.999999} {
		b := newBackoff(10*time.Second, time.Minute)
		b.rand = func() float64 { return r }
		if d := b.delay(); d < 8*time.Second || d > 12*time.Second {
			t.Errorf("delay with rand %v = %v, want within ±20%% of 10s", r, d)
		}
	}
}

// One record the worker refuses among 1000 is isolated and dropped; every other record is stored,
// and the refusal is reported (never the value) until a pass without one.
func TestPushIsolatesARefusedRecord(t *testing.T) {
	const bad = 617
	w := &fakeWorker{push: func(req *syncv1.PushRequest) error {
		for _, r := range req.GetRecords() {
			if strings.Contains(string(r.GetValue()), `"t617"`) {
				return connect.NewError(connect.CodeInvalidArgument, errors.New("record 617 is invalid"))
			}
		}
		return nil
	}}
	p := serve(t, w)
	store := pairedStore(p)
	for i := range 1000 {
		store.add(titleWrite(testReplica, i))
	}
	var logs bytes.Buffer
	c := New(&fakeReplica{}, store, WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err := c.SyncOnce(context.Background()); err != nil {
		t.Fatalf("SyncOnce: %v", err)
	}
	if n := len(w.stored()); n != 999 {
		t.Errorf("worker stored %d records, want 999", n)
	}
	if n := len(store.pending()); n != 0 {
		t.Errorf("%d writes pending, want none (the refused one is dropped)", n)
	}
	st := c.Status()
	if st.Skipped != 1 || !strings.Contains(st.LastError, titleWrite(testReplica, bad).ID) || st.State != StateOffline {
		t.Errorf("Status = %+v, want 1 skipped, offline, and the refused register named", st)
	}
	if out := logs.String(); !strings.Contains(out, "refused a record") || strings.Contains(out, `"t617"`) {
		t.Errorf("logs = %q", out)
	}
	if err := c.SyncOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if st := c.Status(); st.State != StateSyncing || st.LastError != "" {
		t.Errorf("Status after a clean pass = %+v", st)
	}
}

// A rejected token parks the client: status says not authorized, and no more requests are made
// until the device pairs again.
func TestLoopParksWhenUnauthorized(t *testing.T) {
	w := &fakeWorker{push: func(*syncv1.PushRequest) error {
		return connect.NewError(connect.CodeUnauthenticated, nil)
	}}
	p := serve(t, w)
	store := pairedStore(p)
	store.add(titleWrite(testReplica, 1))
	c := startClient(t, &fakeReplica{}, store)
	eventually(t, "not authorized", func() bool { return c.Status().State == StateUnauthorized })
	time.Sleep(5 * fastPoll)
	pushes, pulls, watches := w.counts()
	store.add(titleWrite(testReplica, 2))
	time.Sleep(10 * fastPoll)
	if p2, l2, w2 := w.counts(); p2 != pushes || l2 != pulls || w2 != watches {
		t.Errorf("requests while not authorized: %d→%d pushes, %d→%d pulls, %d→%d watches", pushes, p2, pulls, l2, watches, w2)
	}
	w.mu.Lock()
	w.push = nil
	w.mu.Unlock()
	store.mu.Lock()
	store.st = core.SyncState{Paired: true, Pairing: core.Pairing{DeviceID: "dev-2", Token: "t2", Fingerprint: p.Fingerprint, URLs: p.URLs}}
	store.mu.Unlock()
	eventually(t, "the pending writes after pairing again", func() bool { return len(store.pending()) == 0 && len(w.stored()) == 2 })
}

// silentWorker opens Watch streams that never send anything.
type silentWorker struct{ fakeWorker }

func (w *silentWorker) Watch(ctx context.Context, _ *connect.Request[syncv1.WatchRequest], _ *connect.ServerStream[syncv1.WatchResponse]) error {
	w.mu.Lock()
	w.watches++
	w.mu.Unlock()
	<-ctx.Done()
	return nil
}

// A Watch stream that stays silent past the watchdog is reopened.
func TestWatchdogReopensASilentStream(t *testing.T) {
	w := &silentWorker{}
	store := pairedStore(serveHandler(t, w))
	startClient(t, &fakeReplica{}, store, WithWatchdog(30*time.Millisecond))
	eventually(t, "Watch reopened by the watchdog", func() bool {
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.watches >= 3
	})
}

// One outage is one failure streak, however each attempt's connection failed; another kind of
// failure starts recording again.
func TestSameFailure(t *testing.T) {
	for _, tt := range []struct {
		last, msg string
		same      bool
	}{
		{"worker unreachable: unexpected EOF", "worker unreachable: unexpected EOF", true},
		{"worker unreachable: unexpected EOF", "worker unreachable: read: connection reset by peer", true},
		{"worker unreachable: dial tcp: connection refused", "Internal: boom", false},
		{"Internal: boom", "Internal: bang", false},
		{"Internal: boom", "Internal: boom", true},
	} {
		if got := sameFailure(tt.last, tt.msg); got != tt.same {
			t.Errorf("sameFailure(%q, %q) = %v, want %v", tt.last, tt.msg, got, tt.same)
		}
	}
}
