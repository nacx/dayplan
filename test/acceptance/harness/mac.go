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

package harness

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/adapter/syncctl"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/test/syncfake"
)

// The store satisfies the sync control's storage port, as main wires it.
var _ syncctl.Settings = (*sqlite.Store)(nil)

// MacHeartbeat is the hub worker's Watch heartbeat in tests.
const MacHeartbeat = 50 * time.Millisecond

// Mac is a desktop with the app's sync control (docs/adr/0036-hub-mode-and-sync-control.md),
// wired as main wires it: a Desktop (store, core, running sync client), a syncctl.Controller
// over them with a real hub on HubDir and a free HubPort, the shared mDNS Bus and a fake
// Network, served on an HTTPS test server for the generated SyncControlService client.
// Restart relaunches the app on the same files.
type Mac struct {
	*Desktop
	bus     *syncfake.Bus
	network *syncfake.Network
	port    int
	control *syncctl.Controller
	srv     *httptest.Server
	client  dayplanv1connect.SyncControlServiceClient
}

// NewMac returns a Mac on the bus (shared with the test's other Macs) whose clock starts at
// start. Its sync client is started, like the app's; the controller is started too (it does
// nothing while sync is off).
func NewMac(t testing.TB, bus *syncfake.Bus, start time.Time) *Mac {
	t.Helper()
	port, err := syncfake.FreePort()
	if err != nil {
		t.Fatal(err)
	}
	m := &Mac{
		Desktop: NewDesktop(t, start, syncclient.WithDiscovery(bus)),
		bus:     bus,
		network: syncfake.NewNetwork(),
		port:    port,
	}
	t.Cleanup(m.close)
	m.Start()
	m.open(t)
	return m
}

// SyncControl is the generated client of the Mac's SyncControlService.
func (m *Mac) SyncControl() dayplanv1connect.SyncControlServiceClient { return m.client }

// Controller is the Mac's current controller (a new one after Restart).
func (m *Mac) Controller() *syncctl.Controller { return m.control }

// Network is the Mac's fake network view (interface addresses and names).
func (m *Mac) Network() *syncfake.Network { return m.network }

// HubDir is where the Mac's hub keeps its data.
func (m *Mac) HubDir() string { return filepath.Join(filepath.Dir(m.Path()), "hub") }

// HubPort is the port BecomeHub listens on (free when the Mac was made).
func (m *Mac) HubPort() int { return m.port }

// LoopbackAddress is "127.0.0.1:<HubPort>": links never carry loopback addresses by themselves,
// so tests that join over the network add it as a manual address.
func (m *Mac) LoopbackAddress() string { return fmt.Sprintf("127.0.0.1:%d", m.port) }

// Restart quits and relaunches the app: the controller and the sync client stop, the store and
// core reopen on the same file, and a new client and controller start.
func (m *Mac) Restart(t testing.TB) {
	t.Helper()
	m.close()
	m.Desktop.Restart(t)
	m.open(t)
}

func (m *Mac) open(t testing.TB) {
	t.Helper()
	log := slog.New(slog.NewTextHandler(m.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	dir := m.HubDir()
	m.control = syncctl.New(m.Store(), syncctl.NewClientPort(m.Client(), m.Store(), syncclient.WithLogger(log)),
		func(ctx context.Context) (syncctl.Hub, error) {
			return synchub.Open(ctx, dir, synchub.WithLogger(log), synchub.WithClock(m.Clock),
				synchub.WithAdvertiser(m.bus), synchub.WithHeartbeat(MacHeartbeat), synchub.WithListenHost("127.0.0.1"),
				synchub.WithInstanceName(m.network.ComputerName()))
		},
		func() error { return synchub.Remove(dir) },
		m.bus, m.network,
		syncctl.WithLogger(log), syncctl.WithClock(m.Clock), syncctl.WithDefaultPort(m.port),
		syncctl.WithStatusPoll(20*time.Millisecond), syncctl.WithBrowseInterval(20*time.Millisecond))
	if err := m.control.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(syncctl.NewHandler(m.control))
	m.srv = httptest.NewUnstartedServer(mux)
	m.srv.EnableHTTP2 = true
	m.srv.StartTLS()
	m.client = dayplanv1connect.NewSyncControlServiceClient(m.srv.Client(), m.srv.URL)
}

func (m *Mac) close() {
	if m.srv != nil {
		m.srv.CloseClientConnections()
		m.srv.Close()
		m.srv = nil
	}
	if m.control != nil {
		_ = m.control.Close()
		m.control = nil
	}
}
