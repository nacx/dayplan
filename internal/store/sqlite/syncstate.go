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
		st                               core.SyncState
		urls                             string
		success, failed, unauthz, paired int64
	)
	err := s.db.QueryRowContext(ctx, `SELECT device_id, token, fingerprint, urls, cursor, last_success_ms,
			last_error, last_error_ms, skipped, unauthorized, sync_key, paired_at_ms, last_url
			FROM sync_pairing WHERE id = 1`).
		Scan(&st.Pairing.DeviceID, &st.Pairing.Token, &st.Pairing.Fingerprint, &urls, &st.Progress.Cursor,
			&success, &st.Progress.LastError, &failed, &st.Progress.Skipped, &unauthz, &st.Pairing.Key, &paired,
			&st.Progress.LastURL)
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
	st.Pairing.PairedAt = fromMillis(paired)
	return st, nil
}

// Pair first makes the database file private, then, in one transaction, stores p (replacing
// any pairing, with its key and the time now), resets the progress and re-enqueues every stamped
// register into the outbox with a fresh seq, so the next sync pushes the replica's whole state.
// An invalid p wraps core.ErrInvalid; while this replica is the hub it fails with core.ErrHub;
// a failure stores nothing.
func (s *Store) Pair(ctx context.Context, p core.Pairing) error {
	return s.storePairing(ctx, "pair", p, func(ctx context.Context, tx *sql.Tx) error {
		if hub, err := isHub(ctx, tx); err != nil {
			return err
		} else if hub {
			return core.ErrHub
		}
		return nil
	})
}

// storePairing validates p, makes the database private and, in one transaction, runs before
// (when not nil), then stores p and re-enqueues every register.
func (s *Store) storePairing(ctx context.Context, op string, p core.Pairing, before func(context.Context, *sql.Tx) error) error {
	if err := validPairing(p); err != nil {
		return err
	}
	if err := sqlitedb.MakePrivate(s.path); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	urls, err := json.Marshal(p.URLs)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	var key any
	if p.Key != nil {
		key = p.Key
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if before != nil {
			if err := before(ctx, tx); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO sync_pairing (id, device_id, token, fingerprint, urls,
			sync_key, paired_at_ms) VALUES (1, ?, ?, ?, ?, ?, ?)`, p.DeviceID, p.Token, p.Fingerprint, string(urls),
			key, toMillis(s.clock.Now())); err != nil {
			return err
		}
		return requeue(ctx, tx)
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// requeue re-enqueues every stamped register into the outbox with a fresh seq.
func requeue(ctx context.Context, tx *sql.Tx) error {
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
}

// isHub reports whether the hub settings are stored.
func isHub(ctx context.Context, tx *sql.Tx) (bool, error) {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM sync_hub`).Scan(&n); err != nil {
		return false, fmt.Errorf("read the hub settings: %w", err)
	}
	return n > 0, nil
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
	if p.Key != nil && len(p.Key) != core.KeyLen {
		return fmt.Errorf("%w: the sync key must be %d bytes", core.ErrInvalid, core.KeyLen)
	}
	for _, u := range p.URLs {
		if err := core.CheckWorkerURL(u); err != nil {
			return err
		}
	}
	return nil
}

// Unpair deletes the stored pairing, its key and its progress. The outbox and the data stay. It
// is a no-op when unpaired, and fails with core.ErrHub while this replica is the hub.
func (s *Store) Unpair(ctx context.Context) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if hub, err := isHub(ctx, tx); err != nil {
			return err
		} else if hub {
			return core.ErrHub
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM sync_pairing WHERE id = 1`)
		return err
	})
	if err != nil {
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
			last_error_ms = ?, skipped = ?, unauthorized = ?, last_url = ? WHERE id = 1 AND device_id = ?`,
		p.Cursor, toMillis(p.LastSuccess), p.LastError, toMillis(p.LastErrorAt), p.Skipped, unauthz, p.LastURL, deviceID); err != nil {
		return fmt.Errorf("save sync progress: %w", err)
	}
	return nil
}

