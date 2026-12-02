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

package todaylist_test

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: a task added without a day goes to today, last in today's order, not completed.
func TestAC1_AddGoesToToday(t *testing.T) {
	c := harness.NewClient(t)

	milk := harness.Add(t, c, clientA, "Buy milk", nil)
	if milk.GetId() == "" || milk.GetTitle() != "Buy milk" {
		t.Errorf("added task = %v, want an id and title %q", milk, "Buy milk")
	}
	if !proto.Equal(milk.GetDay(), harness.Today) {
		t.Errorf("day = %v, want today %v", milk.GetDay(), harness.Today)
	}
	if milk.GetCreatedAt() == nil || !isToday(milk.GetCreatedAt()) {
		t.Errorf("created_at = %v, want a creation time today", milk.GetCreatedAt())
	}
	if milk.GetCompletedAt() != nil || milk.GetPhase() == dayplanv1.Phase_PHASE_DONE {
		t.Errorf("new task is done (phase %v, completed_at %v)", milk.GetPhase(), milk.GetCompletedAt())
	}
	snap := harness.TodayList(t, c)
	if len(snap.Tasks) != 1 || !proto.Equal(snap.Tasks[0], milk) {
		t.Fatalf("today = %v, want exactly the added task %v", snap.Tasks, milk)
	}

	// A further add without a day goes to the end of today's order.
	bread := harness.Add(t, c, clientA, "Buy bread", nil)
	snap = harness.TodayList(t, c)
	if got, want := snap.IDs(), []string{milk.GetId(), bread.GetId()}; !slices.Equal(got, want) {
		t.Errorf("today's order = %v, want %v (the newest add last)", got, want)
	}
	if !proto.Equal(bread.GetDay(), harness.Today) || bread.GetRank() <= milk.GetRank() {
		t.Errorf("second add: day %v rank %q, want today and a rank after %q", bread.GetDay(), bread.GetRank(), milk.GetRank())
	}
}

// AC-2: updating the title (mask = title) shows in the snapshot and a change event; notes are unchanged.
func TestAC2_UpdateTitle(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Buy milk", nil)
	harness.SetNotes(t, c, clientA, task.GetId(), "2 litres")
	w := harness.Watch(t, c)

	// Fields outside the mask are ignored, so the notes sent here must not be applied.
	res, err := c.UpdateTask(context.Background(), updateReq(clientA, task.GetId(), "Buy oat milk", "ignored", "title"))
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if got := res.Msg.GetTask(); got.GetTitle() != "Buy oat milk" || got.GetNotes() != "2 litres" {
		t.Errorf("response task = %v, want title %q and notes %q", got, "Buy oat milk", "2 litres")
	}

	got := harness.TodayList(t, c).Find(task.GetId())
	if got.GetTitle() != "Buy oat milk" || got.GetNotes() != "2 litres" {
		t.Errorf("snapshot task = %v, want title %q and notes %q", got, "Buy oat milk", "2 litres")
	}
	if got.GetId() != task.GetId() || !proto.Equal(got.GetDay(), task.GetDay()) || got.GetRank() != task.GetRank() {
		t.Errorf("snapshot task = %v, want id, day and rank unchanged from %v", got, task)
	}

	ev := w.At(t, res.Msg.GetRevision())
	if ev.GetOriginClientId() != clientA {
		t.Errorf("event origin = %q, want %q", ev.GetOriginClientId(), clientA)
	}
	if e := harness.Upserted(ev, task.GetId()); e.GetTitle() != "Buy oat milk" || e.GetNotes() != "2 litres" {
		t.Errorf("event task = %v, want title %q and notes %q", e, "Buy oat milk", "2 litres")
	}

	// Both paths at once change both fields.
	if _, err := c.UpdateTask(context.Background(), updateReq(clientA, task.GetId(), "Milk", "1 litre", "title", "notes")); err != nil {
		t.Fatalf("UpdateTask(title, notes): %v", err)
	}
	if got := harness.TodayList(t, c).Find(task.GetId()); got.GetTitle() != "Milk" || got.GetNotes() != "1 litre" {
		t.Errorf("after mask [title notes]: task = %v, want title %q and notes %q", got, "Milk", "1 litre")
	}

	// An empty mask or an unknown path is rejected and changes nothing.
	before := harness.TodayList(t, c)
	for name, paths := range map[string][]string{
		"empty mask":    nil,
		"unknown path":  {"phase"},
		"sub-path":      {"title.x"},
		"mixed unknown": {"title", "day"},
	} {
		_, err := c.UpdateTask(context.Background(), updateReq(clientA, task.GetId(), "Changed", "changed", paths...))
		if connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("%s: code = %v (%v), want invalid_argument", name, connect.CodeOf(err), err)
		}
	}
	if after := harness.TodayList(t, c); !after.Equal(before) {
		t.Errorf("rejected updates changed the snapshot:\nbefore %v\nafter  %v", before, after)
	}
}

