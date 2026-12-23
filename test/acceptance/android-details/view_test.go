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

package androiddetails_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// The task view's contract (WatchTask): the current view first, notes included; a malformed ID is
// INVALID_ARGUMENT; an unknown or deleted task is the in-band deleted view from the first message
// (no NOT_FOUND); a commit that doesn't change the view sends nothing.

// AC-1: the detail's view of a task holds what the page shows: the task with its notes body, status,
// note, priority, reminder and series, its subtasks (completed ones included, notes left out but
// has_notes set) and the revision.
func TestAC1_TheTaskViewHoldsWhatTheDetailShows(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "Paint the fence", nil)
	harness.SetNotes(t, c, seed, id, "# Plan\nbuy paint")
	harness.SetPriority(t, c, seed, id, dayplanv1.Priority_PRIORITY_HIGH)
	harness.SetPhase(t, c, seed, id, dayplanv1.Phase_PHASE_BLOCKED)
	at := harness.Now.Add(26 * time.Hour).Truncate(time.Minute)
	harness.SetReminder(t, c, seed, id, at)
	a := sub(t, c, "Sand", id)
	b := sub(t, c, "Prime", id)
	harness.SetNotes(t, c, seed, b, "two coats")
	harness.Complete(t, c, seed, a)
	last := harness.SetRecurrence(t, c, seed, id, harness.Daily())

	v := current(t, c, id)
	if v.GetDeleted() {
		t.Fatalf("the view of a live task is deleted")
	}
	task := v.GetTask()
	if task.GetId() != id || task.GetTitle() != "Paint the fence" {
		t.Errorf("the view's task = %s %q, want %s %q", task.GetId(), task.GetTitle(), id, "Paint the fence")
	}
	if task.GetNotes() != "# Plan\nbuy paint" {
		t.Errorf("the view's notes = %q, want the full body", task.GetNotes())
	}
	if task.GetPriority() != dayplanv1.Priority_PRIORITY_HIGH {
		t.Errorf("the view's priority = %s, want HIGH", task.GetPriority())
	}
	harness.WantPhase(t, "the view's task", task, dayplanv1.Phase_PHASE_BLOCKED)
	if got, ok := harness.RemindAt(task); !ok || !got.Equal(at) {
		t.Errorf("the view's reminder = %v (%v), want %v", got, ok, at)
	}
	if s := harness.FindSeries(v, task.GetSeriesId()); s == nil || s.GetRecurrence().GetDaily() == nil {
		t.Errorf("the view's series for %q = %v, want the daily series", task.GetSeriesId(), v.GetSeries())
	}
	wantSubs(t, "the view", v, "Sand", "Prime")
	if subs := v.GetSubtasks(); len(subs) == 2 {
		harness.WantPhase(t, "the completed subtask", subs[0].GetTask(), dayplanv1.Phase_PHASE_DONE)
		if subs[1].GetTask().GetNotes() != "" || !subs[1].GetHasNotes() {
			t.Errorf("subtask with notes: notes %q has_notes %v, want notes left out and has_notes set", subs[1].GetTask().GetNotes(), subs[1].GetHasNotes())
		}
	}
	if v.GetRevision() < last.GetRevision() {
		t.Errorf("the view's revision = %d, want at least the last write's %d", v.GetRevision(), last.GetRevision())
	}
}

// AC-1: WatchTask's contract: a malformed task ID is INVALID_ARGUMENT; an ID that never existed and
// a deleted task are the deleted view from the first message on (the stream stays open), never
// NOT_FOUND.
func TestAC1_TaskViewContract(t *testing.T) {
	c := harness.NewClient(t)
	gone := add(t, c, "Gone", nil)
	harness.Remove(t, c, seed, gone)

	for _, bad := range []string{"", "not-a-uuid", "12345"} {
		err := harness.WatchTask(t, c, bad).Err()
		harness.WantCode(t, "WatchTask("+bad+")", err, connect.CodeInvalidArgument)
	}

	for name, id := range map[string]string{"never existed": uuid.NewString(), "deleted": gone} {
		w := harness.WatchTask(t, c, id)
		if err := w.Err(); err != nil {
			t.Fatalf("WatchTask(%s): %v, want the deleted view", name, err)
		}
	}
	_, v := first(t, c, gone)
	wantDeletedView(t, "a deleted task", v)
	_, v = first(t, c, uuid.NewString())
	wantDeletedView(t, "a task that never existed", v)
}

