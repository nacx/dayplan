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

package sqlite

import (
	"context"
	"errors"

	"github.com/nacx/dayplan/internal/core"
)

// errNotImplemented marks the sync-state methods until they are built.
var errNotImplemented = errors.New("sqlite: not implemented")

// SyncState returns the stored pairing and its progress (docs/adr/0035-sync-client.md).
func (s *Store) SyncState(_ context.Context) (core.SyncState, error) {
	return core.SyncState{}, errNotImplemented
}

// Pair first makes the database file private, then, in one transaction, stores p (replacing
// any pairing), resets the progress and re-enqueues every stamped register into the outbox with
// a fresh seq, so the next sync pushes the replica's whole state. An invalid p wraps
// core.ErrInvalid; a failure stores nothing.
func (s *Store) Pair(_ context.Context, _ core.Pairing) error { return errNotImplemented }

// Unpair deletes the stored pairing and its progress. The outbox and the data stay. It is a
// no-op when unpaired.
func (s *Store) Unpair(_ context.Context) error { return errNotImplemented }

// SaveProgress records p for the pairing of deviceID, and does nothing when the stored pairing
// has another device ID or none, so a stale client never overwrites a newer pairing.
func (s *Store) SaveProgress(_ context.Context, _ string, _ core.SyncProgress) error {
	return errNotImplemented
}

// PendingWrites counts the group writes waiting in the outbox.
func (s *Store) PendingWrites(_ context.Context) (int, error) { return 0, errNotImplemented }
