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
	"bytes"
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: Push stores records and Pull returns them byte-exact, in push order, each with a seq.
func TestAC1_PushStoresAndPullReturnsRecordsByteExact(t *testing.T) {
	_, c := relay(t)
	every := make([]byte, 256)
	for i := range every {
		every[i] = byte(i)
	}
	records := []*syncv1.Record{
		{
			Entity: "task", EntityId: "t1", Group: "title", Stamp: harness.SyncStamp(wall, 0, "replica-a"),
			SchemaVersion: 1, KeyId: 0, Value: []byte(`{"title":"Buy milk"}`),
		},
		{
			Entity: "task", EntityId: "t1", Group: "notes", Stamp: harness.SyncStamp(wall+1, 3, "replica-b"),
			SchemaVersion: 2, KeyId: 7, Value: every,
		},
		{
			Entity: "link", EntityId: "t1|t2", Group: "alive", Stamp: harness.SyncStamp(domain.MaxStampWall, math.MaxUint32, "replica-c"),
			SchemaVersion: math.MaxInt32, KeyId: math.MaxUint32, Value: []byte{0x00, 0xff, 0xfe, 0x00, 0x80},
		},
		{
			Entity: "task", EntityId: "t2", Group: "status", Stamp: harness.SyncStamp(1, 0, "replica-a"),
			SchemaVersion: 1, KeyId: 0,
		},
		{
			Entity: "reminder", EntityId: "r1", Group: "at", Stamp: harness.SyncStamp(wall, 1, "replica-a"),
			SchemaVersion: 3, KeyId: 1, Value: bytes.Repeat([]byte{0xa5}, syncworker.MaxValueBytes),
		},
	}
	head := harness.SyncPush(t, c, records...)

	got, next := harness.SyncPullAll(t, c, 0, 0)
	wantRecords(t, "Pull(0)", got, records)
	wantIncreasing(t, "Pull(0)", got, 0)
	if len(got) == len(records) {
		if last := got[len(got)-1].GetSeq(); head != last {
			t.Errorf("Push head_seq = %d, want the highest seq %d", head, last)
		}
	}
	if next != head {
		t.Errorf("Pull next_seq = %d, want head %d", next, head)
	}
}

// AC-2: pushing a stored record again (same register and stamp), even with another value or key
// ID, is skipped: no new seq, the same head, the original record kept.
func TestAC2_DuplicatePushIsSkipped(t *testing.T) {
	_, c := relay(t)
	orig := rec("t1", "title", wall, 2, "replica-a", "original")
	head := harness.SyncPush(t, c, orig, rec("t2", "title", wall, 0, "replica-a", "other"))
	before, _ := harness.SyncPullAll(t, c, 0, 0)

	changed := proto.CloneOf(orig)
	changed.Value = []byte("changed")
	changed.KeyId = 9
	changed.SchemaVersion = 2
	for _, tc := range []struct {
		name string
		r    *syncv1.Record
	}{
		{"identical", orig},
		{"different value, key ID and schema version", changed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := harness.SyncPush(t, c, tc.r); got != head {
				t.Errorf("Push head_seq = %d, want unchanged %d", got, head)
			}
			after, _ := harness.SyncPullAll(t, c, 0, 0)
			wantSameState(t, "Pull(0) after the duplicate", after, before)
		})
	}
}

