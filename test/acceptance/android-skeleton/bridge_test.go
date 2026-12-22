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

package androidskeleton_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: Open creates a replica at a new path, which keeps a task added through Call across Close
// and Open; a path in a missing or unwritable directory fails Open with a reason, without a panic.
func TestAC1_OpenCreatesAndReopensAReplica(t *testing.T) {
	t.Parallel()
	t.Run("create and reopen", func(t *testing.T) {
		path := dbPath(t)
		c, err := bridge.Open(path, deviceName, "", nil, nil)
		if err != nil {
			t.Fatalf("Open on a new path: %v", err)
		}
		task := add(t, c, "Buy milk", nil)
		if err := c.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("no database at %s after Close: %v", path, err)
		}

		c = open(t, path)
		got := find(snapshot(t, c, today(), today()), task.GetId())
		if got == nil {
			t.Fatalf("GetSnapshot after reopening lacks task %s", task.GetId())
		}
		if got.GetTitle() != "Buy milk" {
			t.Errorf("reopened task title %q, want %q", got.GetTitle(), "Buy milk")
		}
	})

	t.Run("unusable directory", func(t *testing.T) {
		readOnly := t.TempDir()
		if err := os.Chmod(readOnly, 0o500); err != nil {
			t.Fatalf("fixture: chmod: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(readOnly, 0o700) })
		for _, tc := range []struct{ name, path string }{
			{"missing directory", filepath.Join(t.TempDir(), "missing", "dayplan.db")},
			{"unwritable directory", filepath.Join(readOnly, "dayplan.db")},
		} {
			t.Run(tc.name, func(t *testing.T) {
				c, err := bridge.Open(tc.path, deviceName, "", nil, nil)
				if err == nil {
					_ = c.Close()
					t.Fatalf("Open(%s) succeeded, want an error", tc.path)
				}
				if strings.TrimSpace(err.Error()) == "" {
					t.Error("Open's error has an empty message")
				}
			})
		}
	})
}

// AC-2: a Connect unary AddTask through Call, in proto and in JSON, with Content-Type and
// Connect-Protocol-Version: 1, answers 200 with a Content-Type and a body that decodes to the
// added task.
func TestAC2_UnaryCallRoundTrip(t *testing.T) {
	t.Parallel()
	c := open(t, dbPath(t))
	for _, tc := range []struct {
		codec     string
		mediaType string
		marshal   func(proto.Message) ([]byte, error)
		unmarshal func([]byte, proto.Message) error
	}{
		{"proto", "application/proto", proto.Marshal, proto.Unmarshal},
		{"json", "application/json", protojson.Marshal, protojson.Unmarshal},
	} {
		t.Run(tc.codec, func(t *testing.T) {
			title := "Round trip " + tc.codec
			body, err := tc.marshal(&dayplanv1.AddTaskRequest{ClientId: me, Title: title})
			if err != nil {
				t.Fatalf("fixture: marshal: %v", err)
			}
			r, err := c.Call(http.MethodPost, dayplanv1connect.PlannerServiceAddTaskProcedure,
				lines("Content-Type", tc.mediaType, "Connect-Protocol-Version", "1"), body)
			if err != nil {
				t.Fatalf("Call: %v", err)
			}
			if r.Status != http.StatusOK {
				t.Fatalf("status %d (%s), want 200", r.Status, r.Body)
			}
			if ct := parseLines(t, r.Headers).Get("Content-Type"); ct != tc.mediaType {
				t.Errorf("response Content-Type %q, want %q", ct, tc.mediaType)
			}
			var res dayplanv1.AddTaskResponse
			if err := tc.unmarshal(r.Body, &res); err != nil {
				t.Fatalf("decode the response body: %v", err)
			}
			if res.GetTask().GetId() == "" || res.GetTask().GetTitle() != title {
				t.Errorf("response task %v, want a new task titled %q", res.GetTask(), title)
			}
			if find(snapshot(t, c, today(), today()), res.GetTask().GetId()) == nil {
				t.Errorf("the added task %s is not in today's snapshot", res.GetTask().GetId())
			}
		})
	}
}

// AC-3: an AddTask with an empty title answers a Connect invalid_argument error and an unknown
// path HTTP 404, both as responses: no Go error, no panic.
func TestAC3_ConnectErrorsCrossAsConnectErrors(t *testing.T) {
	t.Parallel()
	c := open(t, dbPath(t))

	r, err := call(c, dayplanv1connect.PlannerServiceAddTaskProcedure, &dayplanv1.AddTaskRequest{ClientId: me, Title: ""})
	if err != nil {
		t.Fatalf("empty title: Call returned a Go error %v, want a Connect error response", err)
	}
	wantConnectError(t, "empty title", r, "invalid_argument")

	r, err = c.Call(http.MethodPost, "/dayplan.v1.PlannerService/NoSuchMethod", unaryHeaders, nil)
	if err != nil {
		t.Fatalf("unknown path: Call returned a Go error %v, want a 404 response", err)
	}
	if r.Status != http.StatusNotFound {
		t.Errorf("unknown path: status %d, want 404", r.Status)
	}

	// The core still serves after both.
	add(t, c, "Still serving", nil)
}

// AC-4: request headers given as several "Name: value" lines all reach the handler, and the
// response headers come back as lines, one per value.
//
// The planner handler only reads Connect's own headers, so each line is observed through its
// effect: Content-Encoding (a gzip body that decodes), Accept-Encoding (a gzip response),
// Content-Type and Connect-Protocol-Version. A line whose value holds ": " is sent among them; no
// handler header takes such a value, so its integrity is the bridge's unit test (see the report).
func TestAC4_HeadersCrossAsLines(t *testing.T) {
	t.Parallel()
	c := open(t, dbPath(t))
	var zipped bytes.Buffer
	zw := gzip.NewWriter(&zipped)
	if _, err := zw.Write(marshal(t, &dayplanv1.AddTaskRequest{ClientId: me, Title: "Zipped"})); err != nil {
		t.Fatalf("fixture: gzip: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("fixture: gzip: %v", err)
	}
	headers := lines(
		"Content-Type", "application/proto",
		"X-Dayplan-Note", "time: 09:30: a value with colons",
		"Connect-Protocol-Version", "1",
		"Content-Encoding", "gzip",
		"Accept-Encoding", "gzip",
	)

	r, err := c.Call(http.MethodPost, dayplanv1connect.PlannerServiceAddTaskProcedure, headers, zipped.Bytes())
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if r.Status != http.StatusOK {
		t.Fatalf("status %d (%s), want 200: a request header line did not reach the handler whole", r.Status, r.Body)
	}
	h := parseLines(t, r.Headers)
	if got := h.Values("Content-Type"); len(got) != 1 || got[0] != "application/proto" {
		t.Errorf("response Content-Type lines %q, want one, application/proto", got)
	}
	if got := h.Values("Content-Encoding"); len(got) != 1 || got[0] != "gzip" {
		t.Fatalf("response Content-Encoding lines %q, want one, gzip (Accept-Encoding: gzip was sent)", got)
	}
	zr, err := gzip.NewReader(bytes.NewReader(r.Body))
	if err != nil {
		t.Fatalf("the response body is not gzip: %v", err)
	}
	body, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gunzip the response: %v", err)
	}
	var res dayplanv1.AddTaskResponse
	if err := proto.Unmarshal(body, &res); err != nil {
		t.Fatalf("decode the response: %v", err)
	}
	if res.GetTask().GetTitle() != "Zipped" {
		t.Errorf("the added task is titled %q, want %q", res.GetTask().GetTitle(), "Zipped")
	}
	for name, values := range h {
		for _, v := range values {
			if strings.Contains(v, "\n") {
				t.Errorf("response header %s value %q spans lines", name, v)
			}
		}
	}
}

// AC-5: WatchChanges through StartStream delivers the headers, then the baseline, then a message
// upserting a task added with Call; after Cancel the listener gets exactly one end and no data
// after it.
func TestAC5_ServerStreamLifecycle(t *testing.T) {
	t.Parallel()
	c := open(t, dbPath(t))
	s, r := stream(t, c, dayplanv1connect.PlannerServiceWatchChangesProcedure, &dayplanv1.WatchChangesRequest{})

	status, h := r.waitHeaders(t)
	if status != http.StatusOK {
		t.Fatalf("status %d, want 200", status)
	}
	if ct := h.Get("Content-Type"); ct != "application/connect+proto" {
		t.Errorf("stream Content-Type %q, want application/connect+proto", ct)
	}
	var baseline dayplanv1.WatchChangesResponse
	r.message(t, 0, &baseline)
	if baseline.GetOriginClientId() != "" || len(baseline.GetUpserted()) != 0 {
		t.Errorf("the first message %v is not the baseline", &baseline)
	}

	task := add(t, c, "Live change", nil)
	var ev dayplanv1.WatchChangesResponse
	r.message(t, 1, &ev)
	if harness.Upserted(&ev, task.GetId()) == nil {
		t.Errorf("the change after AddTask %v doesn't upsert task %s", &ev, task.GetId())
	}

	s.Cancel()
	r.waitEnd(t)
	s.Cancel() // idempotent
	add(t, c, "After cancel", nil)
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	r.wantEndedOnce(t, "cancelled WatchChanges")
}

// AC-6: overwriting the request body slice right after StartStream returns doesn't affect the
// stream: the baseline arrives and the stream doesn't fail decoding the request.
func TestAC6_CopyWhatYouKeep(t *testing.T) {
	t.Parallel()
	c := open(t, dbPath(t))
	body := envelope(marshal(t, &dayplanv1.WatchChangesRequest{}))
	r := newRecorder()
	s, err := c.StartStream(http.MethodPost, dayplanv1connect.PlannerServiceWatchChangesProcedure, streamHeaders, body, r)
	if err != nil {
		t.Fatalf("StartStream: %v", err)
	}
	for i := range body {
		body[i] = 0xff // an envelope of an unknown flag and a 4 GiB length
	}
	t.Cleanup(s.Cancel)

	if status, _ := r.waitHeaders(t); status != http.StatusOK {
		t.Fatalf("status %d, want 200", status)
	}
	var baseline dayplanv1.WatchChangesResponse
	r.message(t, 0, &baseline)
	if e := r.failedEndOfStream(); e != "" {
		t.Errorf("the stream failed: %s", e)
	}
	task := add(t, c, "Still watched", nil)
	var ev dayplanv1.WatchChangesResponse
	r.message(t, 1, &ev)
	if harness.Upserted(&ev, task.GetId()) == nil {
		t.Errorf("the change %v doesn't upsert task %s", &ev, task.GetId())
	}
}

// AC-7: 8 goroutines making 100 Calls each while 4 WatchChanges streams are open, then
// cancelled: every call succeeds and every stream ends exactly once (run under -race).
func TestAC7_ConcurrentUse(t *testing.T) {
	t.Parallel()
	c := open(t, dbPath(t))
	type watch struct {
		s *bridge.Stream
		r *recorder
	}
	watches := make([]watch, 4)
	for i := range watches {
		s, r := watchChanges(t, c)
		watches[i] = watch{s, r}
	}

	const goroutines, calls = 8, 100
	errs := make(chan error, goroutines*calls)
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Go(func() {
			for i := range calls {
				var req proto.Message = &dayplanv1.GetPendingCountRequest{}
				procedure := dayplanv1connect.PlannerServiceGetPendingCountProcedure
				if i%2 == 0 {
					req = &dayplanv1.AddTaskRequest{ClientId: me, Title: fmt.Sprintf("g%d-%d", g, i)}
					procedure = dayplanv1connect.PlannerServiceAddTaskProcedure
				}
				r, err := call(c, procedure, req)
				switch {
				case err != nil:
					errs <- fmt.Errorf("goroutine %d call %d: %w", g, i, err)
				case r.Status != http.StatusOK:
					errs <- fmt.Errorf("goroutine %d call %d: status %d (%s)", g, i, r.Status, r.Body)
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	var res dayplanv1.GetPendingCountResponse
	mustCall(t, c, dayplanv1connect.PlannerServiceGetPendingCountProcedure, &dayplanv1.GetPendingCountRequest{}, &res)
	if want := int32(goroutines * calls / 2); res.GetCount() != want {
		t.Errorf("pending count %d after the concurrent adds, want %d", res.GetCount(), want)
	}
	for _, w := range watches {
		if w.r.count() < 2 {
			t.Errorf("a stream got %d messages during the calls, want the baseline and changes", w.r.count())
		}
	}

	var cancels sync.WaitGroup
	for _, w := range watches {
		cancels.Go(w.s.Cancel)
	}
	cancels.Wait()
	for i, w := range watches {
		w.r.waitEnd(t)
		w.r.wantEndedOnce(t, fmt.Sprintf("stream %d", i))
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	for i, w := range watches {
		w.r.wantEndedOnce(t, fmt.Sprintf("stream %d after Close", i))
	}
}

// AC-8: a task added with Call leaves outbox writes stamped by the replica's hybrid clock: wall
// time the system clock's (within 5 s) and the replica's own ID.
func TestAC8_WritesAreStampedByTheReplicasClock(t *testing.T) {
	t.Parallel()
	path := dbPath(t)
	c := open(t, path)
	before := time.Now()
	task := add(t, c, "Stamped", nil)
	after := time.Now()
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	store, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("reopen the replica's store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	replica := store.LastStamp().Replica
	if replica == "" {
		t.Fatal("the replica has no ID")
	}
	n := 0
	for _, w := range harness.Outbox(t, store) {
		if w.ID != task.GetId() {
			continue
		}
		n++
		wall := time.UnixMilli(w.Stamp.Wall)
		if wall.Before(before.Add(-5*time.Second)) || wall.After(after.Add(5*time.Second)) {
			t.Errorf("%s %s write stamped at %s, want the system time %s (±5 s)", w.Entity, w.Group, wall.Format(time.RFC3339Nano), before.Format(time.RFC3339Nano))
		}
		if w.Stamp.Replica != replica {
			t.Errorf("%s %s write stamped by replica %q, want this replica %q", w.Entity, w.Group, w.Stamp.Replica, replica)
		}
	}
	if n == 0 {
		t.Fatalf("the outbox holds no write of task %s", task.GetId())
	}
}