// AC-19: a commit that doesn't change the view sends nothing: after another task is added and then
// the watched task is renamed, the next view is the rename (no view for the unrelated add).
func TestAC19_AnUnrelatedChangeSendsNothing(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "Watched", nil)
	w, v := first(t, c, id)

	add(t, c, "Unrelated", nil)
	harness.SetTitle(t, c, other, id, "Watched again")
	next := w.Next(t)
	if next.GetTask().GetTitle() != "Watched again" {
		t.Errorf("the next view after an unrelated add has title %q (revision %d → %d), want the rename's", next.GetTask().GetTitle(), v.GetRevision(), next.GetRevision())
	}
}

// AC-3: the phone's rename (UpdateTask title) reads in the task view at once and after a restart,
// and another client sees it. An empty title is refused and changes nothing (the phone never sends
// one: it reverts). The title limit is 1,000 code points.
func TestAC3_Rename(t *testing.T) {
	s := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := s.Client()
	id := add(t, c, "Buy pant", nil)
	w, _ := first(t, c, id)

	if _, err := update(c, &dayplanv1.Task{Id: id, Title: "Buy paint"}, "", "title"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	untilTask(t, w, "the rename in the view", func(v *dayplanv1.WatchTaskResponse) bool { return v.GetTask().GetTitle() == "Buy paint" })
	if got := mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), id).GetTask().GetTitle(); got != "Buy paint" {
		t.Errorf("the day list's row = %q, want %q", got, "Buy paint")
	}

	before := current(t, c, id)
	_, err := update(c, &dayplanv1.Task{Id: id, Title: ""}, "", "title")
	harness.WantCode(t, "an empty title", err, connect.CodeInvalidArgument)
	if after := current(t, c, id); after.GetRevision() != before.GetRevision() || after.GetTask().GetTitle() != "Buy paint" {
		t.Errorf("a refused empty title changed the view: %q at %d, want %q at %d", after.GetTask().GetTitle(), after.GetRevision(), "Buy paint", before.GetRevision())
	}

	long := strings.Repeat("😀", 1000) // 1,000 code points, 2,000 UTF-16 units
	if _, err := update(c, &dayplanv1.Task{Id: id, Title: long}, "", "title"); err != nil {
		t.Errorf("a 1,000 code point title: %v, want it accepted", err)
	}
	_, err = update(c, &dayplanv1.Task{Id: id, Title: long + "x"}, "", "title")
	harness.WantCode(t, "a 1,001 code point title", err, connect.CodeInvalidArgument)
	if _, err := update(c, &dayplanv1.Task{Id: id, Title: "Buy paint"}, "", "title"); err != nil {
		t.Fatalf("rename back: %v", err)
	}

	c = s.Restart(t)
	if got := current(t, c, id).GetTask().GetTitle(); got != "Buy paint" {
		t.Errorf("after a restart the title = %q, want %q", got, "Buy paint")
	}
}

// AC-5: notes typed in the detail are saved as they are typed (UpdateTask notes in one edit
// session, each save replacing the last): another client reads the latest text while typing goes
// on, and after a restart. Clearing the notes leaves none: the day list's row has no notes glyph.
func TestAC5_NotesAutosave(t *testing.T) {
	s := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := s.Client()
	id := add(t, c, "Meeting", nil)
	w, _ := first(t, c, id)

	for _, typed := range []string{"L", "Line", "Line one"} {
		typeNotes(t, c, id, typed, "session-1")
	}
	untilTask(t, w, "another client reads the typed notes", func(v *dayplanv1.WatchTaskResponse) bool { return v.GetTask().GetNotes() == "Line one" })
	if !mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), id).GetHasNotes() {
		t.Errorf("the row has no notes glyph after notes were typed")
	}

	typeNotes(t, c, id, "Line one\nLine two", "session-1")
	untilTask(t, w, "typing goes on in the same session", func(v *dayplanv1.WatchTaskResponse) bool { return v.GetTask().GetNotes() == "Line one\nLine two" })

	c = s.Restart(t)
	if got := current(t, c, id).GetTask().GetNotes(); got != "Line one\nLine two" {
		t.Errorf("after a restart the notes = %q, want the last typed text", got)
	}

	w, _ = first(t, c, id)
	typeNotes(t, c, id, "", "session-2")
	untilTask(t, w, "the cleared notes", func(v *dayplanv1.WatchTaskResponse) bool { return v.GetTask().GetNotes() == "" })
	if mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), id).GetHasNotes() {
		t.Errorf("the row still has the notes glyph after the notes were cleared")
	}
}

