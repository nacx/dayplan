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
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: pairing with a fresh worker's setup code exits 0 and prints the device ID and the worker
// URL, never the token; status then reports paired, with that URL, device ID and fingerprint.
func TestAC1_PairWithASetupCode(t *testing.T) {
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	harness.Add(t, d.Stack.Client(), me, "already here", nil)
	wantUnpaired(t, d)

	fp := st.Worker().Fingerprint()
	code := setupCode(t, st)
	r := pair(t, d, "", []string{st.URL()}, fp, "--code", code)
	id, url := wantPairedLine(t, r)
	if url != st.URL() {
		t.Errorf("pair printed URL %s, want %s", url, st.URL())
	}
	devices, err := st.Worker().Devices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].ID != id {
		t.Fatalf("the worker's devices are %+v, want only %s", devices, id)
	}
	if devices[0].Name != harness.DesktopHost {
		t.Errorf("the device is named %q, want the host name %q", devices[0].Name, harness.DesktopHost)
	}
	stored := syncState(t, d)
	if !stored.Paired || stored.Pairing.DeviceID != id || stored.Pairing.Token == "" {
		t.Fatalf("stored pairing = %+v, want device %s with a token", stored.Pairing, id)
	}
	wantNoSecrets(t, "pair's output", r.Stdout+r.Stderr, map[string]string{"token": stored.Pairing.Token})
	wantPaired(t, d, id, st.URL(), fp)

	t.Run("pairing again replaces the pairing and requeues the whole state", func(t *testing.T) {
		other := harness.NewSyncStack(t)
		harness.AckAll(t, d.Store())
		r := d.Pair(t, other, setupCode(t, other))
		id2, url2 := wantPairedLine(t, r)
		if id2 == id || url2 != other.URL() {
			t.Errorf("pairing again printed device %s with %s, want a new device with %s", id2, url2, other.URL())
		}
		wantPaired(t, d, id2, other.URL(), other.Worker().Fingerprint())
		s := status(t, d.Path())
		if s["cursor"] != "0" {
			t.Errorf("status: cursor: %q after pairing again, want 0", s["cursor"])
		}
		regs := len(harness.Registers(t, d.Stack))
		if n := len(harness.Outbox(t, d.Store())); n != regs || regs == 0 {
			t.Errorf("%d pending writes after pairing again, want every register (%d)", n, regs)
		}
		if s["pending"] != strconv.Itoa(regs) {
			t.Errorf("status: pending: %q, want %d", s["pending"], regs)
		}
	})
}

// AC-2: pairing with a fingerprint that isn't the worker's exits non-zero naming the mismatch,
// sends nothing (status stays unpaired, the worker sees no Pair), and the same code then pairs
// with the right fingerprint (given in upper case: fingerprints are case-insensitive).
func TestAC2_FingerprintMismatchSendsNothing(t *testing.T) {
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	code := setupCode(t, st)
	sum := sha256.Sum256([]byte("another certificate"))
	wrong := hex.EncodeToString(sum[:])

	r := pair(t, d, "", []string{st.URL()}, wrong, "--code", code)
	wantFailure(t, "pair with another fingerprint", r, "certificate fingerprint mismatch")
	wantUnpaired(t, d)
	if n := st.Calls("Pair"); n != 0 {
		t.Errorf("the worker received %d Pair requests, want none before the fingerprint matches", n)
	}

	fp := st.Worker().Fingerprint()
	id, _ := wantPairedLine(t, pair(t, d, "", []string{st.URL()}, strings.ToUpper(fp), "--code", code))
	wantPaired(t, d, id, st.URL(), fp)
}

