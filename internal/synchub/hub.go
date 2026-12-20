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

// Package synchub hosts the sync worker inside the Mac app (hub mode,
// docs/adr/0036-hub-mode-and-sync-control.md): the worker on its data directory behind a TLS
// listener that can move to another port, advertised on the local network while it listens. It
// is a host like cmd/dayplan-sync: it imports the worker, and exports only plain types, so the
// adapters that drive it never see the worker's.
package synchub

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/internal/syncworker"
)

// ServiceType is the DNS-SD service type the hub advertises (synclink.ServiceType).
const ServiceType = synclink.ServiceType

// TXT record keys and the advertisement's format version (defined in synclink, shared with the
// Android bridge).
const (
	TXTVersion     = synclink.TXTVersion
	TXTWorkerID    = synclink.TXTWorkerID
	TXTFingerprint = synclink.TXTFingerprint
	AdvertVersion  = synclink.AdvertVersion
)

// Service is what the hub advertises: its instance name, port and TXT record.
type Service struct {
	Instance string
	Port     int
	TXT      map[string]string
}

// Advertiser publishes the hub on the local network; stop withdraws it. main adapts the mDNS
// responder to it; tests use an in-memory fake.
type Advertiser interface {
	Advertise(ctx context.Context, s Service) (stop func(), err error)
}

// Device is a device paired with the hub.
type Device struct {
	ID, Name string
	PairedAt time.Time
	// LastSeen is zero when the device hasn't called the worker since pairing.
	LastSeen time.Time
}

// ErrNotFound is a Revoke of an unknown device.
var ErrNotFound = syncworker.ErrNotFound

// errClosed is a Start on a closed hub.
var errClosed = errors.New("synchub: closed")

type options struct {
	log        *slog.Logger
	clock      syncworker.Clock
	advertiser Advertiser
	instance   string
	heartbeat  time.Duration
	host       string
}

// Option configures a Hub.
type Option func(*options)

// WithLogger sets the logger (default: discard).
func WithLogger(l *slog.Logger) Option { return func(o *options) { o.log = l } }

// WithClock sets the worker's clock (default: the system clock).
func WithClock(c syncworker.Clock) Option { return func(o *options) { o.clock = c } }

// WithAdvertiser sets how the hub is advertised (default: not advertised).
func WithAdvertiser(a Advertiser) Option { return func(o *options) { o.advertiser = a } }

// WithInstanceName sets the advertised instance name (default "dayplan").
func WithInstanceName(name string) Option { return func(o *options) { o.instance = name } }

// WithHeartbeat sets the worker's Watch heartbeat (default syncworker.DefaultHeartbeat).
func WithHeartbeat(d time.Duration) Option { return func(o *options) { o.heartbeat = d } }

// WithListenHost sets the host the hub listens on (default "": every interface). Tests listen on
// 127.0.0.1.
func WithListenHost(h string) Option { return func(o *options) { o.host = h } }

// Hub is the embedded worker and its listener.
type Hub struct {
	opts options
	dir  string
	w    *syncworker.Worker

	mu        sync.Mutex
	closed    bool
	srv       *http.Server
	port      int   // served, 0 when not listening
	listenErr error // why the last Start failed
	stopAd    func()
	adErr     error // why the last advertisement failed
}

// Open opens (creating it on first use) the worker in dir. Nothing listens until Start.
func Open(ctx context.Context, dir string, opts ...Option) (*Hub, error) {
	o := options{log: slog.New(slog.DiscardHandler), instance: "dayplan"}
	for _, opt := range opts {
		opt(&o)
	}
	wopts := []syncworker.Option{syncworker.WithLogger(o.log)}
	if o.clock != nil {
		wopts = append(wopts, syncworker.WithClock(o.clock))
	}
	if o.heartbeat > 0 {
		wopts = append(wopts, syncworker.WithHeartbeat(o.heartbeat))
	}
	w, err := syncworker.Open(ctx, dir, wopts...)
	if err != nil {
		return nil, err
	}
	return &Hub{opts: o, dir: dir, w: w}, nil
}

