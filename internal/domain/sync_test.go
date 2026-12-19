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

package domain

import (
	"math"
	"testing"
	"time"
)

var hlcNow = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func ms(t time.Time) int64 { return t.UnixMilli() }

func TestStampCompare(t *testing.T) {
	base := Stamp{Wall: 10, Counter: 2, Replica: "b"}
	tests := []struct {
		name string
		o    Stamp
		want int
	}{
		{"equal", base, 0},
		{"later wall", Stamp{Wall: 11, Counter: 0, Replica: "a"}, -1},
		{"earlier wall", Stamp{Wall: 9, Counter: 9, Replica: "z"}, 1},
		{"higher counter", Stamp{Wall: 10, Counter: 3, Replica: "a"}, -1},
		{"lower counter", Stamp{Wall: 10, Counter: 1, Replica: "z"}, 1},
		{"replica breaks the tie", Stamp{Wall: 10, Counter: 2, Replica: "c"}, -1},
		{"lower replica", Stamp{Wall: 10, Counter: 2, Replica: "a"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := base.Compare(tt.o); got != tt.want {
				t.Errorf("Compare(%+v) = %d, want %d", tt.o, got, tt.want)
			}
		})
	}
}

func TestHLCTick(t *testing.T) {
	tests := []struct {
		name string
		last Stamp
		now  time.Time
		want Stamp
	}{
		{"new replica", Stamp{}, hlcNow, Stamp{Wall: ms(hlcNow), Replica: "r"}},
		{
			"wall moves forward: counter resets",
			Stamp{Wall: ms(hlcNow) - 5, Counter: 7},
			hlcNow,
			Stamp{Wall: ms(hlcNow), Replica: "r"},
		},
		{
			"same millisecond: counter grows",
			Stamp{Wall: ms(hlcNow), Counter: 3},
			hlcNow,
			Stamp{Wall: ms(hlcNow), Counter: 4, Replica: "r"},
		},
		{
			"wall clock went back: keeps last wall",
			Stamp{Wall: ms(hlcNow) + 60_000, Counter: 1},
			hlcNow,
			Stamp{Wall: ms(hlcNow) + 60_000, Counter: 2, Replica: "r"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewHLC("r", tt.last)
			next, got := c.Tick(tt.now)
			if got != tt.want {
				t.Fatalf("Tick = %+v, want %+v", got, tt.want)
			}
			if got.Compare(c.Last()) <= 0 {
				t.Errorf("Tick %+v not after Last %+v", got, c.Last())
			}
			if next.Last() != got {
				t.Errorf("next.Last = %+v, want %+v", next.Last(), got)
			}
		})
	}
}

func TestHLCTickIsAValue(t *testing.T) {
	c := NewHLC("r", Stamp{})
	_, first := c.Tick(hlcNow)
	_, again := c.Tick(hlcNow)
	if first != again {
		t.Errorf("ticking the same clock twice: %+v then %+v; Tick must not mutate", first, again)
	}
}

func TestHLCTicksIncrease(t *testing.T) {
	c := NewHLC("r", Stamp{})
	var prev Stamp
	for i, now := range []time.Time{hlcNow, hlcNow, hlcNow.Add(-time.Hour), hlcNow.Add(time.Millisecond), hlcNow} {
		var s Stamp
		c, s = c.Tick(now)
		if i > 0 && s.Compare(prev) <= 0 {
			t.Fatalf("tick %d: %+v not after %+v", i, s, prev)
		}
		prev = s
	}
}

// Receiving a remote stamp within the skew moves the clock past it.
func TestHLCReceiveAdvancesPastRemote(t *testing.T) {
	tests := []struct {
		name   string
		last   Stamp
		remote Stamp
	}{
		{"remote ahead by an hour", Stamp{Wall: ms(hlcNow)}, Stamp{Wall: ms(hlcNow.Add(time.Hour)), Counter: 5, Replica: "a"}},
		{
			"same wall, higher counter, lower replica",
			Stamp{Wall: ms(hlcNow), Counter: 1},
			Stamp{Wall: ms(hlcNow), Counter: 9, Replica: "a"},
		},
		{
			"same position, higher replica",
			Stamp{Wall: ms(hlcNow), Counter: 1},
			Stamp{Wall: ms(hlcNow), Counter: 1, Replica: "zzz"},
		},
		{"exactly MaxSkew ahead is not capped", Stamp{}, Stamp{Wall: ms(hlcNow.Add(MaxSkew)), Replica: "a"}},
		{"remote behind", Stamp{Wall: ms(hlcNow)}, Stamp{Wall: ms(hlcNow) - 1000, Replica: "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewHLC("m", tt.last).Receive(tt.remote, hlcNow)
			_, next := c.Tick(hlcNow)
			if next.Compare(tt.remote) <= 0 {
				t.Errorf("next Tick %+v not after remote %+v", next, tt.remote)
			}
			if next.Replica != "m" {
				t.Errorf("next Tick replica %q, want this replica's", next.Replica)
			}
		})
	}
}

