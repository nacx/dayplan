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

package core

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

// Pairing is this replica's registration with one sync worker, stored by the replica and read
// by the sync client (docs/adr/0035-sync-client.md).
type Pairing struct {
	// DeviceID is the worker's ID for this device, a UUID.
	DeviceID string
	// Token is the bearer token the worker issued at pairing. It is a secret: never log it.
	Token string
	// Fingerprint is the lowercase hex SHA-256 of the worker's DER certificate, pinned.
	Fingerprint string
	// URLs are the worker's addresses, tried in order; there is at least one.
	URLs []string
	// Key is the sync key, KeyLen bytes, or nil for a pairing made without one (the CLI, before
	// docs/adr/0036-hub-mode-and-sync-control.md). It is a secret: never log it.
	Key []byte
	// PairedAt is when the pairing was stored; zero for pairings stored before it was recorded.
	PairedAt time.Time
}

// KeyLen is the length of a sync key, in bytes.
const KeyLen = 32

// SyncProgress is what the sync client records about the current pairing.
type SyncProgress struct {
	// Cursor is the worker sequence number applied up to, Pull's after_seq.
	Cursor int64
	// LastSuccess is when a sync pass last succeeded; zero means never.
	LastSuccess time.Time
	// LastError is the last failure's message, "" when the last pass succeeded; LastErrorAt
	// is when it happened.
	LastError   string
	LastErrorAt time.Time
	// Skipped counts the invalid records skipped since pairing.
	Skipped int64
	// Unauthorized is set when the worker rejected the device token.
	Unauthorized bool
	// LastURL is the worker URL that last answered, tried first; "" when none has.
	LastURL string
}

// CheckWorkerURL reports whether u can be a worker URL: an absolute https URL with a host and no
// user info, query or fragment. The certificate pin works only over TLS, so an http URL would
// send codes and tokens in clear (ADR 0035). Errors wrap ErrInvalid.
func CheckWorkerURL(u string) error {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || p.Host == "" || p.User != nil || p.RawQuery != "" || p.ForceQuery || p.Fragment != "" || p.Opaque != "" {
		return fmt.Errorf("%w: a worker URL must be https://host[:port][/path], got %q", ErrInvalid, u)
	}
	return nil
}

// SyncState is the stored pairing and its progress. Paired is false when there is none.
type SyncState struct {
	Paired   bool
	Pairing  Pairing
	Progress SyncProgress
}

// HubConfig is this Mac's hub settings (docs/adr/0036-hub-mode-and-sync-control.md). The zero
// value (Enabled false) means this replica is not a hub.
type HubConfig struct {
	Enabled bool
	// Port is the port the hub listens on, MinHubPort..MaxHubPort.
	Port int
	// Addresses are the manual addresses pairing links carry, at most MaxHubAddresses.
	Addresses []string
	// Stopped is set while the user has stopped the hub; it then doesn't listen.
	Stopped bool
}

// Hub limits and defaults.
const (
	DefaultHubPort  = 7443
	MinHubPort      = 1024
	MaxHubPort      = 65535
	MaxHubAddresses = 10
)

// ErrHub is a pairing command refused because this replica is the sync hub: reset sync first.
var ErrHub = errors.New("this Mac is the sync hub")
