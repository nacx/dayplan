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

package syncworker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
)

func openWorker(t *testing.T, dir string, opts ...Option) *Worker {
	t.Helper()
	w, err := Open(context.Background(), dir, opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func TestValidDeviceName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		ok   bool
	}{
		{"plain", "Pixel 9", true},
		{"unicode", "Ignasi’s Mac — 🍎", true},
		{"64 code points", strings.Repeat("é", 64), true},
		{"empty", "", false},
		{"blank", "   ", false},
		{"65 code points", strings.Repeat("é", 65), false},
		{"newline", "laptop\nfake row", false},
		{"tab", "a\tb", false},
		{"C1 control", "a\u0085b", false},
		{"invalid UTF-8", "a\xffb", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validDeviceName(tt.in)
			if (err == nil) != tt.ok {
				t.Fatalf("validDeviceName(%q) = %v, want ok %v", tt.in, err, tt.ok)
			}
			if err != nil && !errors.Is(err, ErrInvalid) {
				t.Fatalf("error %v does not wrap ErrInvalid", err)
			}
		})
	}
}

func TestCertificatePersistsWithPrivateFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	w := openWorker(t, dir)
	fp := w.Fingerprint()
	if len(fp) != 64 || strings.ToLower(fp) != fp {
		t.Fatalf("fingerprint %q is not lowercase hex SHA-256", fp)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if again := openWorker(t, dir).Fingerprint(); again != fp {
		t.Fatalf("fingerprint after reopen = %s, want %s", again, fp)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o700 {
		t.Errorf("data dir mode = %o, want 700", mode)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("%s mode = %o, want 600", e.Name(), mode)
		}
	}
}

func TestRequireToken(t *testing.T) {
	ctx := context.Background()
	w := openWorker(t, t.TempDir())
	_, token, err := w.RegisterDevice(ctx, "hub")
	if err != nil {
		t.Fatal(err)
	}
	gone, goneToken, err := w.RegisterDevice(ctx, "lost phone")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Revoke(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	reached := false
	reach := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true })
	h := w.requireToken(reach, reach)
	tests := []struct {
		name, path, auth string
		pass             bool
	}{
		{"valid token", syncv1connect.SyncServicePullProcedure, "Bearer " + token, true},
		{"no header", syncv1connect.SyncServicePullProcedure, "", false},
		{"not bearer", syncv1connect.SyncServicePullProcedure, "Basic " + token, false},
		{"malformed", syncv1connect.SyncServicePullProcedure, "Bearer not-a-token", false},
		{"unknown", syncv1connect.SyncServicePullProcedure, "Bearer " + strings.Repeat("A", 43), false},
		{"revoked", syncv1connect.SyncServiceWatchProcedure, "Bearer " + goneToken, false},
		{"pair needs none", syncv1connect.SyncServicePairProcedure, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reached = false
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if reached != tt.pass {
				t.Fatalf("handler reached = %v, want %v", reached, tt.pass)
			}
			if !tt.pass && rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401 (%s)", rec.Code, rec.Body)
			}
		})
	}
	if err := w.Revoke(ctx, gone.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Revoke() = %v, want ErrNotFound", err)
	}
	if code := connect.CodeOf(w.toConnectError(ErrPairingRefused)); code != connect.CodePermissionDenied {
		t.Fatalf("ErrPairingRefused maps to %v", code)
	}
}
