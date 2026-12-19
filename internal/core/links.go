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
	"fmt"
	"slices"
	"strings"

	"github.com/nacx/dayplan/internal/domain"
)

// linkGraph is the in-memory index of every stored link, including links whose tasks are
// deleted: a link is live only while both of its tasks are (see live), so undoing a delete
// brings its links back. See docs/adr/0018-task-links.md.
type linkGraph struct {
	byPair map[domain.Pair]domain.Link
	byTask map[domain.ID]map[domain.Pair]struct{} // the pairs of each task's links
}

// newLinkGraph returns a graph holding links.
func newLinkGraph(links []domain.Link) linkGraph {
	g := linkGraph{
		byPair: make(map[domain.Pair]domain.Link, len(links)),
		byTask: make(map[domain.ID]map[domain.Pair]struct{}, 2*len(links)),
	}
	for _, l := range links {
		g.set(l)
	}
	return g
}

// get returns the link on pair p, if any.
func (g linkGraph) get(p domain.Pair) (domain.Link, bool) {
	l, ok := g.byPair[p]
	return l, ok
}

// set stores l, replacing any link on its pair.
func (g linkGraph) set(l domain.Link) {
	p := l.Pair()
	g.byPair[p] = l
	for _, id := range []domain.ID{p.Lo, p.Hi} {
		ps := g.byTask[id]
		if ps == nil {
			ps = make(map[domain.Pair]struct{})
			g.byTask[id] = ps
		}
		ps[p] = struct{}{}
	}
}

// remove deletes the link on pair p; an absent link is not an error.
func (g linkGraph) remove(p domain.Pair) {
	delete(g.byPair, p)
	for _, id := range []domain.ID{p.Lo, p.Hi} {
		if ps := g.byTask[id]; ps != nil {
			delete(ps, p)
			if len(ps) == 0 {
				delete(g.byTask, id)
			}
		}
	}
}

// live returns the links of task id whose both ends are live per isLive, in no fixed order.
func (g linkGraph) live(id domain.ID, isLive func(domain.ID) bool) []domain.Link {
	ps := g.byTask[id]
	if len(ps) == 0 {
		return nil
	}
	out := make([]domain.Link, 0, len(ps))
	for p := range ps {
		if l := g.byPair[p]; isLive(l.Prereq) && isLive(l.Dependent) {
			out = append(out, l)
		}
	}
	return out
}

// neighbours returns the other ends of every stored link of task id, live or not, in no fixed
// order.
func (g linkGraph) neighbours(id domain.ID) []domain.ID {
	ps := g.byTask[id]
	if len(ps) == 0 {
		return nil
	}
	out := make([]domain.ID, 0, len(ps))
	for p := range ps {
		if p.Lo == id {
			out = append(out, p.Hi)
		} else {
			out = append(out, p.Lo)
		}
	}
	return out
}

// isLive reports whether task id is live. Must be called with mu held.
func (s *Service) isLive(id domain.ID) bool {
	_, ok := s.tasks[id]
	return ok
}

// relations returns the derived per-task state of task id: its live links, sorted by role then
// other task, whether it is blocked (its phase is Blocked, or an unfinished task blocks it), and
// its active reminder. Must be called with mu held.
func (s *Service) relations(id domain.ID) Relations {
	rel := Relations{Reminder: s.reminderOf(id), Blocked: s.tasks[id].Phase == domain.PhaseBlocked}
	links := s.links.live(id, s.isLive)
	if len(links) == 0 {
		return rel
	}
	refs := make([]LinkRef, 0, len(links))
	for _, l := range links {
		if role, other, ok := l.Role(id); ok {
			refs = append(refs, LinkRef{Other: other, Role: role})
		}
	}
	slices.SortFunc(refs, func(a, b LinkRef) int {
		return cmp.Or(cmp.Compare(a.Role, b.Role), cmp.Compare(a.Other, b.Other))
	})
	rel.Links = refs
	rel.Blocked = rel.Blocked || domain.Blocked(id, links, func(p domain.ID) bool { return s.tasks[p].Done() })
	return rel
}

