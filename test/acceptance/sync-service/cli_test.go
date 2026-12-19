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

package syncservice_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

var hexFingerprint = regexp.MustCompile(`^[0-9a-f]{64}$`)

// AC-24: a fresh standalone worker prints a setup code that pairs a first device (as printed,
// lowercase or without hyphens); an earlier or replaced setup code is refused; once a device is
// registered a restart prints no setup code and `setup-code` exits non-zero.
func TestAC24_StandaloneSetupCode(t *testing.T) {
	lower := strings.ToLower
	bare := func(s string) string { return strings.ReplaceAll(s, "-", "") }
	for _, tc := range []struct {
		name  string
		typed func(string) string
	}{
		{"as printed", func(s string) string { return s }},
		{"lowercase", lower},
		{"without hyphens", bare},
		{"lowercase without hyphens", func(s string) string { return lower(bare(s)) }},
	} {
		t.Run("pairs "+tc.name, func(t *testing.T) {
			s := startCLI(t, isolated(t), "--data", t.TempDir())
			code := s.setupCode(t)
			wantSetupCodeFormat(t, code)
			paired := harness.SyncPair(t, s.client(""), tc.typed(code), "laptop")
			harness.SyncPull(t, s.client(paired.GetDeviceToken()), 0, 0)
		})
	}

	t.Run("only the latest code pairs, and none once registered", func(t *testing.T) {
		env, dir := isolated(t), t.TempDir()
		first := startCLI(t, env, "--data", dir)
		earlier := first.setupCode(t)
		first.stop(t)

		s := startCLI(t, env, "--data", dir)
		printed := s.setupCode(t)
		if printed == earlier {
			t.Errorf("a restart printed the same setup code %q", printed)
		}
		wantRefused(t, "the code printed by the earlier start", s.client(""), earlier)

		out, errOut, exit := runCLI(t, env, "setup-code", "--data", dir)
		// The setup code is on its own line; a setup link may follow it (mac-hub-pairing).
		m := setupLine.FindStringSubmatch(out)
		if exit != 0 || m == nil {
			t.Fatalf("dayplan-sync setup-code exited %d\nstdout:\n%s\nstderr:\n%s", exit, out, errOut)
		}
		reissued := m[1]
		wantSetupCodeFormat(t, reissued)
		wantRefused(t, "the code replaced by setup-code", s.client(""), printed)

		paired := harness.SyncPair(t, s.client(""), lower(bare(reissued)), "laptop")
		wantRefused(t, "the setup code once used", s.client(""), reissued)
		s.stop(t)

		s = startCLI(t, env, "--data", dir)
		harness.SyncPull(t, s.client(paired.GetDeviceToken()), 0, 0)
		if out, _, exit := runCLI(t, env, "setup-code", "--data", dir); exit == 0 {
			t.Errorf("dayplan-sync setup-code with a registered device exited 0, printing %q", out)
		}
		wantRefused(t, "the setup code after a restart", s.client(""), reissued)
		if stdout, _ := s.stop(t); strings.Contains(stdout, "setup code") {
			t.Errorf("a registered worker printed a setup code:\n%s", stdout)
		}
	})
}

// AC-25: when a standalone worker's only device is revoked, the next start prints a new setup
// code that pairs.
func TestAC25_BackToUnregistered(t *testing.T) {
	env, dir := isolated(t), t.TempDir()
	s := startCLI(t, env, "--data", dir)
	first := harness.SyncPair(t, s.client(""), s.setupCode(t), "laptop")
	if out, errOut, exit := runCLI(t, env, "revoke", "--data", dir, first.GetDeviceId()); exit != 0 {
		t.Fatalf("dayplan-sync revoke exited %d\nstdout:\n%s\nstderr:\n%s", exit, out, errOut)
	}
	s.stop(t)

	s = startCLI(t, env, "--data", dir)
	again := harness.SyncPair(t, s.client(""), s.setupCode(t), "new laptop")
	harness.SyncPull(t, s.client(again.GetDeviceToken()), 0, 0)
	_, err := s.client(first.GetDeviceToken()).Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{}))
	harness.WantCode(t, "Pull with the revoked token", err, connect.CodeUnauthenticated)
}

