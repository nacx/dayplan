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
	"maps"
	"slices"
	"testing"
	"time"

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

func TestLinkStepMutationAndInverse(t *testing.T) {
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	ba := domain.Link{Prereq: "b", Dependent: "a", Kind: domain.LinkDependsOn}
	cd := domain.Link{Prereq: "c", Dependent: "d", Kind: domain.LinkBlocks}
	st := linkChange(ab.Pair(), &ab, &ba)
	st.linksBefore[cd.Pair()], st.linksAfter[cd.Pair()] = &cd, nil
	m := st.mutation()
	if len(m.Upsert)+len(m.Insert)+len(m.Remove) != 0 || !slices.Equal(m.LinkUpsert, []domain.Link{ba}) ||
		!slices.Equal(m.LinkRemove, []domain.Pair{cd.Pair()}) {
		t.Errorf("mutation = %+v, want upsert b→a and remove c-d", m)
	}
	m = st.inverse().mutation()
	if !slices.Equal(m.LinkUpsert, []domain.Link{ab, cd}) || len(m.LinkRemove) != 0 {
		t.Errorf("inverse mutation = %+v, want upsert a→b and c→d", m)
	}
	if st.session != "" {
		t.Errorf("link step has session %q, want none (never coalesces)", st.session)
	}
}

func TestReminderStepMutationAndInverse(t *testing.T) {
	at := now.Add(time.Hour)
	a1, a2 := domain.Reminder{Task: "a", At: at}, domain.Reminder{Task: "a", At: at.Add(time.Hour)}
	b := domain.Reminder{Task: "b", At: at}
	st := reminderChange("a", &a1, &a2)
	st.remindersBefore["b"], st.remindersAfter["b"] = &b, nil
	m := st.mutation()
	if len(m.Upsert)+len(m.Insert)+len(m.Remove)+len(m.LinkUpsert)+len(m.LinkRemove) != 0 ||
		!slices.Equal(m.ReminderUpsert, []domain.Reminder{a2}) || !slices.Equal(m.ReminderRemove, []domain.ID{"b"}) {
		t.Errorf("mutation = %+v, want reminder upsert a and remove b", m)
	}
	m = st.inverse().mutation()
	if !slices.Equal(m.ReminderUpsert, []domain.Reminder{a1, b}) || len(m.ReminderRemove) != 0 {
		t.Errorf("inverse mutation = %+v, want reminder upsert a (old) and b", m)
	}
	if st.kind != stepOther || st.session != "" || st.taskID != "" {
		t.Errorf("reminder step = %+v, want kind other, no session, no task (never coalesces)", st)
	}
	if got := st.touched(); !slices.Equal(got, []domain.ID{"a", "b"}) {
		t.Errorf("touched = %v, want a and b", got)
	}
}

func TestHistoryPushMergesReminders(t *testing.T) {
	// A merged step keeps the reminder maps of both (only task kinds merge today, so this pins
	// overlay for a step that carries reminders too).
	at := now.Add(time.Hour)
	r := domain.Reminder{Task: "a", At: at}
	var h history
	first := change("a", titled("a", "x"), titled("a", "y"))
	first.kind, first.taskID = stepPriority, "a"
	first.remindersBefore = map[domain.ID]*domain.Reminder{"a": nil}
	first.remindersAfter = map[domain.ID]*domain.Reminder{"a": &r}
	second := change("a", titled("a", "y"), titled("a", "z"))
	second.kind, second.taskID = stepPriority, "a"
	h.push(first)
	h.push(second)
	if len(h.undo) != 1 {
		t.Fatalf("undo has %d steps, want 1 merged", len(h.undo))
	}
	top := h.undo[0]
	if top.remindersBefore["a"] != nil || top.remindersAfter["a"] != &r {
		t.Errorf("merged reminders = %v → %v, want none → %v", top.remindersBefore, top.remindersAfter, r)
	}
}

