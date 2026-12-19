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
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/nacx/dayplan/internal/domain"
)

// effective is what the in-memory graph needs to hold the effective state
// (docs/adr/0033-remote-merge-and-effective-state.md): Service.tasks and Service.links hold the
// effective values, and this keeps the stored values they override and the stamps that order the
// rules (domain.IgnoredParents, domain.AbsentLinks).
type effective struct {
	// position and link are the stored position stamp of every task and link stamp of every
	// pair that has one.
	position map[domain.ID]domain.Stamp
	link     map[domain.Pair]domain.Stamp
	// parents holds the stored parent of each live task whose parent is ignored (its task in
	// memory is top-level); absent holds each stored link treated as absent (not in the graph).
	parents map[domain.ID]domain.ID
	absent  map[domain.Pair]domain.Link
}

// loadEffective loads the stamps that order the rules.
func loadEffective(ctx context.Context, store Store) (effective, error) {
	e := effective{
		position: map[domain.ID]domain.Stamp{},
		link:     map[domain.Pair]domain.Stamp{},
		parents:  map[domain.ID]domain.ID{},
		absent:   map[domain.Pair]domain.Link{},
	}
	pos, err := store.LoadStamps(ctx, domain.EntityTask, domain.GroupPosition)
	if err != nil {
		return e, fmt.Errorf("load position stamps: %w", err)
	}
	for id, st := range pos {
		e.position[domain.ID(id)] = st
	}
	links, err := store.LoadStamps(ctx, domain.EntityLink, domain.GroupLink)
	if err != nil {
		return e, fmt.Errorf("load link stamps: %w", err)
	}
	for id, st := range links {
		if lo, hi, ok := strings.Cut(id, "/"); ok {
			e.link[domain.Pair{Lo: domain.ID(lo), Hi: domain.ID(hi)}] = st
		}
	}
	return e, nil
}

// stamped records the position and link stamps a write recorded.
func (e effective) stamped(stamps Stamps) {
	for k, st := range stamps {
		switch {
		case k.Entity == domain.EntityTask && k.Group == domain.GroupPosition:
			e.position[domain.ID(k.ID)] = st
		case k.Entity == domain.EntityLink && k.Group == domain.GroupLink:
			if lo, hi, ok := strings.Cut(k.ID, "/"); ok {
				e.link[domain.Pair{Lo: domain.ID(lo), Hi: domain.ID(hi)}] = st
			}
		}
	}
}

// overridden reports whether any stored value is overridden now.
func (e effective) overridden() bool { return len(e.parents) > 0 || len(e.absent) > 0 }

// normalize recomputes the effective state from the stored values (memory plus the overrides) and
// puts it in memory: each live task with its effective parent (re-indexing subtasks) and each
// stored link in the graph unless it is absent. It returns the old view (task and relations) of
// every live task whose effective parent or links changed, snapshotted before anything moved.
// Must be called with mu held.
func (s *Service) normalize() map[domain.ID]view {
	e := s.eff
	stored := make(map[domain.ID]domain.Task, len(s.tasks))
	for id, t := range s.tasks {
		if p, ok := e.parents[id]; ok {
			t.ParentID = p
		}
		stored[id] = t
	}
	ignored := domain.IgnoredParents(stored, func(id domain.ID) domain.Stamp { return e.position[id] })

	var live []domain.Link
	for _, l := range s.links.byPair {
		if s.isLive(l.Prereq) && s.isLive(l.Dependent) {
			live = append(live, l)
		}
	}
	for _, l := range e.absent {
		if s.isLive(l.Prereq) && s.isLive(l.Dependent) {
			live = append(live, l)
		}
	}
	absent := domain.AbsentLinks(live, func(p domain.Pair) domain.Stamp { return e.link[p] })

	// What moves: tasks whose parent flips, and both ends of each link that flips.
	var moved []domain.ID
	parentOf := func(t domain.Task) domain.ID {
		if ignored[t.ID] {
			return ""
		}
		return t.ParentID
	}
	for id, t := range stored {
		if parentOf(t) != s.tasks[id].ParentID {
			moved = append(moved, id)
		}
	}
	var linkFlips []domain.Pair
	for p := range absent {
		if _, ok := e.absent[p]; !ok {
			linkFlips = append(linkFlips, p)
		}
	}
	for p, l := range e.absent {
		if !absent[p] && s.isLive(l.Prereq) && s.isLive(l.Dependent) {
			linkFlips = append(linkFlips, p)
		}
	}
	for _, p := range linkFlips {
		moved = append(moved, p.Lo, p.Hi)
	}
	slices.Sort(moved)
	moved = slices.Compact(moved)
	old := make(map[domain.ID]view, len(moved))
	for _, id := range moved {
		if t, ok := s.tasks[id]; ok {
			old[id] = view{t, s.relations(id)}
		}
	}

	for id, t := range stored {
		p := parentOf(t)
		if ignored[id] {
			e.parents[id] = t.ParentID
		} else {
			delete(e.parents, id)
		}
		if p != s.tasks[id].ParentID {
			t.ParentID = p
			s.put(t)
		}
	}
	for p, l := range e.absent {
		if !absent[p] {
			delete(e.absent, p)
			s.links.set(l)
		}
	}
	for p := range absent {
		if l, ok := s.links.get(p); ok {
			e.absent[p] = l
			s.links.remove(p)
		}
	}
	return old
}

