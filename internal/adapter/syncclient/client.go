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

package syncclient

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/nacx/dayplan/internal/core"
)

// Replica is what the client needs from the core; *core.Service satisfies it.
type Replica interface {
	ApplyRemote(ctx context.Context, b core.RemoteBatch) (core.RemoteResult, error)
	Subscribe(ctx context.Context) <-chan core.ChangeEvent
}

var _ Replica = (*core.Service)(nil)

// Store is what the client's loop needs from the replica's storage; *sqlite.Store satisfies
// it. main wires it; the adapter never imports the store (ADR 0035 amends ADR 0003).
type Store interface {
	Outbox(ctx context.Context, limit int) ([]core.GroupWrite, error)
	AckOutbox(ctx context.Context, upTo uint64) error
	PendingWrites(ctx context.Context) (int, error)
	SyncState(ctx context.Context) (core.SyncState, error)
	SaveProgress(ctx context.Context, deviceID string, p core.SyncProgress) error
}

// State is where the client is in its lifecycle.
type State int

// The client's states.
const (
	// StateUnpaired: no pairing is stored; the client makes no requests.
	StateUnpaired State = iota
	// StateSyncing: paired, and the last attempt succeeded (or none failed yet).
	StateSyncing
	// StateOffline: the last attempt failed; the client retries with backoff.
	StateOffline
	// StateUnauthorized: the worker rejected the device token; the client waits for a new
	// pairing.
	StateUnauthorized
)

// Status is a copy of the client's state. Times are Unix milliseconds, 0 for never.
type Status struct {
	State         State
	DeviceID      string
	URL           string // the URL that last answered, else the first stored
	LastSuccessMs int64
	LastError     string
	LastErrorMs   int64
	Pending       int
	Cursor        int64
	Skipped       int64
}

// Errors the client and the commands return.
var (
	ErrNotPaired    = errors.New("syncclient: not paired")
	ErrUnauthorized = errors.New("syncclient: device not authorized")
	ErrRunning      = errors.New("syncclient: continuous sync is running")
	ErrFingerprint  = errors.New("syncclient: certificate fingerprint mismatch")
	ErrCodeRefused  = errors.New("syncclient: pairing code refused")
	ErrUnreachable  = errors.New("syncclient: worker unreachable")
)

// Defaults of the client's options.
const (
	DefaultPoll           = 2 * time.Second
	DefaultDebounce       = 300 * time.Millisecond
	DefaultBackoffFloor   = time.Second
	DefaultBackoffCeiling = 5 * time.Minute
	DefaultPageSize       = 500
	DefaultWatchdog       = 75 * time.Second
)

type config struct {
	logger     *slog.Logger
	clock      core.Clock
	poll       time.Duration
	debounce   time.Duration
	backoffMin time.Duration
	backoffMax time.Duration
	pageSize   int32
	watchdog   time.Duration
}

// Option configures a Client.
type Option func(*config)

// WithLogger sets the logger (default: discard).
func WithLogger(l *slog.Logger) Option { return func(c *config) { c.logger = l } }

// WithClock sets the clock the status times read (default core.SystemClock).
func WithClock(cl core.Clock) Option { return func(c *config) { c.clock = cl } }

// WithPoll sets how often the client reads the stored pairing (default DefaultPoll).
func WithPoll(d time.Duration) Option { return func(c *config) { c.poll = d } }

// WithDebounce sets how long the client waits after a local change before pushing (default
// DefaultDebounce).
func WithDebounce(d time.Duration) Option { return func(c *config) { c.debounce = d } }

// WithBackoff sets the retry delays after a failure: from minimum, doubling, up to maximum,
// with ±20 % jitter (default DefaultBackoffFloor, DefaultBackoffCeiling).
func WithBackoff(minimum, maximum time.Duration) Option {
	return func(c *config) { c.backoffMin, c.backoffMax = minimum, maximum }
}

// WithPageSize sets Pull's page_size (default DefaultPageSize).
func WithPageSize(n int32) Option { return func(c *config) { c.pageSize = n } }

// WithWatchdog sets how long a Watch stream may stay silent before the client reopens it
// (default DefaultWatchdog: 2.5 heartbeats).
func WithWatchdog(d time.Duration) Option { return func(c *config) { c.watchdog = d } }

// Client syncs one replica with the worker its stored pairing names.
type Client struct {
	replica Replica
	store   Store
	cfg     config
}

// New returns a client for the replica and its storage. It does nothing until Start or
// SyncOnce.
func New(r Replica, s Store, opts ...Option) *Client {
	cfg := config{
		logger:     slog.New(slog.DiscardHandler),
		clock:      core.SystemClock{},
		poll:       DefaultPoll,
		debounce:   DefaultDebounce,
		backoffMin: DefaultBackoffFloor,
		backoffMax: DefaultBackoffCeiling,
		pageSize:   DefaultPageSize,
		watchdog:   DefaultWatchdog,
	}
	for _, o := range opts {
		o(&cfg)
	}
	return &Client{replica: r, store: s, cfg: cfg}
}

// Start begins continuous syncing in the background: it follows the stored pairing, pushes
// shortly after local changes, keeps a Watch stream open and retries with backoff. It is
// idempotent.
func (c *Client) Start() {}

// Stop ends continuous syncing and returns within a second; work in flight is retried on the
// next start.
func (c *Client) Stop() {}

// SyncOnce pushes every pending write and pulls until the worker has nothing more. It returns
// ErrNotPaired, ErrUnauthorized, ErrRunning while Start is in effect, or the failure.
func (c *Client) SyncOnce(_ context.Context) error { return errors.ErrUnsupported }

// Status returns a copy of the client's state.
func (c *Client) Status() Status { return Status{} }
