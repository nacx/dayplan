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

// Device is a paired device.
type Device struct {
	// ID is a UUID.
	ID       string
	Name     string
	PairedAt time.Time
}

// CreatePairingCode returns a fresh code (128 random bits, base32 without padding, 26
// characters) and its expiry; it deletes expired codes and the oldest beyond MaxPairingCodes.
func (w *Worker) CreatePairingCode(_ context.Context) (string, time.Time, error) {
	return "", time.Time{}, errNotImplemented
}

// Pair consumes a pairing code, or the setup code while no device is registered, and registers
// a device. The code is normalised first (uppercased; spaces and hyphens removed), so a setup
// code typed in groups still pairs. The name must be 1-64 code points, not blank after
// trimming, with no control characters. Errors: ErrInvalid (name; the code is kept),
// ErrPairingRefused.
func (w *Worker) Pair(_ context.Context, _, _ string) (Device, string, error) {
	return Device{}, "", errNotImplemented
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
func (w *Worker) SetupCode(_ context.Context) (string, error) { return "", errNotImplemented }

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

// Devices lists the paired devices by pairing time, then ID.
func (w *Worker) Devices(ctx context.Context) ([]Device, error) {
	rows, err := w.db.QueryContext(ctx, "SELECT id, name, paired_at FROM devices ORDER BY paired_at, id")
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ds []Device
	for rows.Next() {
		var (
			d  Device
			at int64
		)
		if err := rows.Scan(&d.ID, &d.Name, &at); err != nil {
			return nil, fmt.Errorf("list devices: %w", err)
		}
		d.PairedAt = time.UnixMilli(at)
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
