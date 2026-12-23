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
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/nacx/dayplan/internal/domain"
)

// Search pages are an offset into the matches of one query (ADR 0046): each page is computed
// afresh, so a change between pages (or a new day) may skip or repeat a match, and clients
// de-duplicate by task id. The token is bound to the query it was issued for.

// searchTokenVersion prefixes every search page token, so the format can change without misreading
// old ones.
const searchTokenVersion = "s1"

// excerptBefore is how many runes of the notes an excerpt shows before the match.
const excerptBefore = 30

// excerptAfter is the room an excerpt keeps after a match too long for ExcerptRunes.
const excerptAfter = 60

// containsFold reports whether s contains lq, a query already lower-cased with strings.ToLower,
// ignoring case: the match rule of every text search in the core.
func containsFold(s, lq string) bool {
	return strings.Contains(strings.ToLower(s), lq)
}

// SearchTasks implements Planner. It is a linear scan of the live tasks, like
// SearchLinkCandidates; relations and excerpts are only worked out for the returned page.
func (s *Service) SearchTasks(_ context.Context, q SearchQuery) (SearchPage, error) {
	limit, err := searchLimit(q.Limit)
	if err != nil {
		return SearchPage{}, err
	}
	query := strings.TrimSpace(q.Query)
	if utf8.RuneCountInString(query) > maxQueryLen {
		return SearchPage{}, fmt.Errorf("%w: query must have at most %d characters", ErrInvalid, maxQueryLen)
	}
	query = strings.ToLower(query)
	offset := 0
	if q.PageToken != "" {
		tok, err := decodeSearchToken(q.PageToken, query)
		if err != nil {
			return SearchPage{}, err
		}
		offset = tok.offset
	}
	if query == "" {
		return SearchPage{}, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	today := domain.DayOf(s.clock.Now())
	var matches []searchKey
	for _, t := range s.tasks {
		if containsFold(t.Title, query) || containsFold(t.Notes, query) {
			matches = append(matches, s.searchKeyOf(t, today))
		}
	}
	slices.SortFunc(matches, compareSearch)
	page := SearchPage{Total: len(matches)}
	if offset >= len(matches) {
		return page, nil
	}
	end := offset + min(limit, len(matches)-offset)
	page.Hits = make([]SearchHit, 0, end-offset)
	for _, m := range matches[offset:end] {
		t := s.tasks[m.id]
		hit := SearchHit{Relations: s.relations(t.ID)}
		if t.ParentID != "" {
			if p, ok := s.tasks[t.ParentID]; ok {
				hit.ParentTitle = p.Title
			}
		}
		if !containsFold(t.Title, query) {
			hit.Excerpt = excerpt(t.Notes, query)
		}
		t.Notes = ""
		hit.Task = t
		page.Hits = append(page.Hits, hit)
	}
	if end < len(matches) {
		page.NextPageToken = searchToken{offset: end, query: queryHash(query)}.encode()
	}
	return page, nil
}

// searchKey is a match with what its place in the search order depends on.
type searchKey struct {
	id        domain.ID
	day       domain.Day
	rank      string
	completed time.Time
	done      bool
	// dist is the number of days between today and the task's day.
	dist int
	// topRank and topID place the task's top-level task (itself, or a subtask's parent) in its day.
	topRank string
	topID   domain.ID
	sub     bool
}

// searchKeyOf returns t's key in the search order as of today (s.mu held).
func (s *Service) searchKeyOf(t domain.Task, today domain.Day) searchKey {
	k := searchKey{
		id: t.ID, day: t.Day, rank: t.Rank, completed: t.CompletedAt, done: t.Done(),
		dist: today.DaysUntil(t.Day), topRank: t.Rank, topID: t.ID,
	}
	if k.dist < 0 {
		k.dist = -k.dist
	}
	if t.ParentID != "" {
		k.sub = true
		k.topID = t.ParentID
		if p, ok := s.tasks[t.ParentID]; ok {
			k.topRank = p.Rank
		}
	}
	return k
}

// compareSearch is the search order: open tasks first, nearest day to today first (the later day
// on a tie), then in the day view's order (the top-level task's rank and id, a parent before its
// subtasks, then the subtask's rank and id); then done tasks, most recently completed first.
func compareSearch(a, b searchKey) int {
	if a.done != b.done {
		if a.done {
			return 1
		}
		return -1
	}
	if a.done {
		return cmp.Or(b.completed.Compare(a.completed), strings.Compare(string(a.id), string(b.id)))
	}
	return cmp.Or(
		cmp.Compare(a.dist, b.dist),
		b.day.Compare(a.day),
		strings.Compare(a.topRank, b.topRank),
		strings.Compare(string(a.topID), string(b.topID)),
		compareBool(a.sub, b.sub),
		strings.Compare(a.rank, b.rank),
		strings.Compare(string(a.id), string(b.id)),
	)
}

// compareBool orders false before true.
func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	default:
		return -1
	}
}

