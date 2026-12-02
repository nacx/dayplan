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
)

// step is one undoable intent: the state of every touched task before and after it.
// A nil *Task means the task is absent in that state (not yet created, or deleted).
type step struct {
	before, after map[domain.ID]*domain.Task
	session       string    // edit session of an update; "" for every other intent
	kind          stepKind  // the intent, for coalescing
	taskID        domain.ID // the task the session edits, for coalescing
}

// change returns the step of one task going from before to after (nil = absent).
func change(id domain.ID, before, after *domain.Task) step {
	return step{
		before: map[domain.ID]*domain.Task{id: before},
		after:  map[domain.ID]*domain.Task{id: after},
		taskID: id,
	}
}

// inverse returns the step that reverts s.
func (s step) inverse() step {
	return step{before: s.after, after: s.before, session: s.session, kind: s.kind, taskID: s.taskID}
}

// mutation returns the Mutation that takes the store from s.before to s.after: present tasks
// are upserted (which also undeletes them) and absent ones removed. The result is sorted by ID.
func (s step) mutation() Mutation {
	var m Mutation
	for _, id := range slices.Sorted(maps.Keys(s.after)) {
		if t := s.after[id]; t != nil {
			m.Upsert = append(m.Upsert, *t)
		} else {
			m.Remove = append(m.Remove, id)
		}
	}
	return m
}

// history is the undo and redo stacks of one client, newest last.
type history struct {
	undo, redo []step
	used       uint64 // histories.clock when last used, for LRU eviction
}

// push records a new step: it clears redo and keeps at most historyLimit steps, dropping the
// oldest. A step with the same non-empty session and task as the newest one is coalesced
// into it (the merged step goes from the older before to the newer after).
func (h *history) push(s step) {
	if n := len(h.undo); n > 0 && len(h.redo) == 0 && s.session != "" {
		top := &h.undo[n-1]
		if top.session == s.session && top.taskID == s.taskID {
			top.after = s.after
			return
		}
	}
	h.redo = nil
	h.undo = append(h.undo, s)
	if n := len(h.undo); n > historyLimit {
		h.undo = slices.Delete(h.undo, 0, n-historyLimit)
	}
}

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
