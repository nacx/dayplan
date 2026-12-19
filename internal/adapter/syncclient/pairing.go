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
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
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
	if err := req.check(); err != nil {
		return core.Pairing{}, err
	}
	if err := checkPairRequest(req.request()); err != nil {
		return core.Pairing{}, err
	}
	_, pairing, err := pairWith(ctx, p, req)
	return pairing, err
}

// check validates what the store will refuse, before a single-use code is spent on the worker:
// https URLs, a lowercase hex SHA-256 fingerprint and a key of core.KeyLen bytes or none.
func (req PairRequest) check() error {
	if len(req.URLs) == 0 {
		return fmt.Errorf("%w: no worker URL", core.ErrInvalid)
	}
	for _, u := range req.URLs {
		if err := core.CheckWorkerURL(u); err != nil {
			return err
		}
	}
	if b, err := hex.DecodeString(req.Fingerprint); err != nil || len(b) != 32 || hex.EncodeToString(b) != req.Fingerprint {
		return fmt.Errorf("%w: the fingerprint must be 64 lowercase hex digits", core.ErrInvalid)
	}
	if req.Key != nil && len(req.Key) != core.KeyLen {
		return fmt.Errorf("%w: the sync key must be %d bytes", core.ErrInvalid, core.KeyLen)
	}
	return nil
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
func (c *Client) CreatePairingCode(ctx context.Context) (string, time.Time, error) {
	st, err := c.store.SyncState(ctx)
	switch {
	case err != nil:
		return "", time.Time{}, err
	case !st.Paired:
		return "", time.Time{}, ErrNotPaired
	case st.Progress.Unauthorized:
		return "", time.Time{}, ErrUnauthorized
	}
	var res *syncv1.CreatePairingCodeResponse
	err = newSession(st.Pairing, st.Progress.LastURL, c.cfg.discoverer, c.cfg.logger).call(ctx, pairTimeout, func(ctx context.Context, sc syncv1connect.SyncServiceClient) error {
		r, err := sc.CreatePairingCode(ctx, connect.NewRequest(&syncv1.CreatePairingCodeRequest{}))
		if err == nil {
			res = r.Msg
		}
		return err
	})
	switch {
	case err == nil:
		return res.GetCode(), res.GetExpiresAt().AsTime(), nil
	case classify(err) == classUnauthorized:
		return "", time.Time{}, fmt.Errorf("%w: %w", ErrUnauthorized, err)
	case errors.Is(err, ErrFingerprint):
		return "", time.Time{}, ErrFingerprint
	case classify(err) == classOffline:
		return "", time.Time{}, fmt.Errorf("%w: %s", ErrUnreachable, describe(err))
	}
	return "", time.Time{}, err
}

// Kick makes a running client read the pairing and sync now instead of at its next poll. It
// never blocks, and does nothing while the client isn't running.
func (c *Client) Kick() {
	select {
	case c.kick <- struct{}{}:
	default:
	}
}
