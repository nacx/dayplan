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
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

func TestContainsFold(t *testing.T) {
	tests := []struct {
		name, s, q string
		want       bool
	}{
		{"exact", "Call dentist", "dentist", true},
		{"upper text", "Call DENTIST", "dentist", true},
		{"mixed", "DeNtIsT", "dentist", true},
		{"accented", "Café CRÈME", "crème", true},
		{"accented upper query lowered", "café", strings.ToLower("CAFÉ"), true},
		{"absent", "Groceries", "dentist", false},
		{"empty query", "anything", "", true},
		{"empty text", "", "a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsFold(tt.s, tt.q); got != tt.want {
				t.Errorf("containsFold(%q, %q) = %v, want %v", tt.s, tt.q, got, tt.want)
			}
		})
	}
}

// searchIDs runs SearchTasks and returns the page and its task IDs.
func searchIDs(t *testing.T, s *Service, q SearchQuery) (SearchPage, []domain.ID) {
	t.Helper()
	page, err := s.SearchTasks(context.Background(), q)
	if err != nil {
		t.Fatalf("SearchTasks(%+v): %v", q, err)
	}
	ids := make([]domain.ID, len(page.Hits))
	for i, h := range page.Hits {
		ids[i] = h.Task.ID
	}
	return page, ids
}

func TestSearchTasksMatches(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "V", Title: "Call DENTIST"},
		domain.Task{ID: uid(2), Day: today.AddDays(-40), Rank: "V", Title: "Pay rent", Notes: "ask the Dentist", Phase: domain.PhaseDone, CompletedAt: now.AddDate(0, 0, -40)},
		domain.Task{ID: uid(3), Day: today.AddDays(10), Rank: "V", Title: "Paperwork"},
		domain.Task{ID: uid(4), Day: today.AddDays(10), Rank: "V", Title: "dentist form", ParentID: uid(3), Phase: domain.PhaseDoing},
		domain.Task{ID: uid(5), Day: today, Rank: "W", Title: "Groceries", StatusNote: "dentist"},
		domain.Task{ID: uid(6), Day: today, Rank: "X", Title: "dentist gone"},
		domain.Task{ID: uid(7), Day: today, Rank: "Y", Title: "Café CRÈME"},
	))
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: uid(6)}); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		query string
		want  []domain.ID
	}{
		{"title, notes, subtask, done; not status note or deleted", "dentist", []domain.ID{uid(1), uid(4), uid(2)}},
		{"trimmed, any case", "  DeNtIsT  ", []domain.ID{uid(1), uid(4), uid(2)}},
		{"unicode case", "crème", []domain.ID{uid(7)}},
		{"no match", "zzqx", []domain.ID{}},
		{"blank matches nothing", "   ", []domain.ID{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, got := searchIDs(t, s, SearchQuery{Query: tt.query})
			if !slices.Equal(got, tt.want) {
				t.Errorf("matches = %v, want %v", got, tt.want)
			}
			if page.Total != len(tt.want) || page.NextPageToken != "" {
				t.Errorf("total = %d, next = %q; want %d, none", page.Total, page.NextPageToken, len(tt.want))
			}
		})
	}
}

func TestSearchTasksHitFields(t *testing.T) {
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "V", Title: "Paperwork", Notes: "dentist in notes too"},
		domain.Task{ID: uid(2), Day: today, Rank: "V", Title: "Form", ParentID: uid(1), Notes: "fill the dentist form"},
		domain.Task{ID: uid(3), Day: today, Rank: "W", Title: "Dentist call", Notes: "dentist number"},
	))
	page, _ := searchIDs(t, s, SearchQuery{Query: "dentist"})
	got := map[domain.ID]SearchHit{}
	for _, h := range page.Hits {
		if h.Task.Notes != "" {
			t.Errorf("%s: notes = %q, want them cleared", h.Task.ID, h.Task.Notes)
		}
		got[h.Task.ID] = h
	}
	if h := got[uid(2)]; h.ParentTitle != "Paperwork" || h.Excerpt != "fill the dentist form" {
		t.Errorf("subtask hit = parent %q, excerpt %q", h.ParentTitle, h.Excerpt)
	}
	if h := got[uid(1)]; h.ParentTitle != "" || h.Excerpt != "dentist in notes too" {
		t.Errorf("parent hit = parent %q, excerpt %q", h.ParentTitle, h.Excerpt)
	}
	if h := got[uid(3)]; h.Excerpt != "" {
		t.Errorf("title match has excerpt %q, want none", h.Excerpt)
	}
}

