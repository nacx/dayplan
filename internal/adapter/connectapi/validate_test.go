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
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/testutil"
)

// TestStatusNoteValidation checks the proto constraints on the status note fields against the
// pinned protovalidate runtime: max_len counts code points as sent, the one-line CEL rule
// rejects every line break, and SetStatusNoteRequest.note is required. A request that passes
// validation reaches the handler, so it fails with any code but INVALID_ARGUMENT here (the
// task doesn't exist).
func TestStatusNoteValidation(t *testing.T) {
	p, err := core.New(context.Background(), nopStore{}, testutil.Fixed(benchNow))
	if err != nil {
		t.Fatal(err)
	}
	_, h := connectapi.NewHandler(p)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	client := dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL)
	id := string(benchID(1))

	str := func(s string) *string { return &s }
	tests := []struct {
		name    string
		note    *string
		invalid bool
	}{
		{"unset", nil, false},
		{"empty", str(""), false},
		{"plain", str("waiting on the vendor"), false},
		{"tab and spaces", str("\tpadded  "), false},
		{"200 code points", str(strings.Repeat("a", 200)), false},
		{"200 astral code points", str(strings.Repeat("😀", 200)), false},
		{"201 code points", str(strings.Repeat("a", 201)), true},
		{"201 astral code points", str(strings.Repeat("😀", 201)), true},
		{"201 before trimming", str(" " + strings.Repeat("a", 200)), true},
		{"carriage return", str("a\rb"), true},
		{"line feed", str("a\nb"), true},
		{"vertical tab", str("a\vb"), true},
		{"form feed", str("a\fb"), true},
		{"next line U+0085", str("a\u0085b"), true},
		{"line separator U+2028", str("a b"), true},
		{"paragraph separator U+2029", str("a b"), true},
	}
	for _, tt := range tests {
		t.Run("SetPhase/"+tt.name, func(t *testing.T) {
			_, err := client.SetPhase(context.Background(), connect.NewRequest(&dayplanv1.SetPhaseRequest{
				ClientId: "c", TaskId: id, Phase: dayplanv1.Phase_PHASE_BLOCKED, Note: tt.note,
			}))
			checkInvalid(t, err, tt.invalid)
		})
		t.Run("SetStatusNote/"+tt.name, func(t *testing.T) {
			_, err := client.SetStatusNote(context.Background(), connect.NewRequest(&dayplanv1.SetStatusNoteRequest{
				ClientId: "c", TaskId: id, Note: tt.note,
			}))
			// The note is required on SetStatusNote: omitting it is INVALID_ARGUMENT.
			checkInvalid(t, err, tt.invalid || tt.note == nil)
		})
	}
}

// checkInvalid fails unless err is INVALID_ARGUMENT exactly when invalid is set. A valid request
// still fails further on (unknown task, or a handler not implemented yet).
func checkInvalid(t *testing.T, err error, invalid bool) {
	t.Helper()
	var ce *connect.Error
	if !errors.As(err, &ce) {
		t.Fatalf("got %v, want a Connect error", err)
	}
	if got := ce.Code() == connect.CodeInvalidArgument; got != invalid {
		t.Errorf("got %v, want INVALID_ARGUMENT %v", ce, invalid)
	}
}

// TestPeriodValidation checks WatchDays' and WatchDayCounts' request rules (ADR 0044): from is
// required and a real date (CEL), count is 1..7 or 1..42, and a period past 9999-12-31 is the
// core's INVALID_ARGUMENT. A valid request opens the stream and sends the current value.
func TestPeriodValidation(t *testing.T) {
	p, err := core.New(context.Background(), nopStore{}, testutil.Fixed(benchNow))
	if err != nil {
		t.Fatal(err)
	}
	_, h := connectapi.NewHandler(p)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	client := dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL)

	day := func(y, m, d int32) *date.Date { return &date.Date{Year: y, Month: m, Day: d} }
	tests := []struct {
		name    string
		from    *date.Date
		days    int32 // WatchDays count
		counts  int32 // WatchDayCounts count
		invalid bool
	}{
		{"valid", day(2026, 12, 21), 7, 42, false},
		{"one day", day(2026, 12, 21), 1, 1, false},
		{"unset from", nil, 7, 42, true},
		{"month 13", day(2026, 13, 1), 7, 42, true},
		{"February 30", day(2026, 2, 30), 7, 42, true},
		{"zero count", day(2026, 12, 21), 0, 0, true},
		{"count over the cap", day(2026, 12, 21), 8, 43, true},
		{"past 9999-12-31", day(9999, 12, 30), 7, 42, true},
		{"ends on 9999-12-31", day(9999, 12, 25), 7, 7, false},
	}
	open := func(t *testing.T, err error, recv func() bool, streamErr func() error, invalid bool) {
		t.Helper()
		if err == nil && !recv() {
			err = streamErr()
		}
		if invalid {
			checkInvalid(t, err, true)
		} else if err != nil {
			t.Fatalf("got %v, want the current value", err)
		}
	}
	for _, tt := range tests {
		t.Run("WatchDays/"+tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			s, err := client.WatchDays(ctx, connect.NewRequest(&dayplanv1.WatchDaysRequest{From: tt.from, Count: tt.days}))
			open(t, err, s.Receive, s.Err, tt.invalid)
		})
		t.Run("WatchDayCounts/"+tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			s, err := client.WatchDayCounts(ctx, connect.NewRequest(&dayplanv1.WatchDayCountsRequest{From: tt.from, Count: tt.counts}))
			open(t, err, s.Receive, s.Err, tt.invalid)
		})
	}
}

// TestWatchTaskValidation checks WatchTask's request rule (ADR 0045): task_id is a UUID. A
// well-formed ID opens the stream and sends the current view, even for a task that doesn't exist
// (it reads as deleted, never NOT_FOUND).
func TestWatchTaskValidation(t *testing.T) {
	p, err := core.New(context.Background(), nopStore{}, testutil.Fixed(benchNow))
	if err != nil {
		t.Fatal(err)
	}
	_, h := connectapi.NewHandler(p)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	client := dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL)

	tests := []struct {
		name    string
		id      string
		invalid bool
	}{
		{"unknown task", "0193b0a6-5d3c-7a1e-9f00-000000000001", false},
		{"empty", "", true},
		{"not a UUID", "task-1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			s, err := client.WatchTask(ctx, connect.NewRequest(&dayplanv1.WatchTaskRequest{TaskId: tt.id}))
			if err == nil && !s.Receive() {
				err = s.Err()
			}
			if tt.invalid {
				checkInvalid(t, err, true)
				return
			}
			if err != nil {
				t.Fatalf("got %v, want the current view", err)
			}
			if !s.Msg().GetDeleted() {
				t.Errorf("an unknown task: got %v, want deleted", s.Msg())
			}
		})
	}
}
