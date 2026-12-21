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

package machubpairing_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// Feature-specific helpers; the generic ones (Mac, Desktop, RunSync, SyncStack, the Sync* call
// helpers, WantCode) are in the harness.

// me is the planner client ID the tests' own commands use.
const me = "mac-hub-pairing-test"

var (
	// root is the repository's module root.
	root string
	// bin is the dayplan-sync binary built for this run (AC-11, AC-14, AC-31).
	bin string
)

// TestMain builds cmd/dayplan-sync once into a temporary directory.
func TestMain(m *testing.M) { os.Exit(runTests(m)) }

func runTests(m *testing.M) int {
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil || strings.TrimSpace(string(out)) == "" {
		fmt.Fprintf(os.Stderr, "finding the module root: %v\n", err)
		return 1
	}
	root = filepath.Dir(strings.TrimSpace(string(out)))
	dir, err := os.MkdirTemp("", "dayplan-sync-bin-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()
	bin = filepath.Join(dir, "dayplan-sync")
	build := exec.Command("go", "build", "-o", bin, "./cmd/dayplan-sync")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "building dayplan-sync: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

// --- Waiting ---

// soon bounds every wait on background sync work (passes, status polls, rediscovery).
const soon = 15 * time.Second

// tick is how often waits check their condition.
const tick = 20 * time.Millisecond

// eventually waits until ok holds, failing the test with what after within. It returns how long
// it took.
func eventually(t testing.TB, within time.Duration, what string, ok func() bool) time.Duration {
	t.Helper()
	start := time.Now()
	for !ok() {
		if time.Since(start) > within {
			t.Fatalf("%s: not within %s", what, within)
		}
		time.Sleep(tick)
	}
	return time.Since(start)
}

// --- Sync control calls ---

// status returns the Mac's sync status.
func status(t testing.TB, m *harness.Mac) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().GetSyncStatus(context.Background(), connect.NewRequest(&dayplanv1.GetSyncStatusRequest{}))
	if err != nil {
		t.Fatalf("GetSyncStatus: %v", err)
	}
	return res.Msg.GetStatus()
}

// waitStatus polls GetSyncStatus until ok holds and returns that status.
func waitStatus(t testing.TB, m *harness.Mac, what string, ok func(*dayplanv1.SyncStatus) bool) *dayplanv1.SyncStatus {
	t.Helper()
	var s *dayplanv1.SyncStatus
	eventually(t, soon, what, func() bool {
		s = status(t, m)
		return ok(s)
	})
	return s
}

// synced reports whether a status shows a working sync: syncing with a successful pass.
func synced(s *dayplanv1.SyncStatus) bool {
	return s.GetState() == dayplanv1.SyncState_SYNC_STATE_SYNCING && s.GetLastSuccessAt() != nil
}

// becomeHub makes the Mac the hub and adds its loopback address as a manual address, so the links
// it shows reach it in tests; it returns the status.
func becomeHub(t testing.TB, m *harness.Mac) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().BecomeHub(context.Background(), connect.NewRequest(&dayplanv1.BecomeHubRequest{}))
	if err != nil {
		t.Fatalf("BecomeHub: %v", err)
	}
	if s := res.Msg.GetStatus(); s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_HUB {
		t.Fatalf("BecomeHub: role %v, want hub", s.GetRole())
	}
	// A hub that can't listen is never advertised: say so here, not as a later timeout.
	if h := res.Msg.GetStatus().GetHub(); !h.GetServing() {
		t.Fatalf("BecomeHub: the hub isn't serving on %d: %s", h.GetPort(), h.GetListenError())
	}
	return setAddresses(t, m, m.LoopbackAddress())
}

// newHub returns a Mac on bus that is the hub, reachable through its loopback address.
func newHub(t testing.TB, bus *syncfake.Bus) *harness.Mac {
	t.Helper()
	m := harness.NewMac(t, bus, harness.Now)
	becomeHub(t, m)
	return m
}

// setAddresses replaces the hub's manual addresses and returns the status.
func setAddresses(t testing.TB, m *harness.Mac, addrs ...string) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().SetHubAddresses(context.Background(), connect.NewRequest(&dayplanv1.SetHubAddressesRequest{Addresses: addrs}))
	if err != nil {
		t.Fatalf("SetHubAddresses(%q): %v", addrs, err)
	}
	return res.Msg.GetStatus()
}

// setPort changes the hub's port and returns the status.
func setPort(t testing.TB, m *harness.Mac, port int) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().SetHubPort(context.Background(), connect.NewRequest(&dayplanv1.SetHubPortRequest{Port: int32(port)})) //nolint:gosec // ports fit in int32
	if err != nil {
		t.Fatalf("SetHubPort(%d): %v", port, err)
	}
	return res.Msg.GetStatus()
}

