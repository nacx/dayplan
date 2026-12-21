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
	"maps"
	"slices"

	"github.com/nacx/dayplan/internal/domain"
)

// Undo history: a bounded, in-memory undo/redo stack per client.
// See docs/adr/0005-commands-and-undo.md.
const (
	historyLimit = 100 // steps per client
	clientLimit  = 64  // client histories kept; the least recently used is evicted beyond it
)

// stepKind is the intent a step records, as far as coalescing needs to tell them apart.
type stepKind int

const (
	stepOther    stepKind = iota // any intent that never coalesces on its own
	stepUpdate                   // UpdateTask: coalesces by edit session
	stepPriority                 // SetPriority: consecutive changes to one task coalesce
	stepMove                     // MoveTask: coalesces by move session (a keyboard run)
)

// step is one undoable intent: the state of every touched task, link pair, task reminder and
// series before and after it. A nil *Task means the task is absent in that state (not yet created,
// or deleted); a nil *Link means the pair has no link; a nil *Reminder means the task has no stored
// reminder; a nil *Series means the series has no row (not yet created, or stopped). See
// docs/adr/0018-task-links.md.
type step struct {
	before, after                   map[domain.ID]*domain.Task
	linksBefore, linksAfter         map[domain.Pair]*domain.Link
	remindersBefore, remindersAfter map[domain.ID]*domain.Reminder
	seriesBefore, seriesAfter       map[domain.ID]*domain.Series
	// revive holds the tasks new in the step (before nil) that bring a deleted task back under
	// its ID (a generated occurrence, see generate): apply upserts them instead of inserting.
	// Only a recorded command reads it, so inverse drops it.
	revive  map[domain.ID]bool
	session string    // edit or move session of an update or move; "" for every other intent
	kind    stepKind  // the intent, for coalescing
	taskID  domain.ID // the task the step changes, for coalescing
	// revision is the commit revision of the step's command (or of the latest command merged into
	// it, or of the Redo that restored it), for UndoAt; stamped by apply and Redo.
	revision uint64
}

// change returns the step of one task going from before to after (nil = absent).
func change(id domain.ID, before, after *domain.Task) step {
	return step{
		before: map[domain.ID]*domain.Task{id: before},
		after:  map[domain.ID]*domain.Task{id: after},
		taskID: id,
	}
}

// linkChange returns the step of the link on pair p going from before to after (nil = no
// link). It holds no task states and is of kind stepOther, so it never coalesces.
func linkChange(p domain.Pair, before, after *domain.Link) step {
	return step{
		linksBefore: map[domain.Pair]*domain.Link{p: before},
		linksAfter:  map[domain.Pair]*domain.Link{p: after},
	}
}

// reminderChange returns the step of task id's stored reminder going from before to after (nil
// = none). It holds no task states and is of kind stepOther, so it never coalesces: task steps
// never carry reminders, so undoing one never touches a reminder.
func reminderChange(id domain.ID, before, after *domain.Reminder) step {
	return step{
		remindersBefore: map[domain.ID]*domain.Reminder{id: before},
		remindersAfter:  map[domain.ID]*domain.Reminder{id: after},
	}
}

// inverse returns the step that reverts s.
func (s step) inverse() step {
	return step{
		before: s.after, after: s.before,
		linksBefore: s.linksAfter, linksAfter: s.linksBefore,
		remindersBefore: s.remindersAfter, remindersAfter: s.remindersBefore,
		seriesBefore: s.seriesAfter, seriesAfter: s.seriesBefore,
		session: s.session, kind: s.kind, taskID: s.taskID,
	}
}

