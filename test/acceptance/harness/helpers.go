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

package harness

// Shared acceptance helpers: one call per command, failing the test on an error. Feature folders
// keep only their feature-specific helpers.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/genproto/googleapis/type/dayofweek"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/core"
)

// DayOffset returns the calendar day n days from Today (negative is in the past).
func DayOffset(n int) *date.Date {
	d := Now.AddDate(0, 0, n)
	return &date.Date{Year: int32(d.Year()), Month: int32(d.Month()), Day: int32(d.Day())} //nolint:gosec // calendar values fit in int32
}

// Add adds a task for client on day (nil = no day, i.e. today) and returns it.
func Add(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, title string, day *date.Date) *dayplanv1.Task {
	t.Helper()
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: client, Title: title, Day: day}))
	if err != nil {
		t.Fatalf("AddTask(%q): %v", title, err)
	}
	return res.Msg.GetTask()
}

// Start marks a task in progress (PHASE_DOING).
func Start(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.StartTaskResponse {
	t.Helper()
	res, err := c.StartTask(context.Background(), connect.NewRequest(&dayplanv1.StartTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	return res.Msg
}

// Stop marks a task in progress as not started.
func Stop(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.StopTaskResponse {
	t.Helper()
	res, err := c.StopTask(context.Background(), connect.NewRequest(&dayplanv1.StopTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("StopTask: %v", err)
	}
	return res.Msg
}

// Complete marks a task done.
func Complete(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.CompleteTaskResponse {
	t.Helper()
	res, err := c.CompleteTask(context.Background(), connect.NewRequest(&dayplanv1.CompleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("CompleteTask: %v", err)
	}
	return res.Msg
}

// Uncomplete marks a task not done (reopens it).
func Uncomplete(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.UncompleteTaskResponse {
	t.Helper()
	res, err := c.UncompleteTask(context.Background(), connect.NewRequest(&dayplanv1.UncompleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("UncompleteTask: %v", err)
	}
	return res.Msg
}

// SetPhase sets a task's phase (status).
func SetPhase(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string, p dayplanv1.Phase) *dayplanv1.SetPhaseResponse {
	t.Helper()
	res, err := c.SetPhase(context.Background(), connect.NewRequest(&dayplanv1.SetPhaseRequest{ClientId: client, TaskId: id, Phase: p}))
	if err != nil {
		t.Fatalf("SetPhase: %v", err)
	}
	return res.Msg
}

// Remove deletes a task.
func Remove(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.DeleteTaskResponse {
	t.Helper()
	res, err := c.DeleteTask(context.Background(), connect.NewRequest(&dayplanv1.DeleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	return res.Msg
}

// Undo calls Undo for client.
func Undo(t testing.TB, c dayplanv1connect.PlannerServiceClient, client string) *dayplanv1.UndoResponse {
	t.Helper()
	res, err := c.Undo(context.Background(), connect.NewRequest(&dayplanv1.UndoRequest{ClientId: client}))
	if err != nil {
		t.Fatalf("Undo(%s): %v", client, err)
	}
	return res.Msg
}

// Redo calls Redo for client.
func Redo(t testing.TB, c dayplanv1connect.PlannerServiceClient, client string) *dayplanv1.RedoResponse {
	t.Helper()
	res, err := c.Redo(context.Background(), connect.NewRequest(&dayplanv1.RedoRequest{ClientId: client}))
	if err != nil {
		t.Fatalf("Redo(%s): %v", client, err)
	}
	return res.Msg
}

// SetNotes updates the notes of a task (mask = notes).
func SetNotes(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id, notes string) *dayplanv1.UpdateTaskResponse {
	t.Helper()
	res, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:   client,
		Task:       &dayplanv1.Task{Id: id, Notes: notes},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"notes"}},
	}))
	if err != nil {
		t.Fatalf("UpdateTask(notes %q): %v", notes, err)
	}
	return res.Msg
}

// Snapshot is the whole content of a range: every page concatenated, plus the revision of the
// first page. Tasks come in the snapshot order (day, rank, id), which is the list order. Related
// holds the related tasks of every page as sent (a task may repeat across pages); Equal and
// SameTasks compare Tasks only. Series holds the repeating series of every page as sent (a series
// may repeat across pages).
type Snapshot struct {
	Tasks    []*dayplanv1.Task
	Related  []*dayplanv1.Task
	Series   []*dayplanv1.Series
	Revision uint64
}

// Equal reports whether two snapshots hold the same tasks, in the same order, at the same
// revision.
func (s Snapshot) Equal(o Snapshot) bool {
	if s.Revision != o.Revision || len(s.Tasks) != len(o.Tasks) {
		return false
	}
	for i := range s.Tasks {
		if !proto.Equal(s.Tasks[i], o.Tasks[i]) {
			return false
		}
	}
	return true
}

// SameTasks reports whether two snapshots hold the same tasks in the same order, whatever
// their revisions.
func (s Snapshot) SameTasks(o Snapshot) bool {
	return Snapshot{Tasks: s.Tasks}.Equal(Snapshot{Tasks: o.Tasks})
}

// Find returns the task with the given id, or nil.
func (s Snapshot) Find(id string) *dayplanv1.Task {
	for _, task := range s.Tasks {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

// Task returns the task with the given id, failing the test if it isn't there.
func (s Snapshot) Task(t testing.TB, id string) *dayplanv1.Task {
	t.Helper()
	task := s.Find(id)
	if task == nil {
		t.Fatalf("task %s not in the snapshot", id)
	}
	return task
}

// Children returns the subtasks of parent, in their sibling order.
func (s Snapshot) Children(parent string) []*dayplanv1.Task {
	var out []*dayplanv1.Task
	for _, task := range s.Tasks {
		if task.GetParentId() == parent {
			out = append(out, task)
		}
	}
	return out
}

// IDs returns the task ids in snapshot order.
func (s Snapshot) IDs() []string {
	out := make([]string, 0, len(s.Tasks))
	for _, task := range s.Tasks {
		out = append(out, task.GetId())
	}
	return out
}

// Titles returns the task titles in snapshot order.
func (s Snapshot) Titles() []string {
	out := make([]string, 0, len(s.Tasks))
	for _, task := range s.Tasks {
		out = append(out, task.GetTitle())
	}
	return out
}

// TodayList reads today's list (range [Today, Today], so carried-over and completed-today
// tasks are included), paging to the end.
func TodayList(t testing.TB, c dayplanv1connect.PlannerServiceClient) Snapshot {
	t.Helper()
	return SnapshotRange(t, c, Today, Today, 0)
}

// All reads every task a test creates: the range of 30 days either side of Today, paging to the
// end. Subtasks come like any task, in (day, rank, id) order, so the subtasks of a parent (same
// day) come in their sibling order.
func All(t testing.TB, c dayplanv1connect.PlannerServiceClient) Snapshot {
	t.Helper()
	return SnapshotRange(t, c, DayOffset(-30), DayOffset(30), 0)
}

// SnapshotRange reads [from, to] with the given page size (0: the server's default), paging
// to the end.
func SnapshotRange(t testing.TB, c dayplanv1connect.PlannerServiceClient, from, to *date.Date, pageSize int32) Snapshot {
	t.Helper()
	var out Snapshot
	token := ""
	for page := 0; ; page++ {
		if page > 10_000 {
			t.Fatal("GetSnapshot: paging does not terminate")
		}
		res, err := c.GetSnapshot(context.Background(), connect.NewRequest(&dayplanv1.GetSnapshotRequest{
			From: from, To: to, PageSize: pageSize, PageToken: token,
		}))
		if err != nil {
			t.Fatalf("GetSnapshot: %v", err)
		}
		if page == 0 {
			out.Revision = res.Msg.GetRevision()
		}
		out.Tasks = append(out.Tasks, res.Msg.GetTasks()...)
		out.Related = append(out.Related, res.Msg.GetRelated()...)
		out.Series = append(out.Series, res.Msg.GetSeries()...)
		token = res.Msg.GetNextPageToken()
		if token == "" {
			return out
		}
	}
}

// Watcher is an open WatchChanges stream whose baseline message has been consumed.
type Watcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchChangesResponse]
}

// Watch subscribes to WatchChanges and consumes the baseline message. The stream is bounded by a
// timeout, so an event that never arrives fails the test instead of hanging it.
func Watch(t testing.TB, c dayplanv1connect.PlannerServiceClient) *Watcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchChanges(ctx, connect.NewRequest(&dayplanv1.WatchChangesRequest{}))
	if err != nil {
		t.Fatalf("WatchChanges: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	if !stream.Receive() {
		t.Fatalf("WatchChanges: no baseline message: %v", stream.Err())
	}
	return &Watcher{stream: stream}
}

// Next returns the next change event.
func (w *Watcher) Next(t testing.TB) *dayplanv1.WatchChangesResponse {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchChanges: no change event: %v", w.stream.Err())
	}
	return w.stream.Msg()
}

// At skips events older than revision and returns the event published at revision.
func (w *Watcher) At(t testing.TB, revision uint64) *dayplanv1.WatchChangesResponse {
	t.Helper()
	for {
		ev := w.Next(t)
		switch {
		case ev.GetRevision() == revision:
			return ev
		case ev.GetRevision() > revision:
			t.Fatalf("WatchChanges: no event at revision %d (got %d: %v)", revision, ev.GetRevision(), ev)
		}
	}
}

// Upserted returns the task with the given id among the event's upserted tasks, or nil.
func Upserted(ev interface{ GetUpserted() []*dayplanv1.Task }, id string) *dayplanv1.Task {
	for _, task := range ev.GetUpserted() {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

// SetTitle updates the title of a task for client (mask = title).
func SetTitle(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id, title string) *dayplanv1.UpdateTaskResponse {
	t.Helper()
	res, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:   client,
		Task:       &dayplanv1.Task{Id: id, Title: title},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))
	if err != nil {
		t.Fatalf("UpdateTask(title %q): %v", title, err)
	}
	return res.Msg
}

// PendingCount reads the current pending count with GetPendingCount.
func PendingCount(t testing.TB, c dayplanv1connect.PlannerServiceClient) int32 {
	t.Helper()
	res, err := c.GetPendingCount(context.Background(), connect.NewRequest(&dayplanv1.GetPendingCountRequest{}))
	if err != nil {
		t.Fatalf("GetPendingCount: %v", err)
	}
	return res.Msg.GetCount()
}

// Nest makes task id the last subtask of parent for client.
func Nest(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id, parent string) *dayplanv1.NestTaskResponse {
	t.Helper()
	res, err := c.NestTask(context.Background(), connect.NewRequest(&dayplanv1.NestTaskRequest{ClientId: client, TaskId: id, ParentTaskId: parent}))
	if err != nil {
		t.Fatalf("NestTask(%s under %s): %v", id, parent, err)
	}
	return res.Msg
}

// Unnest makes subtask id top-level (directly after its parent) for client.
func Unnest(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.UnnestTaskResponse {
	t.Helper()
	res, err := c.UnnestTask(context.Background(), connect.NewRequest(&dayplanv1.UnnestTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("UnnestTask(%s): %v", id, err)
	}
	return res.Msg
}

// AddSub adds a subtask of parent for client, right after the sibling subtask after (empty: as
// the parent's last subtask), and returns it.
func AddSub(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, title, parent, after string) *dayplanv1.Task {
	t.Helper()
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{
		ClientId: client, Title: title, ParentTaskId: parent, AfterTaskId: after,
	}))
	if err != nil {
		t.Fatalf("AddTask(%q under %s): %v", title, parent, err)
	}
	return res.Msg.GetTask()
}

// SetCollapsed sets the collapsed view flag of a task for client.
func SetCollapsed(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string, collapsed bool) *dayplanv1.SetCollapsedResponse {
	t.Helper()
	res, err := c.SetCollapsed(context.Background(), connect.NewRequest(&dayplanv1.SetCollapsedRequest{ClientId: client, TaskId: id, Collapsed: &collapsed}))
	if err != nil {
		t.Fatalf("SetCollapsed(%s, %v): %v", id, collapsed, err)
	}
	return res.Msg
}

// SameDay reports whether two dates are the same calendar day.
func SameDay(a, b *date.Date) bool {
	return a.GetYear() == b.GetYear() && a.GetMonth() == b.GetMonth() && a.GetDay() == b.GetDay()
}

// Move moves id onto day (nil: the task's current day) for client, right after `after` and right
// before `before` (empty: first / last of the day), with no move session.
func Move(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string, day *date.Date, after, before string) *dayplanv1.MoveTaskResponse {
	t.Helper()
	res, err := c.MoveTask(context.Background(), connect.NewRequest(&dayplanv1.MoveTaskRequest{
		ClientId:     client,
		TaskId:       id,
		Day:          day,
		AfterTaskId:  after,
		BeforeTaskId: before,
	}))
	if err != nil {
		t.Fatalf("MoveTask(%s to %v after %q before %q): %v", id, day, after, before, err)
	}
	return res.Msg
}

// SetReminder sets the reminder of id to at for client.
func SetReminder(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string, at time.Time) *dayplanv1.SetReminderResponse {
	t.Helper()
	res, err := c.SetReminder(context.Background(), connect.NewRequest(&dayplanv1.SetReminderRequest{
		ClientId: client, TaskId: id, RemindAt: timestamppb.New(at),
	}))
	if err != nil {
		t.Fatalf("SetReminder(%s at %s): %v", id, at.Format(time.RFC3339), err)
	}
	return res.Msg
}

// ClearReminder removes the reminder of id for client.
func ClearReminder(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.ClearReminderResponse {
	t.Helper()
	res, err := c.ClearReminder(context.Background(), connect.NewRequest(&dayplanv1.ClearReminderRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("ClearReminder(%s): %v", id, err)
	}
	return res.Msg
}

// RemindAt returns the task's pending reminder in local time, and false when it has none.
func RemindAt(task *dayplanv1.Task) (time.Time, bool) {
	if task.GetRemindAt() == nil {
		return time.Time{}, false
	}
	return task.GetRemindAt().AsTime().In(time.Local), true
}

// ReminderWatcher is an open WatchReminders stream.
type ReminderWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchRemindersResponse]
	opened bool
}

// WatchReminders subscribes to WatchReminders and reads the opening message, so the watcher is
// registered (and the server delivers due reminders) when it returns. The stream is bounded by a
// timeout, so a reminder that never arrives fails the test instead of hanging it. Watching
// consumes due reminders.
func WatchReminders(t testing.TB, c dayplanv1connect.PlannerServiceClient) *ReminderWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchReminders(ctx, connect.NewRequest(&dayplanv1.WatchRemindersRequest{}))
	if err != nil {
		t.Fatalf("WatchReminders: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	w := &ReminderWatcher{stream: stream}
	w.open(t)
	return w
}

// open reads the opening message (no reminder) once.
func (w *ReminderWatcher) open(t testing.TB) {
	t.Helper()
	if w.opened {
		return
	}
	if !w.stream.Receive() {
		t.Fatalf("WatchReminders: no opening message: %v", w.stream.Err())
	}
	if w.stream.Msg().GetReminder() != nil {
		t.Fatalf("WatchReminders: the opening message carries a reminder: %v", w.stream.Msg())
	}
	w.opened = true
}

// Next returns the next due reminder, reading the opening message first if it hasn't been read.
func (w *ReminderWatcher) Next(t testing.TB) *dayplanv1.DueReminder {
	t.Helper()
	w.open(t)
	if !w.stream.Receive() {
		t.Fatalf("WatchReminders: no due reminder: %v", w.stream.Err())
	}
	if w.stream.Msg().GetReminder() == nil {
		t.Fatalf("WatchReminders: a message without a reminder after the opening one: %v", w.stream.Msg())
	}
	return w.stream.Msg().GetReminder()
}

// LinkErr links dependent to prereq with kind for client and returns the call's outcome.
func LinkErr(c dayplanv1connect.PlannerServiceClient, client, dependent, prereq string, kind dayplanv1.LinkKind) (*dayplanv1.LinkTasksResponse, error) {
	res, err := c.LinkTasks(context.Background(), connect.NewRequest(&dayplanv1.LinkTasksRequest{
		ClientId: client, TaskId: dependent, PrerequisiteTaskId: prereq, Kind: kind,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// Link links dependent to prereq with kind for client ("dependent <kind> prereq").
func Link(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, dependent, prereq string, kind dayplanv1.LinkKind) *dayplanv1.LinkTasksResponse {
	t.Helper()
	res, err := LinkErr(c, client, dependent, prereq, kind)
	if err != nil {
		t.Fatalf("LinkTasks(%s %s %s): %v", dependent, kind, prereq, err)
	}
	return res
}

// WantBlocked checks the derived blocked state of task.
func WantBlocked(t testing.TB, what string, task *dayplanv1.Task, want bool) {
	t.Helper()
	if task.GetBlocked() != want {
		t.Errorf("%s: %q blocked = %v, want %v", what, task.GetTitle(), task.GetBlocked(), want)
	}
}

// WantCode checks that err is a Connect error with the given code.
func WantCode(t testing.TB, what string, err error, want connect.Code) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: succeeded, want %s", what, want)
		return
	}
	if got := connect.CodeOf(err); got != want {
		t.Errorf("%s: code %s (%v), want %s", what, got, err, want)
	}
}

// SetRecurrence makes task id repeat by r for client (or changes its series' rule), letting the
// server choose any new series id.
func SetRecurrence(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string, r *dayplanv1.Recurrence) *dayplanv1.SetRecurrenceResponse {
	t.Helper()
	res, err := c.SetRecurrence(context.Background(), connect.NewRequest(&dayplanv1.SetRecurrenceRequest{ClientId: client, TaskId: id, Recurrence: r}))
	if err != nil {
		t.Fatalf("SetRecurrence: %v", err)
	}
	return res.Msg
}

// StopRecurrence ends the series of task id for client.
func StopRecurrence(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.StopRecurrenceResponse {
	t.Helper()
	res, err := c.StopRecurrence(context.Background(), connect.NewRequest(&dayplanv1.StopRecurrenceRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("StopRecurrence: %v", err)
	}
	return res.Msg
}

// Daily is the every-day cadence.
func Daily() *dayplanv1.Recurrence {
	return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Daily_{Daily: &dayplanv1.Recurrence_Daily{}}}
}

// Weekdays is the Monday-to-Friday cadence.
func Weekdays() *dayplanv1.Recurrence {
	return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Weekdays_{Weekdays: &dayplanv1.Recurrence_Weekdays{}}}
}

// Weekly is the cadence on the given days of the week (none builds an invalid rule).
func Weekly(days ...dayofweek.DayOfWeek) *dayplanv1.Recurrence {
	return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Weekly_{Weekly: &dayplanv1.Recurrence_Weekly{Days: days}}}
}

// EveryNDays is the cadence of every n days, counted from the series' anchor.
func EveryNDays(n int32) *dayplanv1.Recurrence {
	return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_EveryNDays_{EveryNDays: &dayplanv1.Recurrence_EveryNDays{N: n}}}
}

// EveryNWeeks is the cadence of every n weeks, on the anchor's day of the week.
func EveryNWeeks(n int32) *dayplanv1.Recurrence {
	return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_EveryNWeeks_{EveryNWeeks: &dayplanv1.Recurrence_EveryNWeeks{N: n}}}
}

// Monthly is the cadence on day d of each month, clamped to the month's last day.
func Monthly(d int32) *dayplanv1.Recurrence {
	return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Monthly_{Monthly: &dayplanv1.Recurrence_Monthly{DayOfMonth: d}}}
}

// GetSeries returns the repeating series of every page, so a Snapshot can be passed to FindSeries.
func (s Snapshot) GetSeries() []*dayplanv1.Series { return s.Series }

// FindSeries returns the series with the given id among the message's series, or nil. An empty id
// (a task that never repeated) finds nothing.
func FindSeries(msg interface{ GetSeries() []*dayplanv1.Series }, id string) *dayplanv1.Series {
	if id == "" {
		return nil
	}
	for _, series := range msg.GetSeries() {
		if series.GetId() == id {
			return series
		}
	}
	return nil
}

// SetPriority sets the priority of task id for client (PRIORITY_UNSPECIFIED clears it).
func SetPriority(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string, p dayplanv1.Priority) *dayplanv1.SetPriorityResponse {
	t.Helper()
	res, err := c.SetPriority(context.Background(), connect.NewRequest(&dayplanv1.SetPriorityRequest{ClientId: client, TaskId: id, Priority: &p}))
	if err != nil {
		t.Fatalf("SetPriority(%s, %s): %v", id, p, err)
	}
	return res.Msg
}

// TaskIDs returns the ids of tasks, in order.
func TaskIDs(tasks []*dayplanv1.Task) []string {
	out := make([]string, 0, len(tasks))
	for _, task := range tasks {
		out = append(out, task.GetId())
	}
	return out
}

// WantIDs fails the test unless got and want hold the same ids, in any order.
func WantIDs(t testing.TB, what string, got, want []string) {
	t.Helper()
	got, want = slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))
	if !slices.Equal(got, want) {
		t.Errorf("%s: ids %v, want %v", what, got, want)
	}
}

// DayKey renders a date as YYYY-MM-DD ("none" when unset), for comparisons and messages.
func DayKey(d *date.Date) string {
	if d == nil {
		return "none"
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.GetYear(), d.GetMonth(), d.GetDay())
}

// WantDay fails the test unless task is on day.
func WantDay(t testing.TB, what string, task *dayplanv1.Task, day *date.Date) {
	t.Helper()
	if got, want := DayKey(task.GetDay()), DayKey(day); got != want {
		t.Errorf("%s: %q is on %s, want %s", what, task.GetTitle(), got, want)
	}
}

// WantPhase fails the test unless task has the phase want.
func WantPhase(t testing.TB, what string, task *dayplanv1.Task, want dayplanv1.Phase) {
	t.Helper()
	if task.GetPhase() != want {
		t.Errorf("%s: %q phase = %s, want %s", what, task.GetTitle(), task.GetPhase(), want)
	}
}

// LinksOf returns the links of task as a map from the other task's ID to the role.
func LinksOf(task *dayplanv1.Task) map[string]dayplanv1.LinkRole {
	out := map[string]dayplanv1.LinkRole{}
	for _, l := range task.GetLinks() {
		out[l.GetTaskId()] = l.GetRole()
	}
	return out
}

// WantLinks fails the test unless task has exactly the links in want (other task ID → role).
func WantLinks(t testing.TB, what string, task *dayplanv1.Task, want map[string]dayplanv1.LinkRole) {
	t.Helper()
	got := LinksOf(task)
	if len(got) != len(task.GetLinks()) || len(got) != len(want) {
		t.Errorf("%s: %q has links %v, want %v", what, task.GetTitle(), task.GetLinks(), want)
		return
	}
	for id, role := range want {
		if got[id] != role {
			t.Errorf("%s: %q has links %v, want %v", what, task.GetTitle(), task.GetLinks(), want)
			return
		}
	}
}

// outboxPage is how many pending group writes Outbox reads per call.
const outboxPage = 1000

// Outbox returns every pending group write of store (Stack.Store), in sequence order.
func Outbox(t testing.TB, store core.Store) []core.GroupWrite {
	t.Helper()
	ws, err := store.Outbox(context.Background(), outboxPage)
	if err != nil {
		t.Fatalf("read outbox: %v", err)
	}
	if len(ws) == outboxPage {
		t.Fatalf("outbox holds %d or more writes; read it in pages", outboxPage)
	}
	return ws
}

// AckAll acknowledges every pending group write of store, so a test sees only what follows.
func AckAll(t testing.TB, store core.Store) {
	t.Helper()
	ws := Outbox(t, store)
	if len(ws) == 0 {
		return
	}
	if err := store.AckOutbox(context.Background(), ws[len(ws)-1].Seq); err != nil {
		t.Fatalf("ack outbox: %v", err)
	}
}

// GroupValue decodes a group write's JSON value (numbers as float64, as encoding/json does).
func GroupValue(t testing.TB, w core.GroupWrite) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(w.Value, &v); err != nil {
		t.Fatalf("decode %s %s %s value %q: %v", w.Entity, w.ID, w.Group, w.Value, err)
	}
	return v
}

// Unlink removes the link between tasks a and b (either order) for client.
func Unlink(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, a, b string) *dayplanv1.UnlinkTasksResponse {
	t.Helper()
	res, err := c.UnlinkTasks(context.Background(), connect.NewRequest(&dayplanv1.UnlinkTasksRequest{
		ClientId: client, TaskId: a, OtherTaskId: b,
	}))
	if err != nil {
		t.Fatalf("UnlinkTasks(%s, %s): %v", a, b, err)
	}
	return res.Msg
}

// NextReminderWatcher is an open WatchNextReminder stream.
type NextReminderWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchNextReminderResponse]
}

