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

package syncctl

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
)

// Role is what this device is in sync.
type Role int

// The roles.
const (
	RoleOff Role = iota
	RoleHub
	RoleJoined
)

// AttentionAfter is how long sync may fail before the UI draws attention to it.
const AttentionAfter = 24 * time.Hour

// Status is this device's sync role and status.
type Status struct {
	Role  Role
	State syncclient.State
	// LastSuccess, PairedAt and FailingSince are zero when unknown or not applicable.
	LastSuccess  time.Time
	PairedAt     time.Time
	FailingSince time.Time
	Pending      int
	// LastError is a short reason for people; "" when nothing fails.
	LastError string
	Attention bool
	HasKey    bool
	// Hub is set only for RoleHub.
	Hub *HubStatus
}

// HubStatus is the state of the hub this Mac runs.
type HubStatus struct {
	Port           int
	Serving        bool
	Stopped        bool
	ListenError    string
	Addresses      []string // the manual addresses
	Fingerprint    string
	Advertising    bool
	DiscoveryError string
}

// Device is a device paired with this hub.
type Device struct {
	ID         string
	Name       string
	PairedAt   time.Time
	LastSeen   time.Time
	ThisDevice bool
}

// PairingLink is a link to show as a QR code and as text.
type PairingLink struct {
	Link            string
	ExpiresAt       time.Time
	Addresses       []string
	LANAddressFound bool
}

// Discovered is the current set of workers found on the local network.
type Discovered struct {
	Workers []Found
	// Error is why browsing fails; "" while it works.
	Error string
}

// Errors the controller returns; the handler maps them to Connect codes.
var (
	// ErrRole: the command doesn't apply to this device's role (FAILED_PRECONDITION).
	ErrRole = errors.New("syncctl: not available in this sync role")
	// ErrThisDevice: the hub's own device can't be revoked (FAILED_PRECONDITION).
	ErrThisDevice = errors.New("syncctl: this Mac can't be removed")
	// ErrNotServing: the hub isn't listening, or this device was removed (FAILED_PRECONDITION).
	ErrNotServing = errors.New("syncctl: sync isn't available")
	// ErrInvalid: invalid settings (INVALID_ARGUMENT).
	ErrInvalid = errors.New("syncctl: invalid")
	// ErrUnimplemented: contract stub.
	ErrUnimplemented = errors.New("syncctl: not implemented")
)

type config struct {
	log    *slog.Logger
	clock  core.Clock
	poll   time.Duration
	browse time.Duration
	port   int
}

// Option configures a Controller.
type Option func(*config)

// WithLogger sets the logger (default: discard).
func WithLogger(l *slog.Logger) Option { return func(c *config) { c.log = l } }

// WithClock sets the clock (default core.SystemClock).
func WithClock(cl core.Clock) Option { return func(c *config) { c.clock = cl } }

// WithStatusPoll sets how often a watched status is recomputed (default DefaultStatusPoll).
func WithStatusPoll(d time.Duration) Option { return func(c *config) { c.poll = d } }

// WithBrowseInterval sets how often a watched discovery browses (default DefaultBrowseInterval).
func WithBrowseInterval(d time.Duration) Option { return func(c *config) { c.browse = d } }

// WithDefaultPort sets the port BecomeHub listens on (default core.DefaultHubPort); tests pick
// a free one.
func WithDefaultPort(p int) Option { return func(c *config) { c.port = p } }

// Defaults.
const (
	DefaultStatusPoll     = time.Second
	DefaultBrowseInterval = 5 * time.Second
)

// Controller is the sync control.
type Controller struct {
	settings Settings
	client   Client
	open     OpenHub
	remove   RemoveHub
	browser  Browser
	network  Network
	cfg      config
}

// New returns a controller. It does nothing until Start.
func New(s Settings, c Client, open OpenHub, remove RemoveHub, b Browser, n Network, opts ...Option) *Controller {
	cfg := config{log: slog.New(slog.DiscardHandler), clock: core.SystemClock{}, poll: DefaultStatusPoll, browse: DefaultBrowseInterval, port: core.DefaultHubPort}
	for _, o := range opts {
		o(&cfg)
	}
	return &Controller{settings: s, client: c, open: open, remove: remove, browser: b, network: n, cfg: cfg}
}

// Start starts the hub when this device is one and it isn't stopped. It does nothing while off.
func (c *Controller) Start(_ context.Context) error { return nil }

// Close stops and closes the hub, if open.
func (c *Controller) Close() error { return nil }

// Status returns this device's sync status.
func (c *Controller) Status(_ context.Context) (Status, error) {
	return Status{}, ErrUnimplemented
}

// WatchStatus sends the current status, then each new one, until ctx ends (latest-value).
func (c *Controller) WatchStatus(_ context.Context) <-chan Status {
	ch := make(chan Status)
	close(ch)
	return ch
}

// BecomeHub makes this Mac the hub. Errors: ErrRole when sync isn't off.
func (c *Controller) BecomeHub(_ context.Context) (Status, error) {
	return Status{}, ErrUnimplemented
}

// Join pairs this device using a pairing or setup link. Errors: synclink.ErrInvalid,
// syncclient.ErrCodeRefused, syncclient.ErrUnreachable, syncclient.ErrFingerprint, ErrRole.
func (c *Controller) Join(_ context.Context, _ string) (Status, error) {
	return Status{}, ErrUnimplemented
}

// CreatePairingLink creates a one-time code and the link that carries it. Errors: ErrRole
// (off), ErrNotServing, syncclient.ErrUnreachable.
func (c *Controller) CreatePairingLink(_ context.Context) (PairingLink, error) {
	return PairingLink{}, ErrUnimplemented
}

// Devices lists the devices paired with this hub: this Mac first, then by paired time and ID.
// Errors: ErrRole.
func (c *Controller) Devices(_ context.Context) ([]Device, error) {
	return nil, ErrUnimplemented
}

// Revoke removes a device. Errors: ErrRole, ErrThisDevice, synchub.ErrNotFound.
func (c *Controller) Revoke(_ context.Context, _ string) error { return ErrUnimplemented }

// SetPort changes the hub's port. Errors: ErrInvalid, ErrRole.
func (c *Controller) SetPort(_ context.Context, _ int) (Status, error) {
	return Status{}, ErrUnimplemented
}

// SetAddresses replaces the manual addresses. Errors: ErrInvalid, ErrRole.
func (c *Controller) SetAddresses(_ context.Context, _ []string) (Status, error) {
	return Status{}, ErrUnimplemented
}

// StopHub stops serving, keeping everything. Errors: ErrRole.
func (c *Controller) StopHub(_ context.Context) (Status, error) {
	return Status{}, ErrUnimplemented
}

// StartHub resumes serving. Errors: ErrRole.
func (c *Controller) StartHub(_ context.Context) (Status, error) {
	return Status{}, ErrUnimplemented
}

// Reset unpairs this device and forgets the key; on a hub it also deletes the hub's data.
func (c *Controller) Reset(_ context.Context) (Status, error) {
	return Status{}, ErrUnimplemented
}

// WatchWorkers browses the local network while ctx lasts and sends the current set at once,
// then whenever it changes (latest-value).
func (c *Controller) WatchWorkers(_ context.Context) <-chan Discovered {
	ch := make(chan Discovered)
	close(ch)
	return ch
}
