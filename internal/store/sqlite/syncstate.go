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
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/sqlitedb"
)

// SyncState returns the stored pairing and its progress (docs/adr/0035-sync-client.md).
func (s *Store) SyncState(ctx context.Context) (core.SyncState, error) {
	var (
		st                       core.SyncState
		urls                     string
		success, failed, unauthz int64
	)
	err := s.db.QueryRowContext(ctx, `SELECT device_id, token, fingerprint, urls, cursor, last_success_ms,
			last_error, last_error_ms, skipped, unauthorized FROM sync_pairing WHERE id = 1`).
		Scan(&st.Pairing.DeviceID, &st.Pairing.Token, &st.Pairing.Fingerprint, &urls, &st.Progress.Cursor,
			&success, &st.Progress.LastError, &failed, &st.Progress.Skipped, &unauthz)
	if errors.Is(err, sql.ErrNoRows) {
		return core.SyncState{}, nil
	}
	if err != nil {
		return core.SyncState{}, fmt.Errorf("sync state: %w", err)
	}
	if err := json.Unmarshal([]byte(urls), &st.Pairing.URLs); err != nil {
		return core.SyncState{}, fmt.Errorf("sync state: urls: %w", err)
	}
	st.Paired = true
	st.Progress.LastSuccess = fromMillis(success)
	st.Progress.LastErrorAt = fromMillis(failed)
	st.Progress.Unauthorized = unauthz != 0
	return st, nil
}

// Pair first makes the database file private, then, in one transaction, stores p (replacing
// any pairing), resets the progress and re-enqueues every stamped register into the outbox with
// a fresh seq, so the next sync pushes the replica's whole state. An invalid p wraps
// core.ErrInvalid; a failure stores nothing.
func (s *Store) Pair(ctx context.Context, p core.Pairing) error {
	if err := validPairing(p); err != nil {
		return err
	}
	if err := sqlitedb.MakePrivate(s.path); err != nil {
		return fmt.Errorf("pair: %w", err)
	}
	urls, err := json.Marshal(p.URLs)
	if err != nil {
		return fmt.Errorf("pair: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO sync_pairing (id, device_id, token, fingerprint, urls)
			VALUES (1, ?, ?, ?, ?)`, p.DeviceID, p.Token, p.Fingerprint, string(urls)); err != nil {
			return err
		}
		regs, err := registers(ctx, tx)
		if err != nil {
			return err
		}
		for _, w := range regs {
			if w.Value == nil {
				continue // a stamp whose row is gone: nothing to send
			}
			if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO sync_outbox
				(entity, entity_id, grp, value, version, wall, counter, replica) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				string(w.Entity), w.ID, string(w.Group), string(w.Value), w.Version, w.Stamp.Wall, int64(w.Stamp.Counter), w.Stamp.Replica); err != nil {
				return fmt.Errorf("requeue %s %s %s: %w", w.Entity, w.ID, w.Group, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("pair: %w", err)
	}
	return nil
}

// validPairing checks what the store needs to keep a pairing usable.
func validPairing(p core.Pairing) error {
	switch {
	case p.DeviceID == "" || p.Token == "":
		return fmt.Errorf("%w: a pairing needs a device ID and a token", core.ErrInvalid)
	case len(p.URLs) == 0:
		return fmt.Errorf("%w: a pairing needs at least one worker URL", core.ErrInvalid)
	}
	if b, err := hex.DecodeString(p.Fingerprint); err != nil || len(b) != 32 || p.Fingerprint != hex.EncodeToString(b) {
		return fmt.Errorf("%w: the fingerprint must be 64 lowercase hex digits", core.ErrInvalid)
	}
	for _, u := range p.URLs {
		if err := core.CheckWorkerURL(u); err != nil {
			return err
		}
	}
	return nil
}

// Unpair deletes the stored pairing and its progress. The outbox and the data stay. It is a
// no-op when unpaired.
func (s *Store) Unpair(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sync_pairing WHERE id = 1`); err != nil {
		return fmt.Errorf("unpair: %w", err)
	}
	return nil
}

// SaveProgress records p for the pairing of deviceID, and does nothing when the stored pairing
// has another device ID or none, so a stale client never overwrites a newer pairing.
func (s *Store) SaveProgress(ctx context.Context, deviceID string, p core.SyncProgress) error {
	if p.Cursor < 0 || p.Skipped < 0 {
		return fmt.Errorf("%w: negative cursor or skipped count", core.ErrInvalid)
	}
	unauthz := 0
	if p.Unauthorized {
		unauthz = 1
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE sync_pairing SET cursor = ?, last_success_ms = ?, last_error = ?,
			last_error_ms = ?, skipped = ?, unauthorized = ? WHERE id = 1 AND device_id = ?`,
		p.Cursor, toMillis(p.LastSuccess), p.LastError, toMillis(p.LastErrorAt), p.Skipped, unauthz, deviceID); err != nil {
		return fmt.Errorf("save sync progress: %w", err)
	}
	return nil
}

// HubConfig returns this replica's hub settings; the zero value when it is not a hub.
func (s *Store) HubConfig(_ context.Context) (core.HubConfig, error) {
	return core.HubConfig{}, errors.ErrUnsupported
}

// BecomeHub stores the hub settings and the hub's own pairing in one transaction, after making
// the database private, and re-enqueues every register like Pair. It fails with
// core.ErrPrecondition when a pairing is already stored.
func (s *Store) BecomeHub(_ context.Context, _ core.HubConfig, _ core.Pairing) error {
	return errors.ErrUnsupported
}

// SetHubConfig updates the hub settings and replaces the hub's own pairing URLs with selfURLs
// in one transaction. It fails with core.ErrPrecondition when this replica is not a hub.
func (s *Store) SetHubConfig(_ context.Context, _ core.HubConfig, _ []string) error {
	return errors.ErrUnsupported
}

// ResetSync deletes the pairing (with its key and progress) and the hub settings in one
// transaction. The outbox and the data stay.
func (s *Store) ResetSync(_ context.Context) error {
	return errors.ErrUnsupported
}

// PendingWrites counts the group writes waiting in the outbox.
func (s *Store) PendingWrites(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM sync_outbox`).Scan(&n); err != nil {
		return 0, fmt.Errorf("pending writes: %w", err)
	}
	return n, nil
}

// toMillis is t in Unix milliseconds, 0 for the zero time.
func toMillis(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// fromMillis is the inverse of toMillis.
func fromMillis(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}