// WatchNextReminder subscribes to WatchNextReminder. The stream is bounded by a timeout, so a
// value that never arrives fails the test instead of hanging it. Unlike WatchReminders, the
// first message is a value (the current one): read it with Next.
func WatchNextReminder(t testing.TB, c dayplanv1connect.PlannerServiceClient) *NextReminderWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchNextReminder(ctx, connect.NewRequest(&dayplanv1.WatchNextReminderRequest{}))
	if err != nil {
		t.Fatalf("WatchNextReminder: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &NextReminderWatcher{stream: stream}
}

// Next returns the next value in local time, and false when it says there is no active reminder.
func (w *NextReminderWatcher) Next(t testing.TB) (time.Time, bool) {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchNextReminder: no value: %v", w.stream.Err())
	}
	at := w.stream.Msg().GetRemindAt()
	if at == nil {
		return time.Time{}, false
	}
	return at.AsTime().In(time.Local), true
}

// DayWatcher reads a WatchDay stream.
type DayWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchDayResponse]
}

// WatchDay opens a WatchDay stream. The stream is bounded by a timeout, so a view that never
// arrives fails the test instead of hanging it. The first Next is the current view.
func WatchDay(t testing.TB, c dayplanv1connect.PlannerServiceClient) *DayWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchDay(ctx, connect.NewRequest(&dayplanv1.WatchDayRequest{}))
	if err != nil {
		t.Fatalf("WatchDay: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &DayWatcher{stream: stream}
}

// Next returns the next view.
func (w *DayWatcher) Next(t testing.TB) *dayplanv1.WatchDayResponse {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchDay: no view: %v", w.stream.Err())
	}
	return w.stream.Msg()
}

