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

package syncctl

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synclink"
)

// Join pairs this device with a worker using a pairing link (its sync key is stored) or a setup
// link (a new sync key is created: this device is the worker's first). Errors: synclink.ErrInvalid,
// syncclient.ErrCodeRefused, syncclient.ErrUnreachable, syncclient.ErrFingerprint, ErrRole when
// sync isn't off.
func (c *Controller) Join(ctx context.Context, text string) (Status, error) {
	l, err := synclink.Parse(text)
	if err != nil {
		return Status{}, err
	}
	c.mu.Lock()
	err = c.join(ctx, l)
	c.mu.Unlock()
	if err != nil {
		c.cfg.log.Info("join failed", "kind", joinFailure(err))
		return Status{}, err
	}
	c.client.Kick()
	c.notify()
	return c.Status(ctx)
}

func (c *Controller) join(ctx context.Context, l synclink.Link) error {
	if role, err := c.role(ctx); err != nil {
		return err
	} else if role != RoleOff {
		return fmt.Errorf("%w: sync is already on", ErrRole)
	}
	key := l.Key
	if l.Kind == synclink.KindSetup {
		key = make([]byte, core.KeyLen)
		if _, err := rand.Read(key); err != nil {
			return fmt.Errorf("create the sync key: %w", err)
		}
	}
	_, err := c.client.Pair(ctx, syncclient.PairRequest{
		URLs:        l.URLs(core.DefaultHubPort),
		Fingerprint: l.Fingerprint,
		Code:        l.Code,
		Name:        syncclient.DeviceName(c.network.ComputerName(), thisMac),
		Key:         key,
	})
	if err != nil {
		return err
	}
	c.cfg.log.Info("joined a sync worker", "fingerprint", l.Fingerprint, "first device", l.Kind == synclink.KindSetup)
	return nil
}

// joinFailure names a failed join's kind for the log (never the link or its code).
func joinFailure(err error) string {
	switch {
	case errors.Is(err, synclink.ErrInvalid):
		return "not a link"
	case errors.Is(err, syncclient.ErrCodeRefused):
		return "code refused"
	case errors.Is(err, syncclient.ErrFingerprint):
		return "certificate mismatch"
	case errors.Is(err, syncclient.ErrUnreachable):
		return "unreachable"
	case errors.Is(err, ErrRole):
		return "sync already on"
	}
	return "other"
}

// CreatePairingLink creates a one-time pairing code on this device's worker and returns the link
// carrying it with the addresses (on a hub, computed now: LAN, .local, manual, Tailscale; on a
// joined device, its pairing's), the fingerprint and the sync key when held. Errors: ErrRole when
// off, ErrNotServing when the hub doesn't listen or this device was removed,
// syncclient.ErrUnreachable when a joined device's worker doesn't answer.
func (c *Controller) CreatePairingLink(ctx context.Context) (PairingLink, error) {
	role, err := c.role(ctx)
	if err != nil {
		return PairingLink{}, err
	}
	st, err := c.settings.SyncState(ctx)
	if err != nil {
		return PairingLink{}, err
	}
	l := synclink.Link{Kind: synclink.KindPair, Fingerprint: st.Pairing.Fingerprint, Key: st.Pairing.Key}
	var out PairingLink
	switch role {
	case RoleOff:
		return PairingLink{}, fmt.Errorf("%w: sync is off", ErrRole)
	case RoleHub:
		cfg, err := c.settings.HubConfig(ctx)
		if err != nil {
			return PairingLink{}, err
		}
		c.mu.Lock()
		hub := c.hub
		c.mu.Unlock()
		if hub == nil {
			return PairingLink{}, fmt.Errorf("%w: the hub isn't running", ErrNotServing)
		}
		port, _ := hub.Running()
		if port == 0 {
			return PairingLink{}, fmt.Errorf("%w: the hub isn't listening", ErrNotServing)
		}
		addrs, err := c.network.Addrs()
		if err != nil {
			c.cfg.log.Warn("list this Mac's addresses", "error", err)
		}
		l.Addresses = synclink.Addresses(addrs, c.network.LocalHostName(), port, cfg.Addresses)
		out.LANAddressFound = slices.ContainsFunc(addrs, synclink.IsLAN)
		if l.Code, out.ExpiresAt, err = hub.CreatePairingCode(ctx); err != nil {
			return PairingLink{}, err
		}
	case RoleJoined:
		if st.Progress.Unauthorized {
			return PairingLink{}, fmt.Errorf("%w: this device was removed from sync", ErrNotServing)
		}
		l.Addresses = st.Pairing.URLs
		l.Code, out.ExpiresAt, err = c.client.CreatePairingCode(ctx)
		switch {
		case errors.Is(err, syncclient.ErrUnauthorized):
			return PairingLink{}, fmt.Errorf("%w: this device was removed from sync", ErrNotServing)
		case err != nil:
			return PairingLink{}, err
		}
	}
	if len(l.Addresses) == 0 {
		return PairingLink{}, fmt.Errorf("%w: this Mac has no network address; add one in Hub settings", ErrNotServing)
	}
	if out.Link, err = l.Encode(); err != nil {
		// Not the caller's input: never INVALID_ARGUMENT.
		return PairingLink{}, fmt.Errorf("encode the pairing link: %v", err) //nolint:errorlint // deliberately unwrapped
	}
	out.Addresses = l.Addresses
	c.cfg.log.Info("pairing code created", "expires", out.ExpiresAt)
	return out, nil
}
