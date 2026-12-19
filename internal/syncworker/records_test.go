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

package syncworker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
)

func rec(id string, wall int64, counter uint32, replica string) Record {
	return Record{
		Entity: domain.EntityTask, ID: id, Group: domain.GroupTitle,
		Stamp:   domain.Stamp{Wall: wall, Counter: counter, Replica: replica},
		Version: 1, Value: []byte(`{"title":"x"}`),
	}
}

func TestValidRecord(t *testing.T) {
	long := strings.Repeat("x", MaxNameBytes+1)
	tests := []struct {
		name string
		mod  func(*Record)
		ok   bool
	}{
		{"valid", func(*Record) {}, true},
		{"names at the limit", func(r *Record) { r.ID = strings.Repeat("x", MaxNameBytes) }, true},
		{"value at the limit", func(r *Record) { r.Value = make([]byte, MaxValueBytes) }, true},
		{"empty value", func(r *Record) { r.Value = nil }, true},
		{"wall at MaxStampWall", func(r *Record) { r.Stamp.Wall = domain.MaxStampWall }, true},
		{"empty entity", func(r *Record) { r.Entity = "" }, false},
		{"empty ID", func(r *Record) { r.ID = "" }, false},
		{"empty group", func(r *Record) { r.Group = "" }, false},
		{"empty replica", func(r *Record) { r.Stamp.Replica = "" }, false},
		{"long entity", func(r *Record) { r.Entity = domain.Entity(long) }, false},
		{"long ID", func(r *Record) { r.ID = long }, false},
		{"long group", func(r *Record) { r.Group = domain.Group(long) }, false},
		{"long replica", func(r *Record) { r.Stamp.Replica = long }, false},
		{"wall 0", func(r *Record) { r.Stamp.Wall = 0 }, false},
		{"wall past MaxStampWall", func(r *Record) { r.Stamp.Wall = domain.MaxStampWall + 1 }, false},
		{"version 0", func(r *Record) { r.Version = 0 }, false},
		{"value over the limit", func(r *Record) { r.Value = make([]byte, MaxValueBytes+1) }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := rec("a", 10, 0, "r1")
			tt.mod(&r)
			err := validRecord(r)
			if (err == nil) != tt.ok {
				t.Fatalf("validRecord() = %v, want ok %v", err, tt.ok)
			}
			if err != nil && !errors.Is(err, ErrInvalid) {
				t.Fatalf("error %v does not wrap ErrInvalid", err)
			}
		})
	}
}

func TestPushCompaction(t *testing.T) {
	stored := rec("a", 10, 5, "r2")
	tests := []struct {
		name   string
		pushed Record
		wins   bool
	}{
		{"newer wall", rec("a", 11, 0, "r1"), true},
		{"same wall, higher counter", rec("a", 10, 6, "r1"), true},
		{"same wall and counter, higher replica", rec("a", 10, 5, "r3"), true},
		{"equal stamp", rec("a", 10, 5, "r2"), false},
		{"older wall", rec("a", 9, 9, "r9"), false},
		{"same wall, lower counter", rec("a", 10, 4, "r9"), false},
		{"same wall and counter, lower replica", rec("a", 10, 5, "r1"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			w := openWorker(t, t.TempDir())
			first, err := w.Push(ctx, []Record{stored})
			if err != nil {
				t.Fatal(err)
			}
			tt.pushed.Value = []byte("pushed")
			head, err := w.Push(ctx, []Record{tt.pushed})
			if err != nil {
				t.Fatal(err)
			}
			page, err := w.Pull(ctx, 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Records) != 1 {
				t.Fatalf("Pull(0) returned %d records, want 1", len(page.Records))
			}
			got := page.Records[0]
			if tt.wins {
				if head <= first || got.Seq != head || string(got.Value) != "pushed" {
					t.Fatalf("got seq %d value %q head %d, want the pushed record above seq %d", got.Seq, got.Value, head, first)
				}
			} else if head != first || got.Seq != first || string(got.Value) == "pushed" {
				t.Fatalf("got seq %d value %q head %d, want the stored record at seq %d", got.Seq, got.Value, head, first)
			}
		})
	}
}

// A replaced record's seq is never reused, even after the highest seq was replaced and the
// worker reopened (AUTOINCREMENT keeps sqlite_sequence).
func TestSeqNeverReused(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	w := openWorker(t, dir)
	if _, err := w.Push(ctx, []Record{rec("a", 1, 0, "r"), rec("b", 1, 0, "r")}); err != nil {
		t.Fatal(err)
	}
	// Replace b (seq 2, the head) with a newer write: the new record takes 3, and b's old row
	// is gone, so max(seq) alone would hand out 2 again.
	head, err := w.Push(ctx, []Record{rec("b", 2, 0, "r")})
	if err != nil {
		t.Fatal(err)
	}
	if head != 3 {
		t.Fatalf("head = %d, want 3", head)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	w = openWorker(t, dir)
	if head, err = w.Push(ctx, []Record{rec("b", 3, 0, "r")}); err != nil {
		t.Fatal(err)
	}
	if head != 4 {
		t.Fatalf("head after reopen = %d, want 4", head)
	}
}

func TestPullLimits(t *testing.T) {
	ctx := context.Background()
	w := openWorker(t, t.TempDir())
	if _, err := w.Pull(ctx, 0, -1); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Pull(limit -1) = %v, want ErrInvalid", err)
	}
	page, err := w.Pull(ctx, ^uint64(0), 0)
	if err != nil || len(page.Records) != 0 || page.Next != ^uint64(0) || page.More {
		t.Fatalf("Pull(max uint64) = %+v, %v; want an empty page at the cursor", page, err)
	}
}

// A page of large values ends before its values exceed MaxPullBytes, with More set; a page
// always holds at least one record.
func TestPullByteBudget(t *testing.T) {
	ctx := context.Background()
	w := openWorker(t, t.TempDir())
	var rs []Record
	for i := range 12 {
		r := rec(strings.Repeat("a", i+1), 1, 0, "r")
		r.Value = make([]byte, MaxValueBytes)
		rs = append(rs, r)
	}
	if _, err := w.Push(ctx, rs[:6]); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Push(ctx, rs[6:]); err != nil {
		t.Fatal(err)
	}
	perPage := MaxPullBytes / MaxValueBytes
	var after uint64
	total := 0
	for pages := 0; ; pages++ {
		if pages > len(rs) {
			t.Fatal("paging doesn't terminate")
		}
		page, err := w.Pull(ctx, after, MaxPullLimit)
		if err != nil {
			t.Fatal(err)
		}
		size := 0
		for _, r := range page.Records {
			size += len(r.Value)
		}
		if len(page.Records) == 0 || size > MaxPullBytes || (page.More && len(page.Records) != perPage) {
			t.Fatalf("page of %d records, %d value bytes, more %v; want 1..%d records within %d bytes", len(page.Records), size, page.More, perPage, MaxPullBytes)
		}
		total += len(page.Records)
		after = page.Next
		if !page.More {
			break
		}
	}
	if total != len(rs) {
		t.Errorf("pulled %d records in pages, want %d", total, len(rs))
	}
}
