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

// AC-23: receiving a remote stamp within the skew moves the clock past it.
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
		{"exactly MaxSkew ahead is not clamped", Stamp{}, Stamp{Wall: ms(hlcNow.Add(MaxSkew)), Replica: "a"}},
		{"remote behind", Stamp{Wall: ms(hlcNow)}, Stamp{Wall: ms(hlcNow) - 1000, Replica: "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := NewHLC("m", tt.last).Receive(tt.remote, hlcNow)
			if got != tt.remote {
				t.Errorf("Receive returned %+v, want the remote stamp unchanged %+v", got, tt.remote)
			}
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
	c, _ := NewHLC("m", Stamp{Wall: ms(hlcNow)}).Receive(remote, hlcNow)
	c, next := c.Tick(hlcNow)
	if next.Compare(remote) <= 0 {
		t.Fatalf("Tick %+v not after remote %+v", next, remote)
	}
	if _, after := c.Tick(hlcNow); after.Compare(next) <= 0 {
		t.Errorf("second Tick %+v not after %+v", after, next)
	}
}

// AC-24: a remote stamp more than MaxSkew ahead is clamped to the local wall clock.
func TestHLCReceiveClampsFarFuture(t *testing.T) {
	remote := Stamp{Wall: ms(hlcNow.Add(MaxSkew)) + 1, Counter: 4, Replica: "a"}
	c, got := NewHLC("m", Stamp{Wall: ms(hlcNow) - 10}).Receive(remote, hlcNow)
	want := Stamp{Wall: ms(hlcNow), Counter: 4, Replica: "a"}
	if got != want {
		t.Fatalf("Receive = %+v, want %+v", got, want)
	}
	later := hlcNow.Add(3 * time.Second)
	_, next := c.Tick(later)
	if next.Wall > ms(later) {
		t.Errorf("next Tick wall %d is past the local clock %d: the far-future stamp leaked", next.Wall, ms(later))
	}
	if next.Compare(got) <= 0 {
		t.Errorf("next Tick %+v not after the clamped stamp %+v", next, got)
	}
	// Ticking in the same millisecond as the clamp still moves past it.
	_, same := c.Tick(hlcNow)
	if same.Compare(got) <= 0 || same.Wall != ms(hlcNow) {
		t.Errorf("Tick at now = %+v, want after %+v at wall %d", same, got, ms(hlcNow))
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
