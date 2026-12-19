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