// AC-3: an unknown, used or expired code is refused (non-zero exit, "pairing code refused") and
// nothing is stored, and an existing pairing is kept; an invalid device name or a malformed code
// fails with its own message before anything is sent, and the code still pairs afterwards.
func TestAC3_RefusedCode(t *testing.T) {
	refused := func(t *testing.T, st *harness.SyncStack, d *harness.Desktop, code string) {
		t.Helper()
		r := pair(t, d, "", []string{st.URL()}, st.Worker().Fingerprint(), "--code", code)
		wantFailure(t, "pair", r, "pairing code refused")
	}

	t.Run("unknown code", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		d := harness.NewDesktop(t, harness.Now)
		refused(t, st, d, unknownCode(t))
		wantUnpaired(t, d)
	})

	t.Run("used code", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		first, second := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
		code := setupCode(t, st)
		first.Pair(t, st, code)
		refused(t, st, second, code)
		wantUnpaired(t, second)
	})

	t.Run("expired code", func(t *testing.T) {
		clock := harness.NewSettableClock(time.Now())
		st := harness.NewSyncStack(t, syncworker.WithClock(clock))
		first, second := harness.NewDesktop(t, harness.Now), harness.NewDesktop(t, harness.Now)
		first.Pair(t, st, setupCode(t, st))
		code := pairingCode(t, st)
		clock.Set(clock.Now().Add(11 * time.Minute))
		refused(t, st, second, code)
		wantUnpaired(t, second)
	})

	t.Run("an existing pairing is kept", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		d := harness.NewDesktop(t, harness.Now)
		d.Pair(t, st, setupCode(t, st))
		before := syncState(t, d)
		refused(t, st, d, unknownCode(t))
		if after := syncState(t, d); !after.Paired || after.Pairing.DeviceID != before.Pairing.DeviceID || after.Pairing.Token != before.Pairing.Token {
			t.Errorf("after a refused code the pairing is device %s (paired %v), want device %s kept", after.Pairing.DeviceID, after.Paired, before.Pairing.DeviceID)
		}
		wantPaired(t, d, before.Pairing.DeviceID, st.URL(), st.Worker().Fingerprint())
	})

	for _, tc := range []struct {
		name, want string
		args       func(code string) []string
	}{
		{"a name with a control character", "invalid device name", func(code string) []string {
			return []string{"--code", code, "--name", "bad\x07name"}
		}},
		{"a name over 64 characters", "invalid device name", func(code string) []string {
			return []string{"--code", code, "--name", strings.Repeat("n", 65)}
		}},
		{"a malformed code", "invalid code", func(string) []string {
			return []string{"--code", strings.Repeat("A", 65)}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := harness.NewSyncStack(t)
			d := harness.NewDesktop(t, harness.Now)
			code := setupCode(t, st)
			r := pair(t, d, "", []string{st.URL()}, st.Worker().Fingerprint(), tc.args(code)...)
			wantFailure(t, "pair with "+tc.name, r, tc.want)
			if strings.Contains(r.Stderr, "pairing code refused") {
				t.Errorf("pair with %s says the code was refused: %q", tc.name, r.Stderr)
			}
			wantUnpaired(t, d)
			if n := st.Calls("Pair"); n != 0 {
				t.Errorf("the worker received %d Pair requests, want none: the request is validated before dialing", n)
			}
			d.Pair(t, st, code)
		})
	}
}

// AC-4: with no worker listening at any of the given URLs, pair exits non-zero saying the worker
// couldn't be reached, and nothing is stored (an existing pairing is kept).
func TestAC4_UnreachableWorker(t *testing.T) {
	t.Run("unpaired", func(t *testing.T) {
		d := harness.NewDesktop(t, harness.Now)
		sum := sha256.Sum256([]byte("nobody"))
		r := pair(t, d, "", []string{deadURL(t), deadURL(t)}, hex.EncodeToString(sum[:]), "--code", unknownCode(t))
		wantFailure(t, "pair with no worker", r, "worker unreachable")
		wantUnpaired(t, d)
	})

	t.Run("an existing pairing is kept", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		d := harness.NewDesktop(t, harness.Now)
		d.Pair(t, st, setupCode(t, st))
		before := syncState(t, d)
		r := pair(t, d, "", []string{deadURL(t)}, st.Worker().Fingerprint(), "--code", unknownCode(t))
		wantFailure(t, "pair with no worker", r, "worker unreachable")
		if after := syncState(t, d); after.Pairing.DeviceID != before.Pairing.DeviceID || after.Pairing.Token != before.Pairing.Token {
			t.Errorf("after an unreachable worker the pairing is device %s, want device %s kept", after.Pairing.DeviceID, before.Pairing.DeviceID)
		}
		wantPaired(t, d, before.Pairing.DeviceID, st.URL(), st.Worker().Fingerprint())
	})
}

