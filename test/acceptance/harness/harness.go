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
	"sync"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/type/date"

	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

// SettableClock is a core.Clock whose time a test can move, e.g. past midnight.
type SettableClock struct {
	mu  sync.Mutex
	now time.Time
}

// NewSettableClock returns a SettableClock set to now.
func NewSettableClock(now time.Time) *SettableClock { return &SettableClock{now: now} }

// Now returns the current time of the clock.
func (c *SettableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Set moves the clock to now.
func (c *SettableClock) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

// Now is the fixed "current time" every acceptance test runs at.
var Now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

// Today is the calendar day of Now.
var Today = &date.Date{Year: 2026, Month: 12, Day: 1}

// NewClient wires the real stack (sqlite store, core, Connect handler) behind an HTTP test
// server, exactly as main does, and returns a generated client for it.
func NewClient(t testing.TB) dayplanv1connect.PlannerServiceClient {
	t.Helper()
	return NewClientWith(t, fixedClock(Now))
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
	path   string
	clock  core.Clock
	opts   []core.Option
	client dayplanv1connect.PlannerServiceClient
}

// NewStack wires the real stack (sqlite store, core, Connect handler) on a new SQLite file
// behind an HTTP test server, exactly as main does, with the given clock and core options.
func NewStack(t testing.TB, clock core.Clock, opts ...core.Option) *Stack {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	store, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	planner, err := core.New(ctx, store, clock, opts...)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewHandler(planner))
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return &Stack{
		path:   path,
		clock:  clock,
		opts:   opts,
		client: dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL),
	}
}

// Client returns a generated client for the stack's current server.
func (s *Stack) Client() dayplanv1connect.PlannerServiceClient { return s.client }

// Restart closes the server, store and core, reopens them on the same SQLite file with the same
// clock and options, and returns a client for the new server (also returned by Client from then
// on).
func (s *Stack) Restart(t testing.TB) dayplanv1connect.PlannerServiceClient {
	t.Helper()
	t.Fatal("not implemented")
	return nil
}
