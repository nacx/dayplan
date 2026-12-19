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

package main

import (
	"context"
	"net/netip"
	"time"

	"github.com/nacx/dayplan/internal/adapter/mdns"
	"github.com/nacx/dayplan/internal/adapter/syncctl"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/internal/synclink"
)

// The mDNS responder adapted to the ports of the hub and the sync control
// (docs/adr/0036-hub-mode-and-sync-control.md). The adapters can't import each other, so main
// converts their plain types.

// advertiser publishes the hub through the responder.
type advertiser struct{ r *mdns.Responder }

func (a advertiser) Advertise(ctx context.Context, s synchub.Service) (func(), error) {
	return a.r.Advertise(ctx, mdns.Service{Instance: s.Instance, Port: s.Port, TXT: s.TXT})
}

// browser finds workers through the responder.
type browser struct{ r *mdns.Responder }

func (b browser) Browse(ctx context.Context, timeout time.Duration) ([]syncctl.Found, error) {
	found, err := b.r.Browse(ctx, timeout)
	out := make([]syncctl.Found, 0, len(found))
	for _, f := range found {
		out = append(out, syncctl.Found{Name: f.Instance, WorkerID: f.WorkerID})
	}
	return out, err
}

// network is this Mac's interface addresses and names.
type network struct{ r *mdns.Responder }

func (n network) Addrs() ([]netip.Addr, error) { return synclink.InterfaceAddrs() }
func (n network) LocalHostName() string        { return n.r.LocalHostName() }
func (n network) ComputerName() string         { return n.r.ComputerName() }

var (
	_ synchub.Advertiser = advertiser{}
	_ syncctl.Browser    = browser{}
	_ syncctl.Network    = network{}
)
