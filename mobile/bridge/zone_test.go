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
	"strings"
	"testing"
	"time"
)

// An empty or unknown zone keeps time.Local and says why (the valid case runs in its own test
// binary, zonetest, since it changes the process's zone).
func TestApplyZoneKeepsTheZoneOnABadOne(t *testing.T) {
	for _, zone := range []string{"", "Not/AZone"} {
		before := time.Local
		s := &sink{}
		applyZone(zone, newLogger(s))
		if time.Local != before {
			t.Fatalf("applyZone(%q) changed time.Local to %s", zone, time.Local)
		}
		if len(s.lines) != 1 || !strings.Contains(s.lines[0], "time zone") {
			t.Fatalf("applyZone(%q) logged %q, want one time zone warning", zone, s.lines)
		}
	}
}

// The embedded zone database resolves zones without the device's files.
func TestZoneDatabaseIsEmbedded(t *testing.T) {
	if _, err := time.LoadLocation("Asia/Tokyo"); err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
}
