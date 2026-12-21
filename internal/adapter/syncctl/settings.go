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
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/internal/synclink"
)

// Devices lists the devices paired with this hub: this Mac first, then by paired time and ID.
// Errors: ErrRole when this device isn't the hub.
func (c *Controller) Devices(ctx context.Context) ([]Device, error) {
	hub, st, err := c.openHub(ctx)
	if err != nil {
		return nil, err
	}
	ds, err := hub.Devices(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Device, len(ds))
	for i, d := range ds {
		out[i] = Device{ID: d.ID, Name: d.Name, PairedAt: d.PairedAt, LastSeen: d.LastSeen, ThisDevice: d.ID == st.Pairing.DeviceID}
	}
	slices.SortStableFunc(out, func(a, b Device) int {
		switch {
		case a.ThisDevice != b.ThisDevice:
			if a.ThisDevice {
				return -1
			}
			return 1
		case !a.PairedAt.Equal(b.PairedAt):
			return a.PairedAt.Compare(b.PairedAt)
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out, nil
}

// Revoke removes a device from this hub. Errors: ErrRole, ErrThisDevice, synchub.ErrNotFound.
func (c *Controller) Revoke(ctx context.Context, id string) error {
	hub, st, err := c.openHub(ctx)
	if err != nil {
		return err
	}
	if id == st.Pairing.DeviceID {
		return ErrThisDevice
	}
	name := ""
	if ds, err := hub.Devices(ctx); err == nil {
		if i := slices.IndexFunc(ds, func(d synchub.Device) bool { return d.ID == id }); i >= 0 {
			name = ds[i].Name
		}
	}
	if err := hub.Revoke(ctx, id); err != nil {
		return err
	}
	c.cfg.log.Info("device revoked", "id", id, "name", name)
	c.notify()
	return nil
}

// openHub returns the open hub and the stored state. Errors: ErrRole when this device isn't the
// hub, ErrNotServing when the hub couldn't be opened at launch.
func (c *Controller) openHub(ctx context.Context) (Hub, core.SyncState, error) {
	cfg, err := c.settings.HubConfig(ctx)
	if err != nil {
		return nil, core.SyncState{}, err
	}
	if !cfg.Enabled {
		return nil, core.SyncState{}, fmt.Errorf("%w: this Mac isn't the hub", ErrRole)
	}
	st, err := c.settings.SyncState(ctx)
	if err != nil {
		return nil, core.SyncState{}, err
	}
	c.mu.Lock()
	hub := c.hub
	c.mu.Unlock()
	if hub == nil {
		return nil, core.SyncState{}, fmt.Errorf("%w: the hub isn't open", ErrNotServing)
	}
	return hub, st, nil
}

// SetPort saves the hub's port and moves the hub's own pairing to it, then restarts the listener
// on it unless the hub is stopped. A port that can't be bound is still saved (the status shows
// why); the current port again changes nothing. Errors: ErrInvalid, ErrRole.
func (c *Controller) SetPort(ctx context.Context, port int) (Status, error) {
	if port < core.MinHubPort || port > core.MaxHubPort {
		return Status{}, fmt.Errorf("%w: the port must be %d to %d", ErrInvalid, core.MinHubPort, core.MaxHubPort)
	}
	return c.updateHub(ctx, func(cfg *core.HubConfig) bool {
		if cfg.Port == port {
			return false
		}
		cfg.Port = port
		return true
	})
}

// SetAddresses replaces the manual addresses pairing links carry. Errors: ErrInvalid, ErrRole.
func (c *Controller) SetAddresses(ctx context.Context, addrs []string) (Status, error) {
	if len(addrs) > core.MaxHubAddresses {
		return Status{}, fmt.Errorf("%w: at most %d addresses", ErrInvalid, core.MaxHubAddresses)
	}
	seen := map[string]bool{}
	for _, a := range addrs {
		if err := synclink.CheckAddress(a); err != nil {
			return Status{}, fmt.Errorf("%w: %w", ErrInvalid, err)
		}
		if seen[a] {
			return Status{}, fmt.Errorf("%w: %q given twice", ErrInvalid, a)
		}
		seen[a] = true
	}
	return c.updateHub(ctx, func(cfg *core.HubConfig) bool {
		if slices.Equal(cfg.Addresses, addrs) {
			return false
		}
		cfg.Addresses = slices.Clone(addrs)
		return true
	})
}

// StopHub stops serving and advertising; everything else is kept, and the hub stays stopped
// across restarts. Stopping a stopped hub changes nothing. Errors: ErrRole.
func (c *Controller) StopHub(ctx context.Context) (Status, error) {
	return c.updateHub(ctx, func(cfg *core.HubConfig) bool {
		if cfg.Stopped {
			return false
		}
		cfg.Stopped = true
		return true
	})
}

// StartHub resumes serving on the configured port. Starting a running hub changes nothing; a
// port that can't be bound shows in the status. Errors: ErrRole.
func (c *Controller) StartHub(ctx context.Context) (Status, error) {
	return c.updateHub(ctx, func(cfg *core.HubConfig) bool {
		if !cfg.Stopped {
			return false
		}
		cfg.Stopped = false
		return true
	})
}

// updateHub applies change to the stored hub settings and, when it changed them, saves them
// (with the hub's own pairing on the port) and makes the open hub match: stopped, or listening on
// the port. A hub that isn't running when it should (it failed to listen) is retried even when
// nothing changed.
func (c *Controller) updateHub(ctx context.Context, change func(*core.HubConfig) bool) (Status, error) {
	c.mu.Lock()
	err := c.updateHubLocked(ctx, change)
	c.mu.Unlock()
	if err != nil {
		return Status{}, err
	}
	c.client.Kick()
	c.notify()
	return c.Status(ctx)
}

func (c *Controller) updateHubLocked(ctx context.Context, change func(*core.HubConfig) bool) error {
	cfg, err := c.settings.HubConfig(ctx)
	if err != nil {
		return err
	}
	if !cfg.Enabled {
		return fmt.Errorf("%w: this Mac isn't the hub", ErrRole)
	}
	if change(&cfg) {
		if err := c.settings.SetHubConfig(ctx, cfg, selfURLs(cfg.Port)); err != nil {
			return err
		}
		c.cfg.log.Info("hub settings changed", "port", cfg.Port, "addresses", len(cfg.Addresses), "stopped", cfg.Stopped)
	}
	if c.hub == nil {
		if c.hub, err = c.open(ctx); err != nil {
			return fmt.Errorf("open the sync hub: %w", err)
		}
	}
	served, _ := c.hub.Running()
	switch {
	case cfg.Stopped && served != 0:
		return c.hub.Stop()
	case !cfg.Stopped && served != cfg.Port:
		_ = c.hub.Start(cfg.Port) // a listen error is kept by the hub for the status
	}
	return nil
}

// Reset unpairs this device and forgets the sync key; on a hub it also stops and closes the hub
// and deletes its data and devices. Local data stays. Resetting while off changes nothing.
func (c *Controller) Reset(ctx context.Context) (Status, error) {
	// No pass may run across the reset: one in flight would finish with the forgotten pairing,
	// so an unpaired device would still send requests.
	release, err := c.client.Hold(ctx)
	if err != nil {
		return Status{}, err
	}
	c.mu.Lock()
	err = c.reset(ctx)
	c.mu.Unlock()
	release()
	if err != nil {
		return Status{}, err
	}
	c.client.Kick()
	c.notify()
	return c.Status(ctx)
}

func (c *Controller) reset(ctx context.Context) error {
	role, err := c.role(ctx)
	if err != nil || role == RoleOff {
		return err
	}
	if c.hub != nil {
		if err := c.hub.Close(); err != nil {
			c.cfg.log.Warn("close the sync hub", "error", err)
		}
		c.hub = nil
	}
	if err := c.settings.ResetSync(ctx); err != nil {
		return err
	}
	if role == RoleHub {
		if err := c.remove(); err != nil {
			// The settings are gone: the next BecomeHub removes the directory again.
			c.cfg.log.Warn("delete the hub's data", "error", err)
		}
	}
	c.cfg.log.Info("sync reset", "role", map[Role]string{RoleHub: "hub", RoleJoined: "joined"}[role])
	return nil
}
