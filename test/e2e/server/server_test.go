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

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
)

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

func newTestServer(t *testing.T) (*httptest.Server, dayplanv1connect.PlannerServiceClient) {
	t.Helper()
	app := newServer(t.TempDir(), fstest.MapFS{"index.html": {Data: []byte("<html>")}})
	t.Cleanup(app.close)
	if err := app.reset(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.routes())
	t.Cleanup(srv.Close)
	return srv, dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL)
}

func post(t *testing.T, srv *httptest.Server, path string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	return res.StatusCode
}

func addTask(c dayplanv1connect.PlannerServiceClient, title string) (*dayplanv1.Task, error) {
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{
		ClientId: "e2e", Title: title, Day: &date.Date{Year: 2026, Month: 12, Day: 1},
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetTask(), nil
}

func countToday(t *testing.T, c dayplanv1connect.PlannerServiceClient) int {
	t.Helper()
	day := &date.Date{Year: 2026, Month: 12, Day: 1}
	res, err := c.GetSnapshot(context.Background(), connect.NewRequest(&dayplanv1.GetSnapshotRequest{From: day, To: day}))
	if err != nil {
		t.Fatal(err)
	}
	return len(res.Msg.GetTasks())
}

func TestResetStartsEmptyAtTheGivenTime(t *testing.T) {
	srv, c := newTestServer(t)
	if _, err := addTask(c, "before reset"); err != nil {
		t.Fatal(err)
	}
	if code := post(t, srv, "/__e2e/reset?now=2026-12-02T08:30:00Z"); code != http.StatusNoContent {
		t.Fatalf("reset: status %d", code)
	}
	if n := countToday(t, c); n != 0 {
		t.Fatalf("after reset: %d tasks, want 0", n)
	}
	task, err := addTask(c, "after reset")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 2, 8, 30, 0, 0, time.UTC)
	if got := task.GetCreatedAt().AsTime(); !got.Equal(want) {
		t.Fatalf("created at %v, want %v", got, want)
	}
}

func TestClockMovesTheCoreClock(t *testing.T) {
	srv, c := newTestServer(t)
	if code := post(t, srv, "/__e2e/clock?now=2026-12-01T10:15:00Z"); code != http.StatusNoContent {
		t.Fatalf("clock: status %d", code)
	}
	task, err := addTask(c, "t")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 1, 10, 15, 0, 0, time.UTC)
	if got := task.GetCreatedAt().AsTime(); !got.Equal(want) {
		t.Fatalf("created at %v, want %v", got, want)
	}
}

func TestFailMakesTheNextWritesFail(t *testing.T) {
	srv, c := newTestServer(t)
	if code := post(t, srv, "/__e2e/fail?n=2"); code != http.StatusNoContent {
		t.Fatalf("fail: status %d", code)
	}
	for i := range 2 {
		if _, err := addTask(c, "t"); connect.CodeOf(err) != connect.CodeInternal {
			t.Fatalf("write %d: got %v, want an internal error", i, err)
		}
	}
	if _, err := addTask(c, "t"); err != nil {
		t.Fatalf("third write: %v", err)
	}
	if n := countToday(t, c); n != 1 {
		t.Fatalf("%d tasks, want 1", n)
	}
}

func TestDelayDelaysAPICalls(t *testing.T) {
	srv, c := newTestServer(t)
	if code := post(t, srv, "/__e2e/delay?ms=100"); code != http.StatusNoContent {
		t.Fatalf("delay: status %d", code)
	}
	start := time.Now()
	countToday(t, c)
	if took := time.Since(start); took < 100*time.Millisecond {
		t.Fatalf("call took %v, want at least 100ms", took)
	}
	// A reset clears the delay.
	post(t, srv, "/__e2e/reset?now=2026-12-01T09:00:00Z")
	start = time.Now()
	countToday(t, c)
	if took := time.Since(start); took >= 100*time.Millisecond {
		t.Fatalf("call after reset took %v, want no delay", took)
	}
}

func TestControlEndpointsRejectBadInput(t *testing.T) {
	srv, _ := newTestServer(t)
	for _, path := range []string{
		"/__e2e/reset",
		"/__e2e/reset?now=tomorrow",
		"/__e2e/clock?now=",
		"/__e2e/delay?ms=-1",
		"/__e2e/delay?ms=600000",
		"/__e2e/fail?n=x",
	} {
		if code := post(t, srv, path); code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", path, code)
		}
	}
}

