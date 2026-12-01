// Copyright 2026 The dayplan Authors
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

package domain

import (
	"errors"
	"strings"
)

// Ranks are fractional indexes: strings over a base-62 alphabet, compared as plain strings,
// that never end in the zero digit. Between any two ranks there is always another one, so
// moving a task only rewrites the moved task's rank. See docs/adr/0006-fractional-ranking.md.
const rankDigits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// ErrInvalidRank is returned for ranks that are malformed or out of order.
var ErrInvalidRank = errors.New("invalid rank")

// RankBetween returns a rank strictly between a and b. An empty a means "before everything"
// and an empty b means "after everything", so RankBetween("", "") is the first rank of an
// empty list and RankBetween(last, "") appends.
func RankBetween(a, b string) (string, error) {
	if !validRank(a) || !validRank(b) || (b != "" && a >= b) {
		return "", ErrInvalidRank
	}
	return midpoint(a, b), nil
}

func validRank(r string) bool {
	if r == "" {
		return true
	}
	if r[len(r)-1] == rankDigits[0] {
		return false
	}
	for i := 0; i < len(r); i++ {
		if strings.IndexByte(rankDigits, r[i]) < 0 {
			return false
		}
	}
	return true
}

// midpoint requires a < b (b == "" meaning +infinity) and neither ending in the zero digit.
func midpoint(a, b string) string {
	if b != "" {
		// Keep the longest common prefix, treating a as padded with zero digits.
		n := 0
		for n < len(b) && digitAt(a, n) == b[n] {
			n++
		}
		if n > 0 {
			rest := ""
			if n < len(a) {
				rest = a[n:]
			}
			return b[:n] + midpoint(rest, b[n:])
		}
	}
	digitA := 0
	if a != "" {
		digitA = strings.IndexByte(rankDigits, a[0])
	}
	digitB := len(rankDigits)
	if b != "" {
		digitB = strings.IndexByte(rankDigits, b[0])
	}
	if digitB-digitA > 1 {
		return string(rankDigits[(digitA+digitB+1)/2])
	}
	// Consecutive digits: keep a's digit and go one level deeper.
	if len(b) > 1 {
		return b[:1]
	}
	rest := ""
	if len(a) > 1 {
		rest = a[1:]
	}
	return string(rankDigits[digitA]) + midpoint(rest, "")
}

func digitAt(s string, i int) byte {
	if i < len(s) {
		return s[i]
	}
	return rankDigits[0]
}
