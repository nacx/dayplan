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

package androidsync_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// Feature-specific helpers. The bridge is driven as the Android app drives it: Connect by hand
// over Call (as android-skeleton's acceptance tests do), the sync entry points (StartSync,
// StopSync, SyncOnce, SyncNow, ParseLink), and a fake NsdDiscoverer standing in for Kotlin's
// NsdManager browser.

// me is the planner client ID the tests' own commands use.
const me = "android-sync-test"

// deviceName is the name the tests' bridge replicas pair with.
const deviceName = "Test phone"

// soon bounds every wait on the bridge's background work (sync passes, status changes).
const soon = 10 * time.Second

// tick is how often polling waits check their condition.
const tick = 20 * time.Millisecond

// quiet is how long a negative check on the sync loop watches for requests: longer than the
// client's poll and its backoff floor together, so a running loop would have made one.
const quiet = syncclient.DefaultPoll + 2*syncclient.DefaultBackoffFloor

// window is the sync client's discovery window: one NSD browse never outlives it.
const window = syncclient.DiscoveryTimeout

// slack is the scheduling margin added to a time bound.
const slack = 1500 * time.Millisecond

// --- Opening ---

// dbPath is a database path in a new temporary directory.
func dbPath(t testing.TB) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "dayplan.db")
}

