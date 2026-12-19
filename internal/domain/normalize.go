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
	"slices"
	"strings"
)

// The effective state (docs/adr/0029-sync-model.md, docs/adr/0033-remote-merge-and-effective-state.md):
// after a merge, the stored registers may break an invariant each replica enforced locally. These
// pure rules decide, the same way on every replica, which stored parents and links don't take
// effect. They take registers oldest stamp first and keep each one that doesn't break an invariant
// against those kept so far, so in a single cycle the newest loses.

// IgnoredParents returns the tasks whose stored parent the effective state ignores. tasks are
// the live tasks with their stored ParentID, and position gives each task's position stamp.
// Tasks are taken in increasing (position stamp, ID) order; a task keeps its parent only if,
// given the parents kept so far, the parent is in tasks, is not the task itself, is on the
// task's day, is top-level, and the task has no kept subtask.
func IgnoredParents(tasks map[ID]Task, position func(ID) Stamp) map[ID]bool {
	type entry struct {
		id ID
		st Stamp
	}
	var order []entry
	for id, t := range tasks {
		if t.ParentID != "" {
			order = append(order, entry{id, position(id)})
		}
	}
	if len(order) == 0 {
		return nil
	}
	slices.SortFunc(order, func(a, b entry) int { return cmp.Or(a.st.Compare(b.st), strings.Compare(string(a.id), string(b.id))) })
	kept := make(map[ID]ID, len(order)) // task → kept parent
	hasChild := make(map[ID]bool, len(order))
	var ignored map[ID]bool
	for _, e := range order {
		t := tasks[e.id]
		p, ok := tasks[t.ParentID]
		if ok && p.ID != t.ID && p.Day == t.Day && kept[p.ID] == "" && !hasChild[t.ID] {
			kept[t.ID] = p.ID
			hasChild[p.ID] = true
			continue
		}
		if ignored == nil {
			ignored = make(map[ID]bool)
		}
		ignored[t.ID] = true
	}
	return ignored
}

// AbsentLinks returns the pairs of the links the effective state treats as absent. live are the
// stored links whose two tasks are live (only Blocks links are considered), and link gives each
// pair's link stamp. Links are taken in increasing (link stamp, pair) order; a link that would
// close a cycle with the links kept so far is absent.
func AbsentLinks(live []Link, link func(Pair) Stamp) map[Pair]bool {
	type entry struct {
		l  Link
		st Stamp
	}
	var order []entry
	for _, l := range live {
		if l.Kind == LinkBlocks {
			order = append(order, entry{l, link(l.Pair())})
		}
	}
	if len(order) < 2 {
		return nil
	}
	slices.SortFunc(order, func(a, b entry) int {
		return cmp.Or(a.st.Compare(b.st), strings.Compare(PairID(a.l.Pair()), PairID(b.l.Pair())))
	})
	dependents := make(map[ID][]ID, len(order))
	next := func(id ID) []ID { return dependents[id] }
	var absent map[Pair]bool
	for _, e := range order {
		if Reaches(e.l.Dependent, e.l.Prereq, next) {
			if absent == nil {
				absent = make(map[Pair]bool)
			}
			absent[e.l.Pair()] = true
			continue
		}
		dependents[e.l.Prereq] = append(dependents[e.l.Prereq], e.l.Dependent)
	}
	return absent
}
