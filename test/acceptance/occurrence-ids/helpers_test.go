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

package occurrenceids_test

import (
	"context"
	"regexp"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Complete, SetPhase, Remove, Undo, Redo, SetTitle,
// SetRecurrence, StopRecurrence, Daily, Watch, SnapshotRange, Snapshot.Task and Children, TaskIDs,
// WantIDs, WantDay, WantPhase, …) are in the harness.

// Client IDs used by the tests. Fixtures are made by seed, so client starts with no undo history
// and an Undo by client undoes only the command under test.
const (
	client = "client-a"
	seed   = "seed"
)

// The fixed IDs every replica is seeded with: the open occurrence X of series R, with the
// subtasks agenda and minutes (titled as below), and extra, a subtask added later (AC-7).
const (
	idX       = "11111111-1111-4111-8111-111111111111"
	idR       = "22222222-2222-4222-8222-222222222222"
	idAgenda  = "33333333-3333-4333-8333-333333333333"
	idMinutes = "44444444-4444-4444-8444-444444444444"
	idExtra   = "55555555-5555-4555-8555-555555555555"

	titleX       = "Weekly sync"
	titleAgenda  = "Agenda"
	titleMinutes = "Minutes"
	titleExtra   = "Action items"
)

// replica is one planner instance: its stack (on its own SQLite file) and its clock.
type replica struct {
	*harness.Stack
	clock *harness.SettableClock
}

// newReplica returns a replica on a settable clock at harness.Now.
func newReplica(t *testing.T) replica {
	t.Helper()
	clock := harness.NewSettableClock(harness.Now)
	return replica{harness.NewStack(t, clock), clock}
}

// seeded returns a new replica holding the AC-1 setup: X (titleX, today) with the subtasks agenda
// and minutes, the open occurrence of the daily series R, all under the fixed IDs and made by
// seed. It returns X as SetRecurrence answered it.
func seeded(t *testing.T) (replica, *dayplanv1.Task) {
	t.Helper()
	r := newReplica(t)
	c := r.Client()
	addTask(t, c, seed, idX, titleX, harness.Today, "")
	addTask(t, c, seed, idAgenda, titleAgenda, nil, idX)
	addTask(t, c, seed, idMinutes, titleMinutes, nil, idX)
	x := setRecurrence(t, c, seed, idX, harness.Daily(), idR)
	if x.GetSeriesId() != idR {
		t.Fatalf("fixture: X is in series %q after SetRecurrence, want %q", x.GetSeriesId(), idR)
	}
	return r, x
}

// addTask adds a task with the client-chosen id (top-level on day, or a subtask of parent when
// parent is set) for cl and returns it.
func addTask(t *testing.T, c dayplanv1connect.PlannerServiceClient, cl, id, title string, day *date.Date, parent string) *dayplanv1.Task {
	t.Helper()
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{
		ClientId: cl, Title: title, Day: day, TaskId: id, ParentTaskId: parent,
	}))
	if err != nil {
		t.Fatalf("AddTask(%q, id %s): %v", title, id, err)
	}
	return res.Msg.GetTask()
}

// setRecurrence makes task id repeat by r under the client-chosen series id (a new series when
// seriesID is empty) for cl and returns the task as answered.
func setRecurrence(t *testing.T, c dayplanv1connect.PlannerServiceClient, cl, id string, r *dayplanv1.Recurrence, seriesID string) *dayplanv1.Task {
	t.Helper()
	res, err := c.SetRecurrence(context.Background(), connect.NewRequest(&dayplanv1.SetRecurrenceRequest{
		ClientId: cl, TaskId: id, Recurrence: r, SeriesId: seriesID,
	}))
	if err != nil {
		t.Fatalf("SetRecurrence(%s, series %q): %v", id, seriesID, err)
	}
	return res.Msg.GetTask()
}

// all reads every task the tests create (a wide range around today), with their series.
func all(t *testing.T, c dayplanv1connect.PlannerServiceClient) harness.Snapshot {
	t.Helper()
	return harness.SnapshotRange(t, c, harness.DayOffset(-60), harness.DayOffset(60), 0)
}

