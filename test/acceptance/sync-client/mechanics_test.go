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

package syncclient_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-14: two converged desktops left alone for 10 s both report 0 pending writes and neither
// sends a Push (no echo of pulled records); an edit afterwards still reaches the other desktop.
// The test clients poll far faster than the default ones, so they are left alone for the quiet
// window instead of 10 s (see quiet).
func TestAC14_OutboxDrainsAndStaysQuiet(t *testing.T) {
	t.Parallel()
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	harness.Add(t, a.Stack.Client(), me, "from A", nil)
	harness.Add(t, b.Stack.Client(), me, "from B", nil)
	pairAll(t, st, a, b)
	a.Start()
	b.Start()
	waitConverged(t, 10*time.Second, a, b)
	eventually(t, 10*time.Second, "both outboxes drain", func() bool {
		return a.Status().Pending == 0 && b.Status().Pending == 0 && allSent(t, a, b)
	})
	pushes := st.Calls("Push")
	if pushes == 0 {
		t.Fatal("fixture: no Push reached the worker")
	}

	time.Sleep(quiet)
	if n := st.Calls("Push"); n != pushes {
		t.Errorf("%d Pushes in %s with nobody editing, want none", n-pushes, quiet)
	}
	if pa, pb := a.Status().Pending, b.Status().Pending; pa != 0 || pb != 0 || !allSent(t, a, b) {
		t.Errorf("pending writes A %d, B %d after 10 s quiet, want 0", pa, pb)
	}
	id := harness.Add(t, a.Stack.Client(), me, "marker", nil).GetId()
	eventually(t, 5*time.Second, "B shows the marker", func() bool { return find(t, b, id) != nil })
}

// AC-15: on a paired desktop running with Watch open, a created task's records are on the worker
// within 2 s.
func TestAC15_PushFollowsLocalWrites(t *testing.T) {
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	d.Pair(t, st, setupCode(t, st))
	d.Start()
	eventually(t, 10*time.Second, "Watch is open and the first sync done", func() bool {
		return st.Calls("Watch") >= 1 && d.Status().LastSuccessMs != 0
	})

	id := harness.Add(t, d.Stack.Client(), me, "pushed", nil).GetId()
	took := eventually(t, 5*time.Second, "the worker has the task", func() bool { return workerHas(t, st, d, id) })
	if took > 2*time.Second {
		t.Errorf("the worker had the task's records after %s, want within 2 s", took)
	}
}

// AC-16: a desktop with more than 1000 pending writes totalling more than 4 MiB pushes all of them
// over several pushes, none refused, and the other desktop converges.
func TestAC16_LargeBacklogsAreSplit(t *testing.T) {
	t.Parallel() // CPU-heavy, no timing bounds
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	backlog(t, a, 80, 80, 60_000) // values under the worker's old 64 KiB limit as well as its current one
	for range 30 {
		if n, _ := outboxSize(t, a); n > 1000 {
			break
		}
		backlog(t, a, 25, 0, 0)
	}
	a.Pair(t, st, setupCode(t, st))
	if n, size := outboxSize(t, a); n <= 1000 || size <= 4<<20 {
		t.Fatalf("fixture: %d pending writes of %d bytes, want over 1000 and over 4 MiB", n, size)
	}

	if err := a.SyncOnce(); err != nil {
		t.Fatalf("A: SyncOnce: %v", err)
	}
	if n := st.Calls("Push"); n < 2 {
		t.Errorf("%d Pushes, want several", n)
	}
	if s := a.Status(); s.LastError != "" || s.Pending != 0 {
		t.Errorf("A's status after the sync: last error %q, %d pending, want none", s.LastError, s.Pending)
	}
	if n, _ := outboxSize(t, a); n != 0 {
		t.Errorf("%d writes still pending after the sync", n)
	}
	wantWorkerHoldsAll(t, st, a)

	b.Pair(t, st, pairingCode(t, st))
	syncUntilQuiet(t, b, a)
	wantConverged(t, a, b)
}

