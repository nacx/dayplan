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

package todaylist_test

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// maxPageSize is the server maximum page size documented on GetSnapshotRequest.page_size.
const maxPageSize = 1000

// AC-12: paging through GetSnapshot returns every task in range exactly once and clamps large page sizes.
func TestAC12_PaginatedSnapshot(t *testing.T) {
	t.Run("every task exactly once", testPagingEveryTaskOnce)
	t.Run("page size clamped", testPageSizeClamped)
}

func testPagingEveryTaskOnce(t *testing.T) {
	ctx := context.Background()
	c := harness.NewClient(t)

	// In range for today: tasks of today, unfinished ones carried over from earlier days, and
	// one from an earlier day completed today. Out of range: tomorrow's task and a deleted one.
	var want []string
	for i, day := range []int{0, 0, -1, 0, -3, 0, -1, 0} {
		want = append(want, harness.Add(t, c, clientA, "task "+string(rune('a'+i)), harness.DayOffset(day)).GetId())
	}
	doneEarlier := harness.Add(t, c, clientA, "done today", harness.DayOffset(-2))
	harness.Complete(t, c, clientA, doneEarlier.GetId())
	want = append(want, doneEarlier.GetId())
	harness.Add(t, c, clientA, "tomorrow", harness.DayOffset(1))
	gone := harness.Add(t, c, clientA, "deleted", nil)
	harness.Remove(t, c, clientA, gone.GetId())

	single := harness.TodayList(t, c)
	if got := sortedCopy(single.IDs()); !slices.Equal(got, sortedCopy(want)) {
		t.Fatalf("today (one page) = %v, want exactly %v", got, sortedCopy(want))
	}

	for _, size := range []int32{1, 2, 4} {
		var got []string
		token := ""
		for page := 0; ; page++ {
			if page > len(want) {
				t.Fatalf("page size %d: paging does not terminate", size)
			}
			res, err := c.GetSnapshot(ctx, connect.NewRequest(&dayplanv1.GetSnapshotRequest{
				From: harness.Today, To: harness.Today, PageSize: size, PageToken: token,
			}))
			if err != nil {
				t.Fatalf("page size %d, page %d: %v", size, page, err)
			}
			if n := len(res.Msg.GetTasks()); n > int(size) || n == 0 {
				t.Errorf("page size %d, page %d: %d tasks, want 1..%d", size, page, n, size)
			}
			for _, task := range res.Msg.GetTasks() {
				got = append(got, task.GetId())
			}
			token = res.Msg.GetNextPageToken()
			if token == "" {
				break
			}
		}
		// Every task exactly once, in the same order as the single page.
		if !slices.Equal(got, single.IDs()) {
			t.Errorf("page size %d: paged ids = %v, want %v", size, got, single.IDs())
		}
	}

	// A page size above the maximum is accepted (not rejected).
	res, err := c.GetSnapshot(ctx, connect.NewRequest(&dayplanv1.GetSnapshotRequest{
		From: harness.Today, To: harness.Today, PageSize: maxPageSize * 10,
	}))
	if err != nil {
		t.Fatalf("page size above the maximum rejected: %v", err)
	}
	if len(res.Msg.GetTasks()) != len(want) || res.Msg.GetNextPageToken() != "" {
		t.Errorf("page size above the maximum: %d tasks, next token %q; want all %d on one page", len(res.Msg.GetTasks()), res.Msg.GetNextPageToken(), len(want))
	}
}

// testPageSizeClamped checks that a page size above the maximum is clamped to the maximum.
func testPageSizeClamped(t *testing.T) {
	ctx := context.Background()
	c := harness.NewClient(t)
	for i := range maxPageSize + 1 {
		if _, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: clientA, Title: "task", Day: harness.DayOffset(-(i % 3))})); err != nil {
			t.Fatalf("AddTask %d: %v", i, err)
		}
	}

	first, err := c.GetSnapshot(ctx, connect.NewRequest(&dayplanv1.GetSnapshotRequest{
		From: harness.Today, To: harness.Today, PageSize: maxPageSize + 1,
	}))
	if err != nil {
		t.Fatalf("page size above the maximum rejected: %v", err)
	}
	if n := len(first.Msg.GetTasks()); n != maxPageSize || first.Msg.GetNextPageToken() == "" {
		t.Fatalf("first page: %d tasks, next token %q; want %d (clamped) and a next token", n, first.Msg.GetNextPageToken(), maxPageSize)
	}
	second, err := c.GetSnapshot(ctx, connect.NewRequest(&dayplanv1.GetSnapshotRequest{
		From: harness.Today, To: harness.Today, PageSize: maxPageSize + 1, PageToken: first.Msg.GetNextPageToken(),
	}))
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if n := len(second.Msg.GetTasks()); n != 1 || second.Msg.GetNextPageToken() != "" {
		t.Errorf("last page: %d tasks, next token %q; want 1 and no next token", n, second.Msg.GetNextPageToken())
	}
	seen := map[string]bool{}
	for _, task := range append(first.Msg.GetTasks(), second.Msg.GetTasks()...) {
		if seen[task.GetId()] {
			t.Errorf("task %s returned twice", task.GetId())
		}
		seen[task.GetId()] = true
	}
}

func sortedCopy(ids []string) []string {
	out := slices.Clone(ids)
	slices.Sort(out)
	return out
}
