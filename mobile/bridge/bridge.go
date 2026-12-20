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

// Package bridge is the Android composition root (docs/adr/0028-android-shell.md,
// docs/adr/0038-android-composition-and-build.md): bound with gomobile into the app's AAR, it wires
// the core like main.go and exposes its Connect services as an in-process HTTP transport.
//
// Only gomobile-friendly types cross the boundary: strings, []byte, ints, exported structs of those,
// and interfaces implemented in Kotlin for callbacks. Headers travel as "Name: value" lines.
package bridge

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/adapter/syncctl"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/internal/synclink"
)

// Error messages Kotlin matches: gomobile turns a returned error into a java.lang.Exception carrying
// its message.
const (
	// ErrClosedMessage is returned by Call, StartStream and SyncOnce after Close.
	ErrClosedMessage = "dayplan core is closed"
	// ErrNotPairedMessage is returned by SyncOnce while the replica is not paired.
	ErrNotPairedMessage = "sync is not paired"
	// ErrSyncRunningMessage is returned by SyncOnce while StartSync's loop runs (it already syncs).
	ErrSyncRunningMessage = "sync is already running"
	// ErrUnauthorizedMessage is returned by SyncOnce and SyncNow once the worker no longer knows this
	// device (revoked): nothing syncs until it pairs again.
	ErrUnauthorizedMessage = "sync device not authorized"
	// ErrSyncTimeoutMessage is returned by SyncNow when its pass did not end within the timeout.
	ErrSyncTimeoutMessage = "sync pass timed out"
	// ErrNotALinkMessage is returned by ParseLink for text that is not a dayplan pairing link.
	ErrNotALinkMessage = "not a dayplan pairing link"
)

// Names of the worker's mDNS advertisement (docs/adr/0030-sync-transport-and-pairing.md), for the
// Kotlin NsdDiscoverer.
const (
	// NsdServiceType is the service type the hub advertises.
	NsdServiceType = synclink.ServiceType
	// NsdTXTFingerprint is the TXT key holding the worker's certificate fingerprint (lowercase hex).
	NsdTXTFingerprint = synclink.TXTFingerprint
)

var (
	errClosed       = errors.New(ErrClosedMessage)
	errNotPaired    = errors.New(ErrNotPairedMessage)
	errSyncRunning  = errors.New(ErrSyncRunningMessage)
	errUnauthorized = errors.New(ErrUnauthorizedMessage)
	errSyncTimeout  = errors.New(ErrSyncTimeoutMessage)
	errNotALink     = errors.New(ErrNotALinkMessage)
)

// LogSink receives the core's log lines; implemented in Kotlin. level is slog's (-4 debug, 0 info,
// 4 warn, 8 error). Calls come from Go goroutines, possibly concurrently.
type LogSink interface {
	Log(level int, message string)
}

// StreamListener receives a streaming response, in order: OnHeaders once, OnData per flushed chunk,
// OnEnd exactly once (also after Cancel or Close). Called from a Go goroutine.
type StreamListener interface {
	OnHeaders(status int, headers string)
	OnData(chunk []byte)
	OnEnd(trailers string, errMessage string)
}

// NsdDiscoverer finds the sync worker on the local network; implemented in Kotlin with NsdManager
// (docs/adr/0040-android-sync-triggers-and-discovery.md). Discover browses NsdServiceType for at
// most timeoutMs, stops at the first resolved service whose TXT NsdTXTFingerprint equals fingerprint
// (lowercase hex; compare case-insensitively), and returns "host:port" lines (IPv6 hosts in
// brackets), or "" when none matched. It is called from a Go goroutine and may block up to
// timeoutMs. Results are untrusted: the pinned transport checks every address.
type NsdDiscoverer interface {
	Discover(fingerprint string, timeoutMs int64) (string, error)
}

// LinkInfo describes a pairing link for display before pairing. It never carries the link's code or
// sync key.
type LinkInfo struct {
	// Kind is "pair" (join with a pairing code) or "setup" (first device of a standalone worker).
	Kind string
	// Addresses are the worker addresses the client will try, one per line, in order.
	Addresses string
}

// Response is a complete unary response. Headers are "Name: value" lines, one per value.
type Response struct {
	Status  int
	Headers string
	Body    []byte
}

// Stream is an in-flight server stream.
type Stream struct {
	cancel context.CancelFunc
}

// Cancel ends the stream; the listener still gets OnEnd exactly once. It is idempotent and never
// blocks: it only cancels the stream's context, so it is safe to call from inside OnData.
func (s *Stream) Cancel() { s.cancel() }

// Core is one open replica: the core, its store, its sync client and its sync control.
type Core struct {
	// OpenMillis is Open's duration: store open, migrations and loading the core.
	OpenMillis int64

	handler http.Handler
	log     *slog.Logger
	syncer  *syncclient.Client // nil only in tests of the transport
	// shutdown stops what Open wired, in order, before the store closes (closeStore).
	shutdown   func()
	closeStore func() error

	// ctx is the parent of every request, stream and sync pass; Close cancels it.
	ctx    context.Context
	cancel context.CancelFunc

	// mu guards closed and orders Add on inflight before Close's Wait.
	mu       sync.Mutex
	closed   bool
	inflight sync.WaitGroup
	// closeOnce makes a second Close a no-op that returns nil.
	closeOnce sync.Once
	closeErr  error
}