// AC-5: with the worker reachable only at the second of two --urls and no --code, the code is
// read from standard input, pairing succeeds and the printed URL is the second one.
func TestAC5_CodeFromStandardInputSeveralURLs(t *testing.T) {
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	code := setupCode(t, st)
	dead := deadURL(t)

	r := pair(t, d, code+"\n", []string{dead, st.URL()}, st.Worker().Fingerprint())
	id, url := wantPairedLine(t, r)
	if url != st.URL() {
		t.Errorf("pair printed URL %s, want the second one, %s", url, st.URL())
	}
	wantPaired(t, d, id, st.URL(), st.Worker().Fingerprint())
	if urls := syncState(t, d).Pairing.URLs; !slices.Equal(urls, []string{dead, st.URL()}) {
		t.Errorf("stored URLs %v, want both in order: %v", urls, []string{dead, st.URL()})
	}
	wantNoSecrets(t, "pair's output", r.Stdout+r.Stderr, map[string]string{"code": code})
}

// AC-6: unpairing a paired desktop with tasks and pending writes exits 0; status reports unpaired,
// the tasks and pending writes are still there, and the database no longer contains the token.
// Unpairing an unpaired desktop also exits 0.
func TestAC6_Unpair(t *testing.T) {
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	c := d.Stack.Client()
	a := harness.Add(t, c, me, "first", nil)
	b := harness.Add(t, c, me, "second", nil)
	d.Pair(t, st, setupCode(t, st))
	token := syncState(t, d).Pairing.Token
	if token == "" || !dbHolds(t, d.Path(), token) {
		t.Fatalf("fixture: the database doesn't hold the device token after pairing")
	}
	pending := harness.Outbox(t, d.Store())
	if len(pending) == 0 {
		t.Fatal("fixture: no pending writes")
	}

	r := harness.RunSync(t, d.Path(), "", "unpair")
	if r.Code != 0 {
		t.Fatalf("dayplan sync unpair: exit %d, want 0\nstdout: %s\nstderr: %s", r.Code, r.Stdout, r.Stderr)
	}
	wantUnpaired(t, d)
	snap := harness.All(t, c)
	snap.Task(t, a.GetId())
	snap.Task(t, b.GetId())
	if after := harness.Outbox(t, d.Store()); len(after) != len(pending) {
		t.Errorf("%d pending writes after unpairing, want the %d from before", len(after), len(pending))
	}
	if dbHolds(t, d.Path(), token) {
		t.Error("the database still holds the device token after unpairing")
	}

	t.Run("not paired", func(t *testing.T) {
		d := harness.NewDesktop(t, harness.Now)
		if r := harness.RunSync(t, d.Path(), "", "unpair"); r.Code != 0 {
			t.Errorf("dayplan sync unpair when not paired: exit %d, want 0\nstderr: %s", r.Code, r.Stderr)
		}
		wantUnpaired(t, d)
	})
}