// successor returns the one occurrence generated from from, as msg's upserted tasks carry it: the
// top-level task in from's series other than from. It stops the test when there is none or more
// than one.
func successor(t *testing.T, what string, msg interface{ GetUpserted() []*dayplanv1.Task }, from *dayplanv1.Task) *dayplanv1.Task {
	t.Helper()
	var got []*dayplanv1.Task
	for _, task := range msg.GetUpserted() {
		if task.GetId() != from.GetId() && task.GetParentId() == "" && task.GetSeriesId() == from.GetSeriesId() {
			got = append(got, task)
		}
	}
	if len(got) != 1 {
		t.Fatalf("%s: %d occurrences generated from %q among the upserted tasks %v, want 1", what, len(got), from.GetTitle(), harness.TaskIDs(msg.GetUpserted()))
	}
	return got[0]
}

// copies returns the subtasks of parent among tasks, by title (the fixtures' subtask titles are
// distinct, so a copy is matched to the template it was copied from by its title).
func copies(tasks []*dayplanv1.Task, parent string) map[string]*dayplanv1.Task {
	out := map[string]*dayplanv1.Task{}
	for _, task := range (harness.Snapshot{Tasks: tasks}).Children(parent) {
		out[task.GetTitle()] = task
	}
	return out
}

// copyID returns the ID of the copy titled title among the subtasks of parent in tasks, stopping
// the test when there is none.
func copyID(t *testing.T, what string, tasks []*dayplanv1.Task, parent, title string) string {
	t.Helper()
	c, ok := copies(tasks, parent)[title]
	if !ok {
		t.Fatalf("%s: no copy of %q under %s among %v", what, title, parent, harness.TaskIDs(tasks))
	}
	return c.GetId()
}

// wantID fails the test unless got is want.
func wantID(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: ID %q, want %q", what, got, want)
	}
}

// v5 matches a canonical lower-case RFC 9562 version-5 UUID (variant 10xx).
var v5 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// wantV5 fails the test unless id is a canonical lower-case version-5 UUID other than every ID in
// not.
func wantV5(t *testing.T, what, id string, not ...string) {
	t.Helper()
	if !v5.MatchString(id) {
		t.Errorf("%s: ID %q is not a canonical lower-case version-5 UUID", what, id)
	}
	if slices.Contains(not, id) {
		t.Errorf("%s: ID %q reuses an existing ID (one of %v)", what, id, not)
	}
}

// openOf returns the open occurrence of series sid as the replica's store holds it, stopping the
// test when the series isn't stored (or is stopped).
func openOf(t *testing.T, r replica, sid string) string {
	t.Helper()
	series, err := r.Store().LoadSeries(context.Background())
	if err != nil {
		t.Fatalf("LoadSeries: %v", err)
	}
	for _, s := range series {
		if string(s.ID) == sid {
			return string(s.Open)
		}
	}
	t.Fatalf("series %s isn't stored", sid)
	return ""
}

// wantOpen fails the test unless the open occurrence of series sid is want.
func wantOpen(t *testing.T, what string, r replica, sid, want string) {
	t.Helper()
	if got := openOf(t, r, sid); got != want {
		t.Errorf("%s: series %s has open occurrence %q, want %q", what, sid, got, want)
	}
}

// wantUnchanged fails the test unless task id in now is identical (every field) to before.
func wantUnchanged(t *testing.T, what string, now harness.Snapshot, before *dayplanv1.Task) {
	t.Helper()
	got := now.Find(before.GetId())
	if !proto.Equal(got, before) {
		t.Errorf("%s: task %s changed:\ngot  %v\nwant %v", what, before.GetId(), got, before)
	}
}

// occurrenceID and subtaskID are the frozen derivations, as strings.
func occurrenceID(series, occurrence string) string {
	return string(domain.OccurrenceID(domain.ID(series), domain.ID(occurrence)))
}

func subtaskID(successor, template string) string {
	return string(domain.SubtaskOccurrenceID(domain.ID(successor), domain.ID(template)))
}

// at returns harness.Now plus days.
func at(days int) time.Time { return harness.Now.AddDate(0, 0, days) }