// openWith opens the bridge on path with nsd as its discoverer (nil: none), failing the test on
// an error, and closes it when the test ends.
func openWith(t testing.TB, path string, nsd bridge.NsdDiscoverer) *bridge.Core {
	t.Helper()
	c, err := bridge.Open(path, deviceName, "", nil, nsd)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	if c == nil {
		t.Fatalf("Open(%s) returned no core and no error", path)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// open opens the bridge on a fresh database without a discoverer.
func open(t testing.TB) *bridge.Core {
	t.Helper()
	return openWith(t, dbPath(t), nil)
}

// --- Unary calls ---

// unaryHeaders are a Connect unary proto request's headers, one "Name: value" line each.
const unaryHeaders = "Content-Type: application/proto\nConnect-Protocol-Version: 1\n"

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

// connectCode returns the Connect error code of a unary error response ("" for a 200).
func connectCode(t testing.TB, what string, r *bridge.Response) string {
	t.Helper()
	if r.Status == http.StatusOK {
		return ""
	}
	var e struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(r.Body, &e); err != nil {
		t.Fatalf("%s: the error body %q is not a Connect error: %v", what, r.Body, err)
	}
	return e.Code
}

// add adds a task titled title on day (nil: today) through Call and returns it.
func add(t testing.TB, c *bridge.Core, title string, day *date.Date) *dayplanv1.Task {
	t.Helper()
	var res dayplanv1.AddTaskResponse
	mustCall(t, c, dayplanv1connect.PlannerServiceAddTaskProcedure, &dayplanv1.AddTaskRequest{ClientId: me, Title: title, Day: day}, &res)
	return res.GetTask()
}

// addSub adds a subtask titled title under parent through Call and returns it.
func addSub(t testing.TB, c *bridge.Core, title, parent string) *dayplanv1.Task {
	t.Helper()
	var res dayplanv1.AddTaskResponse
	mustCall(t, c, dayplanv1connect.PlannerServiceAddTaskProcedure, &dayplanv1.AddTaskRequest{ClientId: me, Title: title, ParentTaskId: parent}, &res)
	return res.GetTask()
}

// setCollapsed collapses or expands task id through Call (the phone's one write today).
func setCollapsed(t testing.TB, c *bridge.Core, id string, collapsed bool) {
	t.Helper()
	var res dayplanv1.SetCollapsedResponse
	mustCall(t, c, dayplanv1connect.PlannerServiceSetCollapsedProcedure, &dayplanv1.SetCollapsedRequest{ClientId: me, TaskId: id, Collapsed: &collapsed}, &res)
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

// on returns the tasks of the bridge replica on day d.
func on(t testing.TB, c *bridge.Core, d *date.Date) []*dayplanv1.Task {
	t.Helper()
	return snapshot(t, c, d, d)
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

// hasTitle reports whether a task among tasks is titled title.
func hasTitle(tasks []*dayplanv1.Task, title string) bool {
	return slices.ContainsFunc(tasks, func(task *dayplanv1.Task) bool { return task.GetTitle() == title })
}

// day returns the calendar day of tm, in local time, n days later.
func day(tm time.Time, n int) *date.Date {
	d := tm.AddDate(0, 0, n)
	return &date.Date{Year: int32(d.Year()), Month: int32(d.Month()), Day: int32(d.Day())} //nolint:gosec // calendar values fit in int32
}

// today is the bridge's today: it runs on the system clock.
func today() *date.Date { return day(time.Now(), 0) }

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

// timed runs f and returns how long it took.
func timed(f func()) time.Duration {
	start := time.Now()
	f()
	return time.Since(start)
}

// wantErr checks err carries exactly message.
func wantErr(t testing.TB, what string, err error, message string) {
	t.Helper()
	if err == nil || err.Error() != message {
		t.Errorf("%s = %v, want %q", what, err, message)
	}
}

// --- Sync state ---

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

// resetSync unpairs the bridge replica through ResetSync (Unpair, Pair again).
func resetSync(t testing.TB, c *bridge.Core) *dayplanv1.SyncStatus {
	t.Helper()
	var res dayplanv1.ResetSyncResponse
	mustCall(t, c, dayplanv1connect.SyncControlServiceResetSyncProcedure, &dayplanv1.ResetSyncRequest{}, &res)
	return res.GetStatus()
}

// --- Links and pairing ---

// linkTo encodes a link of kind for a worker with fingerprint fp at addrs, carrying code.
func linkTo(t testing.TB, kind synclink.Kind, fp, code string, addrs ...string) string {
	t.Helper()
	text, err := synclink.Link{Kind: kind, Addresses: addrs, Fingerprint: fp, Code: code}.Encode()
	if err != nil {
		t.Fatalf("fixture: encode the link: %v", err)
	}
	return text
}

// setupCode is a fresh setup code of st's worker.
func setupCode(t testing.TB, st *harness.SyncStack) string {
	t.Helper()
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	return code
}

// pairingCode is a new pairing code of st's worker.
func pairingCode(t testing.TB, st *harness.SyncStack) string {
	t.Helper()
	code, _, err := st.Worker().CreatePairingCode(context.Background())
	if err != nil {
		t.Fatalf("CreatePairingCode: %v", err)
	}
	return code
}

// setupLink is st's setup link through its proxy, or through addrs when given: the bridge
// replica becomes the worker's first device.
func setupLink(t testing.TB, st *harness.SyncStack, addrs ...string) string {
	t.Helper()
	if len(addrs) == 0 {
		addrs = []string{st.Proxy().Addr()}
	}
	return linkTo(t, synclink.KindSetup, st.Worker().Fingerprint(), setupCode(t, st), addrs...)
}

// pairingLink is a pairing link for st through its proxy with a new pairing code.
func pairingLink(t testing.TB, st *harness.SyncStack) string {
	t.Helper()
	return linkTo(t, synclink.KindPair, st.Worker().Fingerprint(), pairingCode(t, st), st.Proxy().Addr())
}

// joinRaw sends JoinWorker with text through Call and returns the raw response.
func joinRaw(t testing.TB, c *bridge.Core, text string) *bridge.Response {
	t.Helper()
	r, err := call(c, dayplanv1connect.SyncControlServiceJoinWorkerProcedure, &dayplanv1.JoinWorkerRequest{Link: text})
	if err != nil {
		t.Fatalf("Call(JoinWorker): %v", err)
	}
	return r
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

// deviceID is the worker's ID of the device named name.
func deviceID(t testing.TB, st *harness.SyncStack, name string) string {
	t.Helper()
	ds, err := st.Worker().Devices(context.Background())
	if err != nil {
		t.Fatalf("Devices: %v", err)
	}
	for _, d := range ds {
		if d.Name == name {
			return d.ID
		}
	}
	t.Fatalf("the worker has no device named %q", name)
	return ""
}

// pullsEntity reports whether the worker holds a record of entity id, as seen by token's device.
func pullsEntity(t testing.TB, st *harness.SyncStack, token, id string) bool {
	t.Helper()
	records, _ := harness.SyncPullAll(t, st.Client(token), 0, 500)
	return slices.ContainsFunc(records, func(r *syncv1.Record) bool { return r.GetEntityId() == id })
}

// hostPort strips the scheme from an https base URL.
func hostPort(t testing.TB, base string) string {
	t.Helper()
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		t.Fatalf("fixture: %q is not a base URL", base)
	}
	return u.Host
}

// port is the port of an https base URL.
func port(t testing.TB, base string) int {
	t.Helper()
	_, p, err := net.SplitHostPort(hostPort(t, base))
	if err != nil {
		t.Fatalf("fixture: %q has no port", base)
	}
	n, err := strconv.Atoi(p)
	if err != nil {
		t.Fatalf("fixture: %q has no port", base)
	}
	return n
}

// --- The fake NSD discoverer ---

// nsdCall is one Discover call the bridge made.
type nsdCall struct {
	fingerprint string
	timeoutMs   int64
	took        time.Duration
}

// fakeNSD is a bridge.NsdDiscoverer standing in for Kotlin's NsdManager browser. It answers
// with fixed "host:port" lines (an untrusted answer, whatever the fingerprint) followed by the
// services advertised on bus whose fingerprint matches (what NsdBrowser's matching does). hang
// makes each call block that long first, cut short at timeoutMs unless overrun is set (a
// misbehaving browser). It records every call and how many are in flight.
type fakeNSD struct {
	mu      sync.Mutex
	bus     *syncfake.Bus
	lines   []string
	hang    time.Duration
	overrun bool
	calls   []nsdCall
	active  int
}

var _ bridge.NsdDiscoverer = (*fakeNSD)(nil)

// Discover implements bridge.NsdDiscoverer.
func (f *fakeNSD) Discover(fingerprint string, timeoutMs int64) (string, error) {
	start := time.Now()
	f.mu.Lock()
	f.active++
	bus, lines, hang, overrun := f.bus, slices.Clone(f.lines), f.hang, f.overrun
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.active--
		f.calls = append(f.calls, nsdCall{fingerprint: fingerprint, timeoutMs: timeoutMs, took: time.Since(start)})
	}()
	if hang > 0 {
		if limit := time.Duration(timeoutMs) * time.Millisecond; !overrun && limit < hang {
			hang = limit
		}
		time.Sleep(hang)
	}
	if bus != nil {
		urls, err := bus.Discover(context.Background(), fingerprint)
		if err != nil {
			return "", err
		}
		for _, u := range urls {
			lines = append(lines, strings.TrimPrefix(u, "https://"))
		}
	}
	return strings.Join(lines, "\n"), nil
}

// answer replaces the fixed lines the fake answers with.
func (f *fakeNSD) answer(lines ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lines = lines
}

// count is how many Discover calls ended so far.
func (f *fakeNSD) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

// started is how many Discover calls started so far (ended or in flight).
func (f *fakeNSD) started() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls) + f.active
}

// inFlight is how many Discover calls are running now.
func (f *fakeNSD) inFlight() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active
}