// AC-7: with the app not running, status prints the last successful sync time, the last error,
// the pending count, the cursor and the skipped count the last run recorded, and exits 0;
// unpaired, it says so and exits 0.
func TestAC7_StatusWithoutTheApp(t *testing.T) {
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	harness.Add(t, d.Stack.Client(), me, "synced", nil)
	d.Pair(t, st, setupCode(t, st))
	harness.SyncPush(t, rawClient(t, st), taskRecord(newReplicaID(), "title", newReplicaID(), 1, titleValue(t, "sealed")))
	if err := d.SyncOnce(); err != nil {
		t.Fatalf("SyncOnce: %v", err)
	}
	d.Clock.Set(harness.Now.Add(time.Minute))
	st.Proxy().Cut()
	if err := d.SyncOnce(); err == nil {
		t.Fatal("SyncOnce with the worker unreachable returned nil")
	}
	harness.Add(t, d.Stack.Client(), me, "pending", nil)
	d.Stop()

	stored := syncState(t, d).Progress
	_, head := workerRecords(t, st)
	switch {
	case stored.LastSuccess.IsZero(), stored.LastError == "", !stored.LastErrorAt.After(stored.LastSuccess):
		t.Fatalf("fixture: stored progress %+v, want a success, then a later error", stored)
	case stored.Cursor != int64(head) || stored.Skipped != 1: //nolint:gosec // seqs are far below 2^63
		t.Fatalf("fixture: stored cursor %d and %d skipped, want the head %d and 1", stored.Cursor, stored.Skipped, head)
	}

	s := status(t, d.Path())
	last, err := time.Parse(time.RFC3339, s["last sync"])
	if err != nil {
		t.Errorf("status: last sync: %q is not an RFC 3339 time: %v", s["last sync"], err)
	} else if diff := last.Sub(stored.LastSuccess); diff < -time.Second || diff > time.Second {
		t.Errorf("status: last sync: %s, want %s", last, stored.LastSuccess)
	}
	if !strings.Contains(s["last error"], stored.LastError) {
		t.Errorf("status: last error: %q, want it to hold %q", s["last error"], stored.LastError)
	}
	if want := strconv.Itoa(len(harness.Outbox(t, d.Store()))); s["pending"] != want || want == "0" {
		t.Errorf("status: pending: %q, want %s", s["pending"], want)
	}
	if want := strconv.FormatInt(stored.Cursor, 10); s["cursor"] != want {
		t.Errorf("status: cursor: %q, want %s", s["cursor"], want)
	}
	if s["skipped"] != "1" {
		t.Errorf("status: skipped: %q, want 1", s["skipped"])
	}
	if s["state"] != "offline (retrying)" {
		t.Errorf("status: state: %q, want %q (the last error is newer than the last sync)", s["state"], "offline (retrying)")
	}

	t.Run("unpaired", func(t *testing.T) {
		wantUnpaired(t, harness.NewDesktop(t, harness.Now))
	})
}

// AC-24: pairing a desktop whose database was created 0644 (before ADR 0034) makes it 0600 (and
// its -wal and -shm files), and no output of pair, status or unpair, nor any log line of the
// client, holds the device token or the code.
func TestAC24_SecretsAtRestAndInOutput(t *testing.T) {
	st := harness.NewSyncStack(t)
	d := harness.NewDesktop(t, harness.Now)
	task := harness.Add(t, d.Stack.Client(), me, "private", nil)
	files := []string{d.Path(), d.Path() + "-wal", d.Path() + "-shm"}
	for _, f := range files {
		if err := os.Chmod(f, 0o644); err != nil && !errors.Is(err, fs.ErrNotExist) { //nolint:gosec // the pre-ADR-0034 mode under test
			t.Fatal(err)
		}
	}

	code := setupCode(t, st)
	pr := d.Pair(t, st, code)
	for _, f := range files {
		info, err := os.Stat(f)
		if errors.Is(err, fs.ErrNotExist) && f != d.Path() {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("%s has mode %o after pairing, want 600", f, mode)
		}
	}
	token := syncState(t, d).Pairing.Token

	d.Start()
	eventually(t, 10*time.Second, "the worker has the task", func() bool { return workerHas(t, st, d, task.GetId()) })
	d.Stop()
	sr := harness.RunSync(t, d.Path(), "", "status")
	ur := harness.RunSync(t, d.Path(), "", "unpair")
	if sr.Code != 0 || ur.Code != 0 {
		t.Fatalf("status exit %d, unpair exit %d, want 0", sr.Code, ur.Code)
	}
	secrets := map[string]string{"device token": token, "code": code}
	for name, r := range map[string]harness.CommandResult{"pair": pr, "status": sr, "unpair": ur} {
		wantNoSecrets(t, name+"'s output", r.Stdout+r.Stderr, secrets)
	}
	logs := d.Logs()
	if logs == "" {
		t.Fatal("the client logged nothing (sync started and stopped are logged)")
	}
	wantNoSecrets(t, "the client's log", logs, secrets)
}