// Start listens on port (closing any previous listener), serves the worker and advertises it. A
// listen error is returned and kept for Running; an advertising error is kept for Advertising
// and doesn't fail Start.
func (h *Hub) Start(port int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return errClosed
	}
	h.stopLocked()
	addr := net.JoinHostPort(h.opts.host, strconv.Itoa(port))
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", addr)
	if err != nil {
		h.listenErr = err
		h.opts.log.Warn("sync hub can't listen", "port", port, "error", err)
		return fmt.Errorf("listen on port %d: %w", port, err)
	}
	srv := h.w.NewServer(h.opts.log)
	go func() {
		if err := srv.ServeTLS(ln, "", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			h.opts.log.Warn("sync hub stopped serving", "port", port, "error", err)
		}
	}()
	h.srv, h.port, h.listenErr = srv, port, nil
	h.opts.log.Info("sync hub started", "addr", ln.Addr().String(), "fingerprint", h.w.Fingerprint(), "data", h.dir)
	h.advertiseLocked(port)
	return nil
}

// advertiseLocked advertises the hub on port, keeping any error for Advertising.
func (h *Hub) advertiseLocked(port int) {
	h.adErr = nil
	if h.opts.advertiser == nil {
		return
	}
	stop, err := h.opts.advertiser.Advertise(context.Background(), Service{
		Instance: h.opts.instance,
		Port:     port,
		TXT:      map[string]string{TXTVersion: AdvertVersion, TXTWorkerID: h.w.ID(), TXTFingerprint: h.w.Fingerprint()},
	})
	if err != nil {
		h.adErr = err
		h.opts.log.Warn("sync hub isn't advertised on the local network", "error", err)
		return
	}
	h.stopAd = stop
	h.opts.log.Info("sync hub advertised", "instance", h.opts.instance, "port", port)
}

// Stop closes the listener and its connections (open streams end) and withdraws the
// advertisement. Data is kept. Stopping a stopped hub does nothing.
func (h *Hub) Stop() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopLocked()
	h.listenErr = nil
	return nil
}

// stopLocked stops serving and advertising.
func (h *Hub) stopLocked() {
	if h.stopAd != nil {
		h.stopAd()
		h.stopAd = nil
	}
	h.adErr = nil
	if h.srv != nil {
		_ = h.srv.Close()
		h.opts.log.Info("sync hub stopped", "port", h.port)
		h.srv, h.port = nil, 0
	}
}

// Running reports the port being served, or 0 and the last listen error (nil when stopped).
func (h *Hub) Running() (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.port, h.listenErr
}

// Advertising reports whether the hub is advertised, or the last advertising error.
func (h *Hub) Advertising() (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.stopAd != nil, h.adErr
}

// Fingerprint is the worker certificate's fingerprint (lowercase hex SHA-256 of its DER).
func (h *Hub) Fingerprint() string { return h.w.Fingerprint() }

// WorkerID is the worker's stable ID.
func (h *Hub) WorkerID() string { return h.w.ID() }

// RegisterDevice registers a device with no code (this Mac) and returns it with its token.
func (h *Hub) RegisterDevice(ctx context.Context, name string) (Device, string, error) {
	d, token, err := h.w.RegisterDevice(ctx, name)
	if err != nil {
		return Device{}, "", err
	}
	return device(d), token, nil
}

// CreatePairingCode returns a one-time pairing code and its expiry.
func (h *Hub) CreatePairingCode(ctx context.Context) (string, time.Time, error) {
	return h.w.CreatePairingCode(ctx)
}

// Devices lists the paired devices by pairing time, then ID.
func (h *Hub) Devices(ctx context.Context) ([]Device, error) {
	ds, err := h.w.Devices(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Device, len(ds))
	for i, d := range ds {
		out[i] = device(d)
	}
	return out, nil
}

// device converts a worker device.
func device(d syncworker.Device) Device {
	return Device{ID: d.ID, Name: d.Name, PairedAt: d.PairedAt, LastSeen: d.LastSeen}
}

// Revoke removes a device: its token stops working and its streams end within a heartbeat.
// Errors: ErrNotFound.
func (h *Hub) Revoke(ctx context.Context, id string) error { return h.w.Revoke(ctx, id) }

// Close stops the hub and closes the worker. Later calls fail.
func (h *Hub) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	h.stopLocked()
	h.closed = true
	return h.w.Close()
}

// Remove deletes a hub's data directory; the hub must be closed. A directory that doesn't exist
// is fine; one that doesn't look like a worker's (no sync.db) is refused.
func Remove(dir string) error {
	if dir == "" {
		return errors.New("synchub: no data directory")
	}
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if _, err := os.Stat(filepath.Join(dir, "sync.db")); err != nil {
		return fmt.Errorf("synchub: %s is not a hub's data directory: %w", dir, err)
	}
	return os.RemoveAll(dir)
}