// equalRelations reports whether a and b are the same relations.
func equalRelations(a, b Relations) bool {
	return a.Blocked == b.Blocked && a.Reminder.Equal(b.Reminder) && slices.Equal(a.Links, b.Links)
}

// touched returns the tasks st changes, both ends of the links it writes and the tasks whose
// reminders it writes, sorted by ID, each once.
func (s step) touched() []domain.ID {
	ids := make([]domain.ID, 0, len(s.after)+2*len(s.linksAfter)+len(s.remindersAfter))
	for id := range s.after {
		ids = append(ids, id)
	}
	for p := range s.linksAfter {
		ids = append(ids, p.Lo, p.Hi)
	}
	for id := range s.remindersAfter {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// neighbourRelations returns the relations of the live neighbours of the touched tasks (sorted)
// that aren't touched themselves; nil if there are none. Must be called with mu held.
func (s *Service) neighbourRelations(touched []domain.ID) map[domain.ID]Relations {
	var rel map[domain.ID]Relations
	for _, id := range touched {
		for _, n := range s.links.neighbours(id) {
			if _, seen := rel[n]; seen || !s.isLive(n) {
				continue
			}
			if _, isTouched := slices.BinarySearch(touched, n); isTouched {
				continue
			}
			if rel == nil {
				rel = make(map[domain.ID]Relations)
			}
			rel[n] = s.relations(n)
		}
	}
	return rel
}

// affected returns the event of a step on the touched tasks (sorted), after it is applied to
// memory: the live touched tasks, plus each live neighbour of theirs whose relations differ
// from rel0 (or that has no rel0), sorted by ID, with the relations of each. Must be called
// with mu held.
func (s *Service) affected(touched []domain.ID, rel0 map[domain.ID]Relations) ([]domain.Task, map[domain.ID]Relations) {
	var (
		tasks []domain.Task
		rel   map[domain.ID]Relations
	)
	add := func(t domain.Task, r Relations) {
		if rel == nil {
			rel = make(map[domain.ID]Relations, len(touched))
		}
		tasks = append(tasks, t)
		rel[t.ID] = r
	}
	for _, id := range touched {
		if t, ok := s.tasks[id]; ok {
			add(t, s.relations(id))
		}
	}
	widened := false
	for _, id := range touched {
		for _, n := range s.links.neighbours(id) {
			t, live := s.tasks[n]
			if !live {
				continue
			}
			if _, seen := rel[n]; seen {
				continue // touched, or already added
			}
			if _, isTouched := slices.BinarySearch(touched, n); isTouched {
				continue
			}
			r := s.relations(n)
			if old, ok := rel0[n]; ok && equalRelations(old, r) {
				continue
			}
			add(t, r)
			widened = true
		}
	}
	if widened {
		slices.SortFunc(tasks, func(a, b domain.Task) int { return cmp.Compare(a.ID, b.ID) })
	}
	return tasks, rel
}

// wouldCycle reports whether linking dependent as blocked by prereq would close a cycle of
// live Blocks links, as if any existing link between the two were replaced first. Must be
// called with mu held.
func (s *Service) wouldCycle(dependent, prereq domain.ID) bool {
	replaced := domain.PairOf(dependent, prereq)
	return domain.Reaches(dependent, prereq, func(id domain.ID) []domain.ID {
		var out []domain.ID
		for p := range s.links.byTask[id] {
			if p == replaced {
				continue
			}
			if l := s.links.byPair[p]; l.Kind == domain.LinkBlocks && l.Prereq == id && s.isLive(l.Dependent) {
				out = append(out, l.Dependent)
			}
		}
		return out
	})
}

// sortByDistance orders tasks by how many days they are from near, then like sortTasks.
func sortByDistance(ts []domain.Task, near domain.Day) {
	type match struct {
		dist int
		t    domain.Task
	}
	ms := make([]match, len(ts))
	for i, t := range ts {
		d := near.DaysUntil(t.Day)
		ms[i] = match{dist: max(d, -d), t: t}
	}
	slices.SortFunc(ms, func(a, b match) int {
		return cmp.Or(cmp.Compare(a.dist, b.dist), a.t.Day.Compare(b.t.Day),
			strings.Compare(a.t.Rank, b.t.Rank), strings.Compare(string(a.t.ID), string(b.t.ID)))
	})
	for i, m := range ms {
		ts[i] = m.t
	}
}

// result returns the Result of a command that leaves t at revision, with t's relations and
// active series. Must be called with mu held.
func (s *Service) result(t domain.Task, revision uint64) Result {
	return Result{Task: t, Revision: revision, Relations: s.relations(t.ID), Series: s.seriesOf([]domain.Task{t})}
}

// applied returns the Result of a command that left t by applying ev: t with its relations, at
// ev's revision, with ev as its Change and ev's series plus t's. Must be called with mu held.
func (s *Service) applied(t domain.Task, ev ChangeEvent) Result {
	res := s.result(t, ev.Revision)
	res.Series = s.seriesOf([]domain.Task{t}, ev.Series...)
	res.Change = ev
	return res
}

// checkCycles fails with ErrPrecondition if applying st would leave a cycle of live Blocks
// links. Only the Blocks links that may become live are checked (the links st writes, and the
// links of the tasks st brings back): the graph has no cycle before st, so any cycle after it
// goes through one of them. It reads the state after st virtually, changing nothing. Must be
// called with mu held.
func (s *Service) checkCycles(st step) error {
	revived := false
	for id, t := range st.after {
		if t != nil && st.before[id] == nil && len(s.links.byTask[id]) > 0 {
			revived = true
			break
		}
	}
	if len(st.linksAfter) == 0 && !revived {
		return nil
	}
	closes := s.closesAfter(st)
	for p := range st.linksAfter {
		if closes(p) {
			return fmt.Errorf("%w: link would create a cycle", ErrPrecondition)
		}
	}
	for id, t := range st.after {
		if t == nil || st.before[id] != nil {
			continue // not brought back
		}
		for p := range s.links.byTask[id] {
			if closes(p) {
				return fmt.Errorf("%w: link would create a cycle", ErrPrecondition)
			}
		}
	}
	return nil
}

// closesAfter returns what reports whether the live Blocks link on a pair after st closes a cycle
// of live Blocks links after st. It reads st.linksAfter when called, so later entries count. Must
// be called with mu held.
func (s *Service) closesAfter(st step) func(domain.Pair) bool {
	liveAfter := func(id domain.ID) bool {
		if t, ok := st.after[id]; ok {
			return t != nil
		}
		return s.isLive(id)
	}
	linkAfter := func(p domain.Pair) (domain.Link, bool) {
		if l, ok := st.linksAfter[p]; ok {
			if l == nil {
				return domain.Link{}, false
			}
			return *l, true
		}
		return s.links.get(p)
	}
	// blocking returns the live Blocks link on p after st, if any.
	blocking := func(p domain.Pair) (domain.Link, bool) {
		l, ok := linkAfter(p)
		if !ok || l.Kind != domain.LinkBlocks || !liveAfter(l.Prereq) || !liveAfter(l.Dependent) {
			return domain.Link{}, false
		}
		return l, true
	}
	// dependents follows the live Blocks links after st from a prerequisite to its dependents.
	dependents := func(id domain.ID) []domain.ID {
		var out []domain.ID
		visit := func(p domain.Pair) {
			if l, ok := blocking(p); ok && l.Prereq == id {
				out = append(out, l.Dependent)
			}
		}
		for p := range s.links.byTask[id] {
			if _, written := st.linksAfter[p]; !written {
				visit(p)
			}
		}
		for p := range st.linksAfter {
			if p.Lo == id || p.Hi == id {
				visit(p)
			}
		}
		return out
	}
	return func(p domain.Pair) bool {
		l, ok := blocking(p)
		return ok && domain.Reaches(l.Dependent, l.Prereq, dependents)
	}
}

// comparePairs orders pairs by Lo, then Hi.
func comparePairs(a, b domain.Pair) int {
	return cmp.Or(cmp.Compare(a.Lo, b.Lo), cmp.Compare(a.Hi, b.Hi))
}
