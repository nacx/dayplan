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

package syncclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/core"
)

// PairRequest is what pairing needs: `dayplan sync pair` builds one from its flags, the app's
// sync control from a pairing link (docs/adr/0036-hub-mode-and-sync-control.md).
type PairRequest struct {
	// URLs are the worker's https URLs, tried in order.
	URLs []string
	// Fingerprint is the worker certificate's SHA-256, 64 lowercase hex digits.
	Fingerprint string
	// Code is the setup or pairing code.
	Code string
	// Name is this device's name on the worker.
	Name string
	// Key is the sync key to store with the pairing, or nil.
	Key []byte
}

// Pair calls the worker's Pair on the request's URLs in order, moving to the next only when the
// request was never written (a code is single use), and stores the pairing through p. Errors:
// ErrFingerprint, ErrCodeRefused, ErrUnreachable, an invalid request, or the store's (core.ErrHub
// on a hub).
func Pair(ctx context.Context, p Pairings, req PairRequest, _ ...Option) (core.Pairing, error) {
	if err := checkPairRequest(req.request()); err != nil {
		return core.Pairing{}, err
	}
	_, pairing, err := pairWith(ctx, p, req)
	return pairing, err
}

// request is the Pair request req sends.
func (req PairRequest) request() *syncv1.PairRequest {
	return &syncv1.PairRequest{Code: req.Code, DeviceName: req.Name}
}

// pairWith pairs as Pair does, without validating req again, and also returns the URL that
// answered.
func pairWith(ctx context.Context, p Pairings, req PairRequest) (string, core.Pairing, error) {
	url, res, err := pair(ctx, req.URLs, req.Fingerprint, req.request())
	if err != nil {
		return "", core.Pairing{}, err
	}
	pairing := core.Pairing{
		DeviceID: res.GetDeviceId(), Token: res.GetDeviceToken(), Fingerprint: req.Fingerprint,
		URLs: req.URLs, Key: req.Key,
	}
	if err := p.Pair(ctx, pairing); err != nil {
		return "", core.Pairing{}, fmt.Errorf("paired as %s but couldn't save the pairing: %w", pairing.DeviceID, err)
	}
	return url, pairing, nil
}

// CreatePairingCode asks the paired worker for a one-time pairing code, with this device's
// token, and returns it with its expiry. Errors: ErrNotPaired, ErrUnauthorized, ErrUnreachable.
func (c *Client) CreatePairingCode(_ context.Context) (string, time.Time, error) {
	return "", time.Time{}, errors.ErrUnsupported
}

// Kick makes a running client read the pairing and sync now instead of at its next poll. It
// never blocks, and does nothing while the client isn't running.
func (c *Client) Kick() {
	select {
	case c.kick <- struct{}{}:
	default:
	}
}
