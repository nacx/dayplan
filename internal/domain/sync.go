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

// MaxSkew is how far ahead of the local wall clock a received stamp may be before it is clamped,
// so a device with a wrong clock can't win every conflict for years.
const MaxSkew = 24 * time.Hour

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

// Receive returns the clock after observing remote, and remote as the caller must store it:
// clamped to Wall = now (counter and replica kept) when remote.Wall is more than MaxSkew after
// now. The clock's next Tick is greater than the returned stamp.
func (c HLC) Receive(remote Stamp, now time.Time) (HLC, Stamp) {
	if limit := now.Add(MaxSkew).UnixMilli(); remote.Wall > limit {
		remote.Wall = now.UnixMilli()
	}
	// Keep this replica's ID: only the (Wall, Counter) position moves past the remote stamp, so
	// the next Tick is greater than it whatever the replica IDs.
	if c.last.Wall < remote.Wall || (c.last.Wall == remote.Wall && c.last.Counter < remote.Counter) {
		c.last.Wall, c.last.Counter = remote.Wall, remote.Counter
	}
	return c, remote
}

// TickAbove returns the clock after issuing a local stamp for a group whose stored stamp is floor
// (the zero Stamp when none), and that stamp. The stamp is Tick's when that is greater than
// floor, else (floor.Wall, floor.Counter+1, this replica), carrying into Wall when the counter is
// spent, so a local write always wins over the value it replaces. The clock adopts the stamp only
// up to (now+MaxSkew, 0), like Receive.
func (c HLC) TickAbove(now time.Time, _ Stamp) (HLC, Stamp) { return c.Tick(now) }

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