// AC-26: the worker serves HTTPS only with a self-signed certificate whose fingerprint (hex
// SHA-256 of the DER) it prints; a client pinning it completes calls over HTTP/2 and HTTP/1.1,
// and the fingerprint survives a restart and matches `dayplan-sync fingerprint`.
func TestAC26_TLSWithAPinnedPersistentCertificate(t *testing.T) {
	env, dir := isolated(t), t.TempDir()
	s := startCLI(t, env, "--data", dir)
	fp := s.Fingerprint
	if !hexFingerprint.MatchString(fp) {
		t.Fatalf("printed fingerprint %q is not lowercase hex SHA-256", fp)
	}

	conn, err := tls.Dial("tcp", s.Addr, &tls.Config{InsecureSkipVerify: true}) //nolint:gosec // inspecting the served certificate
	if err != nil {
		t.Fatalf("TLS dial: %v", err)
	}
	cert := conn.ConnectionState().PeerCertificates[0]
	_ = conn.Close()
	if sum := sha256.Sum256(cert.Raw); hex.EncodeToString(sum[:]) != fp {
		t.Errorf("served certificate's SHA-256 = %x, want the printed %s", sum, fp)
	}
	if key, ok := cert.PublicKey.(*ecdsa.PublicKey); !ok || key.Curve != elliptic.P256() {
		t.Errorf("certificate key is %T, want ECDSA P-256", cert.PublicKey)
	}
	if cert.NotAfter.Before(time.Now().AddDate(10, 0, -2)) {
		t.Errorf("certificate valid until %s, want 10 years", cert.NotAfter)
	}

	paired := harness.SyncPair(t, s.client(""), s.setupCode(t), "laptop")
	token := paired.GetDeviceToken()
	harness.SyncPull(t, s.client(token), 0, 0)

	for _, tc := range []struct {
		name  string
		http2 bool
	}{{"HTTP/2", true}, {"HTTP/1.1", false}} {
		t.Run(tc.name, func(t *testing.T) {
			hc := harness.PinnedHTTPClient(fp)
			tr := hc.Transport.(interface{ Unwrap() http.RoundTripper }).Unwrap().(*http.Transport)
			if !tc.http2 {
				tr.ForceAttemptHTTP2 = false
				tr.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
			}
			req, _ := http.NewRequest(http.MethodPost, "https://"+s.Addr+syncv1connect.SyncServicePullProcedure, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			res, err := hc.Do(req)
			if err != nil {
				t.Fatalf("Pull over %s: %v", tc.name, err)
			}
			_ = res.Body.Close()
			if res.StatusCode != http.StatusOK || (res.ProtoMajor == 2) != tc.http2 {
				t.Errorf("Pull over %s: status %d, protocol %s", tc.name, res.StatusCode, res.Proto)
			}
		})
	}

	t.Run("another pin is refused", func(t *testing.T) {
		other := harness.SyncClient("https://"+s.Addr, strings.Repeat("0", 64), token)
		if _, err := other.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{})); err == nil {
			t.Errorf("a client pinning another fingerprint completed a call")
		}
	})

	t.Run("no plain HTTP", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, "http://"+s.Addr+syncv1connect.SyncServicePullProcedure, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return
		}
		_ = res.Body.Close()
		if ct := res.Header.Get("Content-Type"); res.StatusCode == http.StatusOK || strings.HasPrefix(ct, "application/") {
			t.Errorf("plain HTTP got a Connect response: status %d, content type %q", res.StatusCode, ct)
		}
	})

	s.stop(t)
	s = startCLI(t, env, "--data", dir)
	if s.Fingerprint != fp {
		t.Errorf("fingerprint after restart = %s, want %s", s.Fingerprint, fp)
	}
	harness.SyncPull(t, s.client(token), 0, 0)
	out, errOut, exit := runCLI(t, env, "fingerprint", "--data", dir)
	if exit != 0 || strings.TrimSpace(out) != fp {
		t.Errorf("dayplan-sync fingerprint exited %d, printed %q (stderr %q), want %s", exit, out, errOut, fp)
	}
}

