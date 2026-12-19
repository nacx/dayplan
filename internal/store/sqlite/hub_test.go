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

package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

var (
	testKey = bytes.Repeat([]byte{9}, core.KeyLen)
	testHub = core.HubConfig{Enabled: true, Port: 7443, Addresses: []string{"studio.tail1234.ts.net"}}
	// selfPairing is the hub's own pairing: its loopback URL and the sync key.
	selfPairing = core.Pairing{
		DeviceID: "44444444-4444-4444-8444-444444444444", Token: "self-token", Fingerprint: strings.Repeat("ef", 32),
		URLs: []string{"https://127.0.0.1:7443"}, Key: testKey,
	}
)

func hubConfig(t *testing.T, s *Store) core.HubConfig {
	t.Helper()
	cfg, err := s.HubConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestBecomeHubStoresTheHubAndItsPairing(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	if cfg := hubConfig(t, s); cfg.Enabled {
		t.Fatalf("a new store is a hub: %+v", cfg)
	}
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	ackAll(t, s)
	if err := s.BecomeHub(ctx, testHub, selfPairing); err != nil {
		t.Fatal(err)
	}
	if cfg := hubConfig(t, s); !reflect.DeepEqual(cfg, testHub) {
		t.Fatalf("HubConfig = %+v, want %+v", cfg, testHub)
	}
	if st := syncState(t, s); !reflect.DeepEqual(st.Pairing, stored(selfPairing)) {
		t.Fatalf("pairing = %+v, want %+v", st.Pairing, stored(selfPairing))
	}
	if n, err := s.PendingWrites(ctx); err != nil || n == 0 {
		t.Fatalf("becoming the hub re-enqueued nothing (%d, %v)", n, err)
	}
	// Restarting keeps it all.
	if err := s.BecomeHub(ctx, testHub, selfPairing); !errors.Is(err, core.ErrPrecondition) {
		t.Fatalf("BecomeHub again = %v, want ErrPrecondition", err)
	}
}

func TestBecomeHubRefusedWhilePaired(t *testing.T) {
	s, _, _ := openSync(t)
	pair(t, s, testPairing)
	if err := s.BecomeHub(context.Background(), testHub, selfPairing); !errors.Is(err, core.ErrPrecondition) {
		t.Fatalf("BecomeHub while paired = %v, want ErrPrecondition", err)
	}
	if hubConfig(t, s).Enabled || !reflect.DeepEqual(syncState(t, s).Pairing, stored(testPairing)) {
		t.Fatal("a refused BecomeHub changed the state")
	}
}

func TestBecomeHubRejectsInvalidSettings(t *testing.T) {
	s, _, _ := openSync(t)
	ten := slices.Repeat([]string{"h"}, core.MaxHubAddresses+1)
	for name, cfg := range map[string]core.HubConfig{
		"port too low":  {Enabled: true, Port: 1023},
		"port too high": {Enabled: true, Port: 65536},
		"11 addresses":  {Enabled: true, Port: 7443, Addresses: ten},
	} {
		if err := s.BecomeHub(context.Background(), cfg, selfPairing); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: BecomeHub = %v, want ErrInvalid", name, err)
		}
	}
	bad := selfPairing
	bad.Key = []byte{1, 2, 3}
	if err := s.BecomeHub(context.Background(), testHub, bad); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("short key: BecomeHub = %v, want ErrInvalid", err)
	}
	if hubConfig(t, s).Enabled || syncState(t, s).Paired {
		t.Fatal("an invalid BecomeHub stored something")
	}
}