// mutation returns the Mutation that takes the store from s.before to s.after: present tasks
// are upserted (which also undeletes them) and absent ones removed, then present links are
// upserted and absent ones removed, and likewise reminders and series rows. Tasks, reminders and
// series are sorted by ID and links by pair, except that a present task whose parent is present
// too comes after every task that isn't such a child: parent_id is a foreign key, so a new parent
// (a generated occurrence) must be written before its new children, whatever their IDs.
func (s step) mutation() Mutation {
	var m Mutation
	ids := slices.Sorted(maps.Keys(s.after))
	child := func(id domain.ID) int {
		if t := s.after[id]; t != nil && t.ParentID != "" && s.after[t.ParentID] != nil {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(ids, func(a, b domain.ID) int { return cmp.Compare(child(a), child(b)) })
	for _, id := range ids {
		if t := s.after[id]; t != nil {
			m.Upsert = append(m.Upsert, *t)
		} else {
			m.Remove = append(m.Remove, id)
		}
	}
	for _, p := range slices.SortedFunc(maps.Keys(s.linksAfter), comparePairs) {
		if l := s.linksAfter[p]; l != nil {
			m.LinkUpsert = append(m.LinkUpsert, *l)
		} else {
			m.LinkRemove = append(m.LinkRemove, p)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.remindersAfter)) {
		if r := s.remindersAfter[id]; r != nil {
			m.ReminderUpsert = append(m.ReminderUpsert, *r)
		} else {
			m.ReminderRemove = append(m.ReminderRemove, id)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.seriesAfter)) {
		if ser := s.seriesAfter[id]; ser != nil {
			m.SeriesUpsert = append(m.SeriesUpsert, *ser)
		} else {
			m.SeriesRemove = append(m.SeriesRemove, id)
		}
	}
	return m
}

// refs returns the entities s holds before or after it, by kind: its tasks, its link pairs
// (domain.PairID), its tasks' reminders and its series, each once, in no particular order.
// Unlike touched, which collapses links and reminders into the tasks whose events they widen, it
// keeps the kind, so a remote change drops only the steps holding that very entity.
func (s step) refs() []EntityRef {
	seen := make(map[EntityRef]bool)
	var refs []EntityRef
	add := func(e domain.Entity, id string) {
		if r := (EntityRef{Entity: e, ID: id}); !seen[r] {
			seen[r] = true
			refs = append(refs, r)
		}
	}
	for _, m := range []map[domain.ID]*domain.Task{s.before, s.after} {
		for id := range m {
			add(domain.EntityTask, string(id))
		}
	}
	for _, m := range []map[domain.Pair]*domain.Link{s.linksBefore, s.linksAfter} {
		for p := range m {
			add(domain.EntityLink, domain.PairID(p))
		}
	}
	for _, m := range []map[domain.ID]*domain.Reminder{s.remindersBefore, s.remindersAfter} {
		for id := range m {
			add(domain.EntityReminder, string(id))
		}
	}
	for _, m := range []map[domain.ID]*domain.Series{s.seriesBefore, s.seriesAfter} {
		for id := range m {
			add(domain.EntitySeries, string(id))
		}
	}
	return refs
}

// history is the undo and redo stacks of one client, newest last.
type history struct {
	undo, redo []step
	sealed     bool   // set by Undo/Redo: the next push never merges
	used       uint64 // histories.clock when last used, for LRU eviction
}

// push records a new step. When merges(top, s) holds, s is coalesced into the newest step: the
// merged step holds every task, link, reminder and series either touches, each going from its oldest before
// to its newest after (a union of the maps, so a run of moves of a parent that carried different
// subtasks at each move keeps them all); otherwise it is appended, clearing redo and keeping at
// most historyLimit steps, dropping the oldest. It always clears sealed. See
// docs/adr/0013-undo-steps.md, docs/adr/0019-subtasks.md and docs/adr/0020-calendar-views.md.
func (h *history) push(s step) {
	n := len(h.undo)
	merge := n > 0 && h.merges(h.undo[n-1], s)
	h.sealed = false
	if merge {
		top := &h.undo[n-1]
		top.before, top.after = overlay(s.before, top.before), overlay(top.after, s.after)
		top.linksBefore, top.linksAfter = overlay(s.linksBefore, top.linksBefore), overlay(top.linksAfter, s.linksAfter)
		top.remindersBefore = overlay(s.remindersBefore, top.remindersBefore)
		top.remindersAfter = overlay(top.remindersAfter, s.remindersAfter)
		top.seriesBefore, top.seriesAfter = overlay(s.seriesBefore, top.seriesBefore), overlay(top.seriesAfter, s.seriesAfter)
		return
	}
	h.redo = nil
	h.undo = append(h.undo, s)
	if n := len(h.undo); n > historyLimit {
		h.undo = slices.Delete(h.undo, 0, n-historyLimit)
	}
}

// merges reports whether s coalesces into top: both have the same kind and task, there is
// nothing to redo and the history is not sealed. Updates also need the same non-empty edit
// session and moves the same non-empty move session; a run of priority changes needs nothing
// more. Any other kind never coalesces.
func (h *history) merges(top, s step) bool {
	if h.sealed || len(h.redo) > 0 || top.kind != s.kind || top.taskID != s.taskID {
		return false
	}
	switch s.kind {
	case stepUpdate, stepMove:
		return s.session != "" && top.session == s.session
	case stepPriority:
		return true
	default:
		return false
	}
}

// overlay returns a new map with the entries of base, replaced by those of top where both
// have a key.
func overlay[M ~map[K]V, K comparable, V any](base, top M) M {
	m := make(M, len(base)+len(top))
	maps.Copy(m, base)
	maps.Copy(m, top)
	return m
}

// drop removes from both stacks every step holding an entity in changed, then every step
// sharing an entity with a removed one, until none is left to remove (changed grows with each
// removed step's refs, so undoing a kept step never silently reverts a dropped one). The rest
// keep their order. It seals the history when it removed anything and reports whether it did.
// See docs/adr/0013-undo-steps.md.
func (h *history) drop(changed map[EntityRef]bool) bool {
	if len(changed) == 0 {
		return false
	}
	dropped := false
	holds := func(st step) bool {
		for _, r := range st.refs() {
			if changed[r] {
				return true
			}
		}
		return false
	}
	for again := true; again; {
		again = false
		remove := func(st step) bool {
			if !holds(st) {
				return false
			}
			for _, r := range st.refs() {
				changed[r] = true
			}
			again = true
			return true
		}
		h.undo = slices.DeleteFunc(h.undo, remove)
		h.redo = slices.DeleteFunc(h.redo, remove)
		dropped = dropped || again
	}
	if dropped {
		h.seal()
	}
	return dropped
}

// seal makes the next push start a new step. Undo and Redo call it, so a run never continues
// across them.
func (h *history) seal() { h.sealed = true }

// histories maps each client to its history, keeping at most clientLimit of them: the least
// recently used one is evicted when a new client needs room.
type histories struct {
	byClient map[ClientID]*history
	clock    uint64
}

// get returns the history of client, marked as just used, or nil if it has none.
func (hs *histories) get(client ClientID) *history {
	h := hs.byClient[client]
	if h != nil {
		hs.clock++
		h.used = hs.clock
	}
	return h
}

// getOrCreate returns the history of client, creating it (and evicting the least recently
// used one beyond clientLimit) if it has none.
func (hs *histories) getOrCreate(client ClientID) *history {
	if h := hs.get(client); h != nil {
		return h
	}
	if hs.byClient == nil {
		hs.byClient = make(map[ClientID]*history)
	}
	if len(hs.byClient) >= clientLimit {
		var lru ClientID
		var oldest uint64
		for c, h := range hs.byClient {
			if lru == "" || h.used < oldest {
				lru, oldest = c, h.used
			}
		}
		delete(hs.byClient, lru)
	}
	hs.clock++
	h := &history{used: hs.clock}
	hs.byClient[client] = h
	return h
}

// drop runs history.drop on every client's history with the entities a remote batch changed
// (docs/adr/0029-sync-model.md, "Undo stays per device"). It never marks a history as used.
func (hs *histories) drop(changed []EntityRef) {
	if len(changed) == 0 {
		return
	}
	for _, h := range hs.byClient {
		set := make(map[EntityRef]bool, len(changed))
		for _, r := range changed {
			set[r] = true
		}
		h.drop(set)
	}
}
