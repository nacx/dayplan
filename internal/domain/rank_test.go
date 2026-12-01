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
