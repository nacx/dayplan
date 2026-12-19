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

// Package sqlitedb opens SQLite databases and applies embedded numbered migrations, for every
// package that keeps its data in SQLite: the planner store (internal/store/sqlite) and the sync
// worker (internal/syncworker). With internal/store/sqlite it is the only importer of the driver.
// See docs/adr/0002-local-sqlite-store.md and docs/adr/0034-sync-worker.md.
package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// Open opens (creating if needed) the database at path with WAL, synchronous=NORMAL,
// foreign_keys, busy_timeout=5000 and one connection. Every transaction begins IMMEDIATE: it
// takes the write lock at BEGIN, so a read-then-write transaction waits on busy_timeout when
// another process holds the lock, instead of failing with SQLITE_BUSY_SNAPSHOT after another
// process committed between its read and its write. A missing file is created 0600 first;
// SQLite gives its -wal and -shm files the same mode.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600) //nolint:gosec // the caller chooses its database path
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	q := url.Values{}
	for _, p := range []string{"journal_mode(WAL)", "synchronous(NORMAL)", "foreign_keys(1)", "busy_timeout(5000)"} {
		q.Add("_pragma", p)
	}
	q.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// One connection: each database has a single writer in its process, and SQLite serialises
	// writes anyway.
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("open %s: %w", path, err), db.Close())
	}
	return db, nil
}

// Step is a migration's Go step: it runs in the migration's transaction, after its SQL. A
// shipped step is frozen like its SQL.
type Step func(ctx context.Context, tx *sql.Tx) error

// Migrate applies every NNNN_*.sql file at the root of fsys (callers pass fs.Sub of their
// embedded directory) whose number is above PRAGMA user_version, in order, each in its own
// transaction with its step, if any, and then sets user_version to its number.
func Migrate(ctx context.Context, db *sql.DB, fsys fs.FS, steps map[int]Step) error {
	return MigrateTo(ctx, db, fsys, steps, -1)
}

// MigrateTo is Migrate stopping after version upTo; a negative upTo applies every migration.
// Tests use it to build a database at an older schema.
func MigrateTo(ctx context.Context, db *sql.DB, fsys fs.FS, steps map[int]Step, upTo int) error {
	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	files, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, name := range files {
		version, err := strconv.Atoi(strings.SplitN(path.Base(name), "_", 2)[0])
		if err != nil {
			return fmt.Errorf("migration %s: bad name: %w", name, err)
		}
		if upTo >= 0 && version > upTo {
			break
		}
		if version <= current {
			continue
		}
		body, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		if err := InTx(ctx, db, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(body)); err != nil {
				return err
			}
			if step := steps[version]; step != nil {
				if err := step(ctx, tx); err != nil {
					return err
				}
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version))
			return err
		}); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}

// InTx runs fn in a transaction, committing when it returns nil and rolling back otherwise.
func InTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// MakePrivate sets mode 0600 on the database at path and on its -wal and -shm files when they
// exist, for a database created before new files were made private (docs/adr/0035-sync-client.md).
func MakePrivate(path string) error {
	for _, p := range []string{path, path + "-wal", path + "-shm"} {
		err := os.Chmod(p, 0o600)
		if err != nil && (p == path || !errors.Is(err, fs.ErrNotExist)) {
			return fmt.Errorf("make %s private: %w", p, err)
		}
	}
	return nil
}