// AC-5: notes up to the core's 100,000 code points are kept whole in the task view; one more is
// refused.
func TestAC5_NotesAtTheLimit(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "Long notes", nil)
	full := strings.Repeat("é", 100_000)
	typeNotes(t, c, id, full, "s")
	if got := current(t, c, id).GetTask().GetNotes(); got != full {
		t.Errorf("100,000 code points of notes read back as %d runes, want all of them", len([]rune(got)))
	}
	_, err := update(c, &dayplanv1.Task{Id: id, Notes: full + "x"}, "s", "notes")
	harness.WantCode(t, "notes of 100,001 code points", err, connect.CodeInvalidArgument)
}

// AC-9: a subtask's view has no subtasks (the page then shows no Subtasks or Repeat section); its
// parent is named in it.
func TestAC9_ASubtasksViewHasNoSubtasks(t *testing.T) {
	c := harness.NewClient(t)
	p := add(t, c, "Parent", nil)
	a := sub(t, c, "Child", p)

	v := current(t, c, a)
	if v.GetTask().GetParentId() != p {
		t.Errorf("the subtask's parent = %q, want %q", v.GetTask().GetParentId(), p)
	}
	if n := len(v.GetSubtasks()); n != 0 {
		t.Errorf("a subtask's view has %d subtasks, want none", n)
	}
	wantSubs(t, "the parent's view", current(t, c, p), "Child")
}