// A remote stamp with a spent counter still leaves the next Tick after it (no uint32 wrap).
func TestHLCReceiveSpentCounter(t *testing.T) {
	remote := Stamp{Wall: ms(hlcNow) + 5, Counter: math.MaxUint32, Replica: "zzz"}
	c := NewHLC("m", Stamp{Wall: ms(hlcNow)}).Receive(remote, hlcNow)
	c, next := c.Tick(hlcNow)
	if next.Compare(remote) <= 0 {
		t.Fatalf("Tick %+v not after remote %+v", next, remote)
	}
	if _, after := c.Tick(hlcNow); after.Compare(next) <= 0 {
		t.Errorf("second Tick %+v not after %+v", after, next)
	}
}

// A remote stamp more than MaxSkew ahead moves the clock only to now+MaxSkew: the stamp itself is
// the caller's to store unchanged (AC-13).
func TestHLCReceiveCapsTheClock(t *testing.T) {
	remote := Stamp{Wall: ms(hlcNow.Add(2 * 365 * 24 * time.Hour)), Counter: 4, Replica: "a"}
	c := NewHLC("m", Stamp{Wall: ms(hlcNow) - 10}).Receive(remote, hlcNow)
	limit := ms(hlcNow.Add(MaxSkew))
	if got := c.Last(); got.Wall != limit || got.Counter != 0 {
		t.Fatalf("clock after Receive = %+v, want capped at (%d, 0)", got, limit)
	}
	_, next := c.Tick(hlcNow)
	if next.Wall != limit || next.Counter != 1 {
		t.Errorf("next Tick = %+v, want (%d, 1)", next, limit)
	}
	if next.Compare(remote) >= 0 {
		t.Errorf("next Tick %+v caught up with the far-future stamp %+v", next, remote)
	}
}

// TickAbove stamps a local write above the group's stored stamp, and moves the clock only up to
// now+MaxSkew (AC-12, AC-13).
func TestHLCTickAbove(t *testing.T) {
	limit := ms(hlcNow.Add(MaxSkew))
	far := Stamp{Wall: ms(hlcNow.Add(2 * 365 * 24 * time.Hour)), Counter: 7, Replica: "a"}
	tests := []struct {
		name      string
		last      Stamp
		floor     Stamp
		want      Stamp // the stamp issued
		wantClock Stamp // the clock's Last afterwards (Replica "m")
	}{
		{
			"no floor: a plain tick",
			Stamp{Wall: ms(hlcNow) - 5},
			Stamp{},
			Stamp{Wall: ms(hlcNow), Replica: "m"},
			Stamp{Wall: ms(hlcNow), Replica: "m"},
		},
		{
			"floor behind the tick",
			Stamp{Wall: ms(hlcNow) - 5},
			Stamp{Wall: ms(hlcNow) - 1, Counter: 3, Replica: "zzz"},
			Stamp{Wall: ms(hlcNow), Replica: "m"},
			Stamp{Wall: ms(hlcNow), Replica: "m"},
		},
		{
			"floor at the tick's position from a higher replica",
			Stamp{Wall: ms(hlcNow) - 5},
			Stamp{Wall: ms(hlcNow), Replica: "zzz"},
			Stamp{Wall: ms(hlcNow), Counter: 1, Replica: "m"},
			Stamp{Wall: ms(hlcNow), Counter: 1, Replica: "m"},
		},
		{
			"floor an hour ahead",
			Stamp{Wall: ms(hlcNow)},
			Stamp{Wall: ms(hlcNow.Add(time.Hour)), Counter: 2, Replica: "a"},
			Stamp{Wall: ms(hlcNow.Add(time.Hour)), Counter: 3, Replica: "m"},
			Stamp{Wall: ms(hlcNow.Add(time.Hour)), Counter: 3, Replica: "m"},
		},
		{
			"floor with a spent counter",
			Stamp{Wall: ms(hlcNow)},
			Stamp{Wall: ms(hlcNow) + 9, Counter: math.MaxUint32, Replica: "a"},
			Stamp{Wall: ms(hlcNow) + 10, Replica: "m"},
			Stamp{Wall: ms(hlcNow) + 10, Replica: "m"},
		},
		{
			"floor past the cap",
			Stamp{Wall: ms(hlcNow)},
			far,
			Stamp{Wall: far.Wall, Counter: far.Counter + 1, Replica: "m"},
			Stamp{Wall: limit, Replica: "m"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := NewHLC("m", tt.last).TickAbove(hlcNow, tt.floor)
			if got != tt.want {
				t.Errorf("TickAbove = %+v, want %+v", got, tt.want)
			}
			if got.Compare(tt.floor) <= 0 {
				t.Errorf("stamp %+v not above floor %+v", got, tt.floor)
			}
			if c.Last() != tt.wantClock {
				t.Errorf("clock after TickAbove = %+v, want %+v", c.Last(), tt.wantClock)
			}
		})
	}
}