// forget drops the overrides of the entities m writes: memory holds what was stored for them now.
// Must be called with mu held.
func (e effective) forget(m Mutation) {
	for _, ts := range [][]domain.Task{m.Insert, m.Upsert} {
		for _, t := range ts {
			delete(e.parents, t.ID)
		}
	}
	for _, id := range m.Remove {
		delete(e.parents, id)
	}
	for _, p := range m.LinkRemove {
		delete(e.absent, p)
	}
	for _, l := range m.LinkUpsert {
		delete(e.absent, l.Pair())
	}
}

// own are the parents and Blocks links a step writes itself: the tasks whose stored position
// it changes (with their new parent) and the links it stores.
type own struct {
	parents map[domain.ID]domain.ID
	links   map[domain.Pair]domain.Link
}

// ownWrites returns what st writes itself among parents and links, against the stored values
// (memory plus the overrides). Must be called with mu held.
func (s *Service) ownWrites(st step) own {
	o := own{parents: map[domain.ID]domain.ID{}, links: map[domain.Pair]domain.Link{}}
	for id, t := range st.after {
		if t == nil {
			continue
		}
		cur, ok := s.tasks[id]
		if p, over := s.eff.parents[id]; over {
			cur.ParentID = p
		}
		if !ok || cur.ParentID != t.ParentID || cur.Day != t.Day || cur.Rank != t.Rank || cur.PostponeCount != t.PostponeCount {
			o.parents[id] = t.ParentID
		}
	}
	for p, l := range st.linksAfter {
		if l != nil && l.Kind == domain.LinkBlocks {
			o.links[p] = *l
		}
	}
	return o
}

// structural reports whether st changes a task's parent, day or liveness, or writes a link: the
// steps that can bring an override back into effect. Must be called with mu held.
func (s *Service) structural(st step) bool {
	if len(st.linksAfter) > 0 {
		return true
	}
	for id, t := range st.after {
		cur, live := s.tasks[id]
		if t == nil || !live || cur.ParentID != t.ParentID || cur.Day != t.Day {
			return true
		}
	}
	return false
}

// newest orders a step's own writes after every stamp the core knows.
var newest = domain.Stamp{Wall: math.MaxInt64}

// wouldLose reports whether the rules over the stored values plus st, with st's own writes taken
// as the newest, would ignore one of st's own parents or links. Must be called with mu held.
func (s *Service) wouldLose(st step, o own) bool {
	tasks := make(map[domain.ID]domain.Task, len(s.tasks))
	for id, t := range s.tasks {
		if p, ok := s.eff.parents[id]; ok {
			t.ParentID = p
		}
		tasks[id] = t
	}
	for id, t := range st.after {
		if t == nil {
			delete(tasks, id)
		} else {
			tasks[id] = *t
		}
	}
	ignored := domain.IgnoredParents(tasks, func(id domain.ID) domain.Stamp {
		if _, ok := o.parents[id]; ok {
			return newest
		}
		return s.eff.position[id]
	})
	for id, p := range o.parents {
		if p != "" && ignored[id] {
			return true
		}
	}
	links := make(map[domain.Pair]domain.Link, len(s.links.byPair)+len(s.eff.absent))
	maps.Copy(links, s.links.byPair)
	maps.Copy(links, s.eff.absent)
	for p, l := range st.linksAfter {
		if l == nil {
			delete(links, p)
		} else {
			links[p] = *l
		}
	}
	var live []domain.Link
	for _, l := range links {
		_, a := tasks[l.Prereq]
		_, b := tasks[l.Dependent]
		if a && b {
			live = append(live, l)
		}
	}
	absent := domain.AbsentLinks(live, func(p domain.Pair) domain.Stamp {
		if _, ok := o.links[p]; ok {
			return newest
		}
		return s.eff.link[p]
	})
	for p := range o.links {
		if absent[p] {
			return true
		}
	}
	return false
}

// lost reports whether, in memory, one of the own writes isn't effective. Must be called with
// mu held.
func (s *Service) lost(o own) bool {
	for id, p := range o.parents {
		if t, ok := s.tasks[id]; ok && t.ParentID != p {
			return true
		}
	}
	for p := range o.links {
		if _, ok := s.links.get(p); !ok && s.isLive(p.Lo) && s.isLive(p.Hi) {
			return true
		}
	}
	return false
}

// flush returns every current override as its effective value, except those of the entities
// in skip: an ignored parent as the in-memory task (top-level), an absent link as its pair
// removed. Writing them makes the stored values equal the effective ones, so nothing can come back
// into effect over a command's own writes. Must be called with mu held.
func (s *Service) flush(skipTasks map[domain.ID]bool, skipLinks map[domain.Pair]bool) Mutation {
	var m Mutation
	for _, id := range slices.Sorted(maps.Keys(s.eff.parents)) {
		if t, ok := s.tasks[id]; ok && !skipTasks[id] {
			m.Upsert = append(m.Upsert, t)
		}
	}
	for _, p := range slices.SortedFunc(maps.Keys(s.eff.absent), comparePairs) {
		if !skipLinks[p] {
			m.LinkRemove = append(m.LinkRemove, p)
		}
	}
	return m
}