// A BecomeHub whose last statement fails stores neither the hub nor the pairing.
func TestBecomeHubIsAtomic(t *testing.T) {
	s, _, _ := openSync(t)
	if _, err := s.db.Exec(`CREATE TRIGGER fail_pairing BEFORE INSERT ON sync_pairing
		BEGIN SELECT RAISE(ABORT, 'pairing write failed'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.BecomeHub(context.Background(), testHub, selfPairing); err == nil {
		t.Fatal("BecomeHub succeeded past a failing write")
	}
	if hubConfig(t, s).Enabled || syncState(t, s).Paired {
		t.Fatal("a failed BecomeHub left a hub or a pairing behind")
	}
}

func TestPairAndUnpairRefusedOnAHub(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	if err := s.BecomeHub(ctx, testHub, selfPairing); err != nil {
		t.Fatal(err)
	}
	if err := s.Pair(ctx, testPairing); !errors.Is(err, core.ErrHub) {
		t.Errorf("Pair on a hub = %v, want ErrHub", err)
	}
	if err := s.Unpair(ctx); !errors.Is(err, core.ErrHub) {
		t.Errorf("Unpair on a hub = %v, want ErrHub", err)
	}
	if !reflect.DeepEqual(syncState(t, s).Pairing, stored(selfPairing)) {
		t.Fatal("a refused command changed the hub's pairing")
	}
}

func TestSetHubConfig(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	if err := s.SetHubConfig(ctx, testHub, []string{"https://127.0.0.1:7443"}); !errors.Is(err, core.ErrPrecondition) {
		t.Fatalf("SetHubConfig while not a hub = %v, want ErrPrecondition", err)
	}
	if err := s.BecomeHub(ctx, testHub, selfPairing); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveProgress(ctx, selfPairing.DeviceID, core.SyncProgress{Cursor: 5, LastURL: "https://127.0.0.1:7443"}); err != nil {
		t.Fatal(err)
	}
	next := core.HubConfig{Enabled: true, Port: 9443, Addresses: []string{"a.example", "b.example:1"}, Stopped: true}
	if err := s.SetHubConfig(ctx, next, []string{"https://127.0.0.1:9443"}); err != nil {
		t.Fatal(err)
	}
	if cfg := hubConfig(t, s); !reflect.DeepEqual(cfg, next) {
		t.Fatalf("HubConfig = %+v, want %+v", cfg, next)
	}
	st := syncState(t, s)
	if !slices.Equal(st.Pairing.URLs, []string{"https://127.0.0.1:9443"}) || st.Progress.LastURL != "" || st.Progress.Cursor != 5 {
		t.Fatalf("after a port change: URLs %v, last URL %q, cursor %d", st.Pairing.URLs, st.Progress.LastURL, st.Progress.Cursor)
	}
	if err := s.SetHubConfig(ctx, next, []string{"http://127.0.0.1:9443"}); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("an http self URL = %v, want ErrInvalid", err)
	}
	if err := s.SetHubConfig(ctx, next, nil); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("no self URL = %v, want ErrInvalid", err)
	}
}

func TestResetSync(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	if err := s.ResetSync(ctx); err != nil {
		t.Fatalf("ResetSync while off = %v", err)
	}
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	if err := s.BecomeHub(ctx, testHub, selfPairing); err != nil {
		t.Fatal(err)
	}
	if err := s.ResetSync(ctx); err != nil {
		t.Fatal(err)
	}
	if hubConfig(t, s).Enabled || syncState(t, s).Paired {
		t.Fatal("ResetSync left a hub or a pairing")
	}
	if rows, _ := s.db.QueryContext(ctx, `SELECT sync_key FROM sync_pairing`); rows != nil {
		defer func() { _ = rows.Close() }()
		if rows.Next() {
			t.Fatal("the sync key survived ResetSync")
		}
	}
	// The data stays, and the store can become a hub or pair again.
	if n, err := s.PendingWrites(ctx); err != nil || n == 0 {
		t.Fatalf("ResetSync emptied the outbox (%d, %v)", n, err)
	}
	pair(t, s, testPairing)
}

func TestKeyAndLastURLRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	p := testPairing
	p.Key = testKey
	pair(t, s, p)
	if got := syncState(t, s).Pairing.Key; !bytes.Equal(got, testKey) {
		t.Fatalf("key = %x, want %x", got, testKey)
	}
	if err := s.SaveProgress(ctx, p.DeviceID, core.SyncProgress{LastURL: "https://b:7443"}); err != nil {
		t.Fatal(err)
	}
	if got := syncState(t, s).Progress.LastURL; got != "https://b:7443" {
		t.Fatalf("last URL = %q", got)
	}
	bad := testPairing
	bad.Key = []byte{1}
	if err := s.Pair(ctx, bad); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("Pair with a 1-byte key = %v, want ErrInvalid", err)
	}
}

// A database at schema 0009 with a pairing keeps it through migration 0010, with no key, no
// pairing time, no last URL, and no hub.
func TestMigration0010KeepsThePairing(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	openAtVersion(t, path, 9)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO sync_pairing (id, device_id, token, fingerprint, urls, cursor)
		VALUES (1, ?, ?, ?, '["https://a:7443"]', 12)`, testPairing.DeviceID, testPairing.Token, testPairing.Fingerprint); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	st := syncState(t, s)
	if !st.Paired || st.Pairing.Key != nil || !st.Pairing.PairedAt.IsZero() || st.Progress.LastURL != "" || st.Progress.Cursor != 12 {
		t.Fatalf("pairing after migration 0010: %+v", st)
	}
	if hubConfig(t, s).Enabled {
		t.Fatal("a migrated database is a hub")
	}
}
