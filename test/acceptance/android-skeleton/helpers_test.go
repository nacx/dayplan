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
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers. They speak the Connect protocol over the bridge's transport by hand,
// as the app's BridgeHttpClient does for connect-kotlin: header lines, proto bodies, and the
// streaming envelopes re-framed from the raw chunks.

// me is the planner client ID the tests' own commands use.
const me = "android-skeleton-test"

// deviceName is the name the tests' bridge replicas pair with.
const deviceName = "Test phone"

// soon bounds every wait on the bridge's background work (stream messages, sync passes).
const soon = 10 * time.Second

// tick is how often polling waits check their condition.
const tick = 20 * time.Millisecond

// --- Opening ---

// dbPath is a database path in a new temporary directory.
func dbPath(t testing.TB) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "dayplan.db")
}

// logSink collects the bridge's log lines (it outlives the test's logger, so it never calls t.Log).
type logSink struct {
	mu    sync.Mutex
	lines []string
}

func (s *logSink) Log(_ int, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = append(s.lines, message)
}

// open opens the bridge on path, failing the test on an error, and closes it when the test ends.
func open(t testing.TB, path string) *bridge.Core {
	t.Helper()
	c, err := bridge.Open(path, deviceName, "", &logSink{}, nil)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	if c == nil {
		t.Fatalf("Open(%s) returned no core and no error", path)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// --- Header lines ---

// lines encodes headers as the bridge takes them: one "Name: value" line per value.
func lines(kv ...string) string {
	var b strings.Builder
	for i := 0; i+1 < len(kv); i += 2 {
		b.WriteString(kv[i] + ": " + kv[i+1] + "\n")
	}
	return b.String()
}

// parseLines decodes "Name: value" lines into an http.Header, failing on a line of another shape.
func parseLines(t testing.TB, s string) http.Header {
	t.Helper()
	h := http.Header{}
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		name, value, ok := strings.Cut(line, ": ")
		if !ok || name == "" || strings.ContainsAny(name, " \t") {
			t.Fatalf("header line %q is not %q", line, "Name: value")
		}
		h.Add(name, value)
	}
	return h
}

// unaryHeaders are a Connect unary proto request's headers.
var unaryHeaders = lines("Content-Type", "application/proto", "Connect-Protocol-Version", "1")

// streamHeaders are a Connect server-stream proto request's headers.
var streamHeaders = lines("Content-Type", "application/connect+proto", "Connect-Protocol-Version", "1")

// --- Unary calls ---

// marshal encodes m as proto, failing the test on an error.
func marshal(t testing.TB, m proto.Message) []byte {
	t.Helper()
	b, err := proto.Marshal(m)
	if err != nil {
		t.Fatalf("marshal %T: %v", m, err)
	}
	return b
}

// call sends one unary proto request for procedure through Call.
func call(c *bridge.Core, procedure string, req proto.Message) (*bridge.Response, error) {
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, err
	}
	return c.Call(http.MethodPost, procedure, unaryHeaders, body)
}

// mustCall sends req to procedure through Call, checks it answered 200 and decodes the body into
// res.
func mustCall(t testing.TB, c *bridge.Core, procedure string, req, res proto.Message) {
	t.Helper()
	r, err := call(c, procedure, req)
	if err != nil {
		t.Fatalf("Call(%s): %v", procedure, err)
	}
	if r == nil {
		t.Fatalf("Call(%s): no response and no error", procedure)
	}
	if r.Status != http.StatusOK {
		t.Fatalf("Call(%s): status %d, body %s", procedure, r.Status, r.Body)
	}
	if err := proto.Unmarshal(r.Body, res); err != nil {
		t.Fatalf("Call(%s): decode %T: %v", procedure, res, err)
	}
}

// connectError is a Connect unary error response's JSON body.
type connectError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// wantConnectError checks that r is a Connect error response with code.
func wantConnectError(t testing.TB, what string, r *bridge.Response, code string) {
	t.Helper()
	if r.Status == http.StatusOK {
		t.Fatalf("%s: status 200, want a Connect %s error", what, code)
	}
	if ct := parseLines(t, r.Headers).Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s: error Content-Type %q, want application/json", what, ct)
	}
	var e connectError
	if err := json.Unmarshal(r.Body, &e); err != nil {
		t.Fatalf("%s: the error body %q is not a Connect error: %v", what, r.Body, err)
	}
	if e.Code != code {
		t.Errorf("%s: code %q (%s), want %q", what, e.Code, e.Message, code)
	}
}

