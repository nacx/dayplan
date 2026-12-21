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
	"testing"
	"time"
)

func TestSnoozeAt(t *testing.T) {
	now := time.Date(2026, 12, 21, 22, 30, 45, 0, time.UTC) // 23:30:45 in Madrid
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, choice, zone string
		want               time.Time
		err                bool
	}{
		{"10 minutes", "10m", "Europe/Madrid", time.Date(2026, 12, 21, 23, 40, 0, 0, madrid), false},
		{"1 hour", "1h", "Europe/Madrid", time.Date(2026, 12, 22, 0, 30, 0, 0, madrid), false},
		{"tomorrow in the given zone", "tomorrow", "Europe/Madrid", time.Date(2026, 12, 22, 9, 0, 0, 0, madrid), false},
		{"tomorrow in UTC", "tomorrow", "UTC", time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC), false},
		{"unknown zone falls back to Local", "10m", "Nowhere/Else", time.Date(2026, 12, 21, 22, 40, 0, 0, time.UTC), false},
		{"unknown choice", "1d", "UTC", time.Time{}, true},
		{"empty choice", "", "UTC", time.Time{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SnoozeAt(tt.choice, now.UnixMilli(), tt.zone)
			if (err != nil) != tt.err {
				t.Fatalf("err = %v, want error %v", err, tt.err)
			}
			if !tt.err && got != tt.want.UnixMilli() {
				t.Fatalf("got %s, want %s", time.UnixMilli(got).UTC(), tt.want.UTC())
			}
		})
	}
}
