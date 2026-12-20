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
	"fmt"
	"log/slog"
	"strings"
	"sync"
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
	PairedAtMs    int64 // when the pairing was stored, 0 when unknown
	HasKey        bool  // whether the pairing holds a sync key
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
	discoverer Discoverer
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

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	done    chan struct{}
	url     string // the URL that last answered, for Status
	// kick asks the loop to read the pairing and sync now (Kick).
	kick chan struct{}
	// attempt asks the loop for a pass now, ending a backoff wait (Attempt); attempts numbers
	// the passes for the waiters.
	attempt  chan struct{}
	attempts attempts
	// sem holds one token per running pass: passes never overlap, whichever path starts them
	// (the loop or SyncOnce), so their progress saves never race.
	sem chan struct{}
	// onces cancels the SyncOnce calls in flight (under mu): Start takes over from them.
	onces  map[uint64]context.CancelFunc
	onceID uint64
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
	return &Client{
		replica: r, store: s, cfg: cfg,
		kick: make(chan struct{}, 1), attempt: make(chan struct{}, 1), sem: make(chan struct{}, 1),
		onces: map[uint64]context.CancelFunc{},
	}
}

// SyncOnce pushes every pending write and pulls until the worker has nothing more. It returns
// ErrNotPaired, ErrUnauthorized, ErrRunning while Start is in effect, or the failure. It waits
// for a pass already running (never two at once) as long as ctx allows, and Start cancels it:
// the loop takes over (the cancelled pass is retried; syncing again is harmless).
func (c *Client) SyncOnce(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return ErrRunning
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c.onceID++
	id := c.onceID
	c.onces[id] = cancel
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.onces, id)
		c.mu.Unlock()
	}()
	release, err := c.acquire(ctx)
	if err != nil {
		return err
	}
	defer release()
	st, err := c.store.SyncState(ctx)
	switch {
	case err != nil:
		return err
	case !st.Paired:
		return ErrNotPaired
	case st.Progress.Unauthorized:
		return ErrUnauthorized
	}
	return c.pass(ctx, newSession(st.Pairing, st.Progress.LastURL, c.cfg.discoverer, c.cfg.logger), st.Progress)
}

