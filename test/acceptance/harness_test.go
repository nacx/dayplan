package acceptance_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/nacx/dayplan/api/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

// now is the fixed "current time" every acceptance test runs at.
var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

// newClient wires the real stack (sqlite store, core, Connect handler) behind an HTTP test
// server, exactly as main does, and returns a generated client for it.
func newClient(t *testing.T) dayplanv1connect.PlannerServiceClient {
	t.Helper()
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "dayplan.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	planner, err := core.New(ctx, store, fixedClock(now))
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
