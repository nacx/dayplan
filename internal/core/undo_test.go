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
	"fmt"
	"slices"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
)

// titled returns a task with the given id and title.
func titled(id domain.ID, title string) *domain.Task {
	return &domain.Task{ID: id, Title: title}
}

func TestStepMutationAndInverse(t *testing.T) {
	st := step{
		before: map[domain.ID]*domain.Task{"a": nil, "b": titled("b", "old"), "c": titled("c", "gone")},
		after:  map[domain.ID]*domain.Task{"a": titled("a", "new"), "b": titled("b", "edited"), "c": nil},
	}
	m := st.mutation()
	if len(m.Insert) != 0 || len(m.Upsert) != 2 || m.Upsert[0].Title != "new" || m.Upsert[1].Title != "edited" ||
		!slices.Equal(m.Remove, []domain.ID{"c"}) {
		t.Errorf("mutation = %+v, want upsert a, b and remove c", m)
	}
	m = st.inverse().mutation()
	if len(m.Upsert) != 2 || m.Upsert[0].Title != "old" || m.Upsert[1].Title != "gone" ||
		!slices.Equal(m.Remove, []domain.ID{"a"}) {
		t.Errorf("inverse mutation = %+v, want upsert b, c and remove a", m)
	}

	st = change("a", titled("a", "x"), titled("a", "y"))
	st.session, st.kind = "s1", stepUpdate
	if inv := st.inverse(); inv.session != "s1" || inv.kind != stepUpdate || inv.taskID != "a" {
		t.Errorf("inverse = %+v, want session s1, kind update and task a", inv)
	}
}

func TestHistoryPush(t *testing.T) {
	var h history
	h.push(change("a", nil, titled("a", "x")))
	h.push(change("a", titled("a", "x"), titled("a", "y")))
	if len(h.undo) != 2 {
		t.Fatalf("undo has %d steps, want 2", len(h.undo))
	}

	h.redo = []step{change("b", nil, titled("b", "z"))}
	h.push(change("a", titled("a", "y"), nil))
	if len(h.undo) != 3 || h.redo != nil {
		t.Errorf("after a new step: %d undo, %d redo steps, want 3 and 0", len(h.undo), len(h.redo))
	}
}

func TestHistoryPushCoalescesSessions(t *testing.T) {
	edit := func(id domain.ID, from, to, session string) step {
		st := change(id, titled(id, from), titled(id, to))
		st.session = session
		return st
	}
	var h history
	h.push(edit("a", "", "n", "s1"))
	h.push(edit("a", "n", "no", "s1"))
	h.push(edit("a", "no", "notes", "s1"))
	if len(h.undo) != 1 {
		t.Fatalf("one session gave %d steps, want 1", len(h.undo))
	}
	if top := h.undo[0]; top.before["a"].Title != "" || top.after["a"].Title != "notes" {
		t.Errorf("coalesced step goes %q -> %q, want \"\" -> \"notes\"", top.before["a"].Title, top.after["a"].Title)
	}

	h.push(edit("a", "notes", "notes!", "s2")) // another session
	h.push(edit("b", "", "x", "s2"))           // same session, another task
	h.push(edit("b", "x", "xy", ""))           // no session
	h.push(edit("b", "xy", "xyz", ""))         // no session never coalesces
	if len(h.undo) != 5 {
		t.Errorf("got %d steps, want 5", len(h.undo))
	}

	// After an undo, the same session starts a new step instead of changing an older one.
	h.redo = append(h.redo, h.undo[len(h.undo)-1])
	h.undo = h.undo[:len(h.undo)-1]
	h.push(edit("b", "xy", "xyw", ""))
	h.push(edit("a", "notes!", "notes!!", "s2"))
	if len(h.undo) != 6 || h.redo != nil {
		t.Errorf("got %d undo, %d redo steps, want 6 and 0", len(h.undo), len(h.redo))
	}
}

func TestHistoryPushCap(t *testing.T) {
	var h history
	for i := range historyLimit + 5 {
		id := domain.ID(fmt.Sprintf("t%03d", i))
		h.push(change(id, nil, titled(id, "x")))
	}
	if len(h.undo) != historyLimit {
		t.Fatalf("undo has %d steps, want %d", len(h.undo), historyLimit)
	}
	if h.undo[0].taskID != "t005" || h.undo[historyLimit-1].taskID != domain.ID(fmt.Sprintf("t%03d", historyLimit+4)) {
		t.Errorf("kept steps %s..%s, want the newest %d", h.undo[0].taskID, h.undo[historyLimit-1].taskID, historyLimit)
	}
}

func TestHistoriesEvictLeastRecentlyUsed(t *testing.T) {
	var hs histories
	client := func(i int) ClientID { return ClientID(fmt.Sprintf("c%02d", i)) }
	for i := range clientLimit {
		hs.getOrCreate(client(i)).push(change("a", nil, titled("a", "x")))
	}
	if hs.get(client(0)) == nil { // c00 is now the most recently used; c01 the least
		t.Fatal("c00 has no history")
	}
	hs.getOrCreate("new")
	if len(hs.byClient) != clientLimit {
		t.Errorf("kept %d histories, want %d", len(hs.byClient), clientLimit)
	}
	if hs.get(client(1)) != nil {
		t.Error("the least recently used history (c01) was not evicted")
	}
	if h := hs.get(client(0)); h == nil || len(h.undo) != 1 {
		t.Error("a recently used history (c00) was evicted")
	}
	if hs.get("unknown") != nil {
		t.Error("get created a history")
	}
}
