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
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

// Now is the fixed "current time" every acceptance test runs at.
var Now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

// Today is the calendar day of Now.
var Today = &date.Date{Year: 2026, Month: 12, Day: 1}

// NewClient wires the real stack (sqlite store, core, Connect handler) behind an HTTP test
// server, exactly as main does, and returns a generated client for it.
func NewClient(t testing.TB) dayplanv1connect.PlannerServiceClient {
	t.Helper()
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "dayplan.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	planner, err := core.New(ctx, store, fixedClock(Now))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewHandler(planner))
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL)
}