func TestSeriesStepMutationAndInverse(t *testing.T) {
	a := domain.Series{ID: "a", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Open: "x"}
	a2 := a
	a2.Rule = domain.Rule{Cadence: domain.CadenceWeekdays}
	b := domain.Series{ID: "b", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Open: "y"}
	st := seriesChange(a.ID, &a, &a2)
	st.seriesBefore[b.ID], st.seriesAfter[b.ID] = &b, nil
	m := st.mutation()
	if len(m.Upsert)+len(m.Insert)+len(m.Remove)+len(m.LinkUpsert)+len(m.LinkRemove) != 0 ||
		!slices.Equal(m.SeriesUpsert, []domain.Series{a2}) || !slices.Equal(m.SeriesRemove, []domain.ID{"b"}) {
		t.Errorf("mutation = %+v, want upsert a (weekdays) and remove b", m)
	}
	m = st.inverse().mutation()
	if !slices.Equal(m.SeriesUpsert, []domain.Series{a, b}) || len(m.SeriesRemove) != 0 {
		t.Errorf("inverse mutation = %+v, want upsert a (daily) and b", m)
	}
	if st.kind != stepOther || st.taskID != "" {
		t.Errorf("series step = %+v, want kind other and no task (never coalesces)", st)
	}
}

// A present task whose parent is present too comes after the others, whatever the IDs, so a new
// parent is written before its new children; the others stay sorted by ID.
func TestStepMutationOrdersParentsFirst(t *testing.T) {
	parent := &domain.Task{ID: "p"}
	st := change(parent.ID, nil, parent)
	for _, task := range []*domain.Task{{ID: "b", ParentID: "p"}, {ID: "a", ParentID: "p"}, {ID: "z"}, {ID: "c", ParentID: "gone"}} {
		st.before[task.ID], st.after[task.ID] = nil, task
	}
	st.after["gone"] = nil
	m := st.mutation()
	if got, want := ids(m.Upsert), []domain.ID{"c", "p", "z", "a", "b"}; !slices.Equal(got, want) {
		t.Errorf("upsert order = %v, want %v", got, want)
	}
	if !slices.Equal(m.Remove, []domain.ID{"gone"}) {
		t.Errorf("remove = %v, want [gone]", m.Remove)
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
		st.session, st.kind = session, stepUpdate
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

	// The same session and task in a step of another kind (a move after an edit) is a new step,
	// and further moves of that session coalesce into it.
	move := edit("a", "notes!!", "notes!!", "s2")
	move.kind = stepMove
	h.push(move)
	h.push(move)
	if len(h.undo) != 7 || h.undo[6].kind != stepMove {
		t.Errorf("got %d steps, newest of kind %d, want 7 ending in a move", len(h.undo), h.undo[len(h.undo)-1].kind)
	}
}

func TestHistoryPushMerges(t *testing.T) {
	// A step of the given kind on task id; update and move steps carry session.
	type push struct {
		kind    stepKind
		id      domain.ID
		session string
	}
	prio := func(id domain.ID) push { return push{kind: stepPriority, id: id} }
	update := func(id domain.ID, session string) push { return push{kind: stepUpdate, id: id, session: session} }
	move := func(id domain.ID, session string) push { return push{kind: stepMove, id: id, session: session} }
	other := func(id domain.ID) push { return push{kind: stepOther, id: id} }
	seal := push{kind: -1} // not a step: seals the history

	tests := []struct {
		name   string
		pushes []push
		want   int // undo steps afterwards
	}{
		{"a priority run merges", []push{prio("a"), prio("a"), prio("a")}, 1},
		{"a different task splits", []push{prio("a"), prio("b"), prio("a")}, 3},
		{"another kind in between splits", []push{prio("a"), other("a"), prio("a")}, 3},
		{"update then priority on one task", []push{update("a", "s1"), prio("a")}, 2},
		{"priority then update on one task", []push{prio("a"), update("a", "s1"), update("a", "s1")}, 2},
		{"other steps never merge", []push{other("a"), other("a")}, 2},
		{"sealed does not merge", []push{prio("a"), seal, prio("a")}, 2},
		{"push clears the seal", []push{prio("a"), seal, prio("a"), prio("a")}, 2},
		{"an update session merges", []push{update("a", "s1"), update("a", "s1")}, 1},
		{"an update session splits after a seal", []push{update("a", "s1"), seal, update("a", "s1"), update("a", "s1")}, 2},
		{"updates without a session never merge", []push{update("a", ""), update("a", "")}, 2},
		{"a move session merges", []push{move("a", "r"), move("a", "r"), move("a", "r")}, 1},
		{"a move session splits after a seal", []push{move("a", "r"), seal, move("a", "r")}, 2},
		{"a move session splits on another task", []push{move("a", "r"), move("b", "r")}, 2},
		{"moves without a session never merge", []push{move("a", ""), move("a", "")}, 2},
		{"an update and a move with one session split", []push{update("a", "s1"), move("a", "s1")}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var h history
			for i, p := range tt.pushes {
				if p == seal {
					h.seal()
					continue
				}
				st := change(p.id, titled(p.id, fmt.Sprint(i)), titled(p.id, fmt.Sprint(i+1)))
				st.kind, st.session = p.kind, p.session
				h.push(st)
			}
			if len(h.undo) != tt.want {
				t.Errorf("got %d steps, want %d", len(h.undo), tt.want)
			}
			if h.sealed {
				t.Error("history still sealed after a push")
			}
		})
	}

	// A merged run goes from the first before to the last after.
	var h history
	for i := range 3 {
		st := change("a", titled("a", fmt.Sprint(i)), titled("a", fmt.Sprint(i+1)))
		st.kind = stepPriority
		h.push(st)
	}
	if top := h.undo[0]; top.before["a"].Title != "0" || top.after["a"].Title != "3" {
		t.Errorf("merged run goes %q -> %q, want \"0\" -> \"3\"", top.before["a"].Title, top.after["a"].Title)
	}
}