// UndoAtErr calls Undo for client with step_revision set to revision (undo only the step committed
// at that revision), returning the error as is.
func UndoAtErr(c dayplanv1connect.PlannerServiceClient, client string, revision uint64) (*dayplanv1.UndoResponse, error) {
	res, err := c.Undo(context.Background(), connect.NewRequest(&dayplanv1.UndoRequest{ClientId: client, StepRevision: proto.Uint64(revision)}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// UndoAt calls Undo for client with step_revision set to revision, failing the test on an error.
func UndoAt(t testing.TB, c dayplanv1connect.PlannerServiceClient, client string, revision uint64) *dayplanv1.UndoResponse {
	t.Helper()
	res, err := UndoAtErr(c, client, revision)
	if err != nil {
		t.Fatalf("Undo(%s, step_revision %d): %v", client, revision, err)
	}
	return res
}

// WatchDayOn opens a WatchDay stream for the view of day (nil: the local today, following the
// rollover), bounded by a timeout like WatchDay. The first Next is the current view; an error the
// server returns for the request (e.g. an impossible day) shows on the first Next's Err.
func WatchDayOn(t testing.TB, c dayplanv1connect.PlannerServiceClient, day *date.Date) *DayWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchDay(ctx, connect.NewRequest(&dayplanv1.WatchDayRequest{Day: day}))
	if err != nil {
		t.Fatalf("WatchDay(%s): %v", DayKey(day), err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &DayWatcher{stream: stream}
}

// Err receives the next view and returns the stream's error instead of failing the test: nil when
// a view arrived.
func (w *DayWatcher) Err() error {
	if w.stream.Receive() {
		return nil
	}
	return w.stream.Err()
}

// DaysWatcher reads a WatchDays stream.
type DaysWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchDaysResponse]
}

// WatchDays opens a WatchDays stream for count days from from, bounded by a timeout like
// WatchDay. The first Next is the current views; an error the server returns for the request
// shows on the first Next's Err.
func WatchDays(t testing.TB, c dayplanv1connect.PlannerServiceClient, from *date.Date, count int32) *DaysWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchDays(ctx, connect.NewRequest(&dayplanv1.WatchDaysRequest{From: from, Count: count}))
	if err != nil {
		t.Fatalf("WatchDays(%s, %d): %v", DayKey(from), count, err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &DaysWatcher{stream: stream}
}

// Next returns the next views.
func (w *DaysWatcher) Next(t testing.TB) *dayplanv1.WatchDaysResponse {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchDays: no views: %v", w.stream.Err())
	}
	return w.stream.Msg()
}

// Err receives the next views and returns the stream's error instead of failing the test: nil
// when views arrived.
func (w *DaysWatcher) Err() error {
	if w.stream.Receive() {
		return nil
	}
	return w.stream.Err()
}

// DayCountsWatcher reads a WatchDayCounts stream.
type DayCountsWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchDayCountsResponse]
}

