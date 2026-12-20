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

// Package zonetest checks the bridge's time zone in a test binary of its own: Open sets the
// process-global time.Local once, so no other core may run in this process.
package zonetest

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nacx/dayplan/mobile/bridge"
)

type sink struct{ lines []string }

func (s *sink) Log(_ int, msg string) { s.lines = append(s.lines, msg) }

// The first Open sets time.Local to the device's zone (Go keeps UTC on Android otherwise), the
// embedded zone database resolves it without device files, and a later Open's zone is ignored.
func TestOpenSetsTheProcessZoneOnce(t *testing.T) {
	c, err := bridge.Open(filepath.Join(t.TempDir(), "dayplan.db"), "Pixel", "Asia/Tokyo", &sink{}, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if got := time.Local.String(); got != "Asia/Tokyo" {
		t.Fatalf("time.Local = %s, want Asia/Tokyo", got)
	}
	c, err = bridge.Open(filepath.Join(t.TempDir(), "dayplan.db"), "Pixel", "Europe/Madrid", &sink{}, nil)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	_ = c.Close()
	if got := time.Local.String(); got != "Asia/Tokyo" {
		t.Fatalf("after a second Open time.Local = %s, want Asia/Tokyo (set once per process)", got)
	}
}
