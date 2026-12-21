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
	"errors"
	"net/netip"
	"sync"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synchub"
)

// fakeSettings is the storage port in memory.
type fakeSettings struct {
	mu   sync.Mutex
	hub  core.HubConfig
	st   core.SyncState
	fail error // returned by BecomeHub
}

func (f *fakeSettings) SyncState(context.Context) (core.SyncState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.st, nil
}

func (f *fakeSettings) HubConfig(context.Context) (core.HubConfig, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hub, nil
}

func (f *fakeSettings) BecomeHub(_ context.Context, cfg core.HubConfig, p core.Pairing) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	f.hub, f.st = cfg, core.SyncState{Paired: true, Pairing: p}
	return nil
}

func (f *fakeSettings) SetHubConfig(_ context.Context, cfg core.HubConfig, urls []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.hub.Enabled {
		return core.ErrPrecondition
	}
	f.hub = cfg
	f.st.Pairing.URLs = urls
	return nil
}

func (f *fakeSettings) ResetSync(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hub, f.st = core.HubConfig{}, core.SyncState{}
	return nil
}

// fakeClient reports a settable status.
type fakeClient struct {
	mu     sync.Mutex
	status syncclient.Status
	holds  int
	kicks  int
	pair   func(syncclient.PairRequest) (core.Pairing, error)
	code   func() (string, time.Time, error)
}

func (f *fakeClient) Status() syncclient.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeClient) set(s syncclient.Status) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = s
}

func (f *fakeClient) Pair(_ context.Context, req syncclient.PairRequest) (core.Pairing, error) {
	if f.pair == nil {
		return core.Pairing{}, errors.New("no pairing in this test")
	}
	return f.pair(req)
}

func (f *fakeClient) CreatePairingCode(context.Context) (string, time.Time, error) {
	if f.code == nil {
		return "", time.Time{}, errors.New("no code in this test")
	}
	return f.code()
}

func (f *fakeClient) Kick() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.kicks++
}

func (f *fakeClient) Hold(context.Context) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.holds++
	return func() {}, nil
}

// fakeHub is a hub that "listens" unless its port is in taken.
type fakeHub struct {
	mu      sync.Mutex
	taken   map[int]bool
	port    int
	err     error
	started []int
	devices []synchub.Device
	closed  bool
	adErr   error
}

func (h *fakeHub) Start(port int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.started = append(h.started, port)
	if h.taken[port] {
		h.port, h.err = 0, errors.New("listen tcp :7443: bind: address already in use")
		return h.err
	}
	h.port, h.err = port, nil
	return nil
}

func (h *fakeHub) Stop() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.port, h.err = 0, nil
	return nil
}

func (h *fakeHub) Running() (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.port, h.err
}

func (h *fakeHub) Advertising() (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.port != 0 && h.adErr == nil, h.adErr
}

func (h *fakeHub) Fingerprint() string { return fp }
func (h *fakeHub) WorkerID() string    { return "worker" }

func (h *fakeHub) RegisterDevice(_ context.Context, name string) (synchub.Device, string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d := synchub.Device{ID: "11111111-1111-4111-8111-111111111111", Name: name, PairedAt: time.Unix(1, 0)}
	h.devices = append(h.devices, d)
	return d, "token", nil
}

func (h *fakeHub) CreatePairingCode(context.Context) (string, time.Time, error) {
	return "GEZDGNBVGY3TQOJQGEZDGNBVGY", time.Unix(600, 0), nil
}

func (h *fakeHub) Devices(context.Context) ([]synchub.Device, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]synchub.Device{}, h.devices...), nil
}

func (h *fakeHub) Revoke(_ context.Context, id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, d := range h.devices {
		if d.ID == id {
			h.devices = append(h.devices[:i], h.devices[i+1:]...)
			return nil
		}
	}
	return synchub.ErrNotFound
}

func (h *fakeHub) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	return nil
}

// fakeNet is a fixed network.
type fakeNet struct {
	addrs []netip.Addr
	host  string
}

func (n fakeNet) Addrs() ([]netip.Addr, error) { return n.addrs, nil }
func (n fakeNet) LocalHostName() string        { return n.host }
func (n fakeNet) ComputerName() string         { return "Studio Mac" }

// fakeBrowser returns a fixed set; when gate is set, the first Browse waits for it to close.
type fakeBrowser struct {
	mu    sync.Mutex
	found []Found
	err   error
	calls int
	gate  chan struct{}
}

func (b *fakeBrowser) Browse(ctx context.Context, _ time.Duration) ([]Found, error) {
	if b.gate != nil {
		select {
		case <-b.gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls++
	return append([]Found{}, b.found...), b.err
}

// rig is a controller over fakes.
type rig struct {
	c        *Controller
	settings *fakeSettings
	client   *fakeClient
	hub      *fakeHub
	opens    int
	removes  int
	browser  *fakeBrowser
	clock    *settableClock
}

type settableClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *settableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *settableClock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

var t0 = time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)

func newRig(opts ...Option) *rig {
	r := &rig{
		settings: &fakeSettings{}, client: &fakeClient{status: syncclient.Status{State: syncclient.StateUnpaired}},
		hub: &fakeHub{taken: map[int]bool{}}, browser: &fakeBrowser{}, clock: &settableClock{now: t0},
	}
	open := func(context.Context) (Hub, error) { r.opens++; return r.hub, nil }
	remove := func() error { r.removes++; return nil }
	r.c = New(r.settings, r.client, open, remove, r.browser, fakeNet{host: "Studio-Mac"},
		append([]Option{WithClock(r.clock), WithDefaultPort(7443), WithStatusPoll(5 * time.Millisecond), WithBrowseInterval(5 * time.Millisecond)}, opts...)...)
	return r
}