// WatchDayCounts opens a WatchDayCounts stream for count days from from, bounded by a timeout
// like WatchDay. The first Next is the current counts.
func WatchDayCounts(t testing.TB, c dayplanv1connect.PlannerServiceClient, from *date.Date, count int32) *DayCountsWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchDayCounts(ctx, connect.NewRequest(&dayplanv1.WatchDayCountsRequest{From: from, Count: count}))
	if err != nil {
		t.Fatalf("WatchDayCounts(%s, %d): %v", DayKey(from), count, err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &DayCountsWatcher{stream: stream}
}

// Next returns the next counts.
func (w *DayCountsWatcher) Next(t testing.TB) *dayplanv1.WatchDayCountsResponse {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchDayCounts: no counts: %v", w.stream.Err())
	}
	return w.stream.Msg()
}

// Err receives the next counts and returns the stream's error instead of failing the test: nil
// when counts arrived.
func (w *DayCountsWatcher) Err() error {
	if w.stream.Receive() {
		return nil
	}
	return w.stream.Err()
}

// TaskWatcher reads a WatchTask stream.
type TaskWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchTaskResponse]
}

// WatchTask opens a WatchTask stream for the task id, bounded by a timeout like WatchDay. The first
// Next is the current view; an error the server returns for the request shows on the first Next's
// Err.
func WatchTask(t testing.TB, c dayplanv1connect.PlannerServiceClient, id string) *TaskWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchTask(ctx, connect.NewRequest(&dayplanv1.WatchTaskRequest{TaskId: id}))
	if err != nil {
		t.Fatalf("WatchTask(%s): %v", id, err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &TaskWatcher{stream: stream}
}

// Next returns the next view.
func (w *TaskWatcher) Next(t testing.TB) *dayplanv1.WatchTaskResponse {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchTask: no view: %v", w.stream.Err())
	}
	return w.stream.Msg()
}

// Err receives the next view and returns the stream's error instead of failing the test: nil when
// a view arrived.
func (w *TaskWatcher) Err() error {
	if w.stream.Receive() {
		return nil
	}
	return w.stream.Err()
}

// SetStatusNote sets task id's status note as client.
func SetStatusNote(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id, note string) {
	t.Helper()
	if _, err := c.SetStatusNote(context.Background(), connect.NewRequest(&dayplanv1.SetStatusNoteRequest{
		ClientId: client, TaskId: id, Note: &note,
	})); err != nil {
		t.Fatalf("SetStatusNote(%q): %v", note, err)
	}
}