// AC-28: with no flags the worker uses $XDG_DATA_HOME/dayplan-sync, else
// ~/.local/share/dayplan-sync, creates it 0700 with 0600 files, and logs the address, data
// directory and fingerprint; --help shows the :7443 default listen address.
func TestAC28_StandaloneCLIDefaultsAndFiles(t *testing.T) {
	check := func(t *testing.T, env []string, want string) {
		t.Helper()
		s := startCLI(t, env) // no --data
		if s.Data != want {
			t.Errorf("data directory = %q, want %q", s.Data, want)
		}
		if !hexFingerprint.MatchString(s.Fingerprint) || !strings.HasPrefix(s.Addr, "127.0.0.1:") {
			t.Errorf("start-up line has addr %q, fingerprint %q", s.Addr, s.Fingerprint)
		}
		paired := harness.SyncPair(t, s.client(""), s.setupCode(t), "laptop")
		harness.SyncPush(t, s.client(paired.GetDeviceToken()), rec("t1", "title", wall, 0, "replica-a", "v"))
		wantModes(t, want)
		s.stop(t)
		wantModes(t, want)
	}
	t.Run("XDG_DATA_HOME", func(t *testing.T) {
		xdg := t.TempDir()
		check(t, cliEnv(t.TempDir(), xdg), filepath.Join(xdg, "dayplan-sync"))
	})
	t.Run("HOME", func(t *testing.T) {
		home := t.TempDir()
		check(t, cliEnv(home, ""), filepath.Join(home, ".local", "share", "dayplan-sync"))
	})
	t.Run("--help shows :7443", func(t *testing.T) {
		out, errOut, _ := runCLI(t, isolated(t), "--help")
		if !strings.Contains(out+errOut, ":7443") {
			t.Errorf("dayplan-sync --help doesn't show :7443:\n%s%s", out, errOut)
		}
	})
}

// wantModes checks that dir is 0700 and every file in it 0600.
func wantModes(t *testing.T, dir string) {
	t.Helper()
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("data directory: %v", err)
	}
	if fi.Mode().Perm() != 0o700 {
		t.Errorf("%s mode = %o, want 700", dir, fi.Mode().Perm())
	}
	for path := range dataFiles(t, dir) {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("%s mode = %o, want 600", path, fi.Mode().Perm())
		}
	}
}

// AC-29: `dayplan-sync devices` lists the paired devices' ID, name and pairing time while the
// server runs; `dayplan-sync revoke <unknown id>` exits non-zero.
func TestAC29_DevicesListsPairedDevices(t *testing.T) {
	env, dir := isolated(t), t.TempDir()
	before := time.Now().Truncate(time.Second)
	s := startCLI(t, env, "--data", dir)
	laptop := harness.SyncPair(t, s.client(""), s.setupCode(t), "laptop")
	code := harness.SyncCreatePairingCode(t, s.client(laptop.GetDeviceToken())).GetCode()
	phone := harness.SyncPair(t, s.client(""), code, "phone")
	after := time.Now().Add(time.Second)

	out, errOut, exit := runCLI(t, env, "devices", "--data", dir)
	if exit != 0 {
		t.Fatalf("dayplan-sync devices exited %d\nstdout:\n%s\nstderr:\n%s", exit, out, errOut)
	}
	listed := map[string][]string{}
	for line := range strings.Lines(out) {
		fields := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
		listed[fields[0]] = fields
	}
	for _, want := range []struct {
		id, name string
	}{{laptop.GetDeviceId(), "laptop"}, {phone.GetDeviceId(), "phone"}} {
		fields, ok := listed[want.id]
		if !ok {
			t.Errorf("devices doesn't list %s (%s):\n%s", want.id, want.name, out)
			continue
		}
		// mac-hub-pairing (ADR 0036) added the last seen time as a 4th field.
		if len(fields) != 4 || fields[1] != want.name {
			t.Errorf("devices line for %s = %q, want ID, %q, pairing time and last seen, tab-separated", want.id, fields, want.name)
			continue
		}
		at, err := time.Parse(time.RFC3339, fields[2])
		if err != nil || at.Before(before) || at.After(after) {
			t.Errorf("pairing time %q of %s (%v), want between %s and %s", fields[2], want.name, err, before, after)
		}
	}

	if out, _, exit := runCLI(t, env, "revoke", "--data", dir, "00000000-0000-4000-8000-000000000000"); exit == 0 {
		t.Errorf("dayplan-sync revoke of an unknown ID exited 0, printing %q", out)
	}
}

// setupLinkLine is the setup link dayplan-sync prints beside the setup code.
var setupLinkLine = regexp.MustCompile(`(?m)^setup link: \S+\s*$`)

