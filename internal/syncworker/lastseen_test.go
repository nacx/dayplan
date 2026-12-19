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
	"database/sql"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/sqlitedb"
	"github.com/nacx/dayplan/internal/testutil"
)

// lastSeen returns the device's LastSeen as Devices lists it.
func lastSeen(t *testing.T, w *Worker, id string) time.Time {
	t.Helper()
	ds, err := w.Devices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if d.ID == id {
			return d.LastSeen
		}
	}
	t.Fatalf("device %s not listed", id)
	return time.Time{}
}

// call sends an authenticated (or not, token "") Pull through requireToken.
func call(w *Worker, token string) {
	h := w.requireToken(http.NotFoundHandler(), http.NotFoundHandler())
	req := httptest.NewRequest(http.MethodPost, syncv1connect.SyncServicePullProcedure, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	h.ServeHTTP(httptest.NewRecorder(), req)
}

func TestLastSeenIsWrittenAtMostOnceAMinute(t *testing.T) {
	start := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	clock := testutil.NewSettable(start)
	w := openWorker(t, t.TempDir(), WithClock(clock))
	d, token, err := w.RegisterDevice(context.Background(), "phone")
	if err != nil {
		t.Fatal(err)
	}
	if got := lastSeen(t, w, d.ID); !got.IsZero() {
		t.Fatalf("a new device was seen at %v", got)
	}
	call(w, "") // unauthenticated: never recorded
	call(w, strings.Repeat("A", 43))
	if got := lastSeen(t, w, d.ID); !got.IsZero() {
		t.Fatalf("an unauthenticated call recorded %v", got)
	}
	call(w, token)
	if got := lastSeen(t, w, d.ID); !got.Equal(start) {
		t.Fatalf("last seen %v, want %v", got, start)
	}
	clock.Set(start.Add(59 * time.Second))
	call(w, token)
	if got := lastSeen(t, w, d.ID); !got.Equal(start) {
		t.Fatalf("written again within a minute: %v", got)
	}
	later := start.Add(LastSeenResolution)
	clock.Set(later)
	call(w, token)
	if got := lastSeen(t, w, d.ID); !got.Equal(later) {
		t.Fatalf("last seen %v, want %v", got, later)
	}
}

func TestWorkerIDIsStable(t *testing.T) {
	dir := t.TempDir()
	w := openWorker(t, dir)
	id := w.ID()
	if len(id) != 36 {
		t.Fatalf("worker ID %q is not a UUID", id)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if again := openWorker(t, dir).ID(); again != id {
		t.Fatalf("worker ID changed on reopen: %q → %q", id, again)
	}
	if other := openWorker(t, t.TempDir()).ID(); other == id {
		t.Fatal("two workers share an ID")
	}
}

// A worker created before migration 0002 keeps its devices, gets an ID, and lists them as never
// seen.
func TestMigration0002OverExistingDevices(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sqlitedb.Open(ctx, filepath.Join(dir, "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlitedb.MigrateTo(ctx, db, sub, steps, 1); err != nil {
		t.Fatal(err)
	}
	if err := sqlitedb.InTx(ctx, db, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO devices (id, name, token_hash, paired_at) VALUES ('d1', 'old', x'00', 1000)")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	w := openWorker(t, dir)
	if w.ID() == "" {
		t.Fatal("no worker ID after the migration")
	}
	ds, err := w.Devices(ctx)
	if err != nil || len(ds) != 1 || ds[0].Name != "old" || !ds[0].LastSeen.IsZero() {
		t.Fatalf("devices after the migration: %+v, %v", ds, err)
	}
}
