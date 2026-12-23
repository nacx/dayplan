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

package connectapi_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

var (
	dateFrom = date.Date{Year: 2026, Month: 10, Day: 20}
	dateTo   = date.Date{Year: 2027, Month: 1, Day: 12}
)

// nopStore keeps the benchmark on the request path (encoding, handler, core), not on disk.
type nopStore struct {
	tasks  []domain.Task
	series []domain.Series
}

func (s nopStore) Load(context.Context) ([]domain.Task, error)                { return s.tasks, nil }
func (nopStore) Apply(context.Context, core.Mutation) (core.Stamps, error)    { return nil, nil }
func (nopStore) LoadLinks(context.Context) ([]domain.Link, error)             { return nil, nil }
func (nopStore) LoadReminders(context.Context) ([]domain.Reminder, error)     { return nil, nil }
func (s nopStore) LoadSeries(context.Context) ([]domain.Series, error)        { return s.series, nil }
func (nopStore) LoadDeleted(context.Context) (map[domain.ID]time.Time, error) { return nil, nil }
func (nopStore) Outbox(context.Context, int) ([]core.GroupWrite, error)       { return nil, nil }
func (nopStore) AckOutbox(context.Context, uint64) error                      { return nil }
func (nopStore) LoadStamps(context.Context, domain.Entity, domain.Group) (map[string]domain.Stamp, error) {
	return nil, nil
}

func (nopStore) Merge(context.Context, []core.GroupWrite) (core.Merged, error) {
	return core.Merged{}, nil
}

// benchNow is the benchmarks' clock; benchHandler spreads its tasks around its day.
var benchNow = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

// benchHandler serves requests the way the Wails asset server does: an in-process
// http.Handler call with no network, using the Connect protocol with binary protobuf.
func benchHandler(b *testing.B, n int) (string, http.Handler) {
	b.Helper()
	return benchHandlerWith(b, benchTasks(n))
}

// benchTasks returns n top-level tasks spread over a year around benchNow's day.
func benchTasks(n int) []domain.Task {
	today := domain.DayOf(benchNow)
	var ts []domain.Task
	for i := range n {
		ts = append(ts, domain.Task{
			ID: benchID(i), Day: today.AddDays(i%365 - 180),
			Rank: fmt.Sprintf("V%05dV", i), Title: fmt.Sprintf("task number %d with a realistic title", i),
			CreatedAt: benchNow, UpdatedAt: benchNow,
		})
	}
	return ts
}

// benchHandlerWith is benchHandler over the given tasks.
func benchHandlerWith(b *testing.B, ts []domain.Task) (string, http.Handler) {
	b.Helper()
	p, err := core.New(context.Background(), nopStore{tasks: ts}, testutil.Fixed(benchNow))
	if err != nil {
		b.Fatal(err)
	}
	return connectapi.NewHandler(p)
}

// benchID returns the UUID of the i-th benchmark task (task IDs must be UUIDs on the API).
func benchID(i int) domain.ID {
	return domain.ID(fmt.Sprintf("00000000-0000-7000-8000-%012d", i))
}

// call sends one request and returns the response body.
func call(b *testing.B, h http.Handler, path string, body []byte) []byte {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/proto")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		b.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}

func marshal(b *testing.B, m proto.Message) []byte {
	b.Helper()
	body, err := proto.Marshal(m)
	if err != nil {
		b.Fatal(err)
	}
	return body
}

// BenchmarkAddTaskRPC: one command round trip (the hot path of typing a task).
func BenchmarkAddTaskRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	body := marshal(b, &dayplanv1.AddTaskRequest{ClientId: "c", Title: "write the docs"})
	for b.Loop() {
		call(b, h, prefix+"AddTask", body)
	}
}