// add adds a task titled title on day (nil: today) through Call and returns it.
func add(t testing.TB, c *bridge.Core, title string, day *date.Date) *dayplanv1.Task {
	t.Helper()
	var res dayplanv1.AddTaskResponse
	mustCall(t, c, dayplanv1connect.PlannerServiceAddTaskProcedure, &dayplanv1.AddTaskRequest{ClientId: me, Title: title, Day: day}, &res)
	return res.GetTask()
}

// snapshot reads [from, to] through Call, paging to the end.
func snapshot(t testing.TB, c *bridge.Core, from, to *date.Date) []*dayplanv1.Task {
	t.Helper()
	var tasks []*dayplanv1.Task
	token := ""
	for range 1000 {
		var res dayplanv1.GetSnapshotResponse
		mustCall(t, c, dayplanv1connect.PlannerServiceGetSnapshotProcedure, &dayplanv1.GetSnapshotRequest{From: from, To: to, PageToken: token}, &res)
		tasks = append(tasks, res.GetTasks()...)
		if token = res.GetNextPageToken(); token == "" {
			return tasks
		}
	}
	t.Fatal("GetSnapshot: paging does not terminate")
	return nil
}

// find returns the task with id among tasks, or nil.
func find(tasks []*dayplanv1.Task, id string) *dayplanv1.Task {
	for _, task := range tasks {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

// day returns the calendar day of tm, in local time, n days later.
func day(tm time.Time, n int) *date.Date {
	d := tm.AddDate(0, 0, n)
	return &date.Date{Year: int32(d.Year()), Month: int32(d.Month()), Day: int32(d.Day())} //nolint:gosec // calendar values fit in int32
}

// today is the bridge's today: it runs on the system clock.
func today() *date.Date { return day(time.Now(), 0) }

// --- Streams ---

// envelope frames payload as one Connect streaming message (flags 0).
func envelope(payload []byte) []byte {
	b := make([]byte, 5+len(payload))
	binary.BigEndian.PutUint32(b[1:5], uint32(len(payload))) //nolint:gosec // test payloads are small
	copy(b[5:], payload)
	return b
}

// endStreamFlag marks a Connect end-of-stream envelope.
const endStreamFlag = 0x02

// recorder is a StreamListener that records what the bridge delivers, re-framing the raw chunks
// into Connect envelopes as BridgeHttpClient does.
type recorder struct {
	mu      sync.Mutex
	changed chan struct{}

	headerCalls  int
	status       int
	headers      string
	dataBeforeH  int // OnData calls before OnHeaders
	buf          []byte
	msgs         [][]byte // message payloads, in order
	endOfStream  []byte   // the end-of-stream envelope's JSON, when one arrived
	ends         int
	endErr       string
	dataAfterEnd int
}

func newRecorder() *recorder { return &recorder{changed: make(chan struct{})} }

// notifyLocked wakes the waiters; called with mu held.
func (r *recorder) notifyLocked() {
	close(r.changed)
	r.changed = make(chan struct{})
}

func (r *recorder) OnHeaders(status int, headers string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.headerCalls++
	r.status, r.headers = status, headers
	r.notifyLocked()
}

func (r *recorder) OnData(chunk []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.headerCalls == 0 {
		r.dataBeforeH++
	}
	if r.ends > 0 {
		r.dataAfterEnd++
	}
	r.buf = append(r.buf, chunk...)
	for len(r.buf) >= 5 {
		n := int(binary.BigEndian.Uint32(r.buf[1:5]))
		if len(r.buf) < 5+n {
			break
		}
		payload := append([]byte(nil), r.buf[5:5+n]...)
		if r.buf[0]&endStreamFlag != 0 {
			r.endOfStream = payload
		} else {
			r.msgs = append(r.msgs, payload)
		}
		r.buf = r.buf[5+n:]
	}
	r.notifyLocked()
}

func (r *recorder) OnEnd(_, errMessage string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ends++
	r.endErr = errMessage
	r.notifyLocked()
}

// wait waits until ok (called with mu held) holds, failing the test with what after within.
func (r *recorder) wait(t testing.TB, within time.Duration, what string, ok func() bool) {
	t.Helper()
	deadline := time.After(within)
	for {
		r.mu.Lock()
		if ok() {
			r.mu.Unlock()
			return
		}
		ch := r.changed
		r.mu.Unlock()
		select {
		case <-ch:
		case <-deadline:
			r.mu.Lock()
			defer r.mu.Unlock()
			t.Fatalf("%s: not within %s (headers %d, messages %d, end-of-stream %s, ends %d %q)",
				what, within, r.headerCalls, len(r.msgs), r.endOfStream, r.ends, r.endErr)
		}
	}
}

// waitHeaders waits for OnHeaders and returns the status and the parsed headers.
func (r *recorder) waitHeaders(t testing.TB) (int, http.Header) {
	t.Helper()
	r.wait(t, soon, "the stream's headers", func() bool { return r.headerCalls > 0 })
	r.mu.Lock()
	status, headers := r.status, r.headers
	r.mu.Unlock()
	return status, parseLines(t, headers)
}

// message waits for the i-th message (from 0) and decodes it into m. It fails if the stream ends
// first.
func (r *recorder) message(t testing.TB, i int, m proto.Message) {
	t.Helper()
	r.wait(t, soon, "stream message", func() bool { return len(r.msgs) > i || r.endOfStream != nil || r.ends > 0 })
	r.mu.Lock()
	if len(r.msgs) <= i {
		eos, ends, endErr := r.endOfStream, r.ends, r.endErr
		r.mu.Unlock()
		t.Fatalf("the stream ended before message %d: end-of-stream %s, ends %d %q", i, eos, ends, endErr)
	}
	payload := r.msgs[i]
	r.mu.Unlock()
	if err := proto.Unmarshal(payload, m); err != nil {
		t.Fatalf("decode stream message %d as %T: %v", i, m, err)
	}
}

// count returns how many messages arrived so far.
func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.msgs)
}

