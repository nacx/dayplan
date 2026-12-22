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
	"net/netip"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synchub"
)

// Settings is what the controller needs from the replica's storage; *sqlite.Store satisfies it
// (wired by main, ADR 0035's storage-port rule).
type Settings interface {
	SyncState(ctx context.Context) (core.SyncState, error)
	HubConfig(ctx context.Context) (core.HubConfig, error)
	BecomeHub(ctx context.Context, cfg core.HubConfig, p core.Pairing) error
	SetHubConfig(ctx context.Context, cfg core.HubConfig, selfURLs []string) error
	ResetSync(ctx context.Context) error
}

// Client is what the controller needs from the sync client. NewClientPort adapts a
// *syncclient.Client and the store to it.
type Client interface {
	Status() syncclient.Status
	Pair(ctx context.Context, req syncclient.PairRequest) (core.Pairing, error)
	CreatePairingCode(ctx context.Context) (string, time.Time, error)
	Kick()
	// Hold stops every sync request (no pass running or starting) until release.
	Hold(ctx context.Context) (release func(), err error)
}

// Hub is the embedded worker; *synchub.Hub satisfies it.
type Hub interface {
	Start(port int) error
	Stop() error
	Running() (int, error)
	Advertising() (bool, error)
	Fingerprint() string
	WorkerID() string
	RegisterDevice(ctx context.Context, name string) (synchub.Device, string, error)
	CreatePairingCode(ctx context.Context) (string, time.Time, error)
	Devices(ctx context.Context) ([]synchub.Device, error)
	Revoke(ctx context.Context, id string) error
	Close() error
}

var _ Hub = (*synchub.Hub)(nil)

// OpenHub opens the hub on its data directory (creating it on first use).
type OpenHub func(ctx context.Context) (Hub, error)

// RemoveHub deletes the hub's data directory; the hub is closed first.
type RemoveHub func() error

// Found is a worker seen on the local network.
type Found struct {
	Name     string
	WorkerID string
}

// Browser looks for workers on the local network.
type Browser interface {
	Browse(ctx context.Context, timeout time.Duration) ([]Found, error)
}

// Network is what the controller needs to know about this machine: its interface addresses and
// its names.
type Network interface {
	Addrs() ([]netip.Addr, error)
	// LocalHostName is the Bonjour host name, without ".local".
	LocalHostName() string
	// ComputerName is the user-visible name: the hub's device name and advertised instance.
	ComputerName() string
}

// clientPort is a *syncclient.Client with the storage pairing writes to.
type clientPort struct {
	*syncclient.Client
	pairings syncclient.Pairings
	opts     []syncclient.Option
}

// NewClientPort adapts c to Client: Pair goes through syncclient.Pair on p, with opts.
func NewClientPort(c *syncclient.Client, p syncclient.Pairings, opts ...syncclient.Option) Client {
	return clientPort{Client: c, pairings: p, opts: opts}
}

func (c clientPort) Pair(ctx context.Context, req syncclient.PairRequest) (core.Pairing, error) {
	return syncclient.Pair(ctx, c.pairings, req, c.opts...)
}
