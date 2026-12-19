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

// Package harness wires the real stack (SQLite store, core, Connect API) for the acceptance
// tests in test/acceptance and its per-feature folders, and fixes the time they run at.
package harness

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/type/date"

	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/internal/testutil"
)

// SettableClock is a core.Clock whose time a test can move, e.g. past midnight.
type SettableClock = testutil.Settable

// NewSettableClock returns a SettableClock set to now.
func NewSettableClock(now time.Time) *SettableClock { return testutil.NewSettable(now) }

// Now is the fixed "current time" every acceptance test runs at.
var Now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

// Today is the calendar day of Now.
var Today = &date.Date{Year: 2026, Month: 12, Day: 1}

// NewClient wires the real stack (sqlite store, core, Connect handler) behind an HTTP test
// server, exactly as main does, and returns a generated client for it.
func NewClient(t testing.TB) dayplanv1connect.PlannerServiceClient {
	t.Helper()
	return NewClientWith(t, testutil.Fixed(Now))
}

// NewClientWith is NewClient with the given clock and core options, for tests that move time
// (a SettableClock) or tune the core (core.WithDayCheck).
func NewClientWith(t testing.TB, clock core.Clock, opts ...core.Option) dayplanv1connect.PlannerServiceClient {
	t.Helper()
	return NewStack(t, clock, opts...).Client()
}

// Stack is the real stack on one SQLite file. Restart closes the store and core and reopens
// them on the same file, as a relaunch of the app would.
type Stack struct {
	path    string
	clock   core.Clock
	opts    []core.Option
	client  dayplanv1connect.PlannerServiceClient
	store   *sqlite.Store
	planner *core.Service
	srv     *httptest.Server
}

// NewStack wires the real stack (sqlite store, core, Connect handler) on a new SQLite file
// behind an HTTP test server, exactly as main does, with the given clock and core options.
func NewStack(t testing.TB, clock core.Clock, opts ...core.Option) *Stack {
	t.Helper()
	s := &Stack{path: filepath.Join(t.TempDir(), "dayplan.db"), clock: clock, opts: opts}
	t.Cleanup(s.close)
	s.open(t)
	return s
}

// Path is the stack's SQLite file.
func (s *Stack) Path() string { return s.path }

// Client returns a generated client for the stack's current server.
func (s *Stack) Client() dayplanv1connect.PlannerServiceClient { return s.client }

// Store returns the stack's current SQLite store (a new one after Restart), for tests that read
// what the store records beside the API, such as the sync outbox.
func (s *Stack) Store() *sqlite.Store { return s.store }

// Planner returns the stack's current core (a new one after Restart), for tests that reach the
// core beside the API, such as merging remote writes with ApplyRemote.
func (s *Stack) Planner() *core.Service { return s.planner }

// Restart closes the server, store and core, reopens them on the same SQLite file with the same
// clock and options, and returns a client for the new server (also returned by Client from then
// on).
func (s *Stack) Restart(t testing.TB) dayplanv1connect.PlannerServiceClient {
	t.Helper()
	s.close()
	s.open(t)
	return s.client
}

// open opens the store on s.path, loads the core from it and serves it on a new HTTP test server.
func (s *Stack) open(t testing.TB) {
	t.Helper()
	ctx := context.Background()
	store, err := sqlite.Open(ctx, s.path, sqlite.WithClock(s.clock))
	if err != nil {
		t.Fatal(err)
	}
	s.store = store
	planner, err := core.New(ctx, store, s.clock, s.opts...)
	if err != nil {
		t.Fatal(err)
	}
	s.planner = planner
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewHandler(planner))
	s.srv = httptest.NewUnstartedServer(mux)
	s.srv.EnableHTTP2 = true
	s.srv.StartTLS()
	s.client = dayplanv1connect.NewPlannerServiceClient(s.srv.Client(), s.srv.URL)
}

// close stops the server and closes the store. Dropping the client connections first cancels the
// open Watch streams, so the core's subscriptions end and Close doesn't wait on them.
func (s *Stack) close() {
	if s.srv != nil {
		s.srv.CloseClientConnections()
		s.srv.Close()
		s.srv = nil
	}
	if s.store != nil {
		_ = s.store.Close()
		s.store = nil
	}
}