// waitEnd waits for OnEnd.
func (r *recorder) waitEnd(t testing.TB) {
	t.Helper()
	r.wait(t, soon, "the stream's end", func() bool { return r.ends > 0 })
}

// wantEndedOnce checks the listener got exactly one end, no data after it and no data before
// the headers.
func (r *recorder) wantEndedOnce(t testing.TB, what string) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ends != 1 {
		t.Errorf("%s: OnEnd called %d times, want exactly once", what, r.ends)
	}
	if r.dataAfterEnd != 0 {
		t.Errorf("%s: %d OnData calls after OnEnd", what, r.dataAfterEnd)
	}
	if r.dataBeforeH != 0 {
		t.Errorf("%s: %d OnData calls before OnHeaders", what, r.dataBeforeH)
	}
	if r.headerCalls > 1 {
		t.Errorf("%s: OnHeaders called %d times, want once", what, r.headerCalls)
	}
}

// failedEndOfStream reports the error an end-of-stream envelope carries, if any.
func (r *recorder) failedEndOfStream() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.endOfStream == nil {
		return ""
	}
	var eos struct {
		Error *connectError `json:"error"`
	}
	if err := json.Unmarshal(r.endOfStream, &eos); err != nil {
		return "malformed end-of-stream " + string(r.endOfStream)
	}
	if eos.Error == nil {
		return ""
	}
	return eos.Error.Code + ": " + eos.Error.Message
}

// stream starts a server stream for procedure with req's envelope as the body.
func stream(t testing.TB, c *bridge.Core, procedure string, req proto.Message) (*bridge.Stream, *recorder) {
	t.Helper()
	r := newRecorder()
	s, err := c.StartStream(http.MethodPost, procedure, streamHeaders, envelope(marshal(t, req)), r)
	if err != nil {
		t.Fatalf("StartStream(%s): %v", procedure, err)
	}
	if s == nil {
		t.Fatalf("StartStream(%s): no stream and no error", procedure)
	}
	t.Cleanup(s.Cancel)
	return s, r
}