// recorded returns the calls that ended so far.
func (f *fakeNSD) recorded() []nsdCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

// --- Relays: addresses under the test's control ---

// relayMode is what a relay does with a connection.
type relayMode int

const (
	forward relayMode = iota // pass it to the target (the address answers)
	refuse                   // accept and close it at once (the address doesn't answer)
	hang                     // hold it open and never answer (the worker hangs)
)

// trace logs, in order, the relays that carried data from the client to the worker.
type trace struct {
	mu  sync.Mutex
	log []string
}

func (tr *trace) add(name string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.log = append(tr.log, name)
}

// mark is a position in the trace.
func (tr *trace) mark() int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return len(tr.log)
}

// servedSince returns the distinct relays that carried data since mark, in order.
func (tr *trace) servedSince(mark int) []string {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	var out []string
	for _, name := range tr.log[mark:] {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// relay is a loopback TCP address in front of a worker that forwards, refuses or hangs, and
// logs the data it forwards to a trace. Switching away from forward drops its live connections.
type relay struct {
	name   string
	target string
	tr     *trace
	ln     net.Listener

	mu    sync.Mutex
	mode  relayMode
	conns map[net.Conn]struct{}
}

// newRelay listens on a new loopback port in front of target (host:port).
func newRelay(t testing.TB, tr *trace, name, target string) *relay {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &relay{name: name, target: target, tr: tr, ln: ln, conns: map[net.Conn]struct{}{}}
	t.Cleanup(r.close)
	go r.serve()
	return r
}

// addr is the relay's host:port.
func (r *relay) addr() string { return r.ln.Addr().String() }

// set changes the relay's mode; leaving forward drops every live connection.
func (r *relay) set(m relayMode) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mode = m
	if m != forward {
		r.dropLocked()
	}
}

func (r *relay) dropLocked() {
	for c := range r.conns {
		_ = c.Close()
	}
	clear(r.conns)
}

func (r *relay) close() {
	_ = r.ln.Close()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dropLocked()
}

func (r *relay) serve() {
	for {
		c, err := r.ln.Accept()
		if err != nil {
			return
		}
		r.mu.Lock()
		mode := r.mode
		if mode == refuse {
			r.mu.Unlock()
			_ = c.Close()
			continue
		}
		r.conns[c] = struct{}{}
		r.mu.Unlock()
		if mode == forward {
			go r.forward(c)
		}
	}
}

// tracer logs the relay's name on every write towards the worker.
type tracer struct {
	w    io.Writer
	name string
	tr   *trace
}

func (w tracer) Write(p []byte) (int, error) {
	w.tr.add(w.name)
	return w.w.Write(p)
}

func (r *relay) forward(c net.Conn) {
	up, err := (&net.Dialer{Timeout: 5 * time.Second}).Dial("tcp", r.target)
	if err != nil {
		_ = c.Close()
		return
	}
	r.mu.Lock()
	r.conns[up] = struct{}{}
	r.mu.Unlock()
	go func() {
		_, _ = io.Copy(c, up)
		_ = c.Close()
	}()
	_, _ = io.Copy(tracer{w: up, name: r.name, tr: r.tr}, c)
	_ = up.Close()
}

// --- A Mac hub ---

// becomeHub makes m the hub with its loopback address as a manual address, so its links reach
// it in tests.
func becomeHub(t testing.TB, m *harness.Mac) {
	t.Helper()
	ctx := context.Background()
	if _, err := m.SyncControl().BecomeHub(ctx, connect.NewRequest(&dayplanv1.BecomeHubRequest{})); err != nil {
		t.Fatalf("BecomeHub: %v", err)
	}
	if _, err := m.SyncControl().SetHubAddresses(ctx, connect.NewRequest(&dayplanv1.SetHubAddressesRequest{Addresses: []string{m.LoopbackAddress()}})); err != nil {
		t.Fatalf("SetHubAddresses: %v", err)
	}
}

// macStatus reads the Mac's sync status.
func macStatus(t testing.TB, m *harness.Mac) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().GetSyncStatus(context.Background(), connect.NewRequest(&dayplanv1.GetSyncStatusRequest{}))
	if err != nil {
		t.Fatalf("GetSyncStatus: %v", err)
	}
	return res.Msg.GetStatus()
}

// macLink is a fresh pairing link from the Mac's "Pair a device".
func macLink(t testing.TB, m *harness.Mac) string {
	t.Helper()
	res, err := m.SyncControl().CreatePairingLink(context.Background(), connect.NewRequest(&dayplanv1.CreatePairingLinkRequest{}))
	if err != nil {
		t.Fatalf("CreatePairingLink: %v", err)
	}
	return res.Msg.GetLink()
}

// moveHub moves the Mac's hub to a new free port (the hub's address changed); its old address
// stops answering and the new one is advertised.
func moveHub(t testing.TB, m *harness.Mac) int {
	t.Helper()
	p, err := syncfake.FreePort()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.SyncControl().SetHubPort(context.Background(), connect.NewRequest(&dayplanv1.SetHubPortRequest{Port: int32(p)})); err != nil { //nolint:gosec // ports fit in int32
		t.Fatalf("SetHubPort(%d): %v", p, err)
	}
	return p
}
