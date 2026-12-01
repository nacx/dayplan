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

package core

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
)

// pageAll pages through the snapshot of [from, to] with the given page size and returns the IDs
// in the order received and the number of pages.
func pageAll(t *testing.T, s *Service, from, to domain.Day, size int) ([]domain.ID, int) {
	t.Helper()
	var ids []domain.ID
	token := ""
	for pages := 1; ; pages++ {
		if pages > 1000 {
			t.Fatal("paging does not terminate")
		}
		snap, err := s.Snapshot(context.Background(), SnapshotQuery{From: from, To: to, PageSize: size, PageToken: token})
		if err != nil {
			t.Fatalf("page %d: %v", pages, err)
		}
		if len(snap.Tasks) > size {
			t.Errorf("page %d has %d tasks, want at most %d", pages, len(snap.Tasks), size)
		}
		for _, tk := range snap.Tasks {
			ids = append(ids, tk.ID)
		}
		if token = snap.NextPageToken; token == "" {
			return ids, pages
		}
	}
}

func TestSnapshotPagesEveryTaskOnce(t *testing.T) {
	// Tasks sharing a day and a rank are ordered by ID, so the cursor must include it.
	var ts []domain.Task
	for i := range 7 {
		ts = append(ts,
			domain.Task{ID: domain.ID(fmt.Sprintf("same-%d", i)), Day: today, Rank: "V"},
			domain.Task{ID: domain.ID(fmt.Sprintf("rank-%d", i)), Day: today, Rank: fmt.Sprintf("a%d", i)},
			domain.Task{ID: domain.ID(fmt.Sprintf("next-%d", i)), Day: today.AddDays(1), Rank: "V"},
		)
	}
	ts = append(ts, domain.Task{ID: "out", Day: today.AddDays(5), Rank: "V"})
	s := newService(t, newMemStore(ts...))
	from, to := today, today.AddDays(1)
	one, err := s.Snapshot(context.Background(), SnapshotQuery{From: from, To: to})
	if err != nil {
		t.Fatal(err)
	}
	if one.NextPageToken != "" || len(one.Tasks) != 21 {
		t.Fatalf("single page: %d tasks, token %q; want 21 and no token", len(one.Tasks), one.NextPageToken)
	}
	var want []domain.ID
	for _, tk := range one.Tasks {
		want = append(want, tk.ID)
	}
	for _, tc := range []struct{ size, pages int }{{1, 21}, {2, 11}, {3, 7}, {20, 2}, {21, 1}} {
		got, pages := pageAll(t, s, from, to, tc.size)
		if !slices.Equal(got, want) {
			t.Errorf("size %d: ids = %v, want %v", tc.size, got, want)
		}
		if pages != tc.pages {
			t.Errorf("size %d: %d pages, want %d", tc.size, pages, tc.pages)
		}
	}
}

func TestSnapshotPageReportsCurrentRevision(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: "a", Day: today, Rank: "V"},
		domain.Task{ID: "b", Day: today, Rank: "l"},
	))
	first, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today, PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "x"}); err != nil {
		t.Fatal(err)
	}
	second, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today, PageSize: 1, PageToken: first.NextPageToken})
	if err != nil {
		t.Fatal(err)
	}
	if first.Revision != 0 || second.Revision != 1 {
		t.Errorf("revisions = %d, %d; want 0, 1", first.Revision, second.Revision)
	}
	if len(second.Tasks) != 1 || second.Tasks[0].ID != "b" {
		t.Errorf("second page = %+v, want b", second.Tasks)
	}
}

func TestPageSize(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, DefaultPageSize}, {-1, DefaultPageSize}, {1, 1}, {MaxPageSize, MaxPageSize}, {MaxPageSize + 1, MaxPageSize}, {1 << 30, MaxPageSize},
	} {
		if got := pageSize(tc.in); got != tc.want {
			t.Errorf("pageSize(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestSnapshotPageSizeClamped(t *testing.T) {
	ts := make([]domain.Task, MaxPageSize+1)
	for i := range ts {
		ts[i] = domain.Task{ID: domain.ID(fmt.Sprintf("t%05d", i)), Day: today, Rank: "V"}
	}
	s := newService(t, newMemStore(ts...))
	snap, err := s.Snapshot(context.Background(), SnapshotQuery{From: today, To: today, PageSize: 10 * MaxPageSize})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Tasks) != MaxPageSize || snap.NextPageToken == "" {
		t.Errorf("page: %d tasks, token %q; want %d and a next token", len(snap.Tasks), snap.NextPageToken, MaxPageSize)
	}
	snap, err = s.Snapshot(context.Background(), SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Tasks) != DefaultPageSize {
		t.Errorf("default page: %d tasks, want %d", len(snap.Tasks), DefaultPageSize)
	}
}

func TestSnapshotBadPageToken(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: "a", Day: today, Rank: "V"},
		domain.Task{ID: "b", Day: today, Rank: "l"},
	))
	first, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today.AddDays(1), PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	for name, q := range map[string]SnapshotQuery{
		"other range":      {From: today, To: today, PageToken: first.NextPageToken},
		"not base64":       {From: today, To: today, PageToken: "%%%"},
		"wrong version":    {From: today, To: today, PageToken: enc("v0|2026-12-01|V|a|2026-12-01|2026-12-01")},
		"missing field":    {From: today, To: today, PageToken: enc("v1|2026-12-01|V|a|2026-12-01")},
		"empty id":         {From: today, To: today, PageToken: enc("v1|2026-12-01|V||2026-12-01|2026-12-01")},
		"bad cursor day":   {From: today, To: today, PageToken: enc("v1|2026-13-01|V|a|2026-12-01|2026-12-01")},
		"bad range day":    {From: today, To: today, PageToken: enc("v1|2026-12-01|V|a|yesterday|2026-12-01")},
		"plain text token": {From: today, To: today, PageToken: "next"},
	} {
		if _, err := s.Snapshot(ctx, q); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
	// The same token is valid for its own range.
	if _, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today.AddDays(1), PageToken: first.NextPageToken}); err != nil {
		t.Errorf("token for its own range: %v", err)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	c := cursor{day: today, rank: "a0V", id: "0193c0de-0000-7000-8000-000000000001", from: today.AddDays(-3), to: today.AddDays(3)}
	got, err := decodeCursor(c.encode(), c.from, c.to)
	if err != nil {
		t.Fatal(err)
	}
	if got != c {
		t.Errorf("decoded %+v, want %+v", got, c)
	}
}
