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

// LinkKind is the kind of a link: a hard Blocks link or a soft DependsOn link. The zero value
// is not a valid kind.
type LinkKind int8

// Link kinds.
const (
	// LinkBlocks is a hard link: the dependent is blocked while the prerequisite is unfinished.
	LinkBlocks LinkKind = iota + 1
	// LinkDependsOn is a soft link: informational only.
	LinkDependsOn
)

// Link joins two different tasks. Prereq blocks (or is depended on by) Dependent.
type Link struct {
	Prereq, Dependent ID
	Kind              LinkKind
}

// Pair is the unordered pair of task IDs a link joins, with Lo < Hi. At most one link exists
// per Pair.
type Pair struct{ Lo, Hi ID }

// PairOf returns the Pair of a and b, whatever their order. a == b is the caller's error.
func PairOf(a, b ID) Pair {
	if b < a {
		a, b = b, a
	}
	return Pair{Lo: a, Hi: b}
}

// Pair returns the unordered pair of tasks l joins.
func (l Link) Pair() Pair { return PairOf(l.Prereq, l.Dependent) }

// LinkRole is how a link reads from one of its tasks. The zero value is not a valid role.
type LinkRole int8

// Link roles.
const (
	// RoleBlockedBy: this task is the dependent of a Blocks link.
	RoleBlockedBy LinkRole = iota + 1
	// RoleBlocks: this task is the prerequisite of a Blocks link.
	RoleBlocks
	// RoleDependsOn: this task is the dependent of a DependsOn link.
	RoleDependsOn
	// RoleNeededBy: this task is the prerequisite of a DependsOn link.
	RoleNeededBy
)

// Role returns how l reads from task id, and the other task. ok is false if id isn't an end
// of l.
func (l Link) Role(id ID) (role LinkRole, other ID, ok bool) {
	switch {
	case id == l.Dependent && l.Kind == LinkBlocks:
		return RoleBlockedBy, l.Prereq, true
	case id == l.Prereq && l.Kind == LinkBlocks:
		return RoleBlocks, l.Dependent, true
	case id == l.Dependent && l.Kind == LinkDependsOn:
		return RoleDependsOn, l.Prereq, true
	case id == l.Prereq && l.Kind == LinkDependsOn:
		return RoleNeededBy, l.Dependent, true
	}
	return 0, "", false
}

// Reaches reports whether to is reachable from from by following next (prerequisite →
// dependents). A task reaches itself. It is an iterative depth-first search that visits each
// task once.
func Reaches(from, to ID, next func(ID) []ID) bool {
	if from == to {
		return true
	}
	seen := map[ID]bool{from: true}
	stack := []ID{from}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, n := range next(id) {
			if n == to {
				return true
			}
			if !seen[n] {
				seen[n] = true
				stack = append(stack, n)
			}
		}
	}
	return false
}

// Blocked reports whether task id is blocked given its live links and whether each
// prerequisite is done: true if any Blocks link into id has an unfinished prerequisite.
func Blocked(id ID, links []Link, done func(ID) bool) bool {
	for _, l := range links {
		if l.Kind == LinkBlocks && l.Dependent == id && !done(l.Prereq) {
			return true
		}
	}
	return false
}
