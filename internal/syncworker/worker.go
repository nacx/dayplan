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
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

// Limits (spec: Records, Push, Pull).
const (
	// MaxPushRecords is the most records one Push may carry.
	MaxPushRecords = 1000
	// MaxPushBytes is the largest encoded Push request accepted.
	MaxPushBytes = 4 << 20
	// MaxReadBytes is the transport cap on any request: larger ones fail RESOURCE_EXHAUSTED.
	MaxReadBytes = 8 << 20
	// MaxValueBytes is the largest record value.
	MaxValueBytes = 64 << 10
	// MaxNameBytes bounds a record's entity, ID, group and replica.
	MaxNameBytes = 256
	// MaxDeviceNameLen bounds a device name, in code points.
	MaxDeviceNameLen = 64
	// DefaultPullLimit is the page size of a Pull that asks for 0.
	DefaultPullLimit = 500
	// MaxPullLimit is the largest page a Pull returns; larger requests are clamped.
	MaxPullLimit = 1000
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

	errNotImplemented = errors.New("not implemented")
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
	heads *heads
}

// Open opens (creating it 0700 when missing) the worker's data directory dir: sync.db (0600),
// cert.pem and key.pem (0600, generated when missing).
func Open(_ context.Context, dir string, opts ...Option) (*Worker, error) {
	o := options{clock: systemClock{}, log: slog.New(slog.DiscardHandler), heartbeat: DefaultHeartbeat}
	for _, opt := range opts {
		opt(&o)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	return &Worker{dir: dir, opts: o, heads: &heads{}}, nil
}

// Close closes the worker's database.
func (w *Worker) Close() error { return nil }