// HubConfig returns this replica's hub settings; the zero value when it is not the hub.
func (s *Store) HubConfig(ctx context.Context) (core.HubConfig, error) {
	var (
		cfg     core.HubConfig
		addrs   string
		stopped int
	)
	err := s.db.QueryRowContext(ctx, `SELECT port, addresses, stopped FROM sync_hub WHERE id = 1`).Scan(&cfg.Port, &addrs, &stopped)
	if errors.Is(err, sql.ErrNoRows) {
		return core.HubConfig{}, nil
	}
	if err != nil {
		return core.HubConfig{}, fmt.Errorf("hub settings: %w", err)
	}
	if err := json.Unmarshal([]byte(addrs), &cfg.Addresses); err != nil {
		return core.HubConfig{}, fmt.Errorf("hub settings: addresses: %w", err)
	}
	cfg.Enabled, cfg.Stopped = true, stopped != 0
	return cfg, nil
}

// BecomeHub stores the hub settings and the hub's own pairing in one transaction, after making
// the database private, and re-enqueues every register like Pair. It fails with
// core.ErrPrecondition when a pairing is already stored, and wraps core.ErrInvalid for invalid
// settings or pairing.
func (s *Store) BecomeHub(ctx context.Context, cfg core.HubConfig, p core.Pairing) error {
	addrs, err := hubArgs(cfg)
	if err != nil {
		return err
	}
	return s.storePairing(ctx, "become the hub", p, func(ctx context.Context, tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM sync_pairing) + (SELECT count(*) FROM sync_hub)`).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: sync is already on", core.ErrPrecondition)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO sync_hub (id, port, addresses, stopped) VALUES (1, ?, ?, ?)`,
			cfg.Port, addrs, boolInt(cfg.Stopped))
		return err
	})
}

// SetHubConfig updates the hub settings and replaces the hub's own pairing URLs with selfURLs
// in one transaction. It fails with core.ErrPrecondition when this replica is not the hub, and
// wraps core.ErrInvalid for invalid settings or URLs.
func (s *Store) SetHubConfig(ctx context.Context, cfg core.HubConfig, selfURLs []string) error {
	addrs, err := hubArgs(cfg)
	if err != nil {
		return err
	}
	if len(selfURLs) == 0 {
		return fmt.Errorf("%w: the hub needs a URL to reach itself", core.ErrInvalid)
	}
	for _, u := range selfURLs {
		if err := core.CheckWorkerURL(u); err != nil {
			return err
		}
	}
	urls, err := json.Marshal(selfURLs)
	if err != nil {
		return fmt.Errorf("set the hub settings: %w", err)
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE sync_hub SET port = ?, addresses = ?, stopped = ? WHERE id = 1`,
			cfg.Port, addrs, boolInt(cfg.Stopped))
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return fmt.Errorf("%w: this Mac is not the hub", core.ErrPrecondition)
		}
		_, err = tx.ExecContext(ctx, `UPDATE sync_pairing SET urls = ?, last_url = '' WHERE id = 1`, string(urls))
		return err
	})
	if err != nil {
		return fmt.Errorf("set the hub settings: %w", err)
	}
	return nil
}

// hubArgs validates cfg and returns its addresses as stored (a JSON array).
func hubArgs(cfg core.HubConfig) (string, error) {
	switch {
	case cfg.Port < core.MinHubPort || cfg.Port > core.MaxHubPort:
		return "", fmt.Errorf("%w: the hub port must be %d to %d", core.ErrInvalid, core.MinHubPort, core.MaxHubPort)
	case len(cfg.Addresses) > core.MaxHubAddresses:
		return "", fmt.Errorf("%w: at most %d manual addresses", core.ErrInvalid, core.MaxHubAddresses)
	}
	addrs := cfg.Addresses
	if addrs == nil {
		addrs = []string{}
	}
	b, err := json.Marshal(addrs)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// boolInt is b as a 0/1 column value.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ResetSync deletes the pairing (with its key and progress) and the hub settings in one
// transaction. The outbox and the data stay. It is a no-op when sync is off.
func (s *Store) ResetSync(ctx context.Context) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM sync_pairing WHERE id = 1`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM sync_hub WHERE id = 1`)
		return err
	})
	if err != nil {
		return fmt.Errorf("reset sync: %w", err)
	}
	return nil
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
