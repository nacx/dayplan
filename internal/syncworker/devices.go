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
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/nacx/dayplan/internal/sqlitedb"
)

// tokenBytes is the entropy of a device token (256 bits); it is sent base64url without padding.
const tokenBytes = 32

// codeBytes is the entropy of a pairing or setup code (128 bits); it is base32 without padding.
const codeBytes = 16

// codeEncoding encodes codes: uppercase base32 without padding, 26 characters.
var codeEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Code kinds in the codes table.
const (
	kindPair  = "pair"
	kindSetup = "setup"
)

// Device is a paired device.
type Device struct {
	// ID is a UUID.
	ID       string
	Name     string
	PairedAt time.Time
	// LastSeen is when the device last made an authenticated call, to within
	// LastSeenResolution; zero when it hasn't since pairing.
	LastSeen time.Time
}

// LastSeenResolution is the most often a device's last seen time is written.
const LastSeenResolution = time.Minute

// CreatePairingCode returns a fresh code (128 random bits, base32 without padding, 26
// characters) and its expiry; it deletes expired codes and the oldest beyond MaxPairingCodes.
func (w *Worker) CreatePairingCode(ctx context.Context) (string, time.Time, error) {
	code, err := newCode()
	if err != nil {
		return "", time.Time{}, err
	}
	now := w.opts.clock.Now()
	expires := now.Add(PairingCodeTTL)
	w.mu.Lock()
	defer w.mu.Unlock()
	err = sqlitedb.InTx(ctx, w.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM codes WHERE kind = ? AND expires_at <= ?", kindPair, now.UnixMilli()); err != nil {
			return fmt.Errorf("delete expired codes: %w", err)
		}
		// Keep the newest MaxPairingCodes-1 codes, by insertion order, so the new one makes
		// MaxPairingCodes.
		if _, err := tx.ExecContext(ctx, `DELETE FROM codes WHERE kind = ? AND rowid NOT IN
			(SELECT rowid FROM codes WHERE kind = ? ORDER BY rowid DESC LIMIT ?)`,
			kindPair, kindPair, MaxPairingCodes-1); err != nil {
			return fmt.Errorf("evict codes: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO codes (hash, kind, created_at, expires_at) VALUES (?, ?, ?, ?)",
			hashSecret(code), kindPair, now.UnixMilli(), expires.UnixMilli()); err != nil {
			return fmt.Errorf("store code: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return code, expires, nil
}

// Pair consumes a pairing code, or the setup code while no device is registered, and registers
// a device. The code is normalised first (uppercased; spaces and hyphens removed), so a setup
// code typed in groups still pairs. The name must be 1-64 code points, not blank after
// trimming, with no control characters. Errors: ErrInvalid (name; the code is kept),
// ErrPairingRefused.
func (w *Worker) Pair(ctx context.Context, code, name string) (Device, string, error) {
	if err := validDeviceName(name); err != nil {
		return Device{}, "", err
	}
	hash := hashSecret(normalizeCode(code))
	now := w.opts.clock.Now().UnixMilli()
	w.mu.Lock()
	defer w.mu.Unlock()
	var (
		d     Device
		token string
	)
	err := sqlitedb.InTx(ctx, w.db, func(tx *sql.Tx) error {
		var (
			kind    string
			expires sql.NullInt64
		)
		err := tx.QueryRowContext(ctx, "SELECT kind, expires_at FROM codes WHERE hash = ?", hash).Scan(&kind, &expires)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPairingRefused
		}
		if err != nil {
			return fmt.Errorf("read code: %w", err)
		}
		switch kind {
		case kindPair:
			if !expires.Valid || now >= expires.Int64 {
				return ErrPairingRefused
			}
		case kindSetup:
			if registered, err := hasDevices(ctx, tx); err != nil {
				return err
			} else if registered {
				return ErrPairingRefused
			}
		default:
			return ErrPairingRefused
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM codes WHERE hash = ?", hash); err != nil {
			return fmt.Errorf("consume code: %w", err)
		}
		d, token, err = w.insertDevice(ctx, tx, name)
		return err
	})
	if err != nil {
		return Device{}, "", err
	}
	w.opts.log.Info("device paired", "id", d.ID, "name", d.Name)
	return d, token, nil
}

// hasDevices reports whether any device is registered.
func hasDevices(ctx context.Context, tx *sql.Tx) (bool, error) {
	var n int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM devices").Scan(&n); err != nil {
		return false, fmt.Errorf("count devices: %w", err)
	}
	return n > 0, nil
}

// RegisterDevice registers a device with no code (hub mode); same name rule as Pair. It returns
// the device and its token. Errors: ErrInvalid.
func (w *Worker) RegisterDevice(ctx context.Context, name string) (Device, string, error) {
	if err := validDeviceName(name); err != nil {
		return Device{}, "", err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	var (
		d     Device
		token string
	)
	err := sqlitedb.InTx(ctx, w.db, func(tx *sql.Tx) error {
		var err error
		d, token, err = w.insertDevice(ctx, tx, name)
		return err
	})
	if err != nil {
		return Device{}, "", err
	}
	w.opts.log.Info("device registered", "id", d.ID, "name", d.Name)
	return d, token, nil
}

// insertDevice registers a device named name in tx and returns it with its new token.
func (w *Worker) insertDevice(ctx context.Context, tx *sql.Tx, name string) (Device, string, error) {
	token, err := newToken()
	if err != nil {
		return Device{}, "", err
	}
	d := Device{ID: uuid.NewString(), Name: name, PairedAt: w.opts.clock.Now().Truncate(time.Millisecond)}
	if _, err := tx.ExecContext(ctx, "INSERT INTO devices (id, name, token_hash, paired_at) VALUES (?, ?, ?, ?)",
		d.ID, d.Name, hashSecret(token), d.PairedAt.UnixMilli()); err != nil {
		return Device{}, "", fmt.Errorf("insert device: %w", err)
	}
	return d, token, nil
}

// SetupCode replaces the setup code while no device is registered. Errors: ErrRegistered.
func (w *Worker) SetupCode(ctx context.Context) (string, error) {
	code, err := newCode()
	if err != nil {
		return "", err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	err = sqlitedb.InTx(ctx, w.db, func(tx *sql.Tx) error {
		if registered, err := hasDevices(ctx, tx); err != nil {
			return err
		} else if registered {
			return ErrRegistered
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM codes WHERE kind = ?", kindSetup); err != nil {
			return fmt.Errorf("replace setup code: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO codes (hash, kind, created_at) VALUES (?, ?, ?)",
			hashSecret(code), kindSetup, w.opts.clock.Now().UnixMilli()); err != nil {
			return fmt.Errorf("store setup code: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return code, nil
}

// authenticate returns the device ID of a token. Errors: ErrUnauthenticated.
func (w *Worker) authenticate(ctx context.Context, token string) (string, error) {
	if !wellFormedToken(token) {
		return "", ErrUnauthenticated
	}
	var id string
	err := w.db.QueryRowContext(ctx, "SELECT id FROM devices WHERE token_hash = ?", hashSecret(token)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrUnauthenticated
	}
	if err != nil {
		return "", fmt.Errorf("authenticate: %w", err)
	}
	return id, nil
}

// touch records that device id just made an authenticated call: its last seen time is written
// when the one this process last wrote is LastSeenResolution old or more (or none), so a busy
// device costs at most one write a minute. A failure is logged and ignored.
func (w *Worker) touch(ctx context.Context, id string) {
	now := w.opts.clock.Now()
	w.seenMu.Lock()
	last, ok := w.seen[id]
	if ok && now.Sub(last) < LastSeenResolution && !now.Before(last) {
		w.seenMu.Unlock()
		return
	}
	w.seen[id] = now
	w.seenMu.Unlock()
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, err := w.db.ExecContext(context.WithoutCancel(ctx), "UPDATE devices SET last_seen = ? WHERE id = ?", now.UnixMilli(), id); err != nil {
		w.opts.log.Warn("record a device's last seen time", "id", id, "error", err)
	}
}

// Devices lists the paired devices by pairing time, then ID.
func (w *Worker) Devices(ctx context.Context) ([]Device, error) {
	rows, err := w.db.QueryContext(ctx, "SELECT id, name, paired_at, last_seen FROM devices ORDER BY paired_at, id")
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ds []Device
	for rows.Next() {
		var (
			d        Device
			at, seen int64
		)
		if err := rows.Scan(&d.ID, &d.Name, &at, &seen); err != nil {
			return nil, fmt.Errorf("list devices: %w", err)
		}
		d.PairedAt = time.UnixMilli(at)
		if seen != 0 {
			d.LastSeen = time.UnixMilli(seen)
		}
		ds = append(ds, d)
	}
	return ds, rows.Err()
}

// Revoke deletes a device's token: its later calls fail UNAUTHENTICATED, and its open Watch
// streams end at their next heartbeat. Errors: ErrNotFound.
func (w *Worker) Revoke(ctx context.Context, id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	res, err := w.db.ExecContext(ctx, "DELETE FROM devices WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("revoke device: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("revoke device: %w", err)
	} else if n == 0 {
		return fmt.Errorf("device %q: %w", id, ErrNotFound)
	}
	w.opts.log.Info("device revoked", "id", id)
	return nil
}

// validDeviceName applies the device name rule: 1 to MaxDeviceNameLen code points, valid UTF-8,
// not blank after trimming, no control characters (the proto's \p{Cc} pattern).
func validDeviceName(name string) error {
	n := utf8.RuneCountInString(name)
	switch {
	case n < 1 || n > MaxDeviceNameLen:
		return fmt.Errorf("%w: device name must be 1 to %d characters", ErrInvalid, MaxDeviceNameLen)
	case !utf8.ValidString(name):
		return fmt.Errorf("%w: device name is not valid UTF-8", ErrInvalid)
	case strings.TrimSpace(name) == "":
		return fmt.Errorf("%w: device name is blank", ErrInvalid)
	case strings.ContainsFunc(name, unicode.IsControl):
		return fmt.Errorf("%w: device name has a control character", ErrInvalid)
	}
	return nil
}

// newCode returns a new pairing or setup code: codeBytes random bytes in codeEncoding.
func newCode() (string, error) {
	b := make([]byte, codeBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return codeEncoding.EncodeToString(b), nil
}

// normalizeCode turns a code as a person may type it (lowercase, in hyphen- or space-separated
// groups) into the form it was issued in, before it is hashed.
func normalizeCode(code string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, code)
}

// newToken returns a new device token: tokenBytes random bytes, base64url without padding.
func newToken() (string, error) {
	b := make([]byte, tokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// wellFormedToken reports whether token has the shape newToken produces, so a malformed one is
// refused without a lookup.
func wellFormedToken(token string) bool {
	b, err := base64.RawURLEncoding.DecodeString(token)
	return err == nil && len(b) == tokenBytes
}

// hashSecret is how tokens and codes are stored: their SHA-256. Both are high-entropy random
// values, so no salt or slow hash is needed.
func hashSecret(s string) []byte {
	sum := sha256.Sum256([]byte(s))
	return sum[:]
}