// searchLimit returns the page size for a requested one: DefaultSearchPage for 0, at most
// MaxSearchPage; a negative one is ErrInvalid.
func searchLimit(n int) (int, error) {
	switch {
	case n < 0:
		return 0, fmt.Errorf("%w: limit must not be negative", ErrInvalid)
	case n == 0:
		return DefaultSearchPage, nil
	default:
		return min(n, MaxSearchPage), nil
	}
}

// excerpt returns one line of notes around the first occurrence of lq (see SearchHit.Excerpt). The
// notes are lower-cased rune by rune to find it, so its position holds in the original; "" when
// that finds no occurrence (a few special cases of strings.ToLower).
func excerpt(notes, lq string) string {
	rs := []rune(notes)
	lower := make([]rune, len(rs))
	for i, r := range rs {
		switch r {
		case '\n', '\r', '\t', '\v', '\f', ' ', ' ':
			rs[i] = ' '
		}
		lower[i] = unicode.ToLower(rs[i])
	}
	q := []rune(lq)
	at := index(lower, q)
	if at < 0 {
		return ""
	}
	budget := max(ExcerptRunes, len(q)+excerptAfter)
	start := max(0, at-excerptBefore)
	var b strings.Builder
	if start > 0 {
		b.WriteRune('…')
		budget--
	}
	end := len(rs)
	cut := end-start > budget
	if cut {
		end = start + budget - 1
	}
	b.WriteString(string(rs[start:end]))
	if cut {
		b.WriteRune('…')
	}
	return b.String()
}

// index returns the position of the first occurrence of q in s, -1 for none.
func index(s, q []rune) int {
	for i := 0; i+len(q) <= len(s); i++ {
		if slices.Equal(s[i:i+len(q)], q) {
			return i
		}
	}
	return -1
}

// searchToken is where a search page starts, bound to the query it was issued for.
type searchToken struct {
	offset int
	query  uint64
}

// encode returns the opaque page token for t: base64url("s1|offset|query hash in hex").
func (t searchToken) encode() string {
	raw := searchTokenVersion + "|" + strconv.Itoa(t.offset) + "|" + strconv.FormatUint(t.query, 16)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeSearchToken parses a page token for the lower-cased query lq. A token that doesn't parse,
// holds an offset outside 0..math.MaxInt32, or was issued for another query is ErrInvalid.
func decodeSearchToken(token, lq string) (searchToken, error) {
	invalid := fmt.Errorf("%w: page token", ErrInvalid)
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return searchToken{}, invalid
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 3 || parts[0] != searchTokenVersion {
		return searchToken{}, invalid
	}
	offset, err := strconv.Atoi(parts[1])
	if err != nil || offset < 0 || offset > math.MaxInt32 {
		return searchToken{}, invalid
	}
	hash, err := strconv.ParseUint(parts[2], 16, 64)
	if err != nil {
		return searchToken{}, invalid
	}
	if hash != queryHash(lq) {
		return searchToken{}, fmt.Errorf("%w: page token is for another query", ErrInvalid)
	}
	return searchToken{offset: offset, query: hash}, nil
}

// queryHash is the FNV-64a hash of a lower-cased query, binding a page token to it.
func queryHash(lq string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(lq))
	return h.Sum64()
}