// BenchmarkSnapshotRPC: the startup load of +-6 weeks out of 10k tasks, paged with the
// default page size. ms/page is the budget that matters: the UI renders after the first page.
func BenchmarkSnapshotRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	pages := 0
	for b.Loop() {
		token := ""
		for {
			body := call(b, h, prefix+"GetSnapshot", marshal(b, &dayplanv1.GetSnapshotRequest{From: &dateFrom, To: &dateTo, PageToken: token}))
			pages++
			var res dayplanv1.GetSnapshotResponse
			if err := proto.Unmarshal(body, &res); err != nil {
				b.Fatal(err)
			}
			if token = res.GetNextPageToken(); token == "" {
				break
			}
		}
	}
	b.ReportMetric(b.Elapsed().Seconds()*1000/float64(pages), "ms/page")
	b.ReportMetric(float64(pages)/float64(b.N), "pages/op")
}

// BenchmarkSearchTasksRPC: one keystroke of task search over 10k tasks, every title matching, the
// largest page (200 matches): the scan, the mapping and the encoding (budget: well under 16ms).
func BenchmarkSearchTasksRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	body := marshal(b, &dayplanv1.SearchTasksRequest{Query: "task", PageSize: 200})
	for b.Loop() {
		call(b, h, prefix+"SearchTasks", body)
	}
}

// BenchmarkCompleteTaskRPC: one complete or uncomplete round trip (alternating, so every call
// changes the task, records an undo step and publishes).
func BenchmarkCompleteTaskRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	id := string(benchID(0))
	complete := marshal(b, &dayplanv1.CompleteTaskRequest{ClientId: "c", TaskId: id})
	uncomplete := marshal(b, &dayplanv1.UncompleteTaskRequest{ClientId: "c", TaskId: id})
	done := false
	for b.Loop() {
		if done {
			call(b, h, prefix+"UncompleteTask", uncomplete)
		} else {
			call(b, h, prefix+"CompleteTask", complete)
		}
		done = !done
	}
}

// BenchmarkUndoRPC: one undo or redo round trip (alternating over the same completed task).
func BenchmarkUndoRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	call(b, h, prefix+"CompleteTask", marshal(b, &dayplanv1.CompleteTaskRequest{ClientId: "c", TaskId: string(benchID(0))}))
	undo := marshal(b, &dayplanv1.UndoRequest{ClientId: "c"})
	redo := marshal(b, &dayplanv1.RedoRequest{ClientId: "c"})
	undone := false
	for b.Loop() {
		if undone {
			call(b, h, prefix+"Redo", redo)
		} else {
			call(b, h, prefix+"Undo", undo)
		}
		undone = !undone
	}
}

// BenchmarkMoveTaskRPC: one move round trip on a crowded day (alternating a task between two
// positions, so every call validates the neighbours, re-ranks, records an undo step and
// publishes).
func BenchmarkMoveTaskRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	// Tasks 0, 365, 730, 1095, ... share a day, in that order (benchHandler): move task 0
	// between 730 and 1095, then back to the start.
	id := string(benchID(0))
	down := marshal(b, &dayplanv1.MoveTaskRequest{ClientId: "c", TaskId: id, AfterTaskId: string(benchID(730)), BeforeTaskId: string(benchID(1095))})
	up := marshal(b, &dayplanv1.MoveTaskRequest{ClientId: "c", TaskId: id, BeforeTaskId: string(benchID(365))})
	moved := false
	for b.Loop() {
		if moved {
			call(b, h, prefix+"MoveTask", up)
		} else {
			call(b, h, prefix+"MoveTask", down)
		}
		moved = !moved
	}
}