// AC-30: a run that registers, pairs, pushes, pulls and revokes logs the start-up line, the
// pairing and the revocation, and never a token, a pairing code (but the printed setup code) or a
// record value.
func TestAC30_LogsNeverHoldSecrets(t *testing.T) {
	value := "record value " + unknownToken(t)
	t.Run("dayplan-sync", func(t *testing.T) {
		env, dir := isolated(t), t.TempDir()
		s := startCLI(t, env, "--data", dir, "--debug")
		setup := s.setupCode(t)
		laptop := harness.SyncPair(t, s.client(""), setup, "laptop")
		lc := s.client(laptop.GetDeviceToken())
		code := harness.SyncCreatePairingCode(t, lc).GetCode()
		phone := harness.SyncPair(t, s.client(""), code, "phone")
		wrong := unknownCode(t)
		wantRefused(t, "an unknown code", s.client(""), wrong)
		harness.SyncPush(t, lc, rec("t1", "title", wall, 0, "replica-a", value))
		harness.SyncPull(t, s.client(phone.GetDeviceToken()), 0, 0)
		revOut, revErr, exit := runCLI(t, env, "revoke", "--data", dir, phone.GetDeviceId())
		if exit != 0 {
			t.Fatalf("dayplan-sync revoke exited %d\nstdout:\n%s\nstderr:\n%s", exit, revOut, revErr)
		}
		_, err := s.client(phone.GetDeviceToken()).Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{}))
		harness.WantCode(t, "Pull with the revoked token", err, connect.CodeUnauthenticated)
		stdout, stderr := s.stop(t)

		if !strings.Contains(s.StartLine, s.Addr) || !strings.Contains(s.StartLine, dir) || !strings.Contains(s.StartLine, s.Fingerprint) {
			t.Errorf("start-up line = %q, want the address, %s and the fingerprint", s.StartLine, dir)
		}
		all := stdout + stderr + revOut + revErr
		wantEvents(t, all, phone.GetDeviceId())
		// The setup link carries the setup code too (mac-hub-pairing, ADR 0036): both lines are
		// where it is meant to be printed.
		rest := setupLinkLine.ReplaceAllString(setupLine.ReplaceAllString(stdout, ""), "") + stderr + revOut + revErr
		wantNoSecrets(t, "the log", rest, map[string]string{
			"setup code (outside its line)": setup,
			"laptop's token":                laptop.GetDeviceToken(),
			"phone's token":                 phone.GetDeviceToken(),
			"pairing code":                  code,
			"refused code":                  wrong,
		})
		wantNoValue(t, all, value)
	})

	t.Run("hub mode", func(t *testing.T) {
		var buf harness.LogBuffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		st := harness.NewSyncStack(t, syncworker.WithLogger(logger), syncworker.WithHeartbeat(heartbeat))
		_, tokLaptop := st.Register(t, "laptop")
		lc := st.Client(tokLaptop)
		code := harness.SyncCreatePairingCode(t, lc).GetCode()
		phone := harness.SyncPair(t, st.Client(""), code, "phone")
		wrong := unknownCode(t)
		wantRefused(t, "an unknown code", st.Client(""), wrong)
		harness.SyncPush(t, lc, rec("t1", "title", wall, 0, "replica-a", value))
		harness.SyncPull(t, st.Client(phone.GetDeviceToken()), 0, 0)
		if err := st.Worker().Revoke(context.Background(), phone.GetDeviceId()); err != nil {
			t.Fatalf("Revoke: %v", err)
		}
		_, err := st.Client(phone.GetDeviceToken()).Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{}))
		harness.WantCode(t, "Pull with the revoked token", err, connect.CodeUnauthenticated)

		log := buf.String()
		wantEvents(t, log, phone.GetDeviceId())
		wantNoSecrets(t, "the log", log, map[string]string{
			"laptop's token": tokLaptop,
			"phone's token":  phone.GetDeviceToken(),
			"pairing code":   code,
			"refused code":   wrong,
		})
		wantNoValue(t, log, value)
	})
}

// wantEvents checks that log has the phone's pairing (its ID and name) and its revocation.
func wantEvents(t *testing.T, log, phoneID string) {
	t.Helper()
	var paired, revoked bool
	for line := range strings.Lines(log) {
		lower := strings.ToLower(line)
		paired = paired || (strings.Contains(line, phoneID) && strings.Contains(line, "phone") && strings.Contains(lower, "pair"))
		revoked = revoked || (strings.Contains(line, phoneID) && strings.Contains(lower, "revok"))
	}
	if !paired {
		t.Errorf("no pairing event for %s in the log:\n%s", phoneID, log)
	}
	if !revoked {
		t.Errorf("no revocation event for %s in the log:\n%s", phoneID, log)
	}
}

// wantNoValue checks that log holds the record value in no form.
func wantNoValue(t *testing.T, log, value string) {
	t.Helper()
	for _, f := range []string{value, fmt.Sprintf("%x", value)} {
		if strings.Contains(log, f) {
			t.Errorf("the log holds the record value (as %q)", f)
		}
	}
	wantNoSecrets(t, "the log", log, map[string]string{"record value": strings.TrimPrefix(value, "record value ")})
}
