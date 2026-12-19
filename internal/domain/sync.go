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
	"cmp"
	"math"
	"time"
)

// Stamp orders writes across replicas (ADR 0029): wall-clock milliseconds, then a counter, then
// the replica ID. Two replicas never issue the same stamp, so stamps never tie.
type Stamp struct {
	// Wall is a Unix time in milliseconds.
	Wall    int64
	Counter uint32
	Replica string
}

// Compare returns -1, 0 or +1 as s is before, equal to or after o, by (Wall, Counter, Replica).
func (s Stamp) Compare(o Stamp) int {
	if c := cmp.Compare(s.Wall, o.Wall); c != 0 {
		return c
	}
	if c := cmp.Compare(s.Counter, o.Counter); c != 0 {
		return c
	}
	return cmp.Compare(s.Replica, o.Replica)
}

// MaxSkew is how far ahead of the local wall clock the clock may move: a received stamp further
// ahead is stored as received, but the clock stops at now+MaxSkew, so a device with a wrong clock
// can't drag every replica's stamps years ahead.
const MaxSkew = 24 * time.Hour

// MaxStampWall is the latest wall time a stamp may carry: the end of LastDay, in Unix
// milliseconds (docs/adr/0033-remote-merge-and-effective-state.md).
var MaxStampWall = time.Date(LastDay.Year, LastDay.Month, LastDay.Day, 23, 59, 59, 999_000_000, time.UTC).UnixMilli()

// ValidStamp reports whether s may be stored and sent: its wall time is in 1..MaxStampWall. One
// rule for received and issued stamps: a replica never issues a stamp its peers would reject, so a
// local write whose stamp above a stored one would be invalid (another device wrote that register
// at the very limit) is refused instead of splitting the register across replicas.
func ValidStamp(s Stamp) bool { return s.Wall > 0 && s.Wall <= MaxStampWall }

// HLC is a hybrid logical clock (ADR 0029). It is a value: Tick and Receive return the next
// state, so a caller adopts it only once the writes it stamped are committed.
type HLC struct{ last Stamp }

// NewHLC returns the clock of replica, resuming after last (the zero Stamp for a new replica;
// last.Replica is ignored).
func NewHLC(replica string, last Stamp) HLC {
	last.Replica = replica
	return HLC{last: last}
}

// Last returns the latest stamp issued or received.
func (c HLC) Last() Stamp { return c.last }

// Tick returns the clock after issuing a local stamp, and that stamp: greater than Last, with
// Wall = max(now, Last.Wall) and the counter reset to 0 when Wall moves forward. A spent counter
// (math.MaxUint32) carries into Wall instead of wrapping.
func (c HLC) Tick(now time.Time) (HLC, Stamp) {
	next := Stamp{Wall: now.UnixMilli(), Replica: c.last.Replica}
	switch {
	case next.Wall > c.last.Wall:
	case c.last.Counter == math.MaxUint32:
		// The counter is spent (a remote stamp can set it): carry into the wall instead of
		// wrapping, so the stamp still moves forward.
		next.Wall = c.last.Wall + 1
	default:
		next.Wall, next.Counter = c.last.Wall, c.last.Counter+1
	}
	return HLC{last: next}, next
}

// Receive returns the clock after observing remote: past remote's (Wall, Counter), so the next
// Tick is greater than it, but never past (now+MaxSkew, 0). The caller stores remote as received
// (so every replica decides each merge alike); only the clock is capped, so a device with a wrong
// clock can't drag this replica's stamps years ahead (docs/adr/0033-remote-merge-and-effective-state.md).
func (c HLC) Receive(remote Stamp, now time.Time) HLC { return c.adopt(remote, now) }

// TickAbove returns the clock after issuing a local stamp for a group whose stored stamp is floor
// (the zero Stamp when none), and that stamp. The stamp is Tick's when that is greater than
// floor, else (floor.Wall, floor.Counter+1, this replica), carrying into Wall when the counter is
// spent, so a local write always wins over the value it replaces. The clock adopts the stamp only
// up to (now+MaxSkew, 0), like Receive.
func (c HLC) TickAbove(now time.Time, floor Stamp) (HLC, Stamp) {
	c, st := c.Tick(now)
	if st.Compare(floor) > 0 {
		return c, st
	}
	st = Stamp{Wall: floor.Wall, Counter: floor.Counter + 1, Replica: c.last.Replica}
	if floor.Counter == math.MaxUint32 {
		st.Wall, st.Counter = floor.Wall+1, 0
		if floor.Wall == math.MaxInt64 {
			// Saturate rather than wrap below the floor. Received stamps are bounded by
			// MaxStampWall, so only a corrupt stored stamp gets here.
			st.Wall, st.Counter = math.MaxInt64, math.MaxUint32
		}
	}
	return c.adopt(st, now), st
}

// adopt returns the clock moved past s's (Wall, Counter), capped at (now+MaxSkew, 0). It keeps
// this replica's ID, so the next Tick is greater than s whatever the replica IDs.
func (c HLC) adopt(s Stamp, now time.Time) HLC {
	if limit := now.Add(MaxSkew).UnixMilli(); s.Wall > limit {
		s.Wall, s.Counter = limit, 0
	}
	if c.last.Wall < s.Wall || (c.last.Wall == s.Wall && c.last.Counter < s.Counter) {
		c.last.Wall, c.last.Counter = s.Wall, s.Counter
	}
	return c
}

// Entity is a synced entity type.
type Entity string

// Synced entity types.
const (
	EntityTask     Entity = "task"
	EntityLink     Entity = "link"
	EntitySeries   Entity = "series"
	EntityReminder Entity = "reminder"
)

// Group is a field group of an entity: the unit a merge keeps or replaces (ADR 0029's table).
type Group string

// Field groups, by entity.
const (
	// Task groups.
	GroupAlive     Group = "alive"
	GroupPosition  Group = "position"
	GroupStatus    Group = "status"
	GroupTitle     Group = "title"
	GroupNotes     Group = "notes"
	GroupPriority  Group = "priority"
	GroupCollapsed Group = "collapsed"
	GroupSeries    Group = "series"
	// GroupLink is a link's only group.
	GroupLink Group = "link"
	// Series groups.
	GroupPresent Group = "present"
	GroupRule    Group = "rule"
	GroupOpen    Group = "open"
	// GroupReminder is a reminder's only group.
	GroupReminder Group = "reminder"
)

// PairID is the entity ID of the link on p: "<Lo>/<Hi>", whatever the link's direction.
func PairID(p Pair) string { return string(p.Lo) + "/" + string(p.Hi) }
