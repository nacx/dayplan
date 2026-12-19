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
	"log/slog"
	"time"

	"github.com/nacx/dayplan/internal/syncworker"
)

// ServiceType is the DNS-SD service type the hub advertises.
const ServiceType = "_dayplan-sync._tcp"

// TXT record keys and the advertisement's format version.
const (
	TXTVersion     = "v"
	TXTWorkerID    = "id"
	TXTFingerprint = "fp"
	AdvertVersion  = "1"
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

// ErrUnsupported is returned by the contract stubs until the hub is built.
var ErrUnsupported = errors.ErrUnsupported

type options struct {
	log        *slog.Logger
	clock      syncworker.Clock
	advertiser Advertiser
	instance   string
	heartbeat  time.Duration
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

// Hub is the embedded worker and its listener.
type Hub struct {
	opts options //nolint:unused // used once the hub is built (slice 5)
}

// Open opens (creating it on first use) the worker in dir. Nothing listens until Start.
func Open(_ context.Context, _ string, _ ...Option) (*Hub, error) {
	return nil, ErrUnsupported
}

// Start listens on port on every interface (closing any previous listener), serves the worker
// and advertises it. A listen error is returned and kept for Running; an advertising error is
// kept for Advertising and doesn't fail Start.
func (h *Hub) Start(_ int) error { return ErrUnsupported }

// Stop closes the listener (open streams end) and withdraws the advertisement. Data is kept.
func (h *Hub) Stop() error { return ErrUnsupported }

// Running reports the port being served, or 0 and the last listen error.
func (h *Hub) Running() (int, error) { return 0, ErrUnsupported }

// Advertising reports whether the hub is advertised, or the last advertising error.
func (h *Hub) Advertising() (bool, error) { return false, ErrUnsupported }

// Fingerprint is the worker certificate's fingerprint (lowercase hex SHA-256 of its DER).
func (h *Hub) Fingerprint() string { return "" }

// WorkerID is the worker's stable ID.
func (h *Hub) WorkerID() string { return "" }

// RegisterDevice registers a device with no code (this Mac) and returns it with its token.
func (h *Hub) RegisterDevice(_ context.Context, _ string) (Device, string, error) {
	return Device{}, "", ErrUnsupported
}

// CreatePairingCode returns a one-time pairing code and its expiry.
func (h *Hub) CreatePairingCode(_ context.Context) (string, time.Time, error) {
	return "", time.Time{}, ErrUnsupported
}

// Devices lists the paired devices by pairing time, then ID.
func (h *Hub) Devices(_ context.Context) ([]Device, error) { return nil, ErrUnsupported }

// Revoke removes a device. Errors: ErrNotFound.
func (h *Hub) Revoke(_ context.Context, _ string) error { return ErrUnsupported }

// Close stops the hub and closes the worker.
func (h *Hub) Close() error { return nil }

// Remove deletes a hub's data directory; the hub must be closed.
func Remove(_ string) error { return ErrUnsupported }
