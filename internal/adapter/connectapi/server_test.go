package connectapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/dayplan/v1"
	"github.com/nacx/dayplan/api/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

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
	planner, err := core.New(ctx, store, fixedClock(time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)))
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

var today = &date.Date{Year: 2026, Month: 12, Day: 1}

func TestAddAndSnapshot(t *testing.T) {
	ctx := context.Background()
	c := newClient(t)

	added, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: "c1", Title: "write docs"}))
	if err != nil {
		t.Fatal(err)
	}
	got := added.Msg.GetTask()
	if got.GetTitle() != "write docs" || got.GetPhase() != dayplanv1.Phase_PHASE_TODO ||
		got.GetDay().GetDay() != 1 || got.GetCompletedAt() != nil {
		t.Errorf("unexpected task %v", got)
	}

	snap, err := c.GetSnapshot(ctx, connect.NewRequest(&dayplanv1.GetSnapshotRequest{From: today, To: today}))
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Msg.GetTasks()) != 1 || snap.Msg.GetTasks()[0].GetId() != got.GetId() || snap.Msg.GetRevision() != 1 {
		t.Errorf("unexpected snapshot %v", snap.Msg)
	}
}

func TestValidation(t *testing.T) {
	ctx := context.Background()
	c := newClient(t)
	tests := map[string]error{
		"empty title": func() error {
			_, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: "c1"}))
			return err
		}(),
		"missing client": func() error {
			_, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{Title: "x"}))
			return err
		}(),
		"blank title (core rule)": func() error {
			_, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: "c1", Title: "  "}))
			return err
		}(),
		"missing range": func() error {
			_, err := c.GetSnapshot(ctx, connect.NewRequest(&dayplanv1.GetSnapshotRequest{From: today}))
			return err
		}(),
	}
	for name, err := range tests {
		if connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("%s: code = %v (%v), want invalid_argument", name, connect.CodeOf(err), err)
		}
	}
}

func TestWatchChanges(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := newClient(t)

	stream, err := c.WatchChanges(ctx, connect.NewRequest(&dayplanv1.WatchChangesRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.Close() }()
	if !stream.Receive() {
		t.Fatalf("no baseline message: %v", stream.Err())
	}
	if base := stream.Msg(); base.GetRevision() != 0 || len(base.GetUpserted()) != 0 {
		t.Errorf("baseline = %v", base)
	}

	if _, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: "c2", Title: "x"})); err != nil {
		t.Fatal(err)
	}
	if !stream.Receive() {
		t.Fatalf("no change message: %v", stream.Err())
	}
	ev := stream.Msg()
	if ev.GetRevision() != 1 || ev.GetOriginClientId() != "c2" || len(ev.GetUpserted()) != 1 {
		t.Errorf("unexpected change %v", ev)
	}
	cancel()
	for stream.Receive() {
	}
	if err := stream.Err(); err != nil && !errors.Is(err, context.Canceled) && connect.CodeOf(err) != connect.CodeCanceled {
		t.Errorf("stream ended with %v", err)
	}
}

var (
	dateFrom = date.Date{Year: 2026, Month: 10, Day: 20}
	dateTo   = date.Date{Year: 2027, Month: 1, Day: 12}
)
