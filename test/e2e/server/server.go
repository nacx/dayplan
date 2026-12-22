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
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nacx/dayplan/internal/adapter/apphttp"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/adapter/notify"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/adapter/syncctl"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/internal/testutil"
	"github.com/nacx/dayplan/test/syncfake"
)

// apiPrefix is the path prefix of the Connect services the UI calls, as main mounts them.
const apiPrefix = "/dayplan.v1."

// maxDelay bounds /__e2e/delay so a typo cannot hang a test run.
const maxDelay = 30 * time.Second

// server wires the real stack like main.go does, but lets the tests swap it for a fresh one.
type server struct {
	dataDir string
	ui      fs.FS
	clock   *testutil.Settable
	delay   atomic.Int64 // nanoseconds added before every API call

	mu         sync.Mutex // serialises resets
	resets     int
	store      *sqlite.Store
	stopNotify context.CancelFunc // ends the current core's notify.Run
	faults     atomic.Pointer[faultStore]
	api        atomic.Pointer[http.Handler]
	syncer     *syncclient.Client  // the current core's sync client
	control    *syncctl.Controller // the current core's sync control
	bus        atomic.Pointer[syncfake.Bus]
	other      *otherHub // the hub /__e2e/sync/hub stands up, per reset
	network    atomic.Pointer[syncfake.Network]
	planner    atomic.Pointer[core.Service]
	notes      atomic.Pointer[recorder] // what the current core's notify.Run delivered

	reportsMu sync.Mutex
	reports   []apphttp.Report // the UI's reports since the last reset
}

// record keeps a UI report for /__e2e/reports.
func (s *server) record(r apphttp.Report) {
	s.reportsMu.Lock()
	defer s.reportsMu.Unlock()
	s.reports = append(s.reports, r)
}

// handleReports returns the UI's reports since the last reset, as JSON.
func (s *server) handleReports(w http.ResponseWriter, _ *http.Request) {
	s.reportsMu.Lock()
	reports := append([]apphttp.Report{}, s.reports...)
	s.reportsMu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reports)
}

func newServer(dataDir string, ui fs.FS) *server {
	return &server{dataDir: dataDir, ui: ui, clock: &testutil.Settable{}}
}

// routes returns the handler: the API (delayed and swapped on reset), the control endpoints
// and the built UI.
func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /__e2e/reset", s.handleReset)
	mux.HandleFunc("POST /__e2e/clock", s.handleClock)
	mux.HandleFunc("POST /__e2e/delay", s.handleDelay)
	mux.HandleFunc("POST /__e2e/fail", s.handleFail)
	mux.HandleFunc("GET /__e2e/reports", s.handleReports)
	mux.HandleFunc("GET /__e2e/notifications", s.handleNotifications)
	mux.HandleFunc("POST /__e2e/respond", s.handleRespond)
	mux.HandleFunc("POST /__e2e/sync/hub", s.handleSyncHub)
	mux.HandleFunc("POST /__e2e/sync/hub/state", s.handleSyncHubState)
	mux.HandleFunc("POST /__e2e/sync/advertise", s.handleSyncAdvertise)
	mux.HandleFunc("POST /__e2e/sync/peer", s.handleSyncPeer)
	// The app's own routing (apphttp.Route), inside the Wails asset server's response
	// semantics (a response without a status is a 501), so the browser sees what the app's
	// webview sees.
	route := apphttp.Route(apiPrefix, http.HandlerFunc(s.serveAPI), apphttp.Options{
		Logger:   slog.Default(),
		LogPath:  "e2e",
		OnReport: s.record,
	})
	mux.Handle("/", apphttp.WebviewSemantics(route(http.FileServerFS(s.ui))))
	return mux
}

