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
	"time"
)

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
// the device and its token.
func (w *Worker) RegisterDevice(_ context.Context, _ string) (Device, string, error) {
	return Device{}, "", errNotImplemented
}

// SetupCode replaces the setup code while no device is registered. Errors: ErrRegistered.
func (w *Worker) SetupCode(_ context.Context) (string, error) { return "", errNotImplemented }

// Devices lists the paired devices by pairing time, then ID.
func (w *Worker) Devices(_ context.Context) ([]Device, error) { return nil, errNotImplemented }

// Revoke deletes a device's token. Errors: ErrNotFound.
func (w *Worker) Revoke(_ context.Context, _ string) error { return errNotImplemented }