// stopHub stops the hub and returns the status.
func stopHub(t testing.TB, m *harness.Mac) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().StopHub(context.Background(), connect.NewRequest(&dayplanv1.StopHubRequest{}))
	if err != nil {
		t.Fatalf("StopHub: %v", err)
	}
	return res.Msg.GetStatus()
}

// startHub starts the hub and returns the status.
func startHub(t testing.TB, m *harness.Mac) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().StartHub(context.Background(), connect.NewRequest(&dayplanv1.StartHubRequest{}))
	if err != nil {
		t.Fatalf("StartHub: %v", err)
	}
	return res.Msg.GetStatus()
}

// resetSync resets sync and returns the status.
func resetSync(t testing.TB, m *harness.Mac) *dayplanv1.SyncStatus {
	t.Helper()
	res, err := m.SyncControl().ResetSync(context.Background(), connect.NewRequest(&dayplanv1.ResetSyncRequest{}))
	if err != nil {
		t.Fatalf("ResetSync: %v", err)
	}
	return res.Msg.GetStatus()
}

// pairingLink creates a pairing link on the Mac and returns the response and the parsed link.
func pairingLink(t testing.TB, m *harness.Mac) (*dayplanv1.CreatePairingLinkResponse, synclink.Link) {
	t.Helper()
	res, err := m.SyncControl().CreatePairingLink(context.Background(), connect.NewRequest(&dayplanv1.CreatePairingLinkRequest{}))
	if err != nil {
		t.Fatalf("CreatePairingLink: %v", err)
	}
	l, err := synclink.Parse(res.Msg.GetLink())
	if err != nil {
		t.Fatalf("CreatePairingLink returned a link that doesn't parse (%v): %q", err, res.Msg.GetLink())
	}
	return res.Msg, l
}

