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
	"crypto/tls"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/sqlitedb"
)

//go:embed migrations/*.sql
var migrations embed.FS

// metaWorkerID is the meta key of the worker's ID.
const metaWorkerID = "worker_id"

// steps are the migrations' Go steps. A shipped step is frozen like its SQL.
var steps = map[int]sqlitedb.Step{
	// 0002: the worker's ID.
	2: func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO meta (key, value) VALUES ('worker_id', ?)", uuid.NewString())
		return err
	},
}

// Limits (spec: Records, Push, Pull).
const (
	// MaxPushRecords is the most records one Push may carry.
	MaxPushRecords = 1000
	// MaxPushBytes is the largest encoded Push request accepted.
	MaxPushBytes = 4 << 20
	// MaxReadBytes is the transport cap on any request: larger ones fail RESOURCE_EXHAUSTED.
	MaxReadBytes = 8 << 20
	// MaxValueBytes is the largest record value: a replica's largest group value
	// (domain.MaxGroupValue, about 586 KiB) plus 8 KiB of headroom for sealing it (ADR 0035).
	MaxValueBytes = domain.MaxGroupValue + 8<<10
	// MaxNameBytes bounds a record's entity, ID, group and replica.
	MaxNameBytes = 256
	// MaxDeviceNameLen bounds a device name, in code points.
	MaxDeviceNameLen = 64
	// DefaultPullLimit is the page size of a Pull that asks for 0.
	DefaultPullLimit = 500
	// MaxPullLimit is the largest page a Pull returns; larger requests are clamped.
	MaxPullLimit = 1000
	// MaxPullBytes bounds the values of a Pull page: it ends early, with More set, before its
	// values exceed this, and always holds at least one record (ADR 0035).
	MaxPullBytes = 4 << 20
	// MaxPairingCodes is the most pairing codes outstanding at once.
	MaxPairingCodes = 5
	// PairingCodeTTL is how long a pairing code pairs.
	PairingCodeTTL = 10 * time.Minute
	// DefaultHeartbeat is the interval of Watch heartbeats and token re-checks.
	DefaultHeartbeat = 30 * time.Second
)

// Errors. The handler maps them to Connect codes in toConnectError.
var (
	// ErrInvalid is a malformed request (INVALID_ARGUMENT).
	ErrInvalid = errors.New("invalid")
	// ErrUnauthenticated is a missing, unknown or revoked token (UNAUTHENTICATED).
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrPairingRefused is any pairing code that doesn't pair (PERMISSION_DENIED). Its message
	// is the same for every cause.
	ErrPairingRefused = errors.New("pairing code is not valid")
	// ErrNotFound is a Revoke of an unknown device.
	ErrNotFound = errors.New("not found")
	// ErrRegistered is a SetupCode request once a device is registered.
	ErrRegistered = errors.New("a device is already registered")
)

// Clock is the worker's time source. The default is systemClock (time.Now); testutil.Settable
// satisfies it in tests. The worker never imports core.
type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

type options struct {
	clock     Clock
	log       *slog.Logger
	heartbeat time.Duration
}

// Option configures a Worker.
type Option func(*options)

// WithClock sets the worker's clock (default: the system clock).
func WithClock(c Clock) Option { return func(o *options) { o.clock = c } }

// WithLogger sets the worker's logger (default: discard).
func WithLogger(l *slog.Logger) Option { return func(o *options) { o.log = l } }

// WithHeartbeat sets the Watch heartbeat interval (default DefaultHeartbeat); tests use a few
// milliseconds.
func WithHeartbeat(d time.Duration) Option { return func(o *options) { o.heartbeat = d } }

// Worker is one sync worker on its data directory.
type Worker struct {
	dir   string
	opts  options
	db    *sql.DB
	cert  tls.Certificate
	fp    string
	id    string
	heads *heads
	// seenMu guards seen: when each device's last seen time was last written in this process.
	seenMu sync.Mutex
	seen   map[string]time.Time
	// mu serialises the worker's write transactions in this process (other processes, the
	// CLI subcommands, wait on the database lock: transactions begin IMMEDIATE).
	mu sync.Mutex
}

// Open opens (creating it 0700 when missing) the worker's data directory dir: sync.db (0600),
// cert.pem and key.pem (0600, generated when missing).
func Open(ctx context.Context, dir string, opts ...Option) (*Worker, error) {
	o := options{clock: systemClock{}, log: slog.New(slog.DiscardHandler), heartbeat: DefaultHeartbeat}
	for _, opt := range opts {
		opt(&o)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	cert, fp, err := loadOrCreateCert(dir, o.clock.Now())
	if err != nil {
		return nil, err
	}
	db, err := sqlitedb.Open(ctx, filepath.Join(dir, "sync.db"))
	if err != nil {
		return nil, err
	}
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := sqlitedb.Migrate(ctx, db, sub, steps); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	var id string
	if err := db.QueryRowContext(ctx, "SELECT value FROM meta WHERE key = ?", metaWorkerID).Scan(&id); err != nil {
		return nil, errors.Join(fmt.Errorf("read the worker ID: %w", err), db.Close())
	}
	o.log.Debug("sync worker opened", "data", dir, "fingerprint", fp, "id", id)
	return &Worker{dir: dir, opts: o, db: db, cert: cert, fp: fp, id: id, heads: &heads{}, seen: map[string]time.Time{}}, nil
}

// ID is the worker's stable ID, a random UUID created with its database; mDNS advertises it.
func (w *Worker) ID() string { return w.id }

// NewServer returns the HTTP server every host serves the worker with: its handler and TLS
// configuration, header and idle timeouts, and server errors logged to log at Debug.
func (w *Worker) NewServer(log *slog.Logger) *http.Server {
	mux := http.NewServeMux()
	mux.Handle(w.Handler())
	return &http.Server{
		Handler:           mux,
		TLSConfig:         w.TLSConfig(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelDebug),
	}
}

// Close closes the worker's database.
func (w *Worker) Close() error { return w.db.Close() }