// watchChanges opens WatchChanges and waits for its headers and baseline message.
func watchChanges(t testing.TB, c *bridge.Core) (*bridge.Stream, *recorder) {
	t.Helper()
	s, r := stream(t, c, dayplanv1connect.PlannerServiceWatchChangesProcedure, &dayplanv1.WatchChangesRequest{})
	if status, _ := r.waitHeaders(t); status != http.StatusOK {
		t.Fatalf("WatchChanges: status %d, want 200", status)
	}
	var baseline dayplanv1.WatchChangesResponse
	r.message(t, 0, &baseline)
	return s, r
}

// --- Waiting ---

// eventually waits until ok holds, failing the test with what after within.
func eventually(t testing.TB, within time.Duration, what string, ok func() bool) {
	t.Helper()
	start := time.Now()
	for !ok() {
		if time.Since(start) > within {
			t.Fatalf("%s: not within %s", what, within)
		}
		time.Sleep(tick)
	}
}

// --- Sync ---

// syncStatus reads the bridge replica's sync status through Call (SyncControlService).
func syncStatus(t testing.TB, c *bridge.Core) *dayplanv1.SyncStatus {
	t.Helper()
	var res dayplanv1.GetSyncStatusResponse
	mustCall(t, c, dayplanv1connect.SyncControlServiceGetSyncStatusProcedure, &dayplanv1.GetSyncStatusRequest{}, &res)
	return res.GetStatus()
}

// synced reports whether a status shows a working sync: syncing with a successful pass.
func synced(s *dayplanv1.SyncStatus) bool {
	return s.GetState() == dayplanv1.SyncState_SYNC_STATE_SYNCING && s.GetLastSuccessAt() != nil
}

// link encodes a link of kind for the worker behind st (through its proxy) carrying code.
func link(t testing.TB, st *harness.SyncStack, kind synclink.Kind, code string) string {
	t.Helper()
	text, err := synclink.Link{
		Kind:        kind,
		Addresses:   []string{st.Proxy().Addr()},
		Fingerprint: st.Worker().Fingerprint(),
		Code:        code,
	}.Encode()
	if err != nil {
		t.Fatalf("fixture: encode the link: %v", err)
	}
	return text
}

// setupLink is a fresh worker's setup link: the bridge replica is its first device.
func setupLink(t testing.TB, st *harness.SyncStack) string {
	t.Helper()
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	return link(t, st, synclink.KindSetup, code)
}

// pairingLink is a pairing link with a new pairing code from the worker.
func pairingLink(t testing.TB, st *harness.SyncStack) string {
	t.Helper()
	code, _, err := st.Worker().CreatePairingCode(context.Background())
	if err != nil {
		t.Fatalf("CreatePairingCode: %v", err)
	}
	return link(t, st, synclink.KindPair, code)
}

// join pairs the bridge replica with text through JoinWorker over Call and returns the status.
func join(t testing.TB, c *bridge.Core, text string) *dayplanv1.SyncStatus {
	t.Helper()
	var res dayplanv1.JoinWorkerResponse
	mustCall(t, c, dayplanv1connect.SyncControlServiceJoinWorkerProcedure, &dayplanv1.JoinWorkerRequest{Link: text}, &res)
	return res.GetStatus()
}

// workerCalls is the total of requests the worker received, over every procedure the sync
// client uses.
func workerCalls(st *harness.SyncStack) int {
	n := 0
	for _, p := range []string{"Push", "Pull", "Watch", "Pair", "CreatePairingCode"} {
		n += st.Calls(p)
	}
	return n
}

// seedAt opens the replica at path on a clock fixed at at, as a run of the app at that time
// would, and runs seed with a generated client for it; it closes the replica before returning.
func seedAt(t testing.TB, path string, at time.Time, seed func(c dayplanv1connect.PlannerServiceClient)) {
	t.Helper()
	ctx := context.Background()
	clock := harness.NewSettableClock(at)
	store, err := sqlite.Open(ctx, path, sqlite.WithClock(clock))
	if err != nil {
		t.Fatalf("fixture: open %s: %v", path, err)
	}
	defer func() { _ = store.Close() }()
	planner, err := core.New(ctx, store, clock)
	if err != nil {
		t.Fatalf("fixture: load the core: %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewHandler(planner))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	seed(dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL))
}
