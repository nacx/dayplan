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
	"reflect"
	"strings"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
)

// Status returns this device's sync status.
func (c *Controller) Status(ctx context.Context) (Status, error) {
	cfg, err := c.settings.HubConfig(ctx)
	if err != nil {
		return Status{}, err
	}
	cs := c.client.Status()
	s := Status{Role: RoleOff, State: syncclient.StateUnpaired}
	switch {
	case cfg.Enabled:
		s.Role = RoleHub
	case cs.State != syncclient.StateUnpaired:
		s.Role = RoleJoined
	}
	if s.Role == RoleOff {
		return s, nil
	}
	if cs.State == syncclient.StateUnpaired {
		cs.State = syncclient.StateOffline // a hub whose own pairing is gone
	}
	s.State = cs.State
	s.LastSuccess = fromMillis(cs.LastSuccessMs)
	s.PairedAt = fromMillis(cs.PairedAtMs)
	s.Pending = max(cs.Pending, 0)
	s.HasKey = cs.HasKey
	failing := cs.State == syncclient.StateOffline && cs.LastError != ""
	if failing {
		s.FailingSince = fromMillis(cs.LastErrorMs)
	}
	if cs.LastError != "" && cs.State != syncclient.StateSyncing || cs.State == syncclient.StateUnauthorized {
		s.LastError = reason(cs.LastError, cs.State)
	}
	if s.Role == RoleHub {
		s.Hub = c.hubStatus(cfg.Port, cfg.Stopped, cfg.Addresses)
		// The hub's own replica fails only when the hub doesn't serve: the listen error is the
		// one to draw attention to.
		s.Attention = s.Hub.ListenError != ""
		return s, nil
	}
	s.Attention = cs.State == syncclient.StateUnauthorized || failing && c.failedTooLong(s)
	return s, nil
}

// failedTooLong reports whether sync has failed for more than AttentionAfter: since the last
// success, or since pairing when there was none.
func (c *Controller) failedTooLong(s Status) bool {
	since := s.LastSuccess
	if since.IsZero() {
		since = s.PairedAt
	}
	if since.IsZero() {
		since = s.FailingSince
	}
	return !since.IsZero() && c.cfg.clock.Now().Sub(since) > AttentionAfter
}

// hubStatus is the open hub's state with the stored settings.
func (c *Controller) hubStatus(port int, stopped bool, addrs []string) *HubStatus {
	h := &HubStatus{Port: port, Stopped: stopped, Addresses: append([]string{}, addrs...)}
	c.mu.Lock()
	hub := c.hub
	c.mu.Unlock()
	if hub == nil {
		return h
	}
	h.Fingerprint = hub.Fingerprint()
	served, err := hub.Running()
	h.Serving = served != 0
	if err != nil && !stopped {
		h.ListenError = listenReason(err)
	}
	advertising, err := hub.Advertising()
	h.Advertising = advertising
	if err != nil && h.Serving {
		h.DiscoveryError = err.Error()
	}
	return h
}

// listenReason is a listen error for people.
func listenReason(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "address already in use"):
		return "address already in use"
	case strings.Contains(msg, "permission denied"):
		return "permission denied"
	}
	if i := strings.LastIndex(msg, ": "); i >= 0 {
		return msg[i+2:]
	}
	return msg
}

// reason is the sync client's last error as a short reason for people.
func reason(msg string, state syncclient.State) string {
	switch {
	case state == syncclient.StateUnauthorized:
		return "This device was removed from sync"
	case strings.Contains(msg, "fingerprint"):
		return "The hub's certificate changed"
	case strings.HasPrefix(msg, "worker unreachable"):
		return "Couldn't reach the hub"
	case strings.HasPrefix(msg, "worker refused"):
		return "A change couldn't be synced"
	}
	return "Sync failed"
}

// fromMillis is Unix milliseconds as a time, zero for 0.
func fromMillis(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// WatchStatus sends the current status, then each new one, until ctx ends: the status is
// recomputed every poll interval and after every command, and sent when it changed. A slow
// reader gets the latest status (the channel holds one).
func (c *Controller) WatchStatus(ctx context.Context) <-chan Status {
	out := make(chan Status, 1)
	wake, unwatch := c.watch()
	go func() {
		defer close(out)
		defer unwatch()
		tick := time.NewTicker(c.cfg.poll)
		defer tick.Stop()
		var last *Status
		for {
			if s, err := c.Status(ctx); err == nil && (last == nil || !reflect.DeepEqual(*last, s)) {
				last = &s
				select { // drain a value nobody read yet: the newest wins
				case <-out:
				default:
				}
				out <- s
			} else if err != nil && ctx.Err() == nil {
				c.cfg.log.Warn("read the sync status", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			case <-wake:
			}
		}
	}()
	return out
}
