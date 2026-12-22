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

package syncclient_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/sqlitedb"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the generic ones (Desktop, RunSync, SyncStack and its Proxy, the
// Sync* call helpers, History) are in the harness.

// me is the planner client ID the tests' own commands use.
const me = "sync-client-test"

var (
	// root is the repository's module root.
	root string
	// bin is the dayplan-sync binary built for this run (AC-25).
	bin string
)

// TestMain builds cmd/dayplan-sync once into a temporary directory for AC-25.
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

// --- Pairing and the commands ---

// setupCode returns a fresh worker's setup code (the code the standalone binary prints).
func setupCode(t testing.TB, st *harness.SyncStack) string {
	t.Helper()
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	return code
}

// pairingCode returns a new pairing code for another device.
func pairingCode(t testing.TB, st *harness.SyncStack) string {
	t.Helper()
	code, _, err := st.Worker().CreatePairingCode(context.Background())
	if err != nil {
		t.Fatalf("CreatePairingCode: %v", err)
	}
	return code
}

// pairAll pairs the first desktop with the fresh worker's setup code and the others with pairing
// codes, through `dayplan sync pair`.
func pairAll(t testing.TB, st *harness.SyncStack, ds ...*harness.Desktop) {
	t.Helper()
	for i, d := range ds {
		code := setupCode
		if i > 0 {
			code = pairingCode
		}
		d.Pair(t, st, code(t, st))
	}
}

// pair runs `dayplan sync pair --url <url…> --fingerprint fp [args…]` with stdin on the desktop's
// database, without failing the test on a non-zero exit.
func pair(t testing.TB, d *harness.Desktop, stdin string, urls []string, fp string, args ...string) harness.CommandResult {
	t.Helper()
	cmd := []string{"pair"}
	for _, u := range urls {
		cmd = append(cmd, "--url", u)
	}
	cmd = append(cmd, "--fingerprint", fp)
	return harness.RunSync(t, d.Path(), stdin, append(cmd, args...)...)
}

var pairedLine = regexp.MustCompile(`(?m)^paired as (\S+) with (\S+)\s*$`)

// wantPairedLine checks a successful pair's output and returns the device ID and URL it printed.
func wantPairedLine(t testing.TB, r harness.CommandResult) (deviceID, url string) {
	t.Helper()
	if r.Code != 0 {
		t.Fatalf("dayplan sync pair: exit %d, want 0\nstdout: %s\nstderr: %s", r.Code, r.Stdout, r.Stderr)
	}
	m := pairedLine.FindStringSubmatch(r.Stdout)
	if m == nil {
		t.Fatalf("dayplan sync pair printed no %q line:\n%s", "paired as <device-id> with <url>", r.Stdout)
	}
	return m[1], m[2]
}

// wantFailure checks that a command failed (non-zero exit) with a message holding want on stderr.
func wantFailure(t testing.TB, what string, r harness.CommandResult, want string) {
	t.Helper()
	if r.Code == 0 {
		t.Errorf("%s: exit 0, want a failure\nstdout: %s", what, r.Stdout)
		return
	}
	if !strings.Contains(r.Stderr, want) {
		t.Errorf("%s: stderr %q, want it to say %q", what, r.Stderr, want)
	}
}