// notificationsOf reads /__e2e/notifications.
func notificationsOf(t *testing.T, srv *httptest.Server) notifications {
	t.Helper()
	res, err := srv.Client().Get(srv.URL + "/__e2e/notifications")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var n notifications
	if err := json.NewDecoder(res.Body).Decode(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// waitNotifications polls /__e2e/notifications until ok accepts it.
func waitNotifications(t *testing.T, srv *httptest.Server, ok func(notifications) bool) notifications {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		n := notificationsOf(t, srv)
		if ok(n) {
			return n
		}
		if time.Now().After(deadline) {
			t.Fatalf("notifications = %+v", n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func setReminder(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string, at time.Time) {
	t.Helper()
	_, err := c.SetReminder(context.Background(), connect.NewRequest(&dayplanv1.SetReminderRequest{
		ClientId: "e2e", TaskId: id, RemindAt: timestamppb.New(at),
	}))
	if err != nil {
		t.Fatal(err)
	}
}

func TestNotificationsRecordReminders(t *testing.T) {
	srv, c := newTestServer(t)
	task, err := addTask(c, "Call Ann")
	if err != nil {
		t.Fatal(err)
	}
	at := now.Add(30 * time.Minute)
	setReminder(t, c, task.GetId(), at)
	post(t, srv, "/__e2e/clock?now="+url.QueryEscape(at.Format(time.RFC3339)))
	n := waitNotifications(t, srv, func(n notifications) bool { return len(n.Sent) > 0 })
	want := notification{ID: task.GetId(), Title: "Call Ann", Day: "2026-12-01"}
	if len(n.Sent) != 1 || n.Sent[0] != want {
		t.Fatalf("sent %+v, want [%+v]", n.Sent, want)
	}
	if n.Authorizations != 1 {
		t.Fatalf("authorizations = %d, want 1", n.Authorizations)
	}

	_, err = c.CompleteTask(context.Background(), connect.NewRequest(&dayplanv1.CompleteTaskRequest{ClientId: "e2e", TaskId: task.GetId()}))
	if err != nil {
		t.Fatal(err)
	}
	waitNotifications(t, srv, func(n notifications) bool { return len(n.Withdrawn) == 1 && n.Withdrawn[0] == task.GetId() })

	post(t, srv, "/__e2e/reset?now=2026-12-01T09:00:00Z")
	if n := notificationsOf(t, srv); len(n.Sent) != 0 || len(n.Withdrawn) != 0 || n.Authorizations != 0 {
		t.Fatalf("after reset: %+v, want nothing", n)
	}
}

func respond(t *testing.T, srv *httptest.Server, body string) int {
	t.Helper()
	res, err := srv.Client().Post(srv.URL+"/__e2e/respond", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	return res.StatusCode
}

func TestRespondSnoozes(t *testing.T) {
	srv, c := newTestServer(t)
	task, err := addTask(c, "Call Ann")
	if err != nil {
		t.Fatal(err)
	}
	if code := respond(t, srv, `{"taskId":"`+task.GetId()+`","snooze":"1h"}`); code != http.StatusNoContent {
		t.Fatalf("respond: status %d", code)
	}
	day := &date.Date{Year: 2026, Month: 12, Day: 1}
	res, err := c.GetSnapshot(context.Background(), connect.NewRequest(&dayplanv1.GetSnapshotRequest{From: day, To: day}))
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Msg.GetTasks()[0].GetRemindAt().AsTime(); !got.Equal(now.Add(time.Hour)) {
		t.Fatalf("remind at %v, want %v", got, now.Add(time.Hour))
	}
	for _, body := range []string{`{"taskId":"x","snooze":"2h"}`, `not json`} {
		if code := respond(t, srv, body); code != http.StatusBadRequest {
			t.Errorf("respond %s: status %d, want 400", body, code)
		}
	}
}

func TestServesTheUI(t *testing.T) {
	srv, _ := newTestServer(t)
	res, err := srv.Client().Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /: status %d", res.StatusCode)
	}
}

func TestLoopbackOnly(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:4791": true,
		"127.0.0.1:0":    true,
		"0.0.0.0:4791":   false,
		":4791":          false,
		"localhost:4791": false,
		"127.0.0.1":      false,
	} {
		if err := loopbackOnly(addr); (err == nil) != ok {
			t.Errorf("loopbackOnly(%q) = %v, want ok=%v", addr, err, ok)
		}
	}
}
