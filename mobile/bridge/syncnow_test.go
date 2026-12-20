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

package bridge

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// joinStack pairs a fresh phone replica as the first device of a test worker.
func joinStack(t *testing.T) (*Core, *harness.SyncStack) {
	t.Helper()
	st := harness.NewSyncStack(t)
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	link, err := synclink.Link{Kind: synclink.KindSetup, Addresses: []string{st.URL()}, Fingerprint: st.Worker().Fingerprint(), Code: code}.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	c := openTemp(t, "Pixel")
	if resp := callJSON(t, c, "JoinWorker", `{"link":"`+link+`"}`); resp.Status != http.StatusOK {
		t.Fatalf("JoinWorker = %d %s", resp.Status, resp.Body)
	}
	return c, st
}

func wantErr(t *testing.T, what string, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("%s = %v, want nil", what, err)
		}
		return
	}
	if err == nil || err.Error() != want {
		t.Fatalf("%s = %v, want %q", what, err, want)
	}
}

func TestSyncNowUnpairedAndClosed(t *testing.T) {
	c, err := Open(t.TempDir()+"/dayplan.db", "", "", nil, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	wantErr(t, "SyncNow unpaired", c.SyncNow(1000), ErrNotPairedMessage)
	_ = c.Close()
	wantErr(t, "SyncNow after Close", c.SyncNow(1000), ErrClosedMessage)
}

func TestSyncNowRunsOrJoinsAPass(t *testing.T) {
	c, _ := joinStack(t)
	wantErr(t, "SyncNow with the loop stopped", c.SyncNow(5000), "")
	c.StartSync()
	defer c.StopSync()
	start := time.Now()
	wantErr(t, "SyncNow with the loop running", c.SyncNow(5000), "")
	if d := time.Since(start); d > 4*time.Second {
		t.Errorf("SyncNow joined a pass after %v", d)
	}
}

func TestSyncNowAfterRevoke(t *testing.T) {
	c, st := joinStack(t)
	ctx := context.Background()
	devices, err := st.Worker().Devices(ctx)
	if err != nil || len(devices) != 1 {
		t.Fatalf("Devices = %v, %v", devices, err)
	}
	if err := st.Worker().Revoke(ctx, devices[0].ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	wantErr(t, "SyncNow after revoke", c.SyncNow(5000), ErrUnauthorizedMessage)
	wantErr(t, "SyncNow again", c.SyncNow(5000), ErrUnauthorizedMessage)
	wantErr(t, "SyncOnce", c.SyncOnce(), ErrUnauthorizedMessage)
}