// Open opens (or creates) the replica at dbPath and wires it like main.go. deviceName names this
// device when it pairs (the phone's model; blank falls back to "Android phone"). zone is the
// device's IANA time zone (e.g. "Europe/Madrid"): the first Open in the process sets time.Local
// to it, since Go's local zone is always UTC on Android; later ones ignore it, and an empty or
// unknown zone keeps UTC with a warning. log may be nil (discard). nsd finds the worker on the
// local network when its known addresses fail; nil means no discovery. It never touches the
// network: the sync loop starts only with StartSync.
func Open(dbPath, deviceName, zone string, log LogSink, nsd NsdDiscoverer) (*Core, error) {
	start := time.Now()
	ctx := context.Background()
	logger := newLogger(log)
	setZone(zone, logger)

	clock := core.SystemClock{}
	store, err := sqlite.Open(ctx, dbPath, sqlite.WithClock(clock))
	if err != nil {
		logger.Error("open database", "path", dbPath, "error", err)
		return nil, fmt.Errorf("open database: %w", err)
	}
	planner, err := core.New(ctx, store, clock, core.WithLogger(logger))
	if err != nil {
		_ = store.Close()
		logger.Error("load core", "path", dbPath, "error", err)
		return nil, fmt.Errorf("load core: %w", err)
	}
	apiPath, apiHandler := connectapi.NewHandler(planner)
	// The sync client follows the pairing stored in the replica (docs/adr/0035-sync-client.md); it
	// does nothing until StartSync or SyncOnce, and nothing while unpaired. When its known
	// addresses fail, it looks for the worker with the app's NsdManager (nsd), if any.
	syncOpts := []syncclient.Option{syncclient.WithLogger(logger), syncclient.WithClock(clock)}
	if nsd != nil {
		syncOpts = append(syncOpts, syncclient.WithDiscovery(nsdAdapter{k: nsd}))
	}
	syncer := syncclient.New(planner, store, syncOpts...)
	// Late reminders wait for one sync attempt (docs/adr/0037-late-reminder-hold.md).
	planner.UseSyncer(syncer)
	// The sync control (docs/adr/0036-hub-mode-and-sync-control.md) answers the app's pairing,
	// status and reset; a phone is never the hub (ADR 0038).
	control := syncctl.New(store, syncctl.NewClientPort(syncer, store, syncclient.WithLogger(logger)),
		openNoHub, removeNoHub, noBrowser{}, phone{name: deviceName},
		syncctl.WithLogger(logger), syncctl.WithClock(clock))
	// Both Connect services the app calls, as main mounts them for the webview.
	mux := http.NewServeMux()
	mux.Handle(apiPath, apiHandler)
	mux.Handle(syncctl.NewHandler(control))

	c := newCore(mux, logger, func() {
		syncer.Stop()
		_ = control.Close()
	}, store.Close)
	c.syncer = syncer
	c.OpenMillis = time.Since(start).Milliseconds()
	logger.Info("core open", "path", dbPath, "ms", c.OpenMillis)
	return c, nil
}

// newCore returns a Core serving h; shutdown runs in Close before closeStore.
func newCore(h http.Handler, logger *slog.Logger, shutdown func(), closeStore func() error) *Core {
	ctx, cancel := context.WithCancel(context.Background())
	return &Core{handler: h, log: logger, shutdown: shutdown, closeStore: closeStore, ctx: ctx, cancel: cancel}
}

// enter registers an in-flight entry point; the returned func ends it. After Close it fails.
func (c *Core) enter() (func(), error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, errClosed
	}
	c.inflight.Add(1)
	return c.inflight.Done, nil
}

// Call serves one unary request through the core's Connect services (PlannerService and
// SyncControlService). body is used only during the call. A handler panic is answered as a Connect
// "internal" error response. After Close it returns ErrClosedMessage.
func (c *Core) Call(method, path, headers string, body []byte) (*Response, error) {
	done, err := c.enter()
	if err != nil {
		return nil, err
	}
	defer done()
	req, err := newRequest(c.ctx, method, path, headers, body)
	if err != nil {
		return nil, err
	}
	return serveUnary(c.handler, req, c.log), nil
}

// StartStream serves a server-streaming request on a goroutine, delivering the response to l as it
// is flushed. body is copied before StartStream returns (ADR 0028: copy what you keep). After Close
// it returns ErrClosedMessage.
func (c *Core) StartStream(method, path, headers string, body []byte, l StreamListener) (*Stream, error) {
	done, err := c.enter()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(c.ctx)
	// gomobile passes []byte by reference, valid only until this call returns; the goroutine
	// below reads the body later, so it must own a copy.
	req, err := newRequest(ctx, method, path, headers, append([]byte(nil), body...))
	if err != nil {
		cancel()
		done()
		return nil, err
	}
	go func() {
		defer done()
		defer cancel()
		serveStream(c.handler, req, l, c.log)
	}()
	return &Stream{cancel: cancel}, nil
}