// AC-3: a newer write replaces its register's record, with a seq above every earlier one.
func TestAC3_ANewerWriteReplacesTheRegistersRecord(t *testing.T) {
	stored := harness.SyncStamp(wall, 5, "replica-m")
	for _, tc := range []struct {
		name  string
		stamp *syncv1.Stamp
	}{
		{"later wall", harness.SyncStamp(wall+1, 0, "replica-a")},
		{"same wall, higher counter", harness.SyncStamp(wall, 6, "replica-a")},
		{"same wall and counter, higher replica", harness.SyncStamp(wall, 5, "replica-z")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, c := relay(t)
			other := rec("t2", "title", wall, 0, "replica-a", "other")
			before := harness.SyncPush(t, c, harness.SyncRecord("task", "t1", "title", stored, []byte("old")), other)

			newer := harness.SyncRecord("task", "t1", "title", tc.stamp, []byte("new"))
			head := harness.SyncPush(t, c, newer)
			if head <= before {
				t.Errorf("Push head_seq = %d, want above %d", head, before)
			}

			got, _ := harness.SyncPullAll(t, c, 0, 0)
			regs := byRegister(t, "Pull(0)", got)
			r := regs[registerOf(newer)]
			if r == nil {
				t.Fatalf("Pull(0) has no record for t1/title")
			}
			wantRecords(t, "t1/title", []*syncv1.Record{r}, []*syncv1.Record{newer})
			if r.GetSeq() <= before || r.GetSeq() != head {
				t.Errorf("newer record seq = %d, want head %d, above every earlier seq (%d)", r.GetSeq(), head, before)
			}
			if regs[registerOf(other)] == nil || len(got) != 2 {
				t.Errorf("Pull(0) = %d records, want the newer t1/title and t2/title", len(got))
			}
		})
	}
}

// AC-4: an older write is acknowledged but not stored.
func TestAC4_AnOlderWriteIsAcknowledgedButNotStored(t *testing.T) {
	stored := harness.SyncStamp(wall, 5, "replica-m")
	for _, tc := range []struct {
		name  string
		stamp *syncv1.Stamp
	}{
		{"lower wall", harness.SyncStamp(wall-1, 9, "replica-z")},
		{"same wall, lower counter", harness.SyncStamp(wall, 4, "replica-z")},
		{"same wall and counter, lower replica", harness.SyncStamp(wall, 5, "replica-a")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, c := relay(t)
			head := harness.SyncPush(t, c, harness.SyncRecord("task", "t1", "title", stored, []byte("newer")))
			before, _ := harness.SyncPullAll(t, c, 0, 0)

			if got := harness.SyncPush(t, c, harness.SyncRecord("task", "t1", "title", tc.stamp, []byte("older"))); got != head {
				t.Errorf("Push head_seq = %d, want unchanged %d", got, head)
			}
			after, _ := harness.SyncPullAll(t, c, 0, 0)
			wantSameState(t, "Pull(0) after the older write", after, before)
		})
	}
}

// AC-5: after several replicas wrote several registers in any order, a new device pulling from 0
// gets exactly one record per register: the one with the newest stamp.
func TestAC5_CompactionBootstrapsCurrentState(t *testing.T) {
	st, c := relay(t)
	rng := rand.New(rand.NewPCG(5, 5))
	replicas := []string{"replica-a", "replica-b", "replica-c"}
	newest := map[register]*syncv1.Record{}
	var writes []*syncv1.Record
	for e, entity := range []string{"task", "link"} {
		for i := range 3 {
			for _, group := range []string{"title", "status"} {
				seen := map[domain.Stamp]bool{}
				for w := range 6 {
					s := harness.SyncStamp(wall+rng.Int64N(3), rng.Uint32N(3), replicas[rng.IntN(len(replicas))])
					r := harness.SyncRecord(entity, fmt.Sprintf("%s-%d", entity, i), group, s, fmt.Appendf(nil, "%d-%d-%d", e, i, w))
					if seen[stampOf(r)] {
						continue // stamps never tie; a repeat would be a duplicate
					}
					seen[stampOf(r)] = true
					writes = append(writes, r)
					if n := newest[registerOf(r)]; n == nil || stampOf(r).Compare(stampOf(n)) > 0 {
						newest[registerOf(r)] = r
					}
				}
			}
		}
	}
	rng.Shuffle(len(writes), func(i, j int) { writes[i], writes[j] = writes[j], writes[i] })
	for len(writes) > 0 {
		n := min(1+rng.IntN(4), len(writes))
		harness.SyncPush(t, c, writes[:n]...)
		writes = writes[n:]
	}

	_, token := st.Register(t, "new phone")
	got, _ := harness.SyncPullAll(t, st.Client(token), 0, 2)
	regs := byRegister(t, "Pull from 0", got)
	if len(regs) != len(newest) {
		t.Errorf("Pull from 0 = %d registers, want %d", len(regs), len(newest))
	}
	for k, want := range newest {
		r := regs[k]
		if r == nil {
			t.Errorf("register %v missing", k)
			continue
		}
		wantRecords(t, fmt.Sprint(k), []*syncv1.Record{r}, []*syncv1.Record{want})
	}
}

