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
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/mobile/bridge"
)

func get(t *testing.T, method, url string) string {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%s %s: %d %s", method, url, res.StatusCode, b)
	}
	return strings.TrimSpace(string(b))
}

// A phone replica pairs with /link, receives what /add adds on the peer, and is cut off by
// /revoke; /hang makes a pass time out.
func TestPeer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	st, err := start(context.Background(), t.TempDir(), ln, ln.Addr().String(), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(st.close)
	ctl := httptest.NewServer(st.api.mux())
	t.Cleanup(ctl.Close)

	phone, err := bridge.Open(t.TempDir()+"/phone.db", "Pixel", "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = phone.Close() })
	link := get(t, http.MethodGet, ctl.URL+"/link")
	if _, err := call(phone, dayplanv1connect.SyncControlServiceJoinWorkerProcedure, &dayplanv1.JoinWorkerRequest{Link: link}, &dayplanv1.JoinWorkerResponse{}); err != nil {
		t.Fatalf("join: %v", err)
	}
	get(t, http.MethodPost, ctl.URL+"/add?title=From+the+peer")
	deadline := time.Now().Add(10 * time.Second)
	for {
		if err := phone.SyncNow(5000); err != nil {
			t.Fatalf("SyncNow: %v", err)
		}
		var res dayplanv1.GetSnapshotResponse
		if _, err := call(phone, dayplanv1connect.PlannerServiceGetSnapshotProcedure, &dayplanv1.GetSnapshotRequest{From: today(), To: today()}, &res); err != nil {
			t.Fatal(err)
		}
		if len(res.GetTasks()) == 1 && res.GetTasks()[0].GetTitle() == "From the peer" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the peer's task never reached the phone: %v", res.GetTasks())
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got := get(t, http.MethodGet, ctl.URL+"/tasks"); got != "From the peer" {
		t.Errorf("/tasks = %q", got)
	}
	if got := get(t, http.MethodGet, ctl.URL+"/states"); got != "From the peer\tPHASE_TODO\tPRIORITY_UNSPECIFIED" {
		t.Errorf("/states = %q", got)
	}

	if n := get(t, http.MethodPost, ctl.URL+"/clear"); n != "1" {
		t.Errorf("/clear deleted %s tasks, want 1", n)
	}
	if got := get(t, http.MethodGet, ctl.URL+"/tasks"); got != "" {
		t.Errorf("/tasks after /clear = %q", got)
	}

	get(t, http.MethodPost, ctl.URL+"/hang")
	if err := phone.SyncNow(1000); err == nil || err.Error() != bridge.ErrSyncTimeoutMessage {
		t.Errorf("SyncNow while hanging = %v, want %q", err, bridge.ErrSyncTimeoutMessage)
	}
	get(t, http.MethodPost, ctl.URL+"/resume")
	if n := get(t, http.MethodPost, ctl.URL+"/revoke"); n != "1" {
		t.Errorf("/revoke revoked %s devices, want 1", n)
	}
	if err := phone.SyncNow(5000); err == nil || err.Error() != bridge.ErrUnauthorizedMessage {
		t.Errorf("SyncNow after revoke = %v, want %q", err, bridge.ErrUnauthorizedMessage)
	}
}