// StartSync starts the sync loop. It is idempotent, idle while unpaired, and a no-op after Close.
func (c *Core) StartSync() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed && c.syncer != nil {
		c.syncer.Start()
	}
}

// StopSync stops the sync loop. It is idempotent, returns within about a second, and is a no-op
// after Close.
func (c *Core) StopSync() {
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	if !closed && c.syncer != nil {
		c.syncer.Stop()
	}
}

// SyncOnce runs one sync pass now and returns its error: ErrNotPairedMessage while unpaired,
// ErrSyncRunningMessage while StartSync's loop runs, ErrUnauthorizedMessage once the worker no
// longer knows this device, ErrClosedMessage after Close, otherwise the pass's own error
// (offline, worker error).
func (c *Core) SyncOnce() error {
	done, err := c.enter()
	if err != nil {
		return err
	}
	defer done()
	if c.syncer == nil {
		return errNotPaired
	}
	return c.syncErr(c.ctx, c.syncer.SyncOnce(c.ctx))
}

// SyncNow bounds: a pass gets at least minSyncNow and at most maxSyncNow.
const (
	minSyncNow = time.Second
	maxSyncNow = 2 * time.Minute
)

// SyncNow runs or joins one sync pass and returns within timeoutMs (clamped to 1 s..120 s): it
// returns nil once the pass ended, ErrNotPairedMessage or ErrUnauthorizedMessage without a pass,
// ErrSyncTimeoutMessage when the pass outlives the timeout, ErrClosedMessage after Close, otherwise
// the pass's own error. The sync status carries the outcome either way.
//
// With the loop stopped (the background job) it runs a pass under the deadline, waiting for a
// pass in flight first; StartSync cancels it, which returns ErrSyncRunningMessage (the loop took
// over). With the loop running (Sync now in the foreground) it waits for the loop's next pass to
// end; a pass cancelled by StopSync never ends that wait, so it then returns the timeout.
func (c *Core) SyncNow(timeoutMs int64) error {
	done, err := c.enter()
	if err != nil {
		return err
	}
	defer done()
	if c.syncer == nil {
		return errNotPaired
	}
	switch c.syncer.Status().State {
	case syncclient.StateUnpaired:
		return errNotPaired
	case syncclient.StateUnauthorized:
		return errUnauthorized
	}
	ctx, cancel := context.WithTimeout(c.ctx, min(max(time.Duration(timeoutMs)*time.Millisecond, minSyncNow), maxSyncNow))
	defer cancel()
	err = c.syncer.SyncOnce(ctx)
	if !errors.Is(err, syncclient.ErrRunning) {
		return c.syncErr(ctx, err)
	}
	select {
	case <-c.syncer.Attempt(ctx):
		if c.syncer.Status().State == syncclient.StateUnauthorized {
			return errUnauthorized
		}
		return nil
	case <-ctx.Done():
		return c.syncErr(ctx, ctx.Err())
	}
}

// syncErr maps a sync client error from a call under ctx (c.ctx or a child) to the fixed
// messages Kotlin matches.
func (c *Core) syncErr(ctx context.Context, err error) error {
	switch {
	case err == nil:
		return nil
	case c.ctx.Err() != nil:
		return errClosed
	case errors.Is(err, syncclient.ErrNotPaired):
		return errNotPaired
	case errors.Is(err, syncclient.ErrRunning):
		return errSyncRunning
	case errors.Is(err, syncclient.ErrUnauthorized):
		return errUnauthorized
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return errSyncTimeout
	case errors.Is(err, context.Canceled):
		return errSyncRunning // StartSync took over from this pass
	default:
		return err
	}
}

// ParseLink parses a pairing link (whitespace ignored) for display. It returns ErrNotALinkMessage
// for anything else.
func ParseLink(text string) (*LinkInfo, error) {
	l, err := synclink.Parse(text)
	if err != nil {
		return nil, errNotALink
	}
	info := &LinkInfo{Kind: "pair"}
	if l.Kind == synclink.KindSetup {
		info.Kind = "setup"
	}
	addrs := l.URLs(core.DefaultHubPort)
	for i, u := range addrs {
		addrs[i] = strings.TrimPrefix(u, "https://")
	}
	info.Addresses = strings.Join(addrs, "\n")
	return info, nil
}

// Close stops sync, ends every open stream (each listener gets OnEnd once), waits for in-flight
// calls and passes, and closes the store. A second Close returns nil.
func (c *Core) Close() error {
	first := false
	c.closeOnce.Do(func() {
		first = true
		c.mu.Lock()
		c.closed = true
		c.mu.Unlock()
		c.cancel()
		c.shutdown()
		c.inflight.Wait()
		c.closeErr = c.closeStore()
		c.log.Info("core closed", "error", c.closeErr)
	})
	if !first {
		return nil
	}
	return c.closeErr
}