// BenchmarkMoveParentRPC: one move round trip of a parent with 5 subtasks between two days
// (alternating), so every call also carries the subtasks to the new day in the same step.
func BenchmarkMoveParentRPC(b *testing.B) {
	ts := benchTasks(10_000)
	// Task 0 is first on its day, task 1 first on the next one (benchHandler).
	parent := ts[0]
	for i := range 5 {
		ts = append(ts, domain.Task{
			ID: benchID(10_000 + i), ParentID: parent.ID, Day: parent.Day,
			Rank: fmt.Sprintf("V%05dV", i), Title: fmt.Sprintf("subtask number %d", i),
			CreatedAt: benchNow, UpdatedAt: benchNow,
		})
	}
	prefix, h := benchHandlerWith(b, ts)
	id := string(parent.ID)
	next := parent.Day.AddDays(1)
	there := marshal(b, &dayplanv1.MoveTaskRequest{
		ClientId: "c", TaskId: id, BeforeTaskId: string(benchID(1)),
		Day: &date.Date{Year: int32(next.Year), Month: int32(next.Month), Day: int32(next.Day)}, //nolint:gosec // calendar values fit in int32
	})
	back := marshal(b, &dayplanv1.MoveTaskRequest{
		ClientId: "c", TaskId: id, BeforeTaskId: string(benchID(365)),
		Day: &date.Date{Year: int32(parent.Day.Year), Month: int32(parent.Day.Month), Day: int32(parent.Day.Day)}, //nolint:gosec // calendar values fit in int32
	})
	moved := false
	for b.Loop() {
		if moved {
			call(b, h, prefix+"MoveTask", back)
		} else {
			call(b, h, prefix+"MoveTask", there)
		}
		moved = !moved
	}
}

// BenchmarkCompleteGeneratesRPC: one round trip completing the open occurrence of a daily series
// with 3 subtasks, so every call also generates the next occurrence with copies of the subtasks;
// alternated with an undo, which removes it again and reopens the completed one.
func BenchmarkCompleteGeneratesRPC(b *testing.B) {
	ts := benchTasks(10_000)
	parent := ts[0]
	for i := range 3 {
		ts = append(ts, domain.Task{
			ID: benchID(10_000 + i), ParentID: parent.ID, Day: parent.Day,
			Rank: fmt.Sprintf("V%05dV", i), Title: fmt.Sprintf("subtask number %d", i),
			CreatedAt: benchNow, UpdatedAt: benchNow,
		})
	}
	prefix, h := benchHandlerWith(b, ts)
	id := string(parent.ID)
	call(b, h, prefix+"SetRecurrence", marshal(b, &dayplanv1.SetRecurrenceRequest{
		ClientId: "c", TaskId: id,
		Recurrence: &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Daily_{Daily: &dayplanv1.Recurrence_Daily{}}},
	}))
	complete := marshal(b, &dayplanv1.CompleteTaskRequest{ClientId: "c", TaskId: id})
	undo := marshal(b, &dayplanv1.UndoRequest{ClientId: "c"})
	done := false
	for b.Loop() {
		if done {
			call(b, h, prefix+"Undo", undo)
		} else {
			call(b, h, prefix+"CompleteTask", complete)
		}
		done = !done
	}
}

// BenchmarkStopRecurrenceRPC: one round trip stopping a daily series two years old (730
// occurrences, the last one open) within 10k tasks, alternated with an undo that brings it back.
// Both send one series row and no task, so they cost the same whatever the series' age.
func BenchmarkStopRecurrenceRPC(b *testing.B) {
	const members = 730
	ts := benchTasks(10_000)
	today := domain.DayOf(benchNow)
	for i := range members {
		task := domain.Task{
			ID: benchID(10_000 + i), Day: today.AddDays(i - members + 1), Rank: "V", SeriesID: "series",
			Title: "water the plants", CreatedAt: benchNow, UpdatedAt: benchNow,
		}
		if i < members-1 {
			task.Phase, task.CompletedAt = domain.PhaseDone, benchNow
		}
		ts = append(ts, task)
	}
	open := ts[len(ts)-1].ID
	series := domain.Series{ID: "series", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Anchor: ts[10_000].Day, Open: open}
	p, err := core.New(context.Background(), nopStore{tasks: ts, series: []domain.Series{series}}, testutil.Fixed(benchNow))
	if err != nil {
		b.Fatal(err)
	}
	prefix, h := connectapi.NewHandler(p)
	stop := marshal(b, &dayplanv1.StopRecurrenceRequest{ClientId: "c", TaskId: string(open)})
	undo := marshal(b, &dayplanv1.UndoRequest{ClientId: "c"})
	stopped := false
	for b.Loop() {
		if stopped {
			call(b, h, prefix+"Undo", undo)
		} else {
			call(b, h, prefix+"StopRecurrence", stop)
		}
		stopped = !stopped
	}
}
