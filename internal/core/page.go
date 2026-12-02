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
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/nacx/dayplan/internal/domain"
)

// Snapshot pages are a keyset over the order of sortTasks (day, rank, id): a page token holds
// the position of the last task of the previous page, and the next page starts right after it.
// Tasks added or changed between pages may be missed or seen twice; clients catch up with the
// change events newer than the first page's revision.

// tokenVersion prefixes every page token, so the format can change without misreading old ones.
const tokenVersion = "v1"

// cursor is the position of the last task of a page, in the range it was read from.
type cursor struct {
	day      domain.Day
	rank     string
	id       domain.ID
	from, to domain.Day
}

// encode returns the opaque page token for c: base64url("v1|day|rank|id|from|to").
func (c cursor) encode() string {
	raw := strings.Join([]string{tokenVersion, c.day.String(), c.rank, string(c.id), c.from.String(), c.to.String()}, "|")
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// after reports whether t comes after the cursor in (day, rank, id) order.
func (c cursor) after(t domain.Task) bool {
	return cmp.Or(t.Day.Compare(c.day), strings.Compare(t.Rank, c.rank), strings.Compare(string(t.ID), string(c.id))) > 0
}

// decodeCursor parses a page token read from the range [from, to]. A token that doesn't parse,
// or that belongs to another range, is an ErrInvalid.
func decodeCursor(token string, from, to domain.Day) (cursor, error) {
	invalid := fmt.Errorf("%w: page token", ErrInvalid)
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return cursor{}, invalid
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 6 || parts[0] != tokenVersion || parts[3] == "" {
		return cursor{}, invalid
	}
	var days [3]domain.Day
	for i, s := range []string{parts[1], parts[4], parts[5]} {
		if days[i], err = domain.ParseDay(s); err != nil {
			return cursor{}, invalid
		}
	}
	c := cursor{day: days[0], rank: parts[2], id: domain.ID(parts[3]), from: days[1], to: days[2]}
	if c.from != from || c.to != to {
		return cursor{}, fmt.Errorf("%w: page token is for the range %s..%s", ErrInvalid, c.from, c.to)
	}
	return c, nil
}

// pageSize returns the page size to use for a requested one: DefaultPageSize for 0 (or less),
// at most MaxPageSize.
func pageSize(requested int) int {
	if requested <= 0 {
		return DefaultPageSize
	}
	return min(requested, MaxPageSize)
}

// page returns the first size tasks of sorted (in sortTasks order) and the token of the next
// page of [from, to], or "" when there are no more tasks.
func page(sorted []domain.Task, size int, from, to domain.Day) ([]domain.Task, string) {
	if len(sorted) <= size {
		return sorted, ""
	}
	last := sorted[size-1]
	return sorted[:size:size], cursor{day: last.Day, rank: last.Rank, id: last.ID, from: from, to: to}.encode()
}