// AC-3: updating the notes (mask = notes) changes them and leaves the title unchanged.
func TestAC3_UpdateNotes(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Buy milk", nil)
	w := harness.Watch(t, c)

	// Fields outside the mask are ignored, so the title sent here must not be applied.
	res, err := c.UpdateTask(context.Background(), updateReq(clientA, task.GetId(), "ignored", "2 litres\nsemi-skimmed", "notes"))
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if got := res.Msg.GetTask(); got.GetNotes() != "2 litres\nsemi-skimmed" || got.GetTitle() != "Buy milk" {
		t.Errorf("response task = %v, want notes changed and title %q", got, "Buy milk")
	}
	got := harness.TodayList(t, c).Find(task.GetId())
	if got.GetNotes() != "2 litres\nsemi-skimmed" || got.GetTitle() != "Buy milk" {
		t.Errorf("snapshot task = %v, want notes changed and title %q", got, "Buy milk")
	}
	if e := harness.Upserted(w.At(t, res.Msg.GetRevision()), task.GetId()); e.GetNotes() != "2 litres\nsemi-skimmed" || e.GetTitle() != "Buy milk" {
		t.Errorf("event task = %v, want notes changed and title %q", e, "Buy milk")
	}

	// Notes can be cleared.
	harness.SetNotes(t, c, clientA, task.GetId(), "")
	if got := harness.TodayList(t, c).Find(task.GetId()); got.GetNotes() != "" || got.GetTitle() != "Buy milk" {
		t.Errorf("after clearing notes: task = %v, want empty notes and title %q", got, "Buy milk")
	}
}

// AC-4: completing a carried-over task keeps its day and creation time and records today's completion.
func TestAC4_CompleteKeepsDayAndCreation(t *testing.T) {
	c := harness.NewClient(t)
	twoDaysAgo := harness.DayOffset(-2)
	task := harness.Add(t, c, clientA, "File taxes", twoDaysAgo)
	if got := harness.TodayList(t, c).Find(task.GetId()); got == nil {
		t.Fatalf("unfinished task from two days ago is not carried over into today: %v", harness.TodayList(t, c).Tasks)
	}

	res := harness.Complete(t, c, clientA, task.GetId())
	done := res.GetTask()
	if done.GetPhase() != dayplanv1.Phase_PHASE_DONE {
		t.Errorf("phase = %v, want done", done.GetPhase())
	}
	if done.GetCompletedAt() == nil || !isToday(done.GetCompletedAt()) {
		t.Errorf("completed_at = %v, want a time today", done.GetCompletedAt())
	}
	if !proto.Equal(done.GetDay(), twoDaysAgo) {
		t.Errorf("day = %v, want unchanged %v", done.GetDay(), twoDaysAgo)
	}
	if !proto.Equal(done.GetCreatedAt(), task.GetCreatedAt()) {
		t.Errorf("created_at = %v, want unchanged %v", done.GetCreatedAt(), task.GetCreatedAt())
	}

	// Today's snapshot still holds it (completed today), in the same state.
	if got := harness.TodayList(t, c).Find(task.GetId()); !proto.Equal(got, done) {
		t.Errorf("today's snapshot task = %v, want the completed task %v", got, done)
	}
}

