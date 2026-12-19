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
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

var testPairing = core.Pairing{
	DeviceID:    "11111111-1111-4111-8111-111111111111",
	Token:       "secret-token",
	Fingerprint: strings.Repeat("ab", 32),
	URLs:        []string{"https://a:7443", "https://b:7443"},
}

func pair(t *testing.T, s *Store, p core.Pairing) {
	t.Helper()
	if err := s.Pair(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

// stored is p as SyncState returns it after Pair: stamped with the store clock's time (syncNow,
// to the millisecond).
func stored(p core.Pairing) core.Pairing {
	p.PairedAt = time.UnixMilli(syncNow.UnixMilli())
	return p
}

func syncState(t *testing.T, s *Store) core.SyncState {
	t.Helper()
	st, err := s.SyncState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestSyncStateRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	if st := syncState(t, s); st.Paired {
		t.Fatalf("a new store is paired: %+v", st)
	}
	pair(t, s, testPairing)
	st := syncState(t, s)
	if !st.Paired || !reflect.DeepEqual(st.Pairing, stored(testPairing)) || st.Progress != (core.SyncProgress{}) {
		t.Fatalf("SyncState after Pair = %+v", st)
	}
	p := core.SyncProgress{
		Cursor: 42, LastSuccess: time.UnixMilli(5000), LastError: "worker unreachable", LastErrorAt: time.UnixMilli(6000),
		Skipped: 3, Unauthorized: true,
	}
	if err := s.SaveProgress(ctx, testPairing.DeviceID, p); err != nil {
		t.Fatal(err)
	}
	if got := syncState(t, s).Progress; got != p {
		t.Errorf("Progress = %+v, want %+v", got, p)
	}
}

func TestSaveProgressIgnoresAnotherPairing(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	if err := s.SaveProgress(ctx, testPairing.DeviceID, core.SyncProgress{Cursor: 1}); err != nil {
		t.Fatal(err)
	}
	if st := syncState(t, s); st.Paired {
		t.Fatalf("SaveProgress while unpaired created a pairing: %+v", st)
	}
	pair(t, s, testPairing)
	if err := s.SaveProgress(ctx, "22222222-2222-4222-8222-222222222222", core.SyncProgress{Cursor: 9}); err != nil {
		t.Fatal(err)
	}
	if got := syncState(t, s).Progress.Cursor; got != 0 {
		t.Errorf("cursor = %d after a stale device's SaveProgress, want 0", got)
	}
}

func TestPairAgainReplacesAndResets(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	pair(t, s, testPairing)
	if err := s.SaveProgress(ctx, testPairing.DeviceID, core.SyncProgress{Cursor: 7, Skipped: 2, Unauthorized: true}); err != nil {
		t.Fatal(err)
	}
	other := core.Pairing{DeviceID: "33333333-3333-4333-8333-333333333333", Token: "t2", Fingerprint: strings.Repeat("cd", 32), URLs: []string{"https://c"}}
	pair(t, s, other)
	st := syncState(t, s)
	if !reflect.DeepEqual(st.Pairing, stored(other)) || st.Progress != (core.SyncProgress{}) {
		t.Errorf("SyncState after pairing again = %+v, want %+v with progress reset", st, other)
	}
}

func TestPairRejectsInvalid(t *testing.T) {
	s, _, _ := openSync(t)
	tests := []struct {
		name string
		edit func(*core.Pairing)
	}{
		{"no device", func(p *core.Pairing) { p.DeviceID = "" }},
		{"no token", func(p *core.Pairing) { p.Token = "" }},
		{"no URL", func(p *core.Pairing) { p.URLs = nil }},
		{"empty URL", func(p *core.Pairing) { p.URLs = []string{""} }},
		{"http URL", func(p *core.Pairing) { p.URLs = []string{"https://a:7443", "http://b:7443"} }},
		{"short fingerprint", func(p *core.Pairing) { p.Fingerprint = "abcd" }},
		{"uppercase fingerprint", func(p *core.Pairing) { p.Fingerprint = strings.ToUpper(p.Fingerprint) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := testPairing
			p.URLs = append([]string(nil), p.URLs...)
			tt.edit(&p)
			if err := s.Pair(context.Background(), p); !errors.Is(err, core.ErrInvalid) {
				t.Errorf("Pair = %v, want ErrInvalid", err)
			}
			if st := syncState(t, s); st.Paired {
				t.Errorf("an invalid pairing was stored: %+v", st)
			}
		})
	}
}

// Pairing re-enqueues every register: local ones, other replicas' (stamps unchanged) and held
// ones, above every earlier seq, so acking what a running client read before keeps them.
func TestPairRequeuesEveryRegister(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	merge(t, s, taskWrites(syncTask("b"), true, at(1))...)
	merge(t, s, core.GroupWrite{Entity: domain.EntityTask, ID: "b", Group: "color", Value: []byte(`{"color":"red"}`), Version: 1, Stamp: at(2)})
	read := outbox(t, s)
	var readUpTo uint64
	for _, w := range read {
		readUpTo = max(readUpTo, w.Seq)
	}
	pair(t, s, testPairing)
	if err := s.AckOutbox(ctx, readUpTo); err != nil {
		t.Fatal(err)
	}
	regs, err := s.Registers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := outbox(t, s)
	if len(got) != len(regs) {
		t.Fatalf("outbox has %d writes after pairing and acking the earlier ones, want every register (%d)", len(got), len(regs))
	}
	for i := range got {
		if got[i].Seq <= readUpTo {
			t.Errorf("requeued %s %s %s has seq %d, not above the earlier %d", got[i].Entity, got[i].ID, got[i].Group, got[i].Seq, readUpTo)
		}
		got[i].Seq = 0
	}
	byKey := func(ws []core.GroupWrite) map[string]core.GroupWrite {
		m := map[string]core.GroupWrite{}
		for _, w := range ws {
			m[string(w.Entity)+" "+w.ID+" "+string(w.Group)] = w
		}
		return m
	}
	if !reflect.DeepEqual(byKey(got), byKey(regs)) {
		t.Errorf("requeued writes differ from the registers:\n%v\nvs\n%v", got, regs)
	}
	if n, err := s.PendingWrites(ctx); err != nil || n != len(regs) {
		t.Errorf("PendingWrites = %d, %v, want %d", n, err, len(regs))
	}
}

func TestUnpairKeepsDataAndOutbox(t *testing.T) {
	ctx := context.Background()
	s, _, _ := openSync(t)
	apply(t, s, core.Mutation{Insert: []domain.Task{syncTask("a")}})
	pair(t, s, testPairing)
	before := outbox(t, s)
	if err := s.Unpair(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Unpair(ctx); err != nil {
		t.Fatalf("Unpair while unpaired: %v", err)
	}
	if st := syncState(t, s); st.Paired {
		t.Errorf("still paired after Unpair: %+v", st)
	}
	if after := outbox(t, s); len(after) != len(before) {
		t.Errorf("outbox %d writes after Unpair, want %d", len(after), len(before))
	}
	if _, ok := loadTask(t, s, "a"); !ok {
		t.Error("task gone after Unpair")
	}
}

// A database created before files were made private becomes 0600 (with its -wal and -shm)
// when a pairing is stored.
func TestPairMakesDatabasePrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dayplan.db")
	if err := os.WriteFile(path, nil, 0o644); err != nil { //nolint:gosec // the pre-0600 mode under test
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil { //nolint:gosec // the pre-0600 mode under test
		t.Fatal(err)
	}
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	pair(t, s, testPairing)
	for _, f := range []string{path, path + "-wal", path + "-shm"} {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("%s mode = %o after Pair, want 600", filepath.Base(f), mode)
		}
	}
}

// Migration 0009 applies over a database at schema 8 and leaves it unpaired.
func TestMigration0009(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dayplan.db")
	openAtVersion(t, path, 8)
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if st := syncState(t, s); st.Paired {
		t.Errorf("an upgraded database is paired: %+v", st)
	}
	pair(t, s, testPairing)
}
