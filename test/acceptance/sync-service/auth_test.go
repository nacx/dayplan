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
	"encoding/base32"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-16: Push, Pull, Watch and CreatePairingCode fail UNAUTHENTICATED with no, a malformed, an
// unknown or a revoked token, return nothing and store nothing, even with an invalid body.
func TestAC16_CallsRequireAValidToken(t *testing.T) {
	st := harness.NewSyncStack(t)
	_, valid := st.Register(t, "laptop")
	lost, revoked := st.Register(t, "lost phone")
	if err := st.Worker().Revoke(context.Background(), lost.ID); err != nil {
		t.Fatalf("fixture: Revoke: %v", err)
	}
	for _, tc := range []struct{ name, header string }{
		{"no token", ""},
		{"empty bearer", "Bearer "},
		{"no scheme", valid},
		{"another scheme", "Basic " + valid},
		{"trailing field", "Bearer " + valid + " extra"},
		{"unknown token", "Bearer " + unknownToken(t)},
		{"revoked token", "Bearer " + revoked},
	} {
		t.Run(tc.name, func(t *testing.T) { wantUnauthenticated(t, authClient(st, tc.header)) })
	}
	t.Run("nothing stored", func(t *testing.T) {
		if got, next := harness.SyncPullAll(t, st.Client(valid), 0, 0); len(got) != 0 || next != 0 {
			t.Errorf("Pull(0) = %d records, next_seq %d; want none, 0", len(got), next)
		}
	})
}

// AC-17: a paired device's pairing code lets a new device pair: it gets a device ID and a token
// that authorizes Pull, and the code expires 10 minutes after its creation.
func TestAC17_PairingANewDevice(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	st := harness.NewSyncStack(t, syncworker.WithClock(clock))
	_, token := st.Register(t, "laptop")

	created := harness.SyncCreatePairingCode(t, st.Client(token))
	if got, want := created.GetExpiresAt().AsTime(), harness.Now.Add(10*time.Minute); !got.Equal(want) {
		t.Errorf("expires_at = %s, want %s", got, want)
	}
	if b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(created.GetCode()); err != nil || len(b) != 16 {
		t.Errorf("code %q is not 128 bits in base32 (%d bytes, %v)", created.GetCode(), len(b), err)
	}
	if again := harness.SyncCreatePairingCode(t, st.Client(token)); again.GetCode() == created.GetCode() {
		t.Errorf("two pairing codes are equal: %q", again.GetCode())
	}

	paired := harness.SyncPair(t, st.Client(""), created.GetCode(), "phone")
	if paired.GetDeviceId() == "" {
		t.Errorf("Pair returned no device ID")
	}
	if b, err := base64.RawURLEncoding.DecodeString(paired.GetDeviceToken()); err != nil || len(b) != 32 {
		t.Errorf("device token is not 256 bits in base64url (%d bytes, %v)", len(b), err)
	}
	harness.SyncPull(t, st.Client(paired.GetDeviceToken()), 0, 0)

	devices, err := st.Worker().Devices(context.Background())
	if err != nil {
		t.Fatalf("Devices: %v", err)
	}
	if !slices.ContainsFunc(devices, func(d syncworker.Device) bool {
		return d.ID == paired.GetDeviceId() && d.Name == "phone"
	}) {
		t.Errorf("Devices = %v, want the paired phone %s", devices, paired.GetDeviceId())
	}
}

// AC-18: a pairing code used twice, used after 10 minutes, or unknown fails Pair with
// PERMISSION_DENIED and the same message in every case.
func TestAC18_PairingCodesAreSingleUseAndExpire(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	st := harness.NewSyncStack(t, syncworker.WithClock(clock))
	_, token := st.Register(t, "laptop")
	laptop, anon := st.Client(token), st.Client("")

	used := harness.SyncCreatePairingCode(t, laptop).GetCode()
	harness.SyncPair(t, anon, used, "phone")
	expiring := harness.SyncCreatePairingCode(t, laptop).GetCode()
	inTime := harness.SyncCreatePairingCode(t, laptop).GetCode()

	msgs := map[string]string{"used twice": wantRefused(t, "second use", anon, used)}
	clock.Set(harness.Now.Add(10*time.Minute - time.Second))
	harness.SyncPair(t, anon, inTime, "tablet")
	clock.Set(harness.Now.Add(10*time.Minute + time.Second))
	msgs["expired"] = wantRefused(t, "after 10 minutes", anon, expiring)
	msgs["unknown"] = wantRefused(t, "unknown code", anon, unknownCode(t))

	if msgs["used twice"] != msgs["expired"] || msgs["expired"] != msgs["unknown"] {
		t.Errorf("refusal messages differ: %q", msgs)
	}
}