// AC-10: the view lists the tasks at the other end of every link, on any day, one per task, in
// links order, with their title, phase and day; the task's roles give the four groups. A task
// blocked by unfinished U is blocked_by_prerequisite. A task with no links has none.
func TestAC10_LinksAreListedInTheirGroups(t *testing.T) {
	c := harness.NewClient(t)
	task := add(t, c, "T", nil)
	u := add(t, c, "U", thu)
	v := add(t, c, "V", nil)
	w := add(t, c, "W", nil)
	x := add(t, c, "X", fri)
	lone := add(t, c, "Lone", nil)
	harness.Link(t, c, seed, task, u, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // T blocked by U
	harness.Link(t, c, seed, v, task, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // T blocks V
	harness.Link(t, c, seed, task, w, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON) // T depends on W
	harness.Link(t, c, seed, x, task, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON) // T needed by X
	harness.Complete(t, c, seed, w)

	view := current(t, c, task)
	harness.WantLinks(t, "T's links", view.GetTask(), map[string]dayplanv1.LinkRole{
		u: dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY,
		v: dayplanv1.LinkRole_LINK_ROLE_BLOCKS,
		w: dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON,
		x: dayplanv1.LinkRole_LINK_ROLE_NEEDED_BY,
	})
	if got, want := relatedIDs(view), linkIDs(view.GetTask()); !slices.Equal(got, want) {
		t.Errorf("related tasks %v, want one per link in links order %v", got, want)
	}
	rel := related(t, view)
	if r := rel[u]; r == nil {
		t.Errorf("U isn't among the related tasks")
	} else {
		harness.WantDay(t, "the blocker", r, thu)
		harness.WantPhase(t, "the blocker", r, dayplanv1.Phase_PHASE_TODO)
		if r.GetTitle() != "U" {
			t.Errorf("the blocker's title = %q, want %q", r.GetTitle(), "U")
		}
	}
	if r := rel[w]; r != nil {
		harness.WantPhase(t, "the completed dependency", r, dayplanv1.Phase_PHASE_DONE)
	}
	if r := rel[x]; r != nil {
		harness.WantDay(t, "the dependent on Friday", r, fri)
	}
	if !view.GetBlockedByPrerequisite() {
		t.Errorf("T blocked by unfinished U isn't blocked_by_prerequisite")
	}

	empty := current(t, c, lone)
	if len(empty.GetTask().GetLinks()) != 0 || len(empty.GetRelated()) != 0 || empty.GetBlockedByPrerequisite() {
		t.Errorf("a task with no links: links %v related %v blocked %v, want none", empty.GetTask().GetLinks(), relatedIDs(empty), empty.GetBlockedByPrerequisite())
	}
}

// AC-10: related tasks carry no notes, and the series of the task and of its related tasks are each
// listed once.
func TestAC10_RelatedTasksAndTheirSeries(t *testing.T) {
	c := harness.NewClient(t)
	task := add(t, c, "T", nil)
	u := add(t, c, "U", thu)
	harness.SetNotes(t, c, seed, u, "secret plan")
	harness.Link(t, c, seed, task, u, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON)
	mine := harness.SetRecurrence(t, c, seed, task, harness.Daily()).GetTask().GetSeriesId()
	theirs := harness.SetRecurrence(t, c, seed, u, harness.EveryNDays(3)).GetTask().GetSeriesId()

	v := current(t, c, task)
	if r := related(t, v)[u]; r == nil || r.GetNotes() != "" {
		t.Errorf("the related task's notes = %q, want them left out", r.GetNotes())
	}
	ids := []string{}
	for _, s := range v.GetSeries() {
		ids = append(ids, s.GetId())
	}
	harness.WantIDs(t, "the view's series", ids, []string{mine, theirs})
}

// AC-19: while a detail is open, another client's rename, new subtask and reminder show in the task
// view with no user action.
func TestAC19_LiveUpdatesWhileOpen(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "Water plants", nil)
	w, _ := first(t, c, id)
	at := harness.Now.Add(25 * time.Hour).Truncate(time.Minute)

	harness.SetTitle(t, c, other, id, "Water the plants")
	harness.AddSub(t, c, other, "Balcony", id, "")
	harness.SetReminder(t, c, other, id, at)

	untilTask(t, w, "the rename, the subtask and the reminder", func(v *dayplanv1.WatchTaskResponse) bool {
		got, ok := harness.RemindAt(v.GetTask())
		return v.GetTask().GetTitle() == "Water the plants" && slices.Equal(subTitles(v), []string{"Balcony"}) && ok && got.Equal(at)
	})
}

// AC-19: a linked task renamed or completed elsewhere updates in the view (the link's title and
// state follow live).
func TestAC19_RelatedTasksFollowLive(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "T", nil)
	u := add(t, c, "Buy pant", thu)
	harness.Link(t, c, seed, id, u, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	w, _ := first(t, c, id)

	harness.SetTitle(t, c, other, u, "Buy paint")
	harness.Complete(t, c, other, u)
	untilTask(t, w, "the linked task renamed and completed", func(v *dayplanv1.WatchTaskResponse) bool {
		r := related(t, v)[u]
		return r != nil && r.GetTitle() == "Buy paint" && r.GetPhase() == dayplanv1.Phase_PHASE_DONE && !v.GetBlockedByPrerequisite()
	})
}

// AC-20: a task deleted elsewhere while its detail is open turns its view into the deleted view
// (the stream keeps running); an undo brings it back in the same stream. A task completed elsewhere
// stays in its view, completed.
func TestAC20_DeletedOrCompletedElsewhere(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "T", nil)
	sub(t, c, "T1", id)
	w, _ := first(t, c, id)

	harness.Remove(t, c, other, id)
	gone := untilTask(t, w, "the deleted view", func(v *dayplanv1.WatchTaskResponse) bool { return v.GetDeleted() })
	wantDeletedView(t, "deleted elsewhere", gone)

	harness.Undo(t, c, other)
	back := untilTask(t, w, "the task back after an undo", func(v *dayplanv1.WatchTaskResponse) bool { return !v.GetDeleted() })
	if back.GetTask().GetTitle() != "T" {
		t.Errorf("the revived view's title = %q, want %q", back.GetTask().GetTitle(), "T")
	}
	wantSubs(t, "the revived view", back, "T1")

	harness.Complete(t, c, other, id)
	done := untilTask(t, w, "the task completed elsewhere", func(v *dayplanv1.WatchTaskResponse) bool {
		return v.GetTask().GetPhase() == dayplanv1.Phase_PHASE_DONE
	})
	if done.GetDeleted() {
		t.Errorf("a completed task's view is deleted")
	}
}

// AC-20: following a link to a task deleted meanwhile opens the deleted view on the first message
// (the phone shows the notice and closes nothing else); the deleted task is no longer among the
// linking task's related tasks, so the link no longer shows.
func TestAC20_FollowingALinkToADeletedTask(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "T", nil)
	u := add(t, c, "U", thu)
	harness.Link(t, c, seed, id, u, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	w, _ := first(t, c, id)

	harness.Remove(t, c, other, u)
	untilTask(t, w, "the deleted task gone from the related tasks", func(v *dayplanv1.WatchTaskResponse) bool {
		return !slices.Contains(relatedIDs(v), u)
	})
	_, v := first(t, c, u)
	wantDeletedView(t, "the followed link's task", v)
}