// AC-5: uncompleting a completed task makes it not done with no completion time.
func TestAC5_Uncomplete(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientA, "Buy milk", nil)
	harness.Complete(t, c, clientA, task.GetId())

	res := harness.Uncomplete(t, c, clientA, task.GetId())
	for name, got := range map[string]*dayplanv1.Task{
		"response": res.GetTask(),
		"snapshot": harness.TodayList(t, c).Find(task.GetId()),
	} {
		if got == nil {
			t.Errorf("%s: task missing", name)
			continue
		}
		if got.GetPhase() == dayplanv1.Phase_PHASE_DONE || got.GetCompletedAt() != nil {
			t.Errorf("%s: phase %v, completed_at %v, want not done and no completion time", name, got.GetPhase(), got.GetCompletedAt())
		}
		if !proto.Equal(got.GetDay(), task.GetDay()) || !proto.Equal(got.GetCreatedAt(), task.GetCreatedAt()) {
			t.Errorf("%s: day %v created_at %v, want unchanged", name, got.GetDay(), got.GetCreatedAt())
		}
	}
}

// AC-6: a deleted task is absent from the snapshot and a change event reports it removed.
func TestAC6_Delete(t *testing.T) {
	c := harness.NewClient(t)
	keep := harness.Add(t, c, clientA, "Keep", nil)
	gone := harness.Add(t, c, clientA, "Delete me", nil)
	w := harness.Watch(t, c)

	res := harness.Remove(t, c, clientA, gone.GetId())

	snap := harness.TodayList(t, c)
	if snap.Find(gone.GetId()) != nil {
		t.Errorf("deleted task still in the snapshot: %v", snap.Tasks)
	}
	if !proto.Equal(snap.Find(keep.GetId()), keep) {
		t.Errorf("other task changed: %v, want %v", snap.Find(keep.GetId()), keep)
	}
	ev := w.At(t, res.GetRevision())
	if !slices.Contains(ev.GetRemovedIds(), gone.GetId()) || ev.GetOriginClientId() != clientA {
		t.Errorf("event = %v, want %s removed by %s", ev, gone.GetId(), clientA)
	}
}

// AC-25: a task added after another goes right after it; after a carried-over task it is today's first own task; an unknown anchor is not-found.
func TestAC25_AddAfterTask(t *testing.T) {
	ctx := context.Background()
	c := harness.NewClient(t)
	addAfter := func(title, afterID string) (*dayplanv1.Task, error) {
		res, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: clientA, Title: title, AfterTaskId: afterID}))
		if err != nil {
			return nil, err
		}
		return res.Msg.GetTask(), nil
	}

	// Given today's tasks A, B, C, When N is added after A, Then the order is A, N, B, C.
	a := harness.Add(t, c, clientA, "A", nil)
	b := harness.Add(t, c, clientA, "B", nil)
	cc := harness.Add(t, c, clientA, "C", nil)
	n, err := addAfter("N", a.GetId())
	if err != nil {
		t.Fatalf("AddTask(N after A): %v", err)
	}
	if !proto.Equal(n.GetDay(), harness.Today) {
		t.Errorf("N day = %v, want today %v", n.GetDay(), harness.Today)
	}
	if got, want := harness.TodayList(t, c).IDs(), []string{a.GetId(), n.GetId(), b.GetId(), cc.GetId()}; !slices.Equal(got, want) {
		t.Errorf("today's order = %v, want A, N, B, C %v", got, want)
	}

	// Given tasks X and Y carried over from earlier days, When M is added after X, Then M is
	// today's first own task, after every carried-over row.
	x := harness.Add(t, c, clientA, "X", harness.DayOffset(-2))
	y := harness.Add(t, c, clientA, "Y", harness.DayOffset(-1))
	m, err := addAfter("M", x.GetId())
	if err != nil {
		t.Fatalf("AddTask(M after carried-over X): %v", err)
	}
	if !proto.Equal(m.GetDay(), harness.Today) {
		t.Errorf("M day = %v, want today %v", m.GetDay(), harness.Today)
	}
	want := []string{x.GetId(), y.GetId(), m.GetId(), a.GetId(), n.GetId(), b.GetId(), cc.GetId()}
	if got := harness.TodayList(t, c).IDs(); !slices.Equal(got, want) {
		t.Errorf("today's order = %v, want X, Y (carried over), M, A, N, B, C %v", got, want)
	}

	// When the anchor task doesn't exist, Then the call is not-found and nothing changes.
	before := harness.TodayList(t, c)
	if _, err := addAfter("Z", uuid.NewString()); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("AddTask after unknown id: code %v (err %v), want %v", connect.CodeOf(err), err, connect.CodeNotFound)
	}
	if after := harness.TodayList(t, c); !after.Equal(before) {
		t.Errorf("snapshot changed after failed add:\n got %v\nwant %v", after, before)
	}
}