// joinWith calls JoinWorker with text and returns the response or the error.
func joinWith(m *harness.Mac, text string) (*dayplanv1.SyncStatus, error) {
	res, err := m.SyncControl().JoinWorker(context.Background(), connect.NewRequest(&dayplanv1.JoinWorkerRequest{Link: text}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetStatus(), nil
}

// join joins the Mac to a worker with text, failing the test on an error, and returns the status.
func join(t testing.TB, m *harness.Mac, text string) *dayplanv1.SyncStatus {
	t.Helper()
	s, err := joinWith(m, text)
	if err != nil {
		t.Fatalf("JoinWorker: %v", err)
	}
	if s.GetRole() != dayplanv1.SyncRole_SYNC_ROLE_JOINED {
		t.Fatalf("JoinWorker: role %v, want joined", s.GetRole())
	}
	return s
}

// joinHub joins m to hub with a fresh pairing link from hub.
func joinHub(t testing.TB, hub, m *harness.Mac) *dayplanv1.SyncStatus {
	t.Helper()
	res, _ := pairingLink(t, hub)
	return join(t, m, res.GetLink())
}

// listDevices reads every device of the Mac's hub, pageSize at a time (0: the server's default).
func listDevices(t testing.TB, m *harness.Mac, pageSize int32) []*dayplanv1.SyncDevice {
	t.Helper()
	var out []*dayplanv1.SyncDevice
	token := ""
	for page := 0; ; page++ {
		if page > 1000 {
			t.Fatal("ListSyncDevices: paging does not terminate")
		}
		res, err := m.SyncControl().ListSyncDevices(context.Background(), connect.NewRequest(&dayplanv1.ListSyncDevicesRequest{PageSize: pageSize, PageToken: token}))
		if err != nil {
			t.Fatalf("ListSyncDevices: %v", err)
		}
		out = append(out, res.Msg.GetDevices()...)
		token = res.Msg.GetNextPageToken()
		if token == "" {
			return out
		}
	}
}

// deviceIDs returns the IDs of devices, in order.
func deviceIDs(ds []*dayplanv1.SyncDevice) []string {
	out := make([]string, 0, len(ds))
	for _, d := range ds {
		out = append(out, d.GetDeviceId())
	}
	return out
}

// revoke removes a device from the Mac's hub and returns the error.
func revoke(m *harness.Mac, id string) error {
	_, err := m.SyncControl().RevokeSyncDevice(context.Background(), connect.NewRequest(&dayplanv1.RevokeSyncDeviceRequest{DeviceId: id}))
	return err
}

// --- Stored state ---

// syncState reads a desktop's stored pairing and progress.
func syncState(t testing.TB, d *harness.Desktop) core.SyncState {
	t.Helper()
	st, err := d.Store().SyncState(context.Background())
	if err != nil {
		t.Fatalf("SyncState: %v", err)
	}
	return st
}

// hubConfig reads a desktop's stored hub settings.
func hubConfig(t testing.TB, d *harness.Desktop) core.HubConfig {
	t.Helper()
	c, err := d.Store().HubConfig(context.Background())
	if err != nil {
		t.Fatalf("HubConfig: %v", err)
	}
	return c
}

// syncKey returns the sync key a desktop stores with its pairing, failing unless it has one.
func syncKey(t testing.TB, d *harness.Desktop) []byte {
	t.Helper()
	st := syncState(t, d)
	if !st.Paired {
		t.Fatal("the desktop is not paired")
	}
	if len(st.Pairing.Key) != core.KeyLen {
		t.Fatalf("the stored sync key has %d bytes, want %d", len(st.Pairing.Key), core.KeyLen)
	}
	return st.Pairing.Key
}

// --- Devices other than Macs ---

// hubURL is the hub's URL on the loopback port.
func hubURL(port int) string { return fmt.Sprintf("https://127.0.0.1:%d", port) }

// pairRaw pairs a device named name with the hub through the hub's SyncService (a fresh code from
// a pairing link) and returns its ID and token.
func pairRaw(t testing.TB, hub *harness.Mac, port int, name string) (id, token string) {
	t.Helper()
	_, l := pairingLink(t, hub)
	res := harness.SyncPair(t, harness.SyncClient(hubURL(port), l.Fingerprint, ""), l.Code, name)
	return res.GetDeviceId(), res.GetDeviceToken()
}

// pairDesktop pairs a desktop with the hub through `dayplan sync pair` on the loopback address
// of the hub's current port, with a fresh code from a pairing link.
func pairDesktop(t testing.TB, hub *harness.Mac, d *harness.Desktop) {
	t.Helper()
	port := int(status(t, hub).GetHub().GetPort())
	_, l := pairingLink(t, hub)
	r := harness.RunSync(t, d.Path(), "", "pair", "--url", hubURL(port), "--fingerprint", l.Fingerprint, "--code", l.Code)
	if r.Code != 0 {
		t.Fatalf("dayplan sync pair: exit %d\nstdout: %s\nstderr: %s", r.Code, r.Stdout, r.Stderr)
	}
}

// --- Tasks ---

// titles returns the sorted titles of every task of d.
func titles(t testing.TB, d *harness.Desktop) []string {
	t.Helper()
	ts := harness.All(t, d.Stack.Client()).Titles()
	slices.Sort(ts)
	return ts
}

// waitTitles waits until d has a task with each of the titles.
func waitTitles(t testing.TB, d *harness.Desktop, what string, want ...string) {
	t.Helper()
	eventually(t, soon, what, func() bool {
		got := titles(t, d)
		for _, w := range want {
			if !slices.Contains(got, w) {
				return false
			}
		}
		return true
	})
}

// add adds a task titled title to d's planner.
func add(t testing.TB, d *harness.Desktop, title string) {
	t.Helper()
	harness.Add(t, d.Stack.Client(), me, title, nil)
}

// --- The network ---

// refused reports whether nothing accepts TCP connections on the loopback port.
func refused(port int) bool {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		return true
	}
	_ = c.Close()
	return false
}

// servedCertificate dials the loopback port over TLS and returns the certificate it serves and
// its fingerprint (hex SHA-256 of the DER).
func servedCertificate(t testing.TB, port int) (*x509.Certificate, string) {
	t.Helper()
	conn, err := tls.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port), &tls.Config{InsecureSkipVerify: true}) //nolint:gosec // inspecting the served certificate
	if err != nil {
		t.Fatalf("TLS dial of port %d: %v", port, err)
	}
	defer func() { _ = conn.Close() }()
	cert := conn.ConnectionState().PeerCertificates[0]
	sum := sha256.Sum256(cert.Raw)
	return cert, hex.EncodeToString(sum[:])
}

// occupy holds the loopback port until the test ends (or the returned func is called).
func occupy(t testing.TB, port int) func() {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		t.Fatalf("fixture: occupying port %d: %v", port, err)
	}
	var once sync.Once
	release := func() { once.Do(func() { _ = ln.Close() }) }
	t.Cleanup(release)
	return release
}

