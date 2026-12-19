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

import "time"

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
}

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
}

// SyncState is the stored pairing and its progress. Paired is false when there is none.
type SyncState struct {
	Paired   bool
	Pairing  Pairing
	Progress SyncProgress
}