// AC-17: a task whose notes make its value the largest a group can encode to
// (domain.MaxGroupValue) shows the same notes on the other desktop; the worker accepts a value of
// exactly syncworker.MaxValueBytes and refuses one byte more with INVALID_ARGUMENT.
func TestAC17_LargeValuesSync(t *testing.T) {
	t.Run("a value at the domain maximum syncs", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
		id := harness.Add(t, a.Stack.Client(), me, "long notes", nil).GetId()
		notes := setMaxNotes(t, a, id)
		pairAll(t, st, a, b)
		syncUntilQuiet(t, a, b)
		if got := find(t, b, id).GetNotes(); got != notes {
			t.Errorf("B's notes have %d bytes, want A's %d", len(got), len(notes))
		}
		wantConverged(t, a, b)
	})

	t.Run("the worker accepts its value limit and refuses one byte more", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		c := rawClient(t, st)
		replica := newReplicaID()
		harness.SyncPush(t, c, taskRecord(newReplicaID(), domain.GroupNotes, replica, 0, bytes.Repeat([]byte("v"), syncworker.MaxValueBytes)))
		over := taskRecord(newReplicaID(), domain.GroupNotes, replica, 0, bytes.Repeat([]byte("v"), syncworker.MaxValueBytes+1))
		_, err := c.Push(context.Background(), connect.NewRequest(&syncv1.PushRequest{Records: []*syncv1.Record{over}}))
		harness.WantCode(t, "Push of the value limit + 1 byte", err, connect.CodeInvalidArgument)
	})
}

// AC-18: between valid records from A, the worker holds a record with a malformed value, one with
// a non-UUID replica and one with key ID 1; when B pulls, A's records are applied, the three are
// skipped, B's cursor is past all of them, status counts 3 skipped, and the log names each by
// entity, ID, group and replica, without its value.
func TestAC18_InvalidRecordsAreSkipped(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
	first := harness.Add(t, a.Stack.Client(), me, "before", nil).GetId()
	a.Pair(t, st, setupCode(t, st))
	if err := a.SyncOnce(); err != nil {
		t.Fatalf("A: SyncOnce: %v", err)
	}

	type bad struct {
		name   string
		record *syncv1.Record
		value  string
	}
	bads := []bad{
		{"malformed value", nil, `{"title":"MALFORMED-VALUE-MARKER`},
		{"non-UUID replica", nil, "NON-UUID-REPLICA-MARKER"},
		{"key ID 1", nil, "SEALED-VALUE-MARKER"},
	}
	bads[0].record = taskRecord(newReplicaID(), domain.GroupTitle, newReplicaID(), 0, []byte(bads[0].value))
	nonUUID := titleValue(t, bads[1].value)
	bads[1].record = taskRecord(newReplicaID(), domain.GroupTitle, "not-a-uuid", 0, nonUUID)
	sealed := titleValue(t, bads[2].value)
	bads[2].record = taskRecord(newReplicaID(), domain.GroupTitle, newReplicaID(), 1, sealed)
	raw := rawClient(t, st)
	for _, x := range bads {
		harness.SyncPush(t, raw, x.record)
	}
	second := harness.Add(t, a.Stack.Client(), me, "after", nil).GetId()
	if err := a.SyncOnce(); err != nil {
		t.Fatalf("A: SyncOnce: %v", err)
	}

	b.Pair(t, st, pairingCode(t, st))
	if err := b.SyncOnce(); err != nil {
		t.Fatalf("B: SyncOnce: %v", err)
	}
	for _, id := range []string{first, second} {
		if find(t, b, id) == nil {
			t.Errorf("B lacks A's task %s", id)
		}
	}
	_, head := workerRecords(t, st)
	s := b.Status()
	if s.Skipped != 3 {
		t.Errorf("B's status counts %d skipped records, want 3", s.Skipped)
	}
	if s.Cursor != int64(head) { //nolint:gosec // seqs are far below 2^63
		t.Errorf("B's cursor is %d, want past every record: %d", s.Cursor, head)
	}
	if stored := syncState(t, b).Progress; stored.Cursor != int64(head) || stored.Skipped != 3 { //nolint:gosec // seqs are far below 2^63
		t.Errorf("B stored cursor %d and %d skipped, want %d and 3", stored.Cursor, stored.Skipped, head)
	}

	logs := b.Logs()
	for _, x := range bads {
		r := x.record
		var line string
		for l := range strings.SplitSeq(logs, "\n") {
			if strings.Contains(l, r.GetEntityId()) {
				line = l
				break
			}
		}
		switch {
		case line == "":
			t.Errorf("%s: no log line names record %s", x.name, r.GetEntityId())
		case !strings.Contains(line, r.GetEntity()) || !strings.Contains(line, r.GetGroup()) || !strings.Contains(line, r.GetStamp().GetReplica()):
			t.Errorf("%s: the log line doesn't name the entity %q, group %q and replica %q: %s", x.name, r.GetEntity(), r.GetGroup(), r.GetStamp().GetReplica(), line)
		}
		if strings.Contains(logs, x.value) {
			t.Errorf("%s: the log holds the record's value", x.name)
		}
	}
}