// acquire takes the pass token, waiting for a pass in flight while ctx allows. The caller reads
// the progress after it, so a pass never starts from progress an earlier pass has replaced.
func (c *Client) acquire(ctx context.Context) (release func(), err error) {
	select {
	case c.sem <- struct{}{}:
		return func() { <-c.sem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// pass runs one sync pass for the session, starting from prog, and records its outcome. A pass
// that ends, other than cancelled, releases the waiters registered before it started (Attempt).
func (c *Client) pass(ctx context.Context, s *session, prog core.SyncProgress) (err error) {
	n := c.attempts.start()
	defer func() {
		if classify(err) != classCanceled {
			c.attempts.finish(n)
		}
	}()
	out, err := c.push(ctx, s)
	if err == nil {
		c.checkHead(out.head, &prog)
		prog.Skipped += int64(len(out.refused))
		err = c.pull(ctx, s, &prog)
	}
	c.mu.Lock()
	c.url = s.url()
	c.mu.Unlock()
	if err == nil || classify(err) != classOffline {
		prog.LastURL = s.url() // it answered: try it first next time, after a restart too
	}
	if err == nil && len(out.refused) > 0 {
		// Everything else synced, but a write was dropped: keep it visible until a pass with
		// no failure.
		w := out.refused[len(out.refused)-1]
		prog.LastError = fmt.Sprintf("worker refused %s %s %s", w.Entity, w.ID, w.Group)
		prog.LastErrorAt = c.cfg.clock.Now()
		if serr := c.store.SaveProgress(context.WithoutCancel(ctx), s.pairing.DeviceID, prog); serr != nil {
			return fmt.Errorf("save sync progress: %w", serr)
		}
		return nil
	}
	return c.record(ctx, s, prog, err)
}

// checkHead resets the cursor when the worker's head, as a Push just returned it, is below it:
// the worker was restored from an older copy (its seqs are otherwise never reused), so
// everything is pulled again, which is harmless (ApplyRemote merges by stamp). A head of 0 means
// unknown. Watch heads are never used for this: one sent before a pull finished arrives after
// it, below the new cursor.
func (c *Client) checkHead(head uint64, prog *core.SyncProgress) {
	if head == 0 || prog.Cursor <= 0 || head >= uint64(prog.Cursor) {
		return
	}
	c.cfg.logger.Warn("sync: the worker is behind this device's cursor; pulling everything again", "head", head, "cursor", prog.Cursor)
	prog.Cursor = 0
}

// record saves the outcome of a pass (or of a failed call) on top of prog and returns the
// error the caller sees: nil, ErrUnauthorized, or the failure. A cancellation is not recorded.
func (c *Client) record(ctx context.Context, s *session, prog core.SyncProgress, err error) error {
	now := c.cfg.clock.Now()
	switch {
	case err == nil:
		if inStreak(prog) {
			c.cfg.logger.Info("sync recovered", "worker", s.url())
		}
		prog.LastSuccess, prog.LastError, prog.LastErrorAt = now, "", time.Time{}
	case classify(err) == classCanceled:
		return err
	case classify(err) == classUnauthorized:
		prog.Unauthorized = true
		prog.LastError, prog.LastErrorAt = "device not authorized", now
		c.cfg.logger.Warn("sync: the worker no longer accepts this device; pair it again", "worker", s.url())
		err = fmt.Errorf("%w: %w", ErrUnauthorized, err)
	default:
		msg := describe(err)
		if inStreak(prog) && sameFailure(prog.LastError, msg) {
			return err // the same failure again: recorded once per streak
		}
		if !inStreak(prog) {
			c.cfg.logger.Warn("sync failed; retrying", "worker", s.url(), "error", msg)
		}
		prog.LastError, prog.LastErrorAt = msg, now
	}
	// A cancelled ctx must not lose the outcome of a pass that finished.
	if serr := c.store.SaveProgress(context.WithoutCancel(ctx), s.pairing.DeviceID, prog); serr != nil {
		return errors.Join(err, fmt.Errorf("save sync progress: %w", serr))
	}
	return err
}

// sameFailure reports whether two described failures are one failure streak: the same message,
// or both an unreachable worker, however the connection happened to fail (refused, reset, EOF:
// one outage shows several).
func sameFailure(last, msg string) bool {
	const unreachable = "worker unreachable: "
	return last == msg || strings.HasPrefix(last, unreachable) && strings.HasPrefix(msg, unreachable)
}

// inStreak reports whether prog records a failure newer than the last success.
func inStreak(p core.SyncProgress) bool {
	return p.LastError != "" && !p.LastErrorAt.Before(p.LastSuccess)
}

// Status returns a copy of the client's state, read from the stored progress.
func (c *Client) Status() Status {
	ctx := context.Background()
	st, err := c.store.SyncState(ctx)
	if err != nil {
		return Status{State: StateOffline, LastError: err.Error()}
	}
	if !st.Paired {
		return Status{State: StateUnpaired}
	}
	pending, err := c.store.PendingWrites(ctx)
	if err != nil {
		pending = -1
	}
	c.mu.Lock()
	url := c.url
	c.mu.Unlock()
	if url == "" {
		url = st.Pairing.URLs[0]
	}
	p := st.Progress
	return Status{
		State:         stateOf(p),
		DeviceID:      st.Pairing.DeviceID,
		URL:           url,
		LastSuccessMs: millis(p.LastSuccess),
		LastError:     p.LastError,
		LastErrorMs:   millis(p.LastErrorAt),
		Pending:       pending,
		Cursor:        p.Cursor,
		Skipped:       p.Skipped,
		PairedAtMs:    millis(st.Pairing.PairedAt),
		HasKey:        st.Pairing.Key != nil,
	}
}

// stateOf is the state the stored progress of a pairing implies.
func stateOf(p core.SyncProgress) State {
	switch {
	case p.Unauthorized:
		return StateUnauthorized
	case inStreak(p):
		return StateOffline
	}
	return StateSyncing
}

// millis is t in Unix milliseconds, 0 for the zero time.
func millis(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}
