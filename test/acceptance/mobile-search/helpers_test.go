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
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, Complete, SetPhase, SetNotes, Move,
// Remove, …) are in the harness.

// Client IDs used by the tests: fixtures are made by seed, the changes made elsewhere (sync, the
// Mac) by other.
const (
	seed  = "seed"
	other = "other-client"
)

// add adds a top-level task for seed on day (nil: today) and returns its ID.
func add(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string, day *date.Date) string {
	t.Helper()
	return harness.Add(t, c, seed, title, day).GetId()
}

// sub adds a subtask of parent for seed, as its last subtask, and returns its ID.
func sub(t *testing.T, c dayplanv1connect.PlannerServiceClient, title, parent string) string {
	t.Helper()
	return harness.AddSub(t, c, seed, title, parent, "").GetId()
}

// searchErr sends SearchTasks and returns the raw outcome.
func searchErr(c dayplanv1connect.PlannerServiceClient, query string, pageSize int32, token string) (*dayplanv1.SearchTasksResponse, error) {
	res, err := c.SearchTasks(context.Background(), connect.NewRequest(&dayplanv1.SearchTasksRequest{
		Query: query, PageSize: pageSize, PageToken: token,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// page reads one page of SearchTasks, failing the test on an error.
func page(t *testing.T, c dayplanv1connect.PlannerServiceClient, query string, pageSize int32, token string) *dayplanv1.SearchTasksResponse {
	t.Helper()
	res, err := searchErr(c, query, pageSize, token)
	if err != nil {
		t.Fatalf("SearchTasks(%q, size %d, token %q): %v", query, pageSize, token, err)
	}
	return res
}

// search reads the first page of query at the default page size.
func search(t *testing.T, c dayplanv1connect.PlannerServiceClient, query string) *dayplanv1.SearchTasksResponse {
	t.Helper()
	return page(t, c, query, 0, "")
}

// searchAll reads every page of query, following the page tokens, and returns the matches in order.
// It fails the test when a page's total disagrees with the first page's (nothing changes meanwhile).
func searchAll(t *testing.T, c dayplanv1connect.PlannerServiceClient, query string) []*dayplanv1.TaskMatch {
	t.Helper()
	var out []*dayplanv1.TaskMatch
	token := ""
	total := int32(-1)
	for range 100 {
		res := page(t, c, query, 0, token)
		if total >= 0 && res.GetTotalCount() != total {
			t.Errorf("search %q: total %d on a later page, %d on the first", query, res.GetTotalCount(), total)
		}
		total = res.GetTotalCount()
		out = append(out, res.GetMatches()...)
		if token = res.GetNextPageToken(); token == "" {
			return out
		}
	}
	t.Fatalf("search %q: still a next page after 100 pages", query)
	return nil
}

// titles returns the matches' task titles, in order.
func titles(ms []*dayplanv1.TaskMatch) []string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.GetTask().GetTitle())
	}
	return out
}

// ids returns the matches' task IDs, in order.
func ids(ms []*dayplanv1.TaskMatch) []string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.GetTask().GetId())
	}
	return out
}

// match returns the match for task id, or nil.
func match(ms []*dayplanv1.TaskMatch, id string) *dayplanv1.TaskMatch {
	for _, m := range ms {
		if m.GetTask().GetId() == id {
			return m
		}
	}
	return nil
}

// mustMatch returns the match for task id, failing the test when it isn't one.
func mustMatch(t *testing.T, what string, ms []*dayplanv1.TaskMatch, id string) *dayplanv1.TaskMatch {
	t.Helper()
	m := match(ms, id)
	if m == nil {
		t.Fatalf("%s: task %s isn't among the matches %q", what, id, titles(ms))
	}
	return m
}

// wantTitles fails the test unless the matches are titled want, in order.
func wantTitles(t *testing.T, what string, ms []*dayplanv1.TaskMatch, want ...string) {
	t.Helper()
	if got := titles(ms); !slices.Equal(got, want) {
		t.Errorf("%s: matches %q, want %q", what, got, want)
	}
}

// wantEmpty fails the test unless res has no matches, a zero total and no next page.
func wantEmpty(t *testing.T, what string, res *dayplanv1.SearchTasksResponse) {
	t.Helper()
	if len(res.GetMatches()) != 0 || res.GetTotalCount() != 0 || res.GetNextPageToken() != "" {
		t.Errorf("%s: matches %q, total %d, next %q; want none, 0 and no next page",
			what, titles(res.GetMatches()), res.GetTotalCount(), res.GetNextPageToken())
	}
}

// setStatusNote sets a task's status note for seed.
func setStatusNote(t *testing.T, c dayplanv1connect.PlannerServiceClient, id, note string) {
	t.Helper()
	if _, err := c.SetStatusNote(context.Background(), connect.NewRequest(&dayplanv1.SetStatusNoteRequest{
		ClientId: seed, TaskId: id, Note: &note,
	})); err != nil {
		t.Fatalf("SetStatusNote(%q): %v", note, err)
	}
}
