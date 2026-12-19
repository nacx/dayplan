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

package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"
)

func migrationsFS() fstest.MapFS {
	return fstest.MapFS{
		"0001_a.sql": {Data: []byte("CREATE TABLE a (n INTEGER NOT NULL) STRICT;")},
		"0002_b.sql": {Data: []byte("CREATE TABLE b (n INTEGER NOT NULL) STRICT;")},
		"0003_c.sql": {Data: []byte("CREATE TABLE c (n INTEGER NOT NULL) STRICT;")},
	}
}

func open(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, path
}

func version(t *testing.T, db *sql.DB) int {
	t.Helper()
	var v int
	if err := db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestMigrateAppliesInOrderAndSkipsApplied(t *testing.T) {
	ctx := context.Background()
	db, _ := open(t)
	ran := map[int]int{}
	steps := map[int]Step{
		2: func(ctx context.Context, tx *sql.Tx) error {
			ran[2]++
			_, err := tx.ExecContext(ctx, "INSERT INTO b VALUES (1)")
			return err
		},
	}
	if err := MigrateTo(ctx, db, migrationsFS(), steps, 2); err != nil {
		t.Fatal(err)
	}
	if v := version(t, db); v != 2 {
		t.Fatalf("user_version = %d, want 2", v)
	}
	if tableExists(t, db, "c") {
		t.Fatal("MigrateTo(2) applied migration 3")
	}
	if err := Migrate(ctx, db, migrationsFS(), steps); err != nil {
		t.Fatal(err)
	}
	if v := version(t, db); v != 3 || !tableExists(t, db, "c") {
		t.Fatalf("user_version = %d, c exists %v; want 3 and true", v, tableExists(t, db, "c"))
	}
	if ran[2] != 1 {
		t.Fatalf("step 2 ran %d times, want 1", ran[2])
	}
}

func TestMigrateStepFailureRollsBackItsMigration(t *testing.T) {
	ctx := context.Background()
	db, _ := open(t)
	boom := errors.New("boom")
	steps := map[int]Step{2: func(context.Context, *sql.Tx) error { return boom }}
	if err := Migrate(ctx, db, migrationsFS(), steps); !errors.Is(err, boom) {
		t.Fatalf("Migrate() error = %v, want %v", err, boom)
	}
	if v := version(t, db); v != 1 {
		t.Fatalf("user_version = %d, want 1", v)
	}
	if tableExists(t, db, "b") {
		t.Fatal("the failed migration's table exists")
	}
}

func TestMigrateBadName(t *testing.T) {
	db, _ := open(t)
	fsys := fstest.MapFS{"init.sql": {Data: []byte("SELECT 1;")}}
	if err := Migrate(context.Background(), db, fsys, nil); err == nil {
		t.Fatal("Migrate() accepted a migration without a number")
	}
}

func TestOpenCreatesPrivateFiles(t *testing.T) {
	ctx := context.Background()
	db, path := open(t)
	if err := Migrate(ctx, db, migrationsFS(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO a VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{path, path + "-wal", path + "-shm"} {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("%s mode = %o, want 600", filepath.Base(f), mode)
		}
	}
}

// A second process (a second *sql.DB on the same file) committing between a transaction's read
// and its write must make the transaction wait, not fail with SQLITE_BUSY_SNAPSHOT: Open begins
// every transaction IMMEDIATE.
func TestConcurrentWritersFromTwoHandles(t *testing.T) {
	ctx := context.Background()
	db, path := open(t)
	if err := Migrate(ctx, db, migrationsFS(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO a VALUES (0)"); err != nil {
		t.Fatal(err)
	}
	other, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Close() }()

	const rounds = 200
	var wg sync.WaitGroup
	errs := make(chan error, 2*rounds)
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range rounds {
			errs <- InTx(ctx, db, func(tx *sql.Tx) error {
				var n int
				if err := tx.QueryRowContext(ctx, "SELECT n FROM a").Scan(&n); err != nil {
					return err
				}
				_, err := tx.ExecContext(ctx, "UPDATE a SET n = ?", n+1)
				return err
			})
		}
	}()
	go func() {
		defer wg.Done()
		for i := range rounds {
			errs <- InTx(ctx, other, func(tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, "INSERT INTO b VALUES (?)", i)
				return err
			})
		}
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.QueryRow("SELECT n FROM a").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != rounds {
		t.Fatalf("a.n = %d, want %d (lost updates)", n, rounds)
	}
}

// MakePrivate makes an existing database and its -wal and -shm files 0600, and tolerates the
// side files being absent.
func TestMakePrivate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.db")
	for _, f := range []string{path, path + "-wal"} {
		if err := os.WriteFile(f, nil, 0o644); err != nil { //nolint:gosec // the pre-0600 mode under test
			t.Fatal(err)
		}
		if err := os.Chmod(f, 0o644); err != nil { //nolint:gosec // the pre-0600 mode under test
			t.Fatal(err)
		}
	}
	if err := MakePrivate(path); err != nil {
		t.Fatalf("MakePrivate: %v", err)
	}
	for _, f := range []string{path, path + "-wal"} {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("%s mode = %o, want 600", filepath.Base(f), mode)
		}
	}
	if err := MakePrivate(filepath.Join(dir, "missing.db")); err == nil {
		t.Error("MakePrivate of a missing database succeeded")
	}
}