// freePort returns a free TCP port.
func freePort(t testing.TB) int {
	t.Helper()
	p, err := syncfake.FreePort()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// --- Streams ---

// statusStream is an open WatchSyncStatus stream whose messages a goroutine collects.
type statusStream struct {
	ch chan *dayplanv1.SyncStatus
}

// watchStatus opens WatchSyncStatus on the Mac until the test ends.
func watchStatus(t testing.TB, m *harness.Mac) *statusStream {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	s, err := m.SyncControl().WatchSyncStatus(ctx, connect.NewRequest(&dayplanv1.WatchSyncStatusRequest{}))
	if err != nil {
		t.Fatalf("WatchSyncStatus: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	w := &statusStream{ch: make(chan *dayplanv1.SyncStatus, 4096)}
	go func() {
		defer close(w.ch)
		for s.Receive() {
			w.ch <- s.Msg().GetStatus()
		}
	}()
	return w
}

// until receives statuses until ok holds, failing the test after within or when the stream ends;
// it returns the status and how long it took.
func (w *statusStream) until(t testing.TB, within time.Duration, what string, ok func(*dayplanv1.SyncStatus) bool) (*dayplanv1.SyncStatus, time.Duration) {
	t.Helper()
	start := time.Now()
	deadline := time.After(within)
	for {
		select {
		case s, open := <-w.ch:
			if !open {
				t.Fatalf("%s: WatchSyncStatus ended", what)
			}
			if ok(s) {
				return s, time.Since(start)
			}
		case <-deadline:
			t.Fatalf("%s: not within %s", what, within)
		}
	}
}

// workersStream is an open WatchDiscoveredWorkers stream whose messages a goroutine collects.
type workersStream struct {
	ch chan *dayplanv1.WatchDiscoveredWorkersResponse
}

// watchWorkers opens WatchDiscoveredWorkers on the Mac; cancel closes it.
func watchWorkers(t testing.TB, m *harness.Mac) (*workersStream, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	s, err := m.SyncControl().WatchDiscoveredWorkers(ctx, connect.NewRequest(&dayplanv1.WatchDiscoveredWorkersRequest{}))
	if err != nil {
		t.Fatalf("WatchDiscoveredWorkers: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	w := &workersStream{ch: make(chan *dayplanv1.WatchDiscoveredWorkersResponse, 4096)}
	go func() {
		defer close(w.ch)
		for s.Receive() {
			w.ch <- s.Msg()
		}
	}()
	return w, cancel
}

// until receives messages until ok holds, failing the test after within or when the stream ends.
func (w *workersStream) until(t testing.TB, within time.Duration, what string, ok func(*dayplanv1.WatchDiscoveredWorkersResponse) bool) *dayplanv1.WatchDiscoveredWorkersResponse {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case m, open := <-w.ch:
			if !open {
				t.Fatalf("%s: WatchDiscoveredWorkers ended", what)
			}
			if ok(m) {
				return m
			}
		case <-deadline:
			t.Fatalf("%s: not within %s", what, within)
		}
	}
}

// --- Secrets ---

// variants returns the forms a secret could be logged in: as given, upper and lower case, without
// hyphens, and the hex, base32 and base64 forms of the bytes a base64 or base32 secret encodes.
func variants(secret []byte) []string {
	plain := strings.NewReplacer("-", "", " ", "").Replace(string(secret))
	out := []string{string(secret), plain, strings.ToUpper(plain), strings.ToLower(plain)}
	raws := [][]byte{secret}
	for _, enc := range []*base64.Encoding{base64.RawURLEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.StdEncoding} {
		if b, err := enc.DecodeString(plain); err == nil {
			raws = append(raws, b)
		}
	}
	if b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(plain)); err == nil {
		raws = append(raws, b)
	}
	for _, b := range raws {
		out = append(out, hex.EncodeToString(b), base64.StdEncoding.EncodeToString(b), base64.RawURLEncoding.EncodeToString(b),
			base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// wantNoSecrets checks that text holds none of the secrets (by name) in any of their forms.
func wantNoSecrets(t testing.TB, what, text string, secrets map[string][]byte) {
	t.Helper()
	for name, secret := range secrets {
		if len(secret) == 0 {
			t.Fatalf("fixture: the %s is empty", name)
		}
		for _, f := range variants(secret) {
			if len(f) >= 8 && strings.Contains(text, f) {
				t.Errorf("%s holds the %s (as %q)", what, name, f)
				break
			}
		}
	}
}

// --- The dayplan-sync binary ---

// cliWait bounds every wait on the dayplan-sync subprocess.
const cliWait = 30 * time.Second

// isolated is this process's environment with HOME and XDG_DATA_HOME pointed at fresh temporary
// directories, so no run touches the real home.
func isolated(t *testing.T) []string {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "XDG_DATA_HOME=")
	})
	return append(env, "HOME="+t.TempDir(), "XDG_DATA_HOME="+t.TempDir())
}

// runCLI runs a dayplan-sync subcommand to completion and returns its output and exit code.
func runCLI(t *testing.T, env []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), cliWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = env
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		code = exit.ExitCode()
	default:
		t.Fatalf("dayplan-sync %v: %v", args, err)
	}
	return out.String(), errOut.String(), code
}

