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
	"math/rand/v2"
	"testing"
)

func TestRankBetween(t *testing.T) {
	tests := []struct {
		name, a, b, want string
	}{
		{"empty list", "", "", "V"},
		{"append", "V", "", "l"},
		{"prepend", "", "V", "G"},
		{"between", "F", "V", "N"},
		{"consecutive digits", "V", "W", "VV"},
		{"shared prefix", "VV", "VW", "VVV"},
		{"a shorter than b", "V", "V1", "V0V"},
		{"after last digit", "z", "", "zV"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RankBetween(tt.a, tt.b)
			if err != nil {
				t.Fatalf("RankBetween(%q, %q): %v", tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Errorf("RankBetween(%q, %q) = %q, want %q", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestRankBetweenInvalid(t *testing.T) {
	for _, tt := range []struct{ a, b string }{
		{"V", "V"}, {"W", "V"}, {"V0", ""}, {"", "a-"},
	} {
		if _, err := RankBetween(tt.a, tt.b); !errors.Is(err, ErrInvalidRank) {
			t.Errorf("RankBetween(%q, %q) err = %v, want ErrInvalidRank", tt.a, tt.b, err)
		}
	}
}

// Repeatedly inserting at random positions must keep every rank valid, unique and ordered.
func TestRankBetweenRandomInserts(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	ranks := []string{}
	for range 2000 {
		i := r.IntN(len(ranks) + 1)
		var a, b string
		if i > 0 {
			a = ranks[i-1]
		}
		if i < len(ranks) {
			b = ranks[i]
		}
		got, err := RankBetween(a, b)
		if err != nil {
			t.Fatalf("RankBetween(%q, %q): %v", a, b, err)
		}
		if got <= a || (b != "" && got >= b) || !validRank(got) {
			t.Fatalf("RankBetween(%q, %q) = %q, not strictly between", a, b, got)
		}
		ranks = append(ranks[:i], append([]string{got}, ranks[i:]...)...)
	}
}
