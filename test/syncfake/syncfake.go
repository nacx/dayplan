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

// Package syncfake holds the fakes the acceptance harness and the e2e server share for the
// app's sync control (docs/adr/0036-hub-mode-and-sync-control.md): an in-memory mDNS bus and a
// fixed view of the machine's network. Tests and the e2e server only.
package syncfake

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/adapter/syncctl"
	"github.com/nacx/dayplan/internal/synchub"
)

// Bus is an in-memory local network for mDNS: hubs advertise on it, sync controls browse it and
// sync clients discover their worker on it. Every advertised service is reachable at
// https://127.0.0.1:<port>. Share one Bus between the Macs of a test.
type Bus struct {
	mu        sync.Mutex
	next      int
	services  map[int]synchub.Service
	calls     int
	browseErr error
}

// NewBus returns an empty bus.
func NewBus() *Bus { return &Bus{services: map[int]synchub.Service{}} }

var (
	_ synchub.Advertiser    = (*Bus)(nil)
	_ syncctl.Browser       = (*Bus)(nil)
	_ syncclient.Discoverer = (*Bus)(nil)
)

// Advertise implements synchub.Advertiser.
func (b *Bus) Advertise(_ context.Context, s synchub.Service) (func(), error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls++
	b.next++
	id := b.next
	s.TXT = maps.Clone(s.TXT)
	b.services[id] = s
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.services, id)
	}, nil
}

// Browse implements syncctl.Browser.
func (b *Bus) Browse(_ context.Context, _ time.Duration) ([]syncctl.Found, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls++
	if b.browseErr != nil {
		return nil, b.browseErr
	}
	var out []syncctl.Found
	for _, id := range slices.Sorted(maps.Keys(b.services)) {
		s := b.services[id]
		out = append(out, syncctl.Found{Name: s.Instance, WorkerID: s.TXT[synchub.TXTWorkerID]})
	}
	return out, nil
}

// Discover implements syncclient.Discoverer.
func (b *Bus) Discover(_ context.Context, fingerprint string) ([]string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls++
	var out []string
	for _, id := range slices.Sorted(maps.Keys(b.services)) {
		s := b.services[id]
		if s.TXT[synchub.TXTFingerprint] == fingerprint {
			out = append(out, fmt.Sprintf("https://127.0.0.1:%d", s.Port))
		}
	}
	return out, nil
}

// Services returns what is advertised now.
func (b *Bus) Services() []synchub.Service {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]synchub.Service, 0, len(b.services))
	for _, id := range slices.Sorted(maps.Keys(b.services)) {
		out = append(out, b.services[id])
	}
	return out
}

// Calls counts every Advertise, Browse and Discover call (a Mac with sync off makes none).
func (b *Bus) Calls() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.calls
}

// FailBrowse makes Browse fail with err (nil: works again), e.g. local network access denied.
func (b *Bus) FailBrowse(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.browseErr = err
}

// Network is a fixed syncctl.Network. By default it has no interface address and no Bonjour
// host name (so links carry no .local address), and the computer name "Test Mac".
type Network struct {
	mu       sync.Mutex
	addrs    []netip.Addr
	host     string
	computer string
}

// NewNetwork returns the default network.
func NewNetwork() *Network { return &Network{computer: "Test Mac"} }

var _ syncctl.Network = (*Network)(nil)

// Set replaces the interface addresses, the Bonjour host name and the computer name.
func (n *Network) Set(addrs []netip.Addr, localHost, computer string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.addrs, n.host, n.computer = slices.Clone(addrs), localHost, computer
}

// Addrs implements syncctl.Network.
func (n *Network) Addrs() ([]netip.Addr, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return slices.Clone(n.addrs), nil
}

// LocalHostName implements syncctl.Network.
func (n *Network) LocalHostName() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.host
}

// ComputerName implements syncctl.Network.
func (n *Network) ComputerName() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.computer
}

// FreePort returns a TCP port free on this machine right now, on every interface (as a hub
// listens). It picks below the kernels' ephemeral ranges (Linux 32768+, macOS 49152+): a port the
// kernel hands out to binds on :0 and to outgoing connections can be taken again between this
// check and the caller's listen, and a hub that can't listen is never advertised.
func FreePort() (int, error) {
	var lastErr error
	for range 200 {
		p := freePortMin + rand.IntN(freePortMax-freePortMin) //nolint:gosec // test port picking
		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", fmt.Sprintf(":%d", p))
		if err != nil {
			lastErr = err
			continue
		}
		_ = ln.Close()
		return p, nil
	}
	return 0, fmt.Errorf("no free port in %d-%d: %w", freePortMin, freePortMax, lastErr)
}

// The range FreePort picks from: registered ports below every common ephemeral range.
const (
	freePortMin = 20000
	freePortMax = 32000
)