// AC-6: Pull pages by cursor: page size 0 means 500 and above 1000 is clamped to 1000; every
// record appears once, in seq order, and the last page has more = false.
func TestAC6_CursorPagination(t *testing.T) {
	_, c := relay(t)
	const total = 1200
	var all []*syncv1.Record
	for i := range total {
		all = append(all, rec(fmt.Sprintf("t%04d", i), "title", wall, 0, "replica-a", "v"))
	}
	for i := 0; i < total; i += 400 {
		harness.SyncPush(t, c, all[i:i+400]...)
	}

	t.Run("page size 0, then 5000", func(t *testing.T) {
		first := harness.SyncPull(t, c, 0, 0)
		if len(first.GetRecords()) != syncworker.DefaultPullLimit || !first.GetMore() {
			t.Fatalf("Pull(0, 0) = %d records, more %v; want 500, more true", len(first.GetRecords()), first.GetMore())
		}
		got := first.GetRecords()
		next := first.GetNextSeq()
		if last := got[len(got)-1].GetSeq(); next != last {
			t.Errorf("next_seq = %d, want the last record's seq %d", next, last)
		}
		for {
			page := harness.SyncPull(t, c, next, 5000)
			if n := len(page.GetRecords()); n > syncworker.MaxPullLimit || n == 0 {
				t.Fatalf("Pull(%d, 5000) = %d records, want 1..1000", next, n)
			}
			got = append(got, page.GetRecords()...)
			next = page.GetNextSeq()
			if !page.GetMore() {
				break
			}
		}
		wantRecords(t, "pages", got, all)
		wantIncreasing(t, "pages", got, 0)
	})

	t.Run("page size 5000 is clamped to 1000", func(t *testing.T) {
		first := harness.SyncPull(t, c, 0, 5000)
		if len(first.GetRecords()) != syncworker.MaxPullLimit || !first.GetMore() {
			t.Fatalf("Pull(0, 5000) = %d records, more %v; want 1000, more true", len(first.GetRecords()), first.GetMore())
		}
		rest := harness.SyncPull(t, c, first.GetNextSeq(), 5000)
		if len(rest.GetRecords()) != total-syncworker.MaxPullLimit || rest.GetMore() {
			t.Fatalf("second page = %d records, more %v; want 200, more false", len(rest.GetRecords()), rest.GetMore())
		}
		got := append(first.GetRecords(), rest.GetRecords()...)
		wantRecords(t, "pages", got, all)
		wantIncreasing(t, "pages", got, 0)
	})

	t.Run("a negative page size is invalid", func(t *testing.T) {
		_, err := c.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{PageSize: -1}))
		harness.WantCode(t, "Pull(0, -1)", err, connect.CodeInvalidArgument)
	})
}

// AC-7: pulling at or past the head returns nothing, next_seq = after_seq and more = false.
func TestAC7_PullPastTheHead(t *testing.T) {
	_, c := relay(t)
	wantEmpty := func(t *testing.T, after uint64) {
		t.Helper()
		page := harness.SyncPull(t, c, after, 0)
		if len(page.GetRecords()) != 0 || page.GetNextSeq() != after || page.GetMore() {
			t.Errorf("Pull(%d) = %d records, next_seq %d, more %v; want none, %d, false",
				after, len(page.GetRecords()), page.GetNextSeq(), page.GetMore(), after)
		}
	}
	t.Run("empty worker", func(t *testing.T) { wantEmpty(t, 0) })

	head := harness.SyncPush(t, c, rec("t1", "title", wall, 0, "replica-a", "a"), rec("t2", "title", wall, 0, "replica-a", "b"))
	t.Run("at the head", func(t *testing.T) { wantEmpty(t, head) })
	t.Run("past the head", func(t *testing.T) { wantEmpty(t, head+1000) })
}