func TestSearchTasksOrder(t *testing.T) {
	at := func(days int) time.Time { return now.AddDate(0, 0, days) }
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today.AddDays(3), Rank: "V", Title: "x +3"},
		domain.Task{ID: uid(2), Day: today.AddDays(-1), Rank: "V", Title: "x -1"},
		domain.Task{ID: uid(3), Day: today.AddDays(1), Rank: "V", Title: "x +1"},
		domain.Task{ID: uid(4), Day: today.AddDays(-3), Rank: "V", Title: "x -3"},
		domain.Task{ID: uid(5), Day: today, Rank: "W", Title: "x today B"},
		domain.Task{ID: uid(6), Day: today, Rank: "V", Title: "x today A"},
		domain.Task{ID: uid(7), Day: today, Rank: "A", Title: "x sub of A", ParentID: uid(6)},
		domain.Task{ID: uid(8), Day: today, Rank: "U", Title: "parent no match"},
		domain.Task{ID: uid(9), Day: today, Rank: "B", Title: "x sub of unmatched", ParentID: uid(8)},
		domain.Task{ID: uid(10), Day: today.AddDays(-9), Rank: "V", Title: "x done 3 days ago", Phase: domain.PhaseDone, CompletedAt: at(-3)},
		domain.Task{ID: uid(11), Day: today.AddDays(-2), Rank: "V", Title: "x done yesterday", Phase: domain.PhaseDone, CompletedAt: at(-1)},
	))
	_, got := searchIDs(t, s, SearchQuery{Query: "x"})
	// Today in the day view's order (the parent U's subtask, then A and its subtask, then B), then
	// by distance with the future first on a tie, then done by completion.
	want := []domain.ID{uid(9), uid(6), uid(7), uid(5), uid(3), uid(2), uid(1), uid(4), uid(11), uid(10)}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestSearchTasksPaging(t *testing.T) {
	ts := make([]domain.Task, 0, 120)
	for i := range 120 {
		ts = append(ts, domain.Task{ID: uid(i + 1), Day: today.AddDays(i % 30), Rank: fmt.Sprintf("V%03d", i), Title: fmt.Sprintf("item %d", i)})
	}
	s := newService(t, newMemStore(ts...))
	var all []domain.ID
	token := ""
	for range 3 {
		page, ids := searchIDs(t, s, SearchQuery{Query: "item", PageToken: token})
		if page.Total != 120 {
			t.Fatalf("total = %d, want 120", page.Total)
		}
		all = append(all, ids...)
		token = page.NextPageToken
	}
	if token != "" || len(all) != 120 {
		t.Fatalf("after 3 pages: %d matches, next %q; want 120, none", len(all), token)
	}
	seen := map[domain.ID]bool{}
	for _, id := range all {
		if seen[id] {
			t.Fatalf("%s seen twice", id)
		}
		seen[id] = true
	}
	_, one := searchIDs(t, s, SearchQuery{Query: "item", Limit: 120})
	if !slices.Equal(all[:120], one) {
		t.Error("paged order differs from one page of 120")
	}
	for _, tt := range []struct {
		limit, want int
	}{{0, DefaultSearchPage}, {1, 1}, {500, 120}} {
		if _, ids := searchIDs(t, s, SearchQuery{Query: "item", Limit: tt.limit}); len(ids) != tt.want {
			t.Errorf("limit %d: %d matches, want %d", tt.limit, len(ids), tt.want)
		}
	}
	past := searchToken{offset: 500, query: queryHash("item")}.encode()
	if page, ids := searchIDs(t, s, SearchQuery{Query: "item", PageToken: past}); len(ids) != 0 || page.Total != 120 || page.NextPageToken != "" {
		t.Errorf("past the end: %d matches, total %d, next %q", len(ids), page.Total, page.NextPageToken)
	}
}

func TestSearchTasksLargePageIsClamped(t *testing.T) {
	ts := make([]domain.Task, 0, 250)
	for i := range 250 {
		ts = append(ts, domain.Task{ID: uid(i + 1), Day: today, Rank: fmt.Sprintf("V%03d", i), Title: "item"})
	}
	s := newService(t, newMemStore(ts...))
	if _, ids := searchIDs(t, s, SearchQuery{Query: "item", Limit: 1000}); len(ids) != MaxSearchPage {
		t.Errorf("%d matches, want %d", len(ids), MaxSearchPage)
	}
}

