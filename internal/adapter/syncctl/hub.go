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
	"strconv"
	"strings"
	"unicode"

	"github.com/nacx/dayplan/internal/core"
)

// maxDeviceName bounds the hub's own device name, in characters (the worker's limit).
const maxDeviceName = 64

// Start opens the hub when this Mac is one, and starts it unless the user stopped it. It does
// nothing while off or joined. A port that can't be bound is logged and shown in the status.
func (c *Controller) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cfg, err := c.settings.HubConfig(ctx)
	if err != nil || !cfg.Enabled {
		return err
	}
	hub, err := c.open(ctx)
	if err != nil {
		return fmt.Errorf("open the sync hub: %w", err)
	}
	c.hub = hub
	if !cfg.Stopped {
		_ = hub.Start(cfg.Port) // a listen error is kept by the hub for the status
	}
	c.notify()
	return nil
}

// Close stops and closes the hub, if open.
func (c *Controller) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hub == nil {
		return nil
	}
	err := c.hub.Close()
	c.hub = nil
	return err
}

// BecomeHub makes this Mac the hub: it opens a new worker (removing any left by an interrupted
// earlier attempt), registers this Mac with it, stores the hub settings and this Mac's pairing
// with a new sync key, then starts listening on the default port and advertising. A port that
// can't be bound still makes this Mac the hub, with the listen error in the status. Errors:
// ErrRole when sync isn't off.
func (c *Controller) BecomeHub(ctx context.Context) (Status, error) {
	c.mu.Lock()
	err := c.becomeHub(ctx)
	c.mu.Unlock()
	if err != nil {
		return Status{}, err
	}
	c.client.Kick()
	c.notify()
	return c.Status(ctx)
}

func (c *Controller) becomeHub(ctx context.Context) error {
	if role, err := c.role(ctx); err != nil {
		return err
	} else if role != RoleOff {
		return fmt.Errorf("%w: sync is already on", ErrRole)
	}
	// Off never owns a hub directory: one left here is from an attempt that didn't finish.
	if err := c.remove(); err != nil {
		return fmt.Errorf("remove an unfinished hub: %w", err)
	}
	hub, err := c.open(ctx)
	if err != nil {
		return fmt.Errorf("open the sync hub: %w", err)
	}
	undo := func(err error) error {
		_ = hub.Close()
		return errors.Join(err, c.remove())
	}
	dev, token, err := hub.RegisterDevice(ctx, deviceName(c.network.ComputerName()))
	if err != nil {
		return undo(fmt.Errorf("register this Mac: %w", err))
	}
	key := make([]byte, core.KeyLen)
	if _, err := rand.Read(key); err != nil {
		return undo(fmt.Errorf("create the sync key: %w", err))
	}
	port := c.cfg.port
	cfg := core.HubConfig{Enabled: true, Port: port}
	p := core.Pairing{DeviceID: dev.ID, Token: token, Fingerprint: hub.Fingerprint(), URLs: selfURLs(port), Key: key}
	if err := c.settings.BecomeHub(ctx, cfg, p); err != nil {
		return undo(fmt.Errorf("store the hub: %w", err))
	}
	c.hub = hub
	c.cfg.log.Info("this Mac is the sync hub", "fingerprint", hub.Fingerprint(), "port", port)
	_ = hub.Start(port) // a listen error is kept by the hub for the status
	return nil
}

// selfURLs are the URLs the hub's own replica reaches it at.
func selfURLs(port int) []string { return []string{"https://127.0.0.1:" + strconv.Itoa(port)} }

// deviceName is the hub's own device name: the computer name without control characters,
// trimmed, at most maxDeviceName characters; "This Mac" when nothing is left.
func deviceName(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(name, "")))
	if r := []rune(name); len(r) > maxDeviceName {
		name = strings.TrimSpace(string(r[:maxDeviceName]))
	}
	if name == "" {
		return "This Mac"
	}
	return name
}

// role is this device's sync role, from the stored settings.
func (c *Controller) role(ctx context.Context) (Role, error) {
	cfg, err := c.settings.HubConfig(ctx)
	if err != nil {
		return RoleOff, err
	}
	if cfg.Enabled {
		return RoleHub, nil
	}
	st, err := c.settings.SyncState(ctx)
	if err != nil {
		return RoleOff, err
	}
	if st.Paired {
		return RoleJoined, nil
	}
	return RoleOff, nil
}

// notify wakes every status watcher.
func (c *Controller) notify() {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	for ch := range c.watchers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// watch registers a wake-up channel until the returned function is called.
func (c *Controller) watch() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	c.wmu.Lock()
	c.watchers[ch] = struct{}{}
	c.wmu.Unlock()
	return ch, func() {
		c.wmu.Lock()
		delete(c.watchers, ch)
		c.wmu.Unlock()
	}
}