// AC-8: a register's newer record is pulled by a device whose cursor is past its old record.
func TestAC8_AReplacedRecordMovesPastExistingCursors(t *testing.T) {
	st, c := relay(t)
	harness.SyncPush(t, c, rec("t1", "title", wall, 0, "replica-a", "old"), rec("t2", "title", wall, 0, "replica-a", "other"))
	_, token := st.Register(t, "phone")
	phone := st.Client(token)
	_, cursor := harness.SyncPullAll(t, phone, 0, 0)

	newer := rec("t1", "title", wall+1, 0, "replica-b", "new")
	harness.SyncPush(t, c, newer)

	got, _ := harness.SyncPullAll(t, phone, cursor, 0)
	wantRecords(t, "Pull from the cursor", got, []*syncv1.Record{newer})
	wantIncreasing(t, "Pull from the cursor", got, cursor)
}

// AC-9: a device pulling from its next_seq while others push concurrently receives every record
// stored at the end.
func TestAC9_ConcurrentPushesNeverHideRecordsFromACursor(t *testing.T) {
	st, _ := relay(t)
	const pushers, pushes, perPush = 4, 15, 5
	var wg sync.WaitGroup
	var finished atomic.Bool
	errs := make(chan error, pushers)
	for p := range pushers {
		_, token := st.Register(t, fmt.Sprintf("device %d", p))
		c := st.Client(token)
		wg.Go(func() {
			for i := range pushes {
				var rs []*syncv1.Record
				for j := range perPush {
					rs = append(rs, rec(fmt.Sprintf("p%d-%d-%d", p, i, j), "title", wall, 0, fmt.Sprintf("replica-%d", p), "v"))
				}
				if _, err := c.Push(context.Background(), connect.NewRequest(&syncv1.PushRequest{Records: rs})); err != nil {
					errs <- err
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		finished.Store(true)
	}()

	_, token := st.Register(t, "reader")
	reader := st.Client(token)
	seen := map[register]*syncv1.Record{}
	var cursor uint64
	pull := func() bool {
		page := harness.SyncPull(t, reader, cursor, 7)
		wantIncreasing(t, "page", page.GetRecords(), cursor)
		for _, r := range page.GetRecords() {
			seen[registerOf(r)] = r
		}
		cursor = page.GetNextSeq()
		return page.GetMore()
	}
	for !finished.Load() {
		pull()
	}
	for pull() {
	}
	close(errs)
	for err := range errs {
		t.Fatalf("Push: %v", err)
	}

	final, _ := harness.SyncPullAll(t, reader, 0, 0)
	if len(final) != pushers*pushes*perPush {
		t.Errorf("stored %d records, want %d", len(final), pushers*pushes*perPush)
	}
	for _, r := range final {
		if got := seen[registerOf(r)]; got == nil || !proto.Equal(got, r) {
			t.Errorf("the cursor missed %s", show(r))
		}
	}
}

// AC-10: records of entities and groups no app knows are stored, compacted and pulled like any
// other.
func TestAC10_UnknownEntitiesAndGroupsAreRelayed(t *testing.T) {
	_, c := relay(t)
	old := harness.SyncRecord("gizmo", "g1", "sparkle", harness.SyncStamp(wall, 0, "replica-a"), []byte("old"))
	newer := harness.SyncRecord("gizmo", "g1", "sparkle", harness.SyncStamp(wall, 1, "replica-a"), []byte("new"))
	other := harness.SyncRecord("future/kind-v9", "x", "aura", harness.SyncStamp(wall, 0, "replica-b"), []byte{0xde, 0xad})
	harness.SyncPush(t, c, old, other)
	harness.SyncPush(t, c, newer)

	got, _ := harness.SyncPullAll(t, c, 0, 0)
	wantRecords(t, "Pull(0)", got, []*syncv1.Record{other, newer})
}

// AC-11: one invalid record rejects the whole Push with INVALID_ARGUMENT and nothing is stored.
func TestAC11_InvalidRecordsRejectTheWholePush(t *testing.T) {
	_, c := relay(t)
	long := strings.Repeat("x", syncworker.MaxNameBytes+1)
	cases := []struct {
		name string
		mut  func(r *syncv1.Record)
	}{
		{"empty entity", func(r *syncv1.Record) { r.Entity = "" }},
		{"empty entity_id", func(r *syncv1.Record) { r.EntityId = "" }},
		{"empty group", func(r *syncv1.Record) { r.Group = "" }},
		{"empty replica", func(r *syncv1.Record) { r.Stamp.Replica = "" }},
		{"no stamp", func(r *syncv1.Record) { r.Stamp = nil }},
		{"entity over 256 bytes", func(r *syncv1.Record) { r.Entity = long }},
		{"entity_id over 256 bytes", func(r *syncv1.Record) { r.EntityId = long }},
		{"entity_id over 256 bytes in 129 characters", func(r *syncv1.Record) { r.EntityId = strings.Repeat("é", 129) }},
		{"group over 256 bytes", func(r *syncv1.Record) { r.Group = long }},
		{"replica over 256 bytes", func(r *syncv1.Record) { r.Stamp.Replica = long }},
		{"wall 0", func(r *syncv1.Record) { r.Stamp.WallMs = 0 }},
		{"negative wall", func(r *syncv1.Record) { r.Stamp.WallMs = -1 }},
		{"wall above MaxStampWall", func(r *syncv1.Record) { r.Stamp.WallMs = domain.MaxStampWall + 1 }},
		{"schema version 0", func(r *syncv1.Record) { r.SchemaVersion = 0 }},
		{"negative schema version", func(r *syncv1.Record) { r.SchemaVersion = -1 }},
		{"value over the maximum", func(r *syncv1.Record) { r.Value = make([]byte, syncworker.MaxValueBytes+1) }},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bad := rec(fmt.Sprintf("bad-%d", i), "title", wall, 0, "replica-a", "bad")
			tc.mut(bad)
			_, err := c.Push(context.Background(), connect.NewRequest(&syncv1.PushRequest{Records: []*syncv1.Record{
				rec(fmt.Sprintf("before-%d", i), "title", wall, 0, "replica-a", "valid"),
				bad,
				rec(fmt.Sprintf("after-%d", i), "title", wall, 0, "replica-a", "valid"),
			}}))
			harness.WantCode(t, "Push", err, connect.CodeInvalidArgument)
		})
	}
	t.Run("nothing stored", func(t *testing.T) {
		if got, _ := harness.SyncPullAll(t, c, 0, 0); len(got) != 0 {
			t.Errorf("Pull(0) = %d records after rejected pushes, want none", len(got))
		}
	})
	t.Run("at the limits is valid", func(t *testing.T) {
		limit := strings.Repeat("y", syncworker.MaxNameBytes)
		rs := []*syncv1.Record{
			harness.SyncRecord(limit, limit, limit, harness.SyncStamp(domain.MaxStampWall, 0, limit), make([]byte, syncworker.MaxValueBytes)),
			harness.SyncRecord("task", strings.Repeat("é", 128), "title", harness.SyncStamp(1, 0, "replica-a"), []byte("v")),
		}
		harness.SyncPush(t, c, rs...)
		got, _ := harness.SyncPullAll(t, c, 0, 0)
		wantRecords(t, "Pull(0)", got, rs)
	})
}

// AC-12: a Push of no records, of 1001 records, or over 4 MiB fails INVALID_ARGUMENT and stores
// nothing (over 8 MiB the transport refuses it: RESOURCE_EXHAUSTED); 1000 records succeed.
func TestAC12_PushSizeLimits(t *testing.T) {
	_, c := relay(t)
	records := func(n, valueSize int, prefix string) []*syncv1.Record {
		rs := make([]*syncv1.Record, n)
		for i := range rs {
			rs[i] = harness.SyncRecord("task", fmt.Sprintf("%s-%d", prefix, i), "notes", harness.SyncStamp(wall, 0, "replica-a"), make([]byte, valueSize))
		}
		return rs
	}
	push := func(rs []*syncv1.Record) error {
		_, err := c.Push(context.Background(), connect.NewRequest(&syncv1.PushRequest{Records: rs}))
		return err
	}
	sized := func(t *testing.T, rs []*syncv1.Record, lo, hi int) []*syncv1.Record {
		t.Helper()
		if n := proto.Size(&syncv1.PushRequest{Records: rs}); n <= lo || n > hi {
			t.Fatalf("fixture: request is %d bytes, want in (%d, %d]", n, lo, hi)
		}
		return rs
	}

	t.Run("no records", func(t *testing.T) {
		harness.WantCode(t, "Push of 0 records", push(nil), connect.CodeInvalidArgument)
	})
	t.Run("1001 records", func(t *testing.T) {
		harness.WantCode(t, "Push of 1001 records", push(records(syncworker.MaxPushRecords+1, 1, "many")), connect.CodeInvalidArgument)
	})
	t.Run("over 4 MiB", func(t *testing.T) {
		rs := sized(t, records(8, syncworker.MaxValueBytes, "big"), syncworker.MaxPushBytes, syncworker.MaxReadBytes)
		harness.WantCode(t, "Push over 4 MiB", push(rs), connect.CodeInvalidArgument)
	})
	t.Run("over 8 MiB", func(t *testing.T) {
		rs := sized(t, records(17, syncworker.MaxValueBytes, "huge"), syncworker.MaxReadBytes, math.MaxInt)
		harness.WantCode(t, "Push over 8 MiB", push(rs), connect.CodeResourceExhausted)
	})
	t.Run("nothing stored", func(t *testing.T) {
		if got, _ := harness.SyncPullAll(t, c, 0, 0); len(got) != 0 {
			t.Errorf("Pull(0) = %d records after rejected pushes, want none", len(got))
		}
	})
	t.Run("just under 4 MiB", func(t *testing.T) {
		rs := sized(t, records(6, syncworker.MaxValueBytes, "fits"), 0, syncworker.MaxPushBytes)
		harness.SyncPush(t, c, rs...)
	})
	t.Run("exactly 1000 records", func(t *testing.T) {
		rs := records(syncworker.MaxPushRecords, 1, "thousand")
		harness.SyncPush(t, c, rs...)
		got, _ := harness.SyncPullAll(t, c, 0, 0)
		if len(got) < len(rs) {
			t.Fatalf("Pull(0) = %d records, want at least %d", len(got), len(rs))
		}
		wantRecords(t, "the 1000 records", got[len(got)-len(rs):], rs)
	})
}

// AC-13: two records of one register in one Push compact among themselves: the newer is stored,
// whatever their order.
func TestAC13_RecordsInOnePushCompactAmongThemselves(t *testing.T) {
	older := rec("t1", "title", wall, 0, "replica-a", "older")
	newer := rec("t1", "title", wall, 1, "replica-a", "newer")
	for _, tc := range []struct {
		name  string
		order []*syncv1.Record
	}{
		{"older first", []*syncv1.Record{older, newer}},
		{"newer first", []*syncv1.Record{newer, older}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, c := relay(t)
			head := harness.SyncPush(t, c, tc.order...)
			got, _ := harness.SyncPullAll(t, c, 0, 0)
			wantRecords(t, "Pull(0)", got, []*syncv1.Record{newer})
			if len(got) == 1 && got[0].GetSeq() != head {
				t.Errorf("stored seq %d, want head %d", got[0].GetSeq(), head)
			}
		})
	}
}