// Two local writes to the same far-future group: each stamp is above the one before.
func TestHLCTickAboveRepeated(t *testing.T) {
	far := Stamp{Wall: ms(hlcNow.Add(2 * 365 * 24 * time.Hour)), Replica: "a"}
	c, first := NewHLC("m", Stamp{}).TickAbove(hlcNow, far)
	_, second := c.TickAbove(hlcNow, first)
	if second.Compare(first) <= 0 {
		t.Errorf("second write %+v not above the first %+v", second, first)
	}
}

func TestPairID(t *testing.T) {
	a, b := ID("0192-aaaa"), ID("0192-bbbb")
	if PairID(PairOf(a, b)) != PairID(PairOf(b, a)) {
		t.Fatal("PairID depends on orientation")
	}
	if got := PairID(Link{Prereq: b, Dependent: a, Kind: LinkBlocks}.Pair()); got != "0192-aaaa/0192-bbbb" {
		t.Errorf("PairID = %q", got)
	}
}

// A floor at the very top of the stamp range saturates instead of wrapping below it, and a floor
// at MaxStampWall still leaves room (apply-remote review r1 FX-1).
func TestHLCTickAboveNeverWraps(t *testing.T) {
	top := Stamp{Wall: math.MaxInt64, Counter: math.MaxUint32, Replica: "a"}
	_, got := NewHLC("m", Stamp{}).TickAbove(hlcNow, top)
	if got.Wall != math.MaxInt64 || got.Counter != math.MaxUint32 {
		t.Errorf("TickAbove at the top = %+v, want saturated at (MaxInt64, MaxUint32)", got)
	}
	bound := Stamp{Wall: MaxStampWall, Counter: math.MaxUint32, Replica: "a"}
	if _, got := NewHLC("m", Stamp{}).TickAbove(hlcNow, bound); got.Compare(bound) <= 0 {
		t.Errorf("TickAbove(%+v) = %+v, want above it", bound, got)
	}
	if MaxStampWall <= 0 || MaxStampWall >= math.MaxInt64/2 {
		t.Errorf("MaxStampWall = %d, want a far-future bound well below MaxInt64", MaxStampWall)
	}
}

// One rule for received and issued stamps: a stamp issued above the highest valid one is invalid
// (the caller refuses the write); one issued above any lower valid stamp is valid (review r2).
func TestValidStampRoundTrip(t *testing.T) {
	for _, tt := range []struct {
		floor Stamp
		valid bool // whether the stamp TickAbove issues above floor is valid
	}{
		{Stamp{Wall: MaxStampWall, Counter: math.MaxUint32 - 1, Replica: "a"}, true},
		{Stamp{Wall: MaxStampWall - 1, Counter: math.MaxUint32, Replica: "a"}, true},
		{Stamp{Wall: MaxStampWall, Counter: math.MaxUint32, Replica: "a"}, false},
		{Stamp{Wall: 1, Replica: "a"}, true},
	} {
		if !ValidStamp(tt.floor) {
			t.Fatalf("floor %+v is not valid", tt.floor)
		}
		_, got := NewHLC("m", Stamp{}).TickAbove(hlcNow, tt.floor)
		if got.Compare(tt.floor) <= 0 {
			t.Errorf("TickAbove(%+v) = %+v, not above it", tt.floor, got)
		}
		if ValidStamp(got) != tt.valid {
			t.Errorf("TickAbove(%+v) = %+v, valid %v, want %v", tt.floor, got, ValidStamp(got), tt.valid)
		}
	}
	for _, s := range []Stamp{{Wall: 0}, {Wall: -1}, {Wall: MaxStampWall + 1}, {Wall: math.MaxInt64}} {
		if ValidStamp(s) {
			t.Errorf("ValidStamp(%+v) = true", s)
		}
	}
}