// reset replaces the database, the core and the API handler with fresh ones, sets the clock
// to now, clears any delay or pending failures, and delivers the new core's reminders to a
// fresh recorder, as the app delivers them to macOS.
func (s *server) reset(ctx context.Context, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.resets++
	dir := filepath.Join(s.dataDir, strconv.Itoa(s.resets))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	s.clock.Set(now)
	store, err := sqlite.Open(ctx, filepath.Join(dir, "dayplan.db"), sqlite.WithClock(s.clock))
	if err != nil {
		return err
	}
	faults := &faultStore{Store: store}
	// The clock jumps (setNow) instead of time passing: notice it within 50 ms.
	planner, err := core.New(ctx, faults, s.clock, core.WithReminderCheck(50*time.Millisecond))
	if err != nil {
		_ = store.Close()
		return err
	}
	path, plannerAPI := connectapi.NewHandler(planner)
	mux := http.NewServeMux()
	mux.Handle(path, plannerAPI)
	if err := s.resetSync(ctx, dir, planner, store, mux); err != nil {
		_ = store.Close()
		return err
	}
	var api http.Handler = mux
	s.delay.Store(0)
	s.faults.Store(faults)
	s.reportsMu.Lock()
	s.reports = nil
	s.reportsMu.Unlock()
	s.api.Store(&api)
	s.planner.Store(planner)

	if s.stopNotify != nil {
		s.stopNotify()
	}
	notifyCtx, stop := context.WithCancel(context.Background())
	s.stopNotify = stop
	notes := &recorder{}
	s.notes.Store(notes)
	go notify.Run(notifyCtx, planner, notes, s.clock, slog.Default())

	old := s.store
	s.store = store
	if old != nil {
		_ = old.Close()
	}
	return nil
}

// resetSync replaces the sync client and the sync control with fresh ones over the new core and
// store, as main wires them, with a real hub on dir/hub at a free port and an in-memory mDNS bus,
// and mounts the sync control on mux.
func (s *server) resetSync(ctx context.Context, dir string, planner *core.Service, store *sqlite.Store, mux *http.ServeMux) error {
	s.stopSync()
	port, err := syncfake.FreePort()
	if err != nil {
		return err
	}
	bus, network := syncfake.NewBus(), syncfake.NewNetwork()
	// A Bonjour host name, as every Mac has, so links always carry an address.
	network.Set(nil, "dayplan-e2e", "Test Mac")
	log := slog.Default()
	syncer := syncclient.New(planner, store, syncclient.WithLogger(log), syncclient.WithClock(s.clock),
		syncclient.WithDiscovery(bus),
		// Retry quickly: specs stop and restart the other hub and expect the device back within
		// expect's 5 s; the app's 1 s → 5 min backoff can be at its 4 s step by then.
		syncclient.WithBackoff(100*time.Millisecond, 500*time.Millisecond))
	hubDir := filepath.Join(dir, "hub")
	control := syncctl.New(store, syncctl.NewClientPort(syncer, store, syncclient.WithLogger(log)),
		func(ctx context.Context) (syncctl.Hub, error) {
			return synchub.Open(ctx, hubDir, synchub.WithLogger(log), synchub.WithClock(s.clock),
				synchub.WithAdvertiser(bus), synchub.WithInstanceName(network.ComputerName()),
				synchub.WithListenHost("127.0.0.1"))
		},
		func() error { return synchub.Remove(hubDir) },
		bus, network,
		syncctl.WithLogger(log), syncctl.WithClock(s.clock), syncctl.WithDefaultPort(port))
	syncer.Start()
	if err := control.Start(ctx); err != nil {
		syncer.Stop()
		return err
	}
	s.syncer, s.control = syncer, control
	s.bus.Store(bus)
	s.network.Store(network)
	mux.Handle(syncctl.NewHandler(control))
	return nil
}

// stopSync stops the current sync client and closes the current sync control.
func (s *server) stopSync() {
	if s.other != nil {
		s.other.close()
		s.other = nil
	}
	if s.control != nil {
		_ = s.control.Close()
		s.control = nil
	}
	if s.syncer != nil {
		s.syncer.Stop()
		s.syncer = nil
	}
}

func (s *server) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopSync()
	if s.stopNotify != nil {
		s.stopNotify()
	}
	if s.store != nil {
		_ = s.store.Close()
	}
}

func (s *server) serveAPI(w http.ResponseWriter, r *http.Request) {
	if d := time.Duration(s.delay.Load()); d > 0 {
		t := time.NewTimer(d)
		select {
		case <-t.C:
		case <-r.Context().Done():
			t.Stop()
			return
		}
	}
	(*s.api.Load()).ServeHTTP(w, r)
}

