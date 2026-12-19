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

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/core"
)

// pairedStore returns a store paired with p.
func pairedStore(p core.Pairing) *fakeStore {
	return &fakeStore{st: core.SyncState{Paired: true, Pairing: p}}
}

// Pulled writes are applied grouped by the replica that wrote them, in first-seen order.
func TestPullGroupsByReplica(t *testing.T) {
	w := &fakeWorker{}
	for i, r := range []string{otherA, otherB, otherA, testReplica, otherB} {
		w.records = append(w.records, seal(titleWrite(r, i)))
		w.records[i].Seq = uint64(i + 1)
	}
	p := serve(t, w)
	replica := &fakeReplica{}
	store := pairedStore(p)
	if err := New(replica, store).SyncOnce(context.Background()); err != nil {
		t.Fatalf("SyncOnce: %v", err)
	}
	var got []string
	for _, b := range replica.applied() {
		got = append(got, b.Source+":"+strings.Repeat("w", len(b.Writes)))
	}
	want := []string{otherA + ":ww", otherB + ":ww", testReplica + ":w"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("batches = %v, want %v", got, want)
	}
	if c := store.st.Progress.Cursor; c != 5 {
		t.Errorf("cursor = %d, want 5", c)
	}
}

// Invalid records are skipped one by one (logged without their value); the rest of the page is
// applied and the cursor moves past them.
func TestPullSkipsInvalidRecords(t *testing.T) {
	malformed := seal(titleWrite(otherA, 2))
	malformed.Value = []byte(`{"title":"","secret":"do-not-log"}`)
	foreign := seal(titleWrite(otherA, 3))
	foreign.Stamp.Replica = "not-a-uuid"
	encrypted := seal(titleWrite(otherA, 4))
	encrypted.KeyId = 1
	w := &fakeWorker{records: []*syncv1.Record{seal(titleWrite(otherA, 1)), malformed, foreign, encrypted, seal(titleWrite(otherA, 5))}}
	for i, r := range w.records {
		r.Seq = uint64(i + 1)
	}
	p := serve(t, w)
	replica := &fakeReplica{}
	store := pairedStore(p)
	var logs bytes.Buffer
	c := New(replica, store, WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err := c.SyncOnce(context.Background()); err != nil {
		t.Fatalf("SyncOnce: %v", err)
	}
	applied := 0
	for _, b := range replica.applied() {
		applied += len(b.Writes)
	}
	if applied != 2 {
		t.Errorf("applied %d writes, want the 2 valid ones", applied)
	}
	if pr := store.st.Progress; pr.Cursor != 5 || pr.Skipped != 3 {
		t.Errorf("progress = %+v, want cursor 5 and 3 skipped", pr)
	}
	if out := logs.String(); strings.Count(out, "sync skipped a record") != 3 || strings.Contains(out, "do-not-log") {
		t.Errorf("logs = %q: want 3 skips, no values", out)
	}
	if st := c.Status(); st.Skipped != 3 || st.Cursor != 5 || st.State != StateSyncing || st.LastSuccessMs == 0 {
		t.Errorf("Status = %+v", st)
	}
}

// Pages are pulled until the worker has no more, and the cursor is saved after each.
func TestPullPagesAndSavesCursor(t *testing.T) {
	w := &fakeWorker{}
	for i := range 7 {
		w.records = append(w.records, seal(titleWrite(otherA, i)))
		w.records[i].Seq = uint64(i + 1)
	}
	p := serve(t, w)
	store := pairedStore(p)
	if err := New(&fakeReplica{}, store, WithPageSize(3)).SyncOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	var cursors []int64
	for _, pr := range store.saved {
		cursors = append(cursors, pr.Cursor)
	}
	if len(w.pulls) != 3 || len(cursors) < 3 || cursors[0] != 3 || cursors[1] != 6 || cursors[2] != 7 {
		t.Errorf("%d pulls, saved cursors %v; want 3 pulls and 3, 6, 7", len(w.pulls), cursors)
	}
}

// A store failure while applying leaves the cursor where it was and fails the pass.
func TestPullKeepsCursorOnApplyFailure(t *testing.T) {
	w := &fakeWorker{records: []*syncv1.Record{seal(titleWrite(otherA, 1))}}
	w.records[0].Seq = 1
	p := serve(t, w)
	store := pairedStore(p)
	replica := &fakeReplica{fail: errors.New("disk full")}
	err := New(replica, store).SyncOnce(context.Background())
	if err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("SyncOnce = %v, want the apply failure", err)
	}
	if pr := store.st.Progress; pr.Cursor != 0 || pr.LastError == "" {
		t.Errorf("progress = %+v, want cursor 0 and the error recorded", pr)
	}
}

// A worker head below the cursor (a worker restored from an older copy) resets the cursor, so
// everything is pulled again.
func TestHeadBelowCursorResets(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	store := pairedStore(p)
	store.st.Progress.Cursor = 50
	store.add(titleWrite(testReplica, 1))
	if err := New(&fakeReplica{}, store).SyncOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(w.pulls) == 0 || w.pulls[0].GetAfterSeq() != 0 {
		t.Errorf("pulls = %v, want the first after seq 0", w.pulls)
	}
	if c := store.st.Progress.Cursor; c != 1 {
		t.Errorf("cursor = %d, want 1", c)
	}
}

func TestSyncOnceStates(t *testing.T) {
	if err := New(&fakeReplica{}, &fakeStore{}).SyncOnce(context.Background()); !errors.Is(err, ErrNotPaired) {
		t.Errorf("SyncOnce unpaired = %v, want ErrNotPaired", err)
	}
	store := pairedStore(core.Pairing{DeviceID: "d", URLs: []string{"https://127.0.0.1:1"}})
	store.st.Progress.Unauthorized = true
	if err := New(&fakeReplica{}, store).SyncOnce(context.Background()); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("SyncOnce unauthorized = %v, want ErrUnauthorized", err)
	}
	if st := New(&fakeReplica{}, &fakeStore{}).Status(); st.State != StateUnpaired {
		t.Errorf("Status unpaired = %+v", st)
	}
}

// An unreachable worker fails the pass, and the error is recorded once per streak.
func TestSyncOnceRecordsFailureOnce(t *testing.T) {
	store := pairedStore(core.Pairing{DeviceID: "d", Token: "t", Fingerprint: strings.Repeat("0", 64), URLs: []string{"https://127.0.0.1:1"}})
	c := New(&fakeReplica{}, store)
	for range 3 {
		if err := c.SyncOnce(context.Background()); err == nil {
			t.Fatal("SyncOnce against nothing succeeded")
		}
	}
	if len(store.saved) != 1 || !strings.HasPrefix(store.saved[0].LastError, "worker unreachable") {
		t.Errorf("saved %+v, want one record of the failure", store.saved)
	}
	if st := c.Status(); st.State != StateOffline || st.LastErrorMs == 0 {
		t.Errorf("Status = %+v, want offline", st)
	}
}
