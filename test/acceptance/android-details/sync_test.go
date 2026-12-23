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
	"context"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-26: every edit the detail makes on the phone's core (rename, notes in an edit session, a new
// subtask, a link, a cadence and a reminder) reaches a paired Mac's core with the same values after
// a sync (the phone's outbox merged into the Mac).
func TestAC26_DetailEditsSyncToTheMac(t *testing.T) {
	phoneCore := harness.NewReplica(t, harness.Now)
	mac := harness.NewReplica(t, harness.Now)
	p, m := phoneCore.Client(), mac.Client()

	id := add(t, p, "Buy pant", nil)
	u := add(t, p, "Buy brushes", nil)
	harness.Exchange(t, phoneCore, mac)

	if _, err := update(p, &dayplanv1.Task{Id: id, Title: "Buy paint"}, "", "title"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	typeNotes(t, p, id, "Line one", "session-1")
	typeNotes(t, p, id, "Line one\n- [ ] white", "session-1")
	if _, err := addSub(p, id, "Sand first"); err != nil {
		t.Fatalf("add subtask: %v", err)
	}
	harness.Link(t, p, phone, id, u, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	if err := setRecurrence(p, id, harness.EveryNDays(3)); err != nil {
		t.Fatalf("cadence: %v", err)
	}
	at := harness.Now.Add(26 * time.Hour).Truncate(time.Minute)
	harness.SetReminder(t, p, phone, id, at)
	want := current(t, p, id)

	harness.Exchange(t, phoneCore, mac)
	got := current(t, m, id)
	if got.GetDeleted() {
		t.Fatalf("the Mac doesn't have the task")
	}
	task := got.GetTask()
	if task.GetTitle() != "Buy paint" {
		t.Errorf("the Mac's title = %q, want %q", task.GetTitle(), "Buy paint")
	}
	if task.GetNotes() != "Line one\n- [ ] white" {
		t.Errorf("the Mac's notes = %q, want the last typed text", task.GetNotes())
	}
	if !slices.Equal(subTitles(got), []string{"Sand first"}) {
		t.Errorf("the Mac's subtasks = %v, want [Sand first]", subTitles(got))
	}
	harness.WantLinks(t, "the Mac's links", task, map[string]dayplanv1.LinkRole{u: dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY})
	if r := cadence(got, task); !proto.Equal(r, harness.EveryNDays(3)) {
		t.Errorf("the Mac's cadence = %v, want every 3 days", r)
	}
	if r, ok := harness.RemindAt(task); !ok || !r.Equal(at) {
		t.Errorf("the Mac's reminder = %v (%v), want %v", r, ok, at)
	}
	if !proto.Equal(task.GetRemindAt(), want.GetTask().GetRemindAt()) || task.GetSeriesId() != want.GetTask().GetSeriesId() {
		t.Errorf("the Mac's task differs from the phone's: %v vs %v", task, want.GetTask())
	}
}

// AC-19: a change synced in from the Mac (a sync merge, not a local command) shows in the open
// detail's task view with no user action.
func TestAC19_ASyncMergeShowsInTheOpenDetail(t *testing.T) {
	phoneCore := harness.NewReplica(t, harness.Now)
	mac := harness.NewReplica(t, harness.Now)
	id := add(t, phoneCore.Client(), "Buy pant", nil)
	harness.Exchange(t, phoneCore, mac)
	w, _ := first(t, phoneCore.Client(), id)

	mac.Clock.Set(harness.Now.Add(time.Minute))
	harness.SetTitle(t, mac.Client(), other, id, "Buy paint")
	harness.Exchange(t, mac, phoneCore)
	untilTask(t, w, "the Mac's rename", func(v *dayplanv1.WatchTaskResponse) bool { return v.GetTask().GetTitle() == "Buy paint" })
}

// AC-21: refused edits leave the task view at the core's state: a link that became a cycle
// meanwhile (T blocked by U, after another client made U ← V ← T: FAILED_PRECONDITION), a reminder whose minute passed (INVALID_ARGUMENT) and a subtask
// added to a parent completed meanwhile (FAILED_PRECONDITION). The phone shows "Couldn't save:
// <reason>" from the error and the view it then reads.
func TestAC21_RefusedEditsLeaveTheCoresState(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock)
	task := add(t, c, "T", nil)
	u := add(t, c, "U", nil)
	v := add(t, c, "V", nil)
	harness.Link(t, c, other, u, v, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)    // U blocked by V
	harness.Link(t, c, other, v, task, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // made meanwhile elsewhere: V blocked by T
	harness.SetReminder(t, c, seed, task, harness.Now.Add(2*time.Hour))
	before := current(t, c, task)

	_, err := harness.LinkErr(c, phone, task, u, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.WantCode(t, "a link that became a cycle", err, connect.CodeFailedPrecondition)

	picked := harness.Now.Add(time.Minute).Truncate(time.Minute)
	clock.Set(picked.Add(10 * time.Second)) // the minute passed while the editor was open
	_, err = c.SetReminder(context.Background(), connect.NewRequest(&dayplanv1.SetReminderRequest{
		ClientId: phone, TaskId: task, RemindAt: timestampOf(picked),
	}))
	harness.WantCode(t, "a reminder whose minute passed", err, connect.CodeInvalidArgument)

	harness.Complete(t, c, other, task)
	afterComplete := current(t, c, task)
	_, err = c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{
		ClientId: phone, Title: "late", ParentTaskId: task, TaskId: uuid.NewString(),
	}))
	harness.WantCode(t, "a subtask of a parent completed meanwhile", err, connect.CodeFailedPrecondition)

	after := current(t, c, task)
	if after.GetRevision() != afterComplete.GetRevision() || len(after.GetSubtasks()) != 0 {
		t.Errorf("the refused add changed the view: revision %d → %d, subtasks %v", afterComplete.GetRevision(), after.GetRevision(), subTitles(after))
	}
	harness.WantLinks(t, "T after the refusals", after.GetTask(), harness.LinksOf(before.GetTask()))
	if r, ok := harness.RemindAt(after.GetTask()); ok && !r.Equal(harness.Now.Add(2*time.Hour)) {
		t.Errorf("T's reminder = %v, want the one before the refusal", r)
	}
}

// timestampOf is t as a protobuf timestamp.
func timestampOf(t time.Time) *timestamppb.Timestamp { return timestamppb.New(t) }