// AC-19: creating a sixth outstanding code invalidates the oldest; the other five still pair.
func TestAC19_AtMostFiveOutstandingCodes(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	st := harness.NewSyncStack(t, syncworker.WithClock(clock))
	_, token := st.Register(t, "laptop")
	laptop, anon := st.Client(token), st.Client("")

	var codes []string
	for i := range syncworker.MaxPairingCodes + 1 {
		clock.Set(harness.Now.Add(time.Duration(i) * time.Second))
		codes = append(codes, harness.SyncCreatePairingCode(t, laptop).GetCode())
	}
	evicted := wantRefused(t, "the oldest code", anon, codes[0])
	if unknown := wantRefused(t, "an unknown code", anon, unknownCode(t)); evicted != unknown {
		t.Errorf("evicted code message %q, want the same as an unknown code's %q", evicted, unknown)
	}
	for i, code := range codes[1:] {
		harness.SyncPair(t, anon, code, "device "+string(rune('A'+i)))
	}
}

// AC-20: Pair with an empty, blank, control-character or over-64-character name fails
// INVALID_ARGUMENT and keeps the code.
func TestAC20_PairValidatesTheDeviceName(t *testing.T) {
	st := harness.NewSyncStack(t)
	_, token := st.Register(t, "laptop")
	anon := st.Client("")
	code := harness.SyncCreatePairingCode(t, st.Client(token)).GetCode()

	for _, tc := range []struct{ name, deviceName string }{
		{"empty", ""},
		{"blank", "   "},
		{"blank with tabs", "\t \t"},
		{"NUL", "pho\x00ne"},
		{"newline", "phone\nINFO forged"},
		{"bell", "phone\a"},
		{"DEL", "phone\x7f"},
		{"C1 control", "phone\u0085"},
		{"65 ASCII characters", strings.Repeat("a", 65)},
		{"65 characters", strings.Repeat("é", 65)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := anon.Pair(context.Background(), connect.NewRequest(&syncv1.PairRequest{Code: code, DeviceName: tc.deviceName}))
			harness.WantCode(t, "Pair", err, connect.CodeInvalidArgument)
		})
	}

	// The code was kept, and 64 characters (128 bytes) are a valid name.
	name := strings.Repeat("é", syncworker.MaxDeviceNameLen)
	paired := harness.SyncPair(t, anon, code, name)
	harness.SyncPull(t, st.Client(paired.GetDeviceToken()), 0, 0)
}

// AC-21: neither device tokens nor pairing codes (outstanding, used or the setup code) appear in
// the worker's files, raw or encoded.
func TestAC21_SecretsAreStoredOnlyAsHashes(t *testing.T) {
	scan := func(t *testing.T, dir string, secrets map[string]string) {
		t.Helper()
		for path, content := range dataFiles(t, dir) {
			wantNoSecrets(t, path, content, secrets)
		}
	}
	t.Run("tokens and pairing codes", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		_, local := st.Register(t, "laptop")
		laptop := st.Client(local)
		used := harness.SyncCreatePairingCode(t, laptop).GetCode()
		paired := harness.SyncPair(t, st.Client(""), used, "phone")
		outstanding := harness.SyncCreatePairingCode(t, laptop).GetCode()
		harness.SyncPush(t, laptop, rec("t1", "title", wall, 0, "replica-a", "v"))
		secrets := map[string]string{
			"registered device's token": local,
			"paired device's token":     paired.GetDeviceToken(),
			"used pairing code":         used,
			"outstanding pairing code":  outstanding,
		}
		scan(t, st.Dir(), secrets)
		st.Restart(t)
		scan(t, st.Dir(), secrets)
	})
	t.Run("setup code", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		code, err := st.Worker().SetupCode(context.Background())
		if err != nil {
			t.Fatalf("SetupCode: %v", err)
		}
		scan(t, st.Dir(), map[string]string{"setup code": code})
	})
}