// status runs `dayplan sync status` on the database at path, checks it exits 0 and returns its
// `key: value` lines.
func status(t testing.TB, path string) map[string]string {
	t.Helper()
	r := harness.RunSync(t, path, "", "status")
	if r.Code != 0 {
		t.Fatalf("dayplan sync status: exit %d, want 0\nstdout: %s\nstderr: %s", r.Code, r.Stdout, r.Stderr)
	}
	m := map[string]string{}
	for line := range strings.SplitSeq(r.Stdout, "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok {
			m[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	if m["paired"] == "" {
		t.Fatalf("dayplan sync status printed no %q line:\n%s", "paired", r.Stdout)
	}
	return m
}

// wantUnpaired checks that status reports the desktop unpaired and the database holds no pairing.
func wantUnpaired(t testing.TB, d *harness.Desktop) {
	t.Helper()
	if s := status(t, d.Path()); s["paired"] != "no" {
		t.Errorf("status: paired: %q, want no", s["paired"])
	}
	if st := syncState(t, d); st.Paired {
		t.Errorf("the database holds a pairing with device %s", st.Pairing.DeviceID)
	}
}

// wantPaired checks that status reports the desktop paired with device id at url, pinning fp.
func wantPaired(t testing.TB, d *harness.Desktop, id, url, fp string) {
	t.Helper()
	s := status(t, d.Path())
	if p := s["paired"]; p == "no" {
		t.Fatalf("status: paired: no, want paired")
	}
	if !strings.Contains(s["worker"], url) {
		t.Errorf("status: worker: %q, want %s", s["worker"], url)
	}
	if s["device"] != id {
		t.Errorf("status: device: %q, want %s", s["device"], id)
	}
	if s["fingerprint"] != fp {
		t.Errorf("status: fingerprint: %q, want %s", s["fingerprint"], fp)
	}
}

// syncState reads the desktop's stored pairing and progress.
func syncState(t testing.TB, d *harness.Desktop) core.SyncState {
	t.Helper()
	st, err := d.Store().SyncState(context.Background())
	if err != nil {
		t.Fatalf("SyncState: %v", err)
	}
	return st
}

// deadURL returns an HTTPS URL on a loopback port nothing listens on.
func deadURL(t testing.TB) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return "https://" + addr
}

// unknownCode returns a well-formed pairing code no worker issued.
func unknownCode(t testing.TB) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

// variants returns the forms a secret could be printed or logged in: as given, upper and lower
// case, without hyphens and spaces, and the hex and base64 forms of the bytes a base64 or base32
// secret encodes.
func variants(secret string) []string {
	plain := strings.NewReplacer("-", "", " ", "").Replace(secret)
	out := []string{secret, plain, strings.ToUpper(plain), strings.ToLower(plain)}
	var raws [][]byte
	for _, enc := range []*base64.Encoding{base64.RawURLEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.StdEncoding} {
		if b, err := enc.DecodeString(plain); err == nil {
			raws = append(raws, b)
		}
	}
	if b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(plain)); err == nil {
		raws = append(raws, b)
	}
	for _, b := range raws {
		out = append(out, hex.EncodeToString(b), base64.StdEncoding.EncodeToString(b), base64.RawURLEncoding.EncodeToString(b))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// wantNoSecrets checks that text holds none of the secrets (by name) in any of their forms.
func wantNoSecrets(t testing.TB, what, text string, secrets map[string]string) {
	t.Helper()
	for name, secret := range secrets {
		if secret == "" {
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

// dbHolds reports whether any value of any table of the SQLite database at path contains secret,
// read through SQL on a connection of its own.
func dbHolds(t testing.TB, path, secret string) bool {
	t.Helper()
	ctx := context.Background()
	db, err := sqlitedb.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if tableHolds(t, db, table, secret) {
			return true
		}
	}
	return false
}

// tableHolds reports whether any value of table contains secret.
func tableHolds(t testing.TB, db *sql.DB, table, secret string) bool {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `SELECT * FROM "`+strings.ReplaceAll(table, `"`, `""`)+`"`) //nolint:gosec // table names come from sqlite_master
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		for _, v := range vals {
			switch v := v.(type) {
			case string:
				if strings.Contains(v, secret) {
					return true
				}
			case []byte:
				if bytes.Contains(v, []byte(secret)) {
					return true
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return false
}

// --- Waiting ---

// tick is how often waits check their condition.
const tick = 20 * time.Millisecond

// quiet is how long a negative check watches a client for requests it must not send. The spec's
// windows (10 s, 30 s) are for the default timings; the test clients poll every 50 ms and retry
// within 500 ms at most (harness desktopDefaults), so 2 s covers 40 polls and 4 of the longest
// retries: a client that kept syncing would show in it many times over.
const quiet = 2 * time.Second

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

// calls counts every request the worker received.
func calls(st *harness.SyncStack) int {
	n := 0
	for _, p := range []string{"Push", "Pull", "Watch", "Pair", "CreatePairingCode"} {
		n += st.Calls(p)
	}
	return n
}

// --- The worker's records ---

// workerRecords returns every record the worker holds, through its Go API (not counted in Calls),
// and its head seq.
func workerRecords(t testing.TB, st *harness.SyncStack) ([]syncworker.Record, uint64) {
	t.Helper()
	var all []syncworker.Record
	after := uint64(0)
	for range 100_000 {
		p, err := st.Worker().Pull(context.Background(), after, 1000)
		if err != nil {
			t.Fatalf("worker Pull(%d): %v", after, err)
		}
		all = append(all, p.Records...)
		after = p.Next
		if !p.More {
			return all, after
		}
	}
	t.Fatal("worker Pull never reported more = false")
	return nil, 0
}

// workerHas reports whether the worker holds every register d stores for the entity id, with the
// same stamp and value.
func workerHas(t testing.TB, st *harness.SyncStack, d *harness.Desktop, id string) bool {
	t.Helper()
	recs, _ := workerRecords(t, st)
	held := byRegister(recs)
	n := 0
	for _, w := range harness.Registers(t, d.Stack) {
		if w.ID != id {
			continue
		}
		n++
		r, ok := held[core.GroupKey{Entity: w.Entity, ID: w.ID, Group: w.Group}]
		if !ok || r.Stamp != w.Stamp || !bytes.Equal(r.Value, w.Value) {
			return false
		}
	}
	if n == 0 {
		t.Fatalf("fixture: the desktop stores no register of %s", id)
	}
	return true
}

// wantWorkerHoldsAll checks that the worker holds exactly d's registers: one record per register,
// with its stamp and value.
func wantWorkerHoldsAll(t testing.TB, st *harness.SyncStack, d *harness.Desktop) {
	t.Helper()
	recs, _ := workerRecords(t, st)
	held := byRegister(recs)
	regs := harness.Registers(t, d.Stack)
	if len(recs) != len(regs) {
		t.Errorf("the worker holds %d records, want one per register of the desktop (%d)", len(recs), len(regs))
	}
	for _, w := range regs {
		r, ok := held[core.GroupKey{Entity: w.Entity, ID: w.ID, Group: w.Group}]
		switch {
		case !ok:
			t.Errorf("the worker lacks %s", harness.DescribeWrite(w))
		case r.Stamp != w.Stamp || !bytes.Equal(r.Value, w.Value):
			t.Errorf("the worker holds %s/%s/%s at %v, want %s", r.Entity, r.ID, r.Group, r.Stamp, harness.DescribeWrite(w))
		}
	}
}

// byRegister indexes records by register.
func byRegister(rs []syncworker.Record) map[core.GroupKey]syncworker.Record {
	m := make(map[core.GroupKey]syncworker.Record, len(rs))
	for _, r := range rs {
		m[core.GroupKey{Entity: r.Entity, ID: r.ID, Group: r.Group}] = r
	}
	return m
}

// rawClient registers a device on the worker (hub mode) and returns a client with its token, for
// pushing records no desktop would write.
func rawClient(t testing.TB, st *harness.SyncStack) syncv1connect.SyncServiceClient {
	t.Helper()
	_, token := st.Register(t, "raw")
	return st.Client(token)
}

// titleValue returns a valid schema-1 value of a task's title group holding title, as a desktop
// writes it (taken from a scratch replica's outbox).
func titleValue(t testing.TB, title string) []byte {
	t.Helper()
	r := harness.NewReplica(t, harness.Now)
	task := harness.Add(t, r.Client(), me, title, nil)
	for _, w := range harness.Outbox(t, r.Store()) {
		if w.ID == task.GetId() && w.Group == domain.GroupTitle {
			return w.Value
		}
	}
	t.Fatalf("fixture: no title write for %s", task.GetId())
	return nil
}

// taskRecord is a record of a task's group at wall time Now, stamped by replica, with key ID keyID.
func taskRecord(id string, group domain.Group, replica string, keyID uint32, value []byte) *syncv1.Record {
	r := harness.SyncRecord(string(domain.EntityTask), id, string(group), harness.SyncStamp(harness.Now.UnixMilli(), 0, replica), value)
	r.KeyId = keyID
	return r
}

// --- Convergence ---

// effective renders a desktop's effective state through its planner API: every task (ignoring
// updated_at) and every series, in order.
func effective(t testing.TB, d *harness.Desktop) []string {
	t.Helper()
	snap := harness.All(t, d.Stack.Client())
	var lines []string
	for _, task := range snap.Tasks {
		c := proto.CloneOf(task)
		c.UpdatedAt = nil
		lines = append(lines, "task "+prototext.MarshalOptions{}.Format(c))
	}
	var series []string
	for _, s := range snap.Series {
		series = append(series, "series "+prototext.MarshalOptions{}.Format(s))
	}
	slices.Sort(series)
	return append(lines, slices.Compact(series)...)
}

// divergence describes how the desktops differ from the first one, "" when they have converged:
// identical stored registers and the same effective state.
func divergence(t testing.TB, ds ...*harness.Desktop) string {
	t.Helper()
	regs0, state0 := harness.Registers(t, ds[0].Stack), effective(t, ds[0])
	for i, d := range ds[1:] {
		if regs := harness.Registers(t, d.Stack); !reflect.DeepEqual(regs, regs0) {
			return fmt.Sprintf("desktop %d's registers differ from desktop 0's:\n%s\nvs\n%s", i+1, harness.DescribeWrites(regs), harness.DescribeWrites(regs0))
		}
		if state := effective(t, d); !slices.Equal(state, state0) {
			return fmt.Sprintf("desktop %d's effective state differs from desktop 0's:\n%s\nvs\n%s", i+1, strings.Join(state, "\n"), strings.Join(state0, "\n"))
		}
	}
	return ""
}

// wantConverged fails the test unless the desktops have converged.
func wantConverged(t testing.TB, ds ...*harness.Desktop) {
	t.Helper()
	if d := divergence(t, ds...); d != "" {
		t.Fatalf("not converged: %s", d)
	}
}

// waitConverged waits until the desktops have converged, failing after within; it returns how long
// it took.
func waitConverged(t testing.TB, within time.Duration, ds ...*harness.Desktop) time.Duration {
	t.Helper()
	start := time.Now()
	for {
		d := divergence(t, ds...)
		if d == "" {
			return time.Since(start)
		}
		if time.Since(start) > within {
			t.Fatalf("not converged within %s: %s", within, d)
		}
		time.Sleep(tick)
	}
}

// maxRounds bounds the sync passes of every desktop before they must be quiet.
const maxRounds = 6

// syncUntilQuiet runs SyncOnce on every desktop in turn, at least twice each (so each pulls what
// every other pushed), until every outbox is empty.
func syncUntilQuiet(t testing.TB, ds ...*harness.Desktop) {
	t.Helper()
	for round := range maxRounds {
		for i, d := range ds {
			if err := d.SyncOnce(); err != nil {
				t.Fatalf("round %d: desktop %d: SyncOnce: %v", round, i, err)
			}
		}
		if round > 0 && allSent(t, ds...) {
			return
		}
	}
	t.Fatalf("an outbox is not empty after %d sync rounds", maxRounds)
}

// allSent reports whether every desktop's outbox is empty.
func allSent(t testing.TB, ds ...*harness.Desktop) bool {
	t.Helper()
	for _, d := range ds {
		if n, _ := outboxSize(t, d); n > 0 {
			return false
		}
	}
	return true
}

// titles returns the sorted titles of every task of d.
func titles(t testing.TB, d *harness.Desktop) []string {
	t.Helper()
	ts := harness.All(t, d.Stack.Client()).Titles()
	slices.Sort(ts)
	return ts
}

// find returns the task id of d through its planner API, or nil.
func find(t testing.TB, d *harness.Desktop, id string) *dayplanv1.Task {
	t.Helper()
	return harness.All(t, d.Stack.Client()).Find(id)
}

// --- Fixtures ---

// backlog adds n tasks to d, the first big of them with notes of noteLen ASCII characters, and
// returns their IDs.
func backlog(t testing.TB, d *harness.Desktop, n, big, noteLen int) []string {
	t.Helper()
	c := d.Stack.Client()
	notes := strings.Repeat("n", noteLen)
	ids := make([]string, 0, n)
	for i := range n {
		id := harness.Add(t, c, me, fmt.Sprintf("backlog %04d", i), nil).GetId()
		if i < big {
			harness.SetNotes(t, c, me, id, notes)
		}
		ids = append(ids, id)
	}
	return ids
}

// outboxSize returns the number of pending writes of d and the bytes of their values, reading
// the whole outbox (harness.Outbox stops at 1000).
func outboxSize(t testing.TB, d *harness.Desktop) (writes, valueBytes int) {
	t.Helper()
	ws, err := d.Store().Outbox(context.Background(), 1<<20)
	if err != nil {
		t.Fatalf("read outbox: %v", err)
	}
	for _, w := range ws {
		valueBytes += len(w.Value)
	}
	return len(ws), valueBytes
}

// notesValue returns the value of task id's pending notes write on d.
func notesValue(t testing.TB, d *harness.Desktop, id string) []byte {
	t.Helper()
	for _, w := range harness.Outbox(t, d.Store()) {
		if w.ID == id && w.Group == domain.GroupNotes {
			return w.Value
		}
	}
	t.Fatalf("fixture: no pending notes write for %s", id)
	return nil
}

// setMaxNotes sets task id's notes on d so that its notes value is exactly domain.MaxGroupValue
// bytes, within domain.MaxNotesLen characters, and returns the notes. It measures how the value
// encodes the notes (the bytes around them, and how many an escaped '<' takes) and fills the rest
// with 4-byte characters.
func setMaxNotes(t testing.TB, d *harness.Desktop, id string) string {
	t.Helper()
	c := d.Stack.Client()
	harness.SetNotes(t, c, me, id, "x")
	around := len(notesValue(t, d, id)) - 1
	const probe = 1000
	harness.SetNotes(t, c, me, id, strings.Repeat("<", probe))
	wide := (len(notesValue(t, d, id)) - around) / probe
	if wide <= 4 {
		t.Fatalf("fixture: '<' encodes in %d bytes; no notes of %d characters reach %d bytes", wide, domain.MaxNotesLen, domain.MaxGroupValue)
	}
	// wide·k + 4·m + 1·r = body, k + m + r = MaxNotesLen  ⇒  (wide−4)·k − 3·r = body − 4·MaxNotesLen.
	body := domain.MaxGroupValue - around
	diff := body - 4*domain.MaxNotesLen
	for r := range wide {
		if (diff+3*r)%(wide-4) != 0 {
			continue
		}
		k := (diff + 3*r) / (wide - 4)
		m := domain.MaxNotesLen - k - r
		if k < 0 || m < 0 {
			break
		}
		notes := strings.Repeat("<", k) + strings.Repeat("😀", m) + strings.Repeat("a", r)
		harness.SetNotes(t, c, me, id, notes)
		if n := len(notesValue(t, d, id)); n != domain.MaxGroupValue {
			t.Fatalf("fixture: the notes value is %d bytes, want %d", n, domain.MaxGroupValue)
		}
		if n := utf8.RuneCountInString(notes); n > domain.MaxNotesLen {
			t.Fatalf("fixture: %d characters of notes, over %d", n, domain.MaxNotesLen)
		}
		return notes
	}
	t.Fatalf("fixture: no notes of %d characters make a %d-byte value", domain.MaxNotesLen, domain.MaxGroupValue)
	return ""
}

// newReplicaID returns a fresh replica ID (a UUID).
func newReplicaID() string { return uuid.NewString() }

// --- The dayplan-sync binary (AC-25), as in test/acceptance/sync-service ---

// cliWait bounds every wait on the dayplan-sync subprocess.
const cliWait = 30 * time.Second

// isolatedEnv is this process's environment with HOME and XDG_DATA_HOME pointed at temporary
// directories, so the subprocess never touches the real home.
func isolatedEnv(t *testing.T) []string {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "XDG_DATA_HOME=")
	})
	return append(env, "HOME="+t.TempDir(), "XDG_DATA_HOME="+t.TempDir())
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
	// URL and Fingerprint are read from its start-up log line.
	URL, Fingerprint string
}

var (
	startLine = regexp.MustCompile(`(?m)^.*sync worker started.*$`)
	setupLine = regexp.MustCompile(`(?m)^setup code: (\S+)\s*$`)
)

// startCLI starts `dayplan-sync --listen 127.0.0.1:0 --data <temp>` and waits for its start-up
// log line. The process is stopped when the test ends.
func startCLI(t *testing.T) *cliServer {
	t.Helper()
	s := &cliServer{stdout: newOutput(), stderr: newOutput(), done: make(chan struct{})}
	s.cmd = exec.Command(bin, "--listen", "127.0.0.1:0", "--data", t.TempDir()) //nolint:gosec // the binary built in TestMain
	s.cmd.Env = isolatedEnv(t)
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
	addr, fp := logValue(line, "addr"), logValue(line, "fingerprint")
	if addr == "" || fp == "" {
		t.Fatalf("start-up line lacks addr or fingerprint: %s", line)
	}
	s.URL, s.Fingerprint = "https://"+addr, fp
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

// setupCode waits for the setup code line on stdout and returns the code as printed.
func (s *cliServer) setupCode(t *testing.T) string {
	t.Helper()
	return s.wait(t, s.stdout, setupLine)[1]
}
