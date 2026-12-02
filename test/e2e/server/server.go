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
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

// maxDelay bounds /__e2e/delay so a typo cannot hang a test run.
const maxDelay = 30 * time.Second

// server wires the real stack like main.go does, but lets the tests swap it for a fresh one.
type server struct {
	dataDir string
	ui      fs.FS
	clock   *testClock
	delay   atomic.Int64 // nanoseconds added before every API call

	mu      sync.Mutex // serialises resets
	resets  int
	store   *sqlite.Store
	faults  atomic.Pointer[faultStore]
	api     atomic.Pointer[http.Handler]
	apiPath string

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
	return &server{dataDir: dataDir, ui: ui, clock: &testClock{}}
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
	// The app's own routing (apphttp.Route), inside the Wails asset server's response
	// semantics (a response without a status is a 501), so the browser sees what the app's
	// webview sees.
	route := apphttp.Route(s.apiPath, http.HandlerFunc(s.serveAPI), apphttp.Options{
		Logger:   slog.Default(),
		LogPath:  "e2e",
		OnReport: s.record,
	})
	mux.Handle("/", apphttp.WebviewSemantics(route(http.FileServerFS(s.ui))))
	return mux
}

// reset replaces the database, the core and the API handler with fresh ones, sets the clock
// to now and clears any delay or pending failures.
func (s *server) reset(ctx context.Context, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.resets++
	dir := filepath.Join(s.dataDir, strconv.Itoa(s.resets))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	store, err := sqlite.Open(ctx, filepath.Join(dir, "dayplan.db"))
	if err != nil {
		return err
	}
	faults := &faultStore{Store: store}
	s.clock.set(now)
	planner, err := core.New(ctx, faults, s.clock)
	if err != nil {
		_ = store.Close()
		return err
	}
	path, api := connectapi.NewHandler(planner)
	s.apiPath = path
	s.delay.Store(0)
	s.faults.Store(faults)
	s.reportsMu.Lock()
	s.reports = nil
	s.reportsMu.Unlock()
	s.api.Store(&api)

	old := s.store
	s.store = store
	if old != nil {
		_ = old.Close()
	}
	return nil
}

func (s *server) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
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
	s.clock.set(now)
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

// testClock is a core.Clock the tests move with /__e2e/clock.
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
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
func (f *faultStore) Apply(ctx context.Context, m core.Mutation) error {
	for {
		n := f.failing.Load()
		if n <= 0 {
			return f.Store.Apply(ctx, m)
		}
		if f.failing.CompareAndSwap(n, n-1) {
			return errInjected
		}
	}
}
