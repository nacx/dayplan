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
	"path/filepath"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

const jsonHeaders = "Content-Type: application/json\nConnect-Protocol-Version: 1"

func openTemp(t *testing.T, name string) *Core {
	t.Helper()
	c, err := Open(filepath.Join(t.TempDir(), "dayplan.db"), name, "", nil, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func callJSON(t *testing.T, c *Core, method, body string) *Response {
	t.Helper()
	resp, err := c.Call("POST", "/dayplan.v1.SyncControlService/"+method, jsonHeaders, []byte(body))
	if err != nil {
		t.Fatalf("Call %s: %v", method, err)
	}
	return resp
}

func TestHubCommandsRefusedOnAPhone(t *testing.T) {
	c := openTemp(t, "Pixel 9")
	for _, method := range []string{"BecomeHub", "CreatePairingLink", "StartHub", "StopHub", "ListSyncDevices"} {
		resp := callJSON(t, c, method, "{}")
		if !strings.Contains(string(resp.Body), `"code":"failed_precondition"`) {
			t.Errorf("%s = %d %s, want failed_precondition", method, resp.Status, resp.Body)
		}
	}
	// The sync status is served, and the phone is not paired.
	resp := callJSON(t, c, "GetSyncStatus", "{}")
	if resp.Status != http.StatusOK || !strings.Contains(string(resp.Body), "UNPAIRED") {
		t.Fatalf("GetSyncStatus = %d %s, want an unpaired status", resp.Status, resp.Body)
	}
}

func TestPhoneName(t *testing.T) {
	for name, want := range map[string]string{"Pixel 9": "Pixel 9", "  ": phoneFallbackName, "": phoneFallbackName} {
		if got := (phone{name: name}).ComputerName(); got != want {
			t.Errorf("phone{%q}.ComputerName() = %q, want %q", name, got, want)
		}
	}
}

func TestJoinNamesThePhone(t *testing.T) {
	st := harness.NewSyncStack(t)
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	link, err := synclink.Link{Kind: synclink.KindSetup, Addresses: []string{st.URL()}, Fingerprint: st.Worker().Fingerprint(), Code: code}.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	c := openTemp(t, "")
	if resp := callJSON(t, c, "JoinWorker", `{"link":"`+link+`"}`); resp.Status != http.StatusOK {
		t.Fatalf("JoinWorker = %d %s", resp.Status, resp.Body)
	}
	devices, err := st.Worker().Devices(context.Background())
	if err != nil {
		t.Fatalf("Devices: %v", err)
	}
	if len(devices) != 1 || devices[0].Name != phoneFallbackName {
		t.Fatalf("worker devices = %+v, want one named %q", devices, phoneFallbackName)
	}
	// Paired: a pass now syncs; while the loop runs, it is refused.
	if err := c.SyncOnce(); err != nil {
		t.Fatalf("SyncOnce while paired: %v", err)
	}
	c.StartSync()
	if err := c.SyncOnce(); err == nil || err.Error() != ErrSyncRunningMessage {
		t.Fatalf("SyncOnce while the loop runs: %v, want %q", err, ErrSyncRunningMessage)
	}
	c.StopSync()
}

func TestSyncMethodsAfterClose(t *testing.T) {
	c, err := Open(filepath.Join(t.TempDir(), "dayplan.db"), "", "", nil, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := c.SyncOnce(); err == nil || err.Error() != ErrNotPairedMessage {
		t.Fatalf("SyncOnce unpaired: %v, want %q", err, ErrNotPairedMessage)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	c.StartSync() // a no-op: must not start a loop on a closed store
	c.StopSync()
	if err := c.SyncOnce(); err == nil || err.Error() != ErrClosedMessage {
		t.Fatalf("SyncOnce after Close: %v, want %q", err, ErrClosedMessage)
	}
}