func (s *server) handleReset(w http.ResponseWriter, r *http.Request) {
	now, err := parseNow(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.reset(r.Context(), now); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleClock(w http.ResponseWriter, r *http.Request) {
	now, err := parseNow(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.clock.Set(now)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleDelay(w http.ResponseWriter, r *http.Request) {
	ms, err := parseCount(r, "ms")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	d := time.Duration(ms) * time.Millisecond
	if d > maxDelay {
		http.Error(w, fmt.Sprintf("ms must be at most %d", maxDelay.Milliseconds()), http.StatusBadRequest)
		return
	}
	s.delay.Store(int64(d))
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleFail(w http.ResponseWriter, r *http.Request) {
	n, err := parseCount(r, "n")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.faults.Load().failNext(n)
	w.WriteHeader(http.StatusNoContent)
}

// handleNotifications returns what the current core's reminders showed, as JSON.
func (s *server) handleNotifications(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.notes.Load().snapshot())
}

// snoozes are the snooze choices /__e2e/respond accepts.
var snoozes = map[string]domain.Snooze{
	"10m":      domain.SnoozeTenMinutes,
	"1h":       domain.SnoozeOneHour,
	"tomorrow": domain.SnoozeTomorrow,
}

// handleRespond answers a notification with a snooze, as the user does from the alert's
// Options menu: {"taskId": "...", "snooze": "10m" | "1h" | "tomorrow"}.
func (s *server) handleRespond(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TaskID string `json:"taskId"`
		Snooze string `json:"snooze"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	snooze, ok := snoozes[req.Snooze]
	if !ok {
		http.Error(w, "snooze must be 10m, 1h or tomorrow", http.StatusBadRequest)
		return
	}
	notify.Respond(r.Context(), s.planner.Load(), s.clock, notify.Response{TaskID: req.TaskID, Snooze: snooze}, slog.Default())
	w.WriteHeader(http.StatusNoContent)
}

// recorder is the e2e server's notify.Notifier: it allows notifications and records what the
// app would show and withdraw.
type recorder struct {
	mu   sync.Mutex
	seen notifications
}

// notifications is what /__e2e/notifications returns.
type notifications struct {
	Sent           []notification `json:"sent"`
	Withdrawn      []string       `json:"withdrawn"`
	Authorizations int            `json:"authorizations"`
}

type notification struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Day   string `json:"day"`
}

func (n *recorder) Authorize() (bool, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seen.Authorizations++
	return true, nil
}

func (n *recorder) Send(x notify.Notification) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seen.Sent = append(n.seen.Sent, notification(x))
	return nil
}

func (n *recorder) Withdraw(id string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seen.Withdrawn = append(n.seen.Withdrawn, id)
}

// snapshot copies what was recorded, with empty lists rather than null.
func (n *recorder) snapshot() notifications {
	n.mu.Lock()
	defer n.mu.Unlock()
	return notifications{
		Sent:           append([]notification{}, n.seen.Sent...),
		Withdrawn:      append([]string{}, n.seen.Withdrawn...),
		Authorizations: n.seen.Authorizations,
	}
}

// parseNow reads the RFC 3339 "now" query parameter, in the server's local time zone (the
// core's day rules use the clock's zone).
func parseNow(r *http.Request) (time.Time, error) {
	v := r.URL.Query().Get("now")
	if v == "" {
		return time.Time{}, errors.New("now is required (RFC 3339)")
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(v))
	if err != nil {
		return time.Time{}, fmt.Errorf("now: %w", err)
	}
	return t.Local(), nil
}

// parseCount reads a non-negative integer query parameter.
func parseCount(r *http.Request, name string) (int64, error) {
	n, err := strconv.ParseInt(r.URL.Query().Get(name), 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer", name)
	}
	return n, nil
}

// errInjected is what a failing write returns; the core reports it as an internal error.
var errInjected = errors.New("e2e: injected store failure")

// faultStore is the real store, except that the next k writes fail (for rollback tests).
type faultStore struct {
	*sqlite.Store
	failing atomic.Int64
}

func (f *faultStore) failNext(n int64) { f.failing.Store(n) }

// Apply fails while failures are pending, and otherwise writes through.
func (f *faultStore) Apply(ctx context.Context, m core.Mutation) (core.Stamps, error) {
	for {
		n := f.failing.Load()
		if n <= 0 {
			return f.Store.Apply(ctx, m)
		}
		if f.failing.CompareAndSwap(n, n-1) {
			return nil, errInjected
		}
	}
}