func TestSearchTasksInvalid(t *testing.T) {
	s := newService(t, newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "V", Title: "item"}))
	enc := func(raw string) string { return base64.RawURLEncoding.EncodeToString([]byte(raw)) }
	tests := []struct {
		name string
		q    SearchQuery
	}{
		{"query over the limit", SearchQuery{Query: strings.Repeat("é", maxQueryLen+1)}},
		{"negative limit", SearchQuery{Query: "item", Limit: -1}},
		{"token not base64", SearchQuery{Query: "item", PageToken: "%%%"}},
		{"token of another query", SearchQuery{Query: "item", PageToken: searchToken{offset: 1, query: queryHash("ite")}.encode()}},
		{"token of another version", SearchQuery{Query: "item", PageToken: enc("s0|1|" + strconv.FormatUint(queryHash("item"), 16))}},
		{"negative offset", SearchQuery{Query: "item", PageToken: enc("s1|-1|" + strconv.FormatUint(queryHash("item"), 16))}},
		{"huge offset", SearchQuery{Query: "item", PageToken: enc("s1|9999999999|" + strconv.FormatUint(queryHash("item"), 16))}},
		{"bad hash", SearchQuery{Query: "item", PageToken: enc("s1|1|zz")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.SearchTasks(context.Background(), tt.q); !errors.Is(err, ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
	// The control: the longest query is accepted.
	if _, err := s.SearchTasks(context.Background(), SearchQuery{Query: strings.Repeat("é", maxQueryLen)}); err != nil {
		t.Errorf("a %d-rune query: %v", maxQueryLen, err)
	}
}

func TestExcerpt(t *testing.T) {
	long := strings.Repeat("a", 50) + " dentist " + strings.Repeat("b", 200)
	tests := []struct {
		name, notes, q, want string
	}{
		{"whole short notes", "call the dentist", "dentist", "call the dentist"},
		{"line breaks one for one", "first\nthe\tdentist", "dentist", "first the dentist"},
		{"cut both sides", long, "dentist", "…" + strings.Repeat("a", 29) + " dentist " + strings.Repeat("b", 120-1-29-9-1) + "…"},
		{"no context cut at the start", "dentist " + strings.Repeat("b", 200), "dentist", "dentist " + strings.Repeat("b", 120-8-1) + "…"},
		{"upper case in notes kept", "Ask the DENTIST", "dentist", "Ask the DENTIST"},
		{"absent", "nothing here", "dentist", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := excerpt(tt.notes, tt.q)
			if got != tt.want {
				t.Errorf("excerpt = %q, want %q", got, tt.want)
			}
			if n := utf8.RuneCountInString(got); n > ExcerptRunes {
				t.Errorf("excerpt has %d runes, want at most %d", n, ExcerptRunes)
			}
		})
	}
	// A match longer than the budget allows is kept whole.
	q := strings.Repeat("q", 100)
	got := excerpt(strings.Repeat("a", 40)+q+strings.Repeat("b", 200), q)
	if !strings.Contains(got, q) || utf8.RuneCountInString(got) != len(q)+excerptAfter {
		t.Errorf("long match excerpt has %d runes and contains the match: %v", utf8.RuneCountInString(got), strings.Contains(got, q))
	}
}

// BenchmarkSearchTasks measures one keystroke of task search over 10k tasks with 500-byte notes:
// a query matching every title (all sorted, first page) and one matching only notes (budget:
// well under 16ms).
func BenchmarkSearchTasks(b *testing.B) {
	ts := benchTasks()
	notes := strings.Repeat("lorem ipsum dolor sit amet ", 18) + "needle"
	for i := range ts {
		ts[i].Title = fmt.Sprintf("task number %d with a realistic title", i)
		ts[i].Notes = notes
	}
	s, err := New(context.Background(), newMemStore(ts...), testutil.Fixed(now))
	if err != nil {
		b.Fatal(err)
	}
	for _, query := range []string{"TASK", "needle"} {
		b.Run(fmt.Sprintf("query=%q", query), func(b *testing.B) {
			q := SearchQuery{Query: query}
			for b.Loop() {
				if _, err := s.SearchTasks(context.Background(), q); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