func TestHistoryPushMergesUnion(t *testing.T) {
	// A merged step holds every task and link of both steps: before keeps the oldest state of
	// each, after the newest.
	p, q := domain.Pair{Lo: "a", Hi: "b"}, domain.Pair{Lo: "a", Hi: "c"}
	link := func(p domain.Pair) *domain.Link { return &domain.Link{Prereq: p.Lo, Dependent: p.Hi} }
	first := step{
		before:      map[domain.ID]*domain.Task{"a": titled("a", "0"), "b": titled("b", "0")},
		after:       map[domain.ID]*domain.Task{"a": titled("a", "1"), "b": titled("b", "1")},
		linksBefore: map[domain.Pair]*domain.Link{p: nil},
		linksAfter:  map[domain.Pair]*domain.Link{p: link(p)},
		kind:        stepMove, session: "r", taskID: "a",
	}
	second := step{
		before:      map[domain.ID]*domain.Task{"a": titled("a", "1"), "c": titled("c", "0")},
		after:       map[domain.ID]*domain.Task{"a": titled("a", "2"), "c": titled("c", "1")},
		linksBefore: map[domain.Pair]*domain.Link{q: link(q)},
		linksAfter:  map[domain.Pair]*domain.Link{q: nil},
		kind:        stepMove, session: "r", taskID: "a",
	}
	var h history
	h.push(first)
	h.push(second)
	if len(h.undo) != 1 {
		t.Fatalf("got %d steps, want 1", len(h.undo))
	}
	top := h.undo[0]
	titles := func(m map[domain.ID]*domain.Task) map[domain.ID]string {
		out := map[domain.ID]string{}
		for id, t := range m {
			out[id] = t.Title
		}
		return out
	}
	if got, want := titles(top.before), map[domain.ID]string{"a": "0", "b": "0", "c": "0"}; !maps.Equal(got, want) {
		t.Errorf("before = %v, want %v", got, want)
	}
	if got, want := titles(top.after), map[domain.ID]string{"a": "2", "b": "1", "c": "1"}; !maps.Equal(got, want) {
		t.Errorf("after = %v, want %v", got, want)
	}
	if top.linksBefore[p] != nil || top.linksBefore[q] == nil || len(top.linksBefore) != 2 {
		t.Errorf("links before = %v, want %v without a link and %v linked", top.linksBefore, p, q)
	}
	if top.linksAfter[p] == nil || top.linksAfter[q] != nil || len(top.linksAfter) != 2 {
		t.Errorf("links after = %v, want %v linked and %v without a link", top.linksAfter, p, q)
	}
	if len(first.after) != 2 || first.after["a"].Title != "1" {
		t.Errorf("merging changed the pushed step: %v", titles(first.after))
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

// A merged step holds the union of the tasks its steps touch, each from its oldest before to
// its newest after, and never edits the maps of the steps it merged.
func TestHistoryPushUnion(t *testing.T) {
	move := func(states ...*domain.Task) step {
		st := step{before: map[domain.ID]*domain.Task{}, after: map[domain.ID]*domain.Task{}, kind: stepMove, session: "r", taskID: "p"}
		for i := 0; i < len(states); i += 2 {
			st.before[states[i].ID], st.after[states[i].ID] = states[i], states[i+1]
		}
		return st
	}
	first := move(titled("p", "0"), titled("p", "1"), titled("c", "0"), titled("c", "1"))
	var h history
	h.push(first)
	h.push(move(titled("p", "1"), titled("p", "2")))
	h.push(move(titled("p", "2"), titled("p", "3"), titled("d", "0"), titled("d", "1")))
	if len(h.undo) != 1 {
		t.Fatalf("got %d steps, want 1", len(h.undo))
	}
	top := h.undo[0]
	want := map[domain.ID][2]string{"p": {"0", "3"}, "c": {"0", "1"}, "d": {"0", "1"}}
	if len(top.before) != len(want) || len(top.after) != len(want) {
		t.Errorf("merged step touches %d/%d tasks, want %d", len(top.before), len(top.after), len(want))
	}
	for id, w := range want {
		if top.before[id].Title != w[0] || top.after[id].Title != w[1] {
			t.Errorf("%s goes %q -> %q, want %q -> %q", id, top.before[id].Title, top.after[id].Title, w[0], w[1])
		}
	}
	if len(first.before) != 2 || first.after["p"].Title != "1" {
		t.Errorf("merging edited the first step's maps: %+v", first)
	}
}

func TestStepRefs(t *testing.T) {
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	rem := domain.Reminder{Task: "c", At: now}
	ref := func(e domain.Entity, id string) EntityRef { return EntityRef{Entity: e, ID: id} }
	for _, tc := range []struct {
		name string
		st   step
		want []EntityRef
	}{
		{"task, before and after", change("a", nil, titled("a", "x")), []EntityRef{ref(domain.EntityTask, "a")}},
		{"link pair", linkChange(ab.Pair(), nil, &ab), []EntityRef{ref(domain.EntityLink, domain.PairID(ab.Pair()))}},
		{"reminder, not its task", reminderChange("c", &rem, nil), []EntityRef{ref(domain.EntityReminder, "c")}},
		{"series", seriesChange("s", nil, &domain.Series{ID: "s"}), []EntityRef{ref(domain.EntitySeries, "s")}},
		{"tasks only in before", step{before: map[domain.ID]*domain.Task{"d": nil}}, []EntityRef{ref(domain.EntityTask, "d")}},
		{"empty", step{}, nil},
	} {
		got := tc.st.refs()
		slices.SortFunc(got, func(a, b EntityRef) int {
			return cmp.Or(cmp.Compare(a.Entity, b.Entity), cmp.Compare(a.ID, b.ID))
		})
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: refs = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestHistoryDrop(t *testing.T) {
	task := func(id domain.ID) EntityRef { return EntityRef{Entity: domain.EntityTask, ID: string(id)} }
	pair := func(ids ...domain.ID) step {
		st := step{before: map[domain.ID]*domain.Task{}, after: map[domain.ID]*domain.Task{}}
		for _, id := range ids {
			st.before[id], st.after[id] = titled(id, "old"), titled(id, "new")
		}
		return st
	}
	taskIDs := func(steps []step) [][]domain.ID {
		var out [][]domain.ID
		for _, st := range steps {
			out = append(out, slices.Sorted(maps.Keys(st.after)))
		}
		return out
	}
	ids := func(groups ...[]domain.ID) [][]domain.ID { return groups }
	for _, tc := range []struct {
		name             string
		undo, redo       []step
		changed          []EntityRef
		wantUndo         [][]domain.ID
		wantRedo         [][]domain.ID
		wantDropped      bool
		wantSealedAfter  bool
		wantSealedBefore bool
	}{
		{
			name: "direct match on the undo stack", undo: []step{pair("w"), pair("t"), pair("u")},
			changed: []EntityRef{task("t")}, wantUndo: ids([]domain.ID{"w"}, []domain.ID{"u"}),
			wantDropped: true, wantSealedAfter: true,
		},
		{
			name: "direct match on the redo stack", undo: []step{pair("u")}, redo: []step{pair("t")},
			changed: []EntityRef{task("t")}, wantUndo: ids([]domain.ID{"u"}),
			wantDropped: true, wantSealedAfter: true,
		},
		{
			name:        "shared entities to a fixed point, across both stacks",
			undo:        []step{pair("w"), pair("t1"), pair("t1", "t2"), pair("u")},
			redo:        []step{pair("x", "t1"), pair("x"), pair("y")},
			changed:     []EntityRef{task("t2")},
			wantUndo:    ids([]domain.ID{"w"}, []domain.ID{"u"}),
			wantRedo:    ids([]domain.ID{"y"}),
			wantDropped: true, wantSealedAfter: true,
		},
		{
			name: "no match keeps everything and the seal", undo: []step{pair("a"), pair("b")}, redo: []step{pair("c")},
			changed:  []EntityRef{task("z"), {Entity: domain.EntityReminder, ID: "a"}},
			wantUndo: ids([]domain.ID{"a"}, []domain.ID{"b"}), wantRedo: ids([]domain.ID{"c"}),
		},
		{
			name: "empty set is a no-op", undo: []step{pair("a")}, wantUndo: ids([]domain.ID{"a"}),
			wantSealedBefore: true, wantSealedAfter: true,
		},
	} {
		h := &history{undo: tc.undo, redo: tc.redo, sealed: tc.wantSealedBefore}
		set := make(map[EntityRef]bool)
		for _, r := range tc.changed {
			set[r] = true
		}
		if got := h.drop(set); got != tc.wantDropped {
			t.Errorf("%s: drop = %v, want %v", tc.name, got, tc.wantDropped)
		}
		if got := taskIDs(h.undo); !slices.EqualFunc(got, tc.wantUndo, slices.Equal) {
			t.Errorf("%s: undo = %v, want %v", tc.name, got, tc.wantUndo)
		}
		if got := taskIDs(h.redo); !slices.EqualFunc(got, tc.wantRedo, slices.Equal) {
			t.Errorf("%s: redo = %v, want %v", tc.name, got, tc.wantRedo)
		}
		if h.sealed != tc.wantSealedAfter {
			t.Errorf("%s: sealed = %v, want %v", tc.name, h.sealed, tc.wantSealedAfter)
		}
	}
}

func TestHistoryDropMatchesByKind(t *testing.T) {
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	rem := domain.Reminder{Task: "a", At: now}
	steps := func() []step {
		return []step{
			change("a", titled("a", "x"), titled("a", "y")),
			linkChange(ab.Pair(), nil, &ab),
			reminderChange("a", nil, &rem),
			seriesChange("s", nil, &domain.Series{ID: "s"}),
		}
	}
	for _, tc := range []struct {
		ref  EntityRef
		left int // the index of the one step dropped
	}{
		{EntityRef{Entity: domain.EntityTask, ID: "a"}, 0},
		{EntityRef{Entity: domain.EntityLink, ID: domain.PairID(ab.Pair())}, 1},
		{EntityRef{Entity: domain.EntityReminder, ID: "a"}, 2},
		{EntityRef{Entity: domain.EntitySeries, ID: "s"}, 3},
	} {
		h := &history{undo: steps()}
		h.drop(map[EntityRef]bool{tc.ref: true})
		if len(h.undo) != 3 {
			t.Errorf("%v: %d steps left, want 3 (only step %d dropped)", tc.ref, len(h.undo), tc.left)
		}
		for _, st := range h.undo {
			if slices.Contains(st.refs(), tc.ref) {
				t.Errorf("%v: a step holding it was kept", tc.ref)
			}
		}
	}
}

func TestHistoriesDrop(t *testing.T) {
	var hs histories
	hs.getOrCreate("c1").push(change("t", titled("t", "a"), titled("t", "b")))
	h2 := hs.getOrCreate("c2")
	h2.push(change("t", titled("t", "a"), titled("t", "c")))
	h2.push(change("u", titled("u", "a"), titled("u", "b")))
	h3 := hs.getOrCreate("c3")
	h3.push(change("v", titled("v", "a"), titled("v", "b")))
	used := map[ClientID]uint64{}
	for c, h := range hs.byClient {
		used[c] = h.used
	}
	clock := hs.clock

	hs.drop([]EntityRef{{Entity: domain.EntityTask, ID: "t"}})
	if n := len(hs.byClient["c1"].undo); n != 0 {
		t.Errorf("c1 has %d steps, want 0", n)
	}
	if n := len(h2.undo); n != 1 || h2.undo[0].taskID != "u" {
		t.Errorf("c2 undo = %+v, want only u's step", h2.undo)
	}
	if n := len(h3.undo); n != 1 || h3.sealed {
		t.Errorf("c3 has %d steps (sealed %v), want its 1 step untouched", n, h3.sealed)
	}
	for c, h := range hs.byClient {
		if h.used != used[c] {
			t.Errorf("%s used = %d, want %d (drop never marks a history used)", c, h.used, used[c])
		}
	}
	if hs.clock != clock {
		t.Errorf("clock = %d, want %d", hs.clock, clock)
	}
}
