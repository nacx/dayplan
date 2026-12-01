// Copyright 2026 The dayplan Authors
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
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

var (
	dateFrom = date.Date{Year: 2026, Month: 10, Day: 20}
	dateTo   = date.Date{Year: 2027, Month: 1, Day: 12}
)

// nopStore keeps the benchmark on the request path (encoding, handler, core), not on disk.
type nopStore struct{ tasks []domain.Task }

func (s nopStore) Load(context.Context) ([]domain.Task, error) { return s.tasks, nil }
func (nopStore) Apply(context.Context, core.Mutation) error    { return nil }

// benchHandler serves requests the way the Wails asset server does: an in-process
// http.Handler call with no network, using the Connect protocol with binary protobuf.
func benchHandler(b *testing.B, n int) (string, http.Handler) {
	b.Helper()
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	today := domain.DayOf(now)
	var ts []domain.Task
	for i := range n {
		ts = append(ts, domain.Task{
			ID: domain.ID(fmt.Sprintf("t%05d", i)), Day: today.AddDays(i%365 - 180),
			Rank: fmt.Sprintf("V%05dV", i), Title: fmt.Sprintf("task number %d with a realistic title", i),
			CreatedAt: now, UpdatedAt: now,
		})
	}
	p, err := core.New(context.Background(), nopStore{ts}, fixedClock(now))
	if err != nil {
		b.Fatal(err)
	}
	return connectapi.NewHandler(p)
}

func call(b *testing.B, h http.Handler, path string, body []byte) {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/proto")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		b.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
	}
}

// BenchmarkAddTaskRPC: one command round trip (the hot path of typing a task).
func BenchmarkAddTaskRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	body, _ := proto.Marshal(&dayplanv1.AddTaskRequest{ClientId: "c", Title: "write the docs"})
	for b.Loop() {
		call(b, h, prefix+"AddTask", body)
	}
}

// BenchmarkSnapshotRPC: the startup load of +-6 weeks out of 10k tasks.
func BenchmarkSnapshotRPC(b *testing.B) {
	prefix, h := benchHandler(b, 10_000)
	body, _ := proto.Marshal(&dayplanv1.GetSnapshotRequest{From: &dateFrom, To: &dateTo})
	for b.Loop() {
		call(b, h, prefix+"GetSnapshot", body)
	}
}