// output collects a subprocess stream and signals every write.
type output struct {
	mu      sync.Mutex
	buf     strings.Builder
	changed chan struct{}
}

func newOutput() *output { return &output{changed: make(chan struct{})} }

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.buf.Write(p)
	close(o.changed)
	o.changed = make(chan struct{})
	return len(p), nil
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.String()
}

func (o *output) match(re *regexp.Regexp) ([]string, chan struct{}) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return re.FindStringSubmatch(o.buf.String()), o.changed
}

// cliServer is a running `dayplan-sync` serve process.
type cliServer struct {
	cmd            *exec.Cmd
	stdout, stderr *output
	done           chan struct{}
	// Addr and Fingerprint are read from its start-up log line.
	Addr, Fingerprint string
}

var (
	startLine = regexp.MustCompile(`(?m)^.*sync worker started.*$`)
	setupLine = regexp.MustCompile(`(?m)^setup code: (\S+)\s*$`)
	// setupLink matches a setup link anywhere in the output.
	setupLink = regexp.MustCompile(`dayplan://setup\?\S+`)
)

// startCLI starts `dayplan-sync --listen 127.0.0.1:<port> args...` and waits for its start-up log
// line, from which it reads the bound address and the fingerprint. The process is stopped when
// the test ends.
func startCLI(t *testing.T, env []string, port int, args ...string) *cliServer {
	t.Helper()
	s := &cliServer{stdout: newOutput(), stderr: newOutput(), done: make(chan struct{})}
	s.cmd = exec.Command(bin, append([]string{"--listen", fmt.Sprintf("127.0.0.1:%d", port)}, args...)...) //nolint:gosec // the binary this test built
	s.cmd.Env = env
	s.cmd.Stdout, s.cmd.Stderr = s.stdout, s.stderr
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		_ = s.cmd.Wait()
		close(s.done)
	}()
	t.Cleanup(func() {
		select {
		case <-s.done:
		default:
			_ = s.cmd.Process.Kill()
			<-s.done
		}
	})
	line := s.wait(t, s.stderr, startLine)[0]
	s.Addr = logValue(line, "addr")
	s.Fingerprint = logValue(line, "fingerprint")
	if s.Addr == "" || s.Fingerprint == "" {
		t.Fatalf("start-up line lacks addr or fingerprint: %s", line)
	}
	return s
}

// logValue returns the value of key in a slog text line ("" when absent).
func logValue(line, key string) string {
	m := regexp.MustCompile(`(?:^|\s)` + regexp.QuoteMeta(key) + `=("(?:[^"\\]|\\.)*"|\S+)`).FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	if v, err := strconv.Unquote(m[1]); err == nil {
		return v
	}
	return m[1]
}

// wait waits for re to match o and returns the match; it fails the test when the process ends
// first or after cliWait.
func (s *cliServer) wait(t *testing.T, o *output, re *regexp.Regexp) []string {
	t.Helper()
	deadline := time.After(cliWait)
	for {
		m, changed := o.match(re)
		if m != nil {
			return m
		}
		select {
		case <-changed:
		case <-s.done:
			if m, _ := o.match(re); m != nil {
				return m
			}
			t.Fatalf("dayplan-sync exited before printing %q\nstdout:\n%s\nstderr:\n%s", re, s.stdout, s.stderr)
		case <-deadline:
			t.Fatalf("dayplan-sync didn't print %q within %s\nstdout:\n%s\nstderr:\n%s", re, cliWait, s.stdout, s.stderr)
		}
	}
}

// stop interrupts the server, waits for it to exit and returns everything it printed on stdout.
func (s *cliServer) stop(t *testing.T) string {
	t.Helper()
	_ = s.cmd.Process.Signal(os.Interrupt)
	select {
	case <-s.done:
	case <-time.After(cliWait):
		_ = s.cmd.Process.Kill()
		<-s.done
		t.Errorf("dayplan-sync didn't stop within %s of an interrupt", cliWait)
	}
	return s.stdout.String()
}

// normCode normalises a printed code as links carry it: upper case, no hyphens or spaces.
func normCode(code string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
}
