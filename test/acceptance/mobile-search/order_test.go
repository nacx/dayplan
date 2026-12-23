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

package mobilesearch_test

import (
	"fmt"
	"slices"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-7: open tasks come first, nearest day to today first (the future before the past at equal
// distance, the day view's order within a day), then done tasks, most recently completed first.
func TestAC7_OpenByDistanceThenDoneByCompletion(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock)
	add(t, c, "match +3", harness.DayOffset(3))
	harness.SetPhase(t, c, seed, add(t, c, "match -1", harness.DayOffset(-1)), dayplanv1.Phase_PHASE_BLOCKED)
	harness.Start(t, c, seed, add(t, c, "match +1", harness.DayOffset(1)))
	add(t, c, "match -3", harness.DayOffset(-3))
	add(t, c, "match A", nil)
	add(t, c, "match B", nil)
	add(t, c, "unrelated", nil)
	// The done tasks' own days are in the opposite order to their completion times: done tasks
	// order by completion, not by day.
	older := add(t, c, "match done 3 days ago", harness.DayOffset(-1))
	newer := add(t, c, "match done yesterday", harness.DayOffset(-6))
	clock.Set(harness.Now.AddDate(0, 0, -3))
	harness.Complete(t, c, seed, older)
	clock.Set(harness.Now.AddDate(0, 0, -1))
	harness.Complete(t, c, seed, newer)
	clock.Set(harness.Now)

	wantTitles(t, `search "match"`, searchAll(t, c, "match"),
		"match A", "match B", "match +1", "match -1", "match +3", "match -3",
		"match done yesterday", "match done 3 days ago")
}

// AC-7: within a day the order is the day view's: a subtask right after its parent when both match,
// otherwise at its parent's position.
func TestAC7_WithinADayTheDayViewOrder(t *testing.T) {
	c := harness.NewClient(t)
	quiet := add(t, c, "Errands", nil) // doesn't match; its subtask does
	sub(t, c, "match under errands", quiet)
	parent := add(t, c, "match parent", nil)
	add(t, c, "match after", nil)
	sub(t, c, "match child", parent) // added after "match after", listed after its parent

	wantTitles(t, `search "match"`, searchAll(t, c, "match"),
		"match under errands", "match parent", "match child", "match after")
}

// AC-8: with 120 matches the first page holds 50 and the total 120; following the page tokens reads
// all 120 in order, with no duplicates, and the last page has no next token.
func TestAC8_PagingAndTotalCount(t *testing.T) {
	c := harness.NewClient(t)
	var want []string
	for i := range 120 {
		want = append(want, add(t, c, fmt.Sprintf("item %03d", i), nil))
	}
	add(t, c, "something else", nil)

	first := search(t, c, "item")
	if first.GetTotalCount() != 120 {
		t.Errorf(`search "item": total %d, want 120`, first.GetTotalCount())
	}
	if len(first.GetMatches()) != 50 || first.GetNextPageToken() == "" {
		t.Fatalf(`search "item": first page %d matches, next %q; want 50 and a next page`, len(first.GetMatches()), first.GetNextPageToken())
	}

	var got []string
	sizes := []int{}
	token := ""
	for range 3 {
		res := page(t, c, "item", 0, token)
		if res.GetTotalCount() != 120 {
			t.Errorf("page %d: total %d, want 120 on every page", len(sizes)+1, res.GetTotalCount())
		}
		got = append(got, ids(res.GetMatches())...)
		sizes = append(sizes, len(res.GetMatches()))
		token = res.GetNextPageToken()
	}
	if !slices.Equal(sizes, []int{50, 50, 20}) {
		t.Errorf("page sizes %v, want [50 50 20]", sizes)
	}
	if token != "" {
		t.Errorf("the third page has next token %q, want none", token)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the three pages read %d matches, want all 120 in the day order with no duplicates", len(got))
	}

	// A page size is honoured (0 means 50; larger than 200 is clamped, never rejected).
	if n := len(page(t, c, "item", 7, "").GetMatches()); n != 7 {
		t.Errorf("page size 7: %d matches", n)
	}
	if n := len(page(t, c, "item", 1000, "").GetMatches()); n != 120 {
		t.Errorf("page size 1000: %d matches, want all 120 (clamped to 200)", n)
	}
}

// AC-8: a page token belongs to its query; a token from another query, a malformed one, or a
// negative page size is INVALID_ARGUMENT.
func TestAC8_PageTokenBelongsToItsQuery(t *testing.T) {
	c := harness.NewClient(t)
	for i := range 60 {
		add(t, c, fmt.Sprintf("item %03d", i), nil)
	}
	token := search(t, c, "item").GetNextPageToken()
	if token == "" {
		t.Fatalf(`search "item": no next page with 60 matches`)
	}

	_, err := searchErr(c, "ite", 0, token)
	harness.WantCode(t, "a token of another query", err, connect.CodeInvalidArgument)
	_, err = searchErr(c, "item", 0, "not a token")
	harness.WantCode(t, "a malformed token", err, connect.CodeInvalidArgument)
	_, err = searchErr(c, "item", -1, "")
	harness.WantCode(t, "a negative page size", err, connect.CodeInvalidArgument)
	if res := page(t, c, "item", 0, token); len(res.GetMatches()) != 10 || res.GetNextPageToken() != "" {
		t.Errorf(`the next page of "item": %d matches, next %q; want the last 10 and no next page`,
			len(res.GetMatches()), res.GetNextPageToken())
	}
}