// AC-22: a revoked device's token fails every call, its open Watch ends UNAUTHENTICATED within
// 30 s, the other device keeps working, and listing devices no longer shows it; revoked through
// the Go API or `dayplan-sync revoke` on the running worker's data directory.
func TestAC22_Revocation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		revoke func(t *testing.T, st *harness.SyncStack, id string)
	}{
		{"Go API", func(t *testing.T, st *harness.SyncStack, id string) {
			if err := st.Worker().Revoke(context.Background(), id); err != nil {
				t.Fatalf("Revoke: %v", err)
			}
		}},
		{"dayplan-sync revoke", func(t *testing.T, st *harness.SyncStack, id string) {
			if out, errOut, code := runCLI(t, isolated(t), "revoke", "--data", st.Dir(), id); code != 0 {
				t.Fatalf("dayplan-sync revoke exited %d\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := harness.NewSyncStack(t, syncworker.WithHeartbeat(heartbeat))
			kept, tokKept := st.Register(t, "laptop")
			lost, tokLost := st.Register(t, "phone")
			laptop, phone := st.Client(tokKept), st.Client(tokLost)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			lostWatch := harness.SyncWatch(ctx, t, phone)
			harness.SyncRecv(t, lostWatch)
			keptWatch := harness.SyncWatch(ctx, t, laptop)
			harness.SyncRecv(t, keptWatch)

			tc.revoke(t, st, lost.ID)

			harness.WantCode(t, "the revoked device's open Watch", harness.SyncWatchEnd(lostWatch), connect.CodeUnauthenticated)
			wantUnauthenticated(t, phone)

			head := harness.SyncPush(t, laptop, rec("t1", "title", wall, 0, "replica-a", "v"))
			harness.SyncPull(t, laptop, 0, 0)
			harness.SyncCreatePairingCode(t, laptop)
			recvUntil(t, keptWatch, func(m *syncv1.WatchResponse) bool { return m.GetHeadSeq() == head })

			devices, err := st.Worker().Devices(context.Background())
			if err != nil {
				t.Fatalf("Devices: %v", err)
			}
			ids := make([]string, len(devices))
			for i, d := range devices {
				ids[i] = d.ID
			}
			if !slices.Equal(ids, []string{kept.ID}) {
				t.Errorf("Devices = %v, want only %s", ids, kept.ID)
			}
			if tc.name == "dayplan-sync revoke" {
				out, _, code := runCLI(t, isolated(t), "devices", "--data", st.Dir())
				if code != 0 || strings.Contains(out, lost.ID) || !strings.Contains(out, kept.ID) {
					t.Errorf("dayplan-sync devices (exit %d) = %q, want %s and not %s", code, out, kept.ID, lost.ID)
				}
			}
		})
	}

	t.Run("unknown device", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		d, _ := st.Register(t, "laptop")
		if err := st.Worker().Revoke(context.Background(), d.ID); err != nil {
			t.Fatalf("Revoke: %v", err)
		}
		for _, id := range []string{d.ID, "00000000-0000-4000-8000-000000000000"} {
			if err := st.Worker().Revoke(context.Background(), id); !errors.Is(err, syncworker.ErrNotFound) {
				t.Errorf("Revoke(%s) = %v, want ErrNotFound", id, err)
			}
		}
	})
}

// AC-23: a device registered locally through the Go API (hub mode, no code) gets an ID and a token
// that authorizes every call.
func TestAC23_HubModeLocalRegistration(t *testing.T) {
	st := harness.NewSyncStack(t)
	d, token := st.Register(t, "Mac")
	if d.ID == "" || d.Name != "Mac" || token == "" {
		t.Fatalf("RegisterDevice = %+v, token %q; want an ID, the name and a token", d, token)
	}
	c := st.Client(token)

	t.Run("listed", func(t *testing.T) {
		devices, err := st.Worker().Devices(context.Background())
		if err != nil {
			t.Fatalf("Devices: %v", err)
		}
		if len(devices) != 1 || devices[0].ID != d.ID || devices[0].Name != "Mac" {
			t.Errorf("Devices = %+v, want only %+v", devices, d)
		}
	})
	t.Run("Push", func(t *testing.T) { harness.SyncPush(t, c, rec("t1", "title", wall, 0, "replica-a", "v")) })
	t.Run("Pull", func(t *testing.T) { harness.SyncPull(t, c, 0, 0) })
	t.Run("Watch", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		harness.SyncRecv(t, harness.SyncWatch(ctx, t, c))
	})
	t.Run("CreatePairingCode", func(t *testing.T) { harness.SyncCreatePairingCode(t, c) })
}
