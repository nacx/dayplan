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

func TestReminderPresets(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	at := func(loc *time.Location, d, h, m int) int64 {
		return time.Date(2026, 12, d, h, m, 0, 0, loc).UnixMilli()
	}
	tests := []struct {
		name string
		now  time.Time
		zone string
		want Presets
	}{
		{
			"Tuesday morning in Madrid", time.Date(2026, 12, 22, 10, 20, 37, 0, madrid), "Europe/Madrid",
			Presets{Hour: at(madrid, 22, 11, 20), Later: at(madrid, 22, 18, 0), Tomorrow: at(madrid, 23, 9, 0), Week: at(madrid, 28, 9, 0)},
		},
		{
			"from 17:00 later is 0", time.Date(2026, 12, 22, 17, 0, 0, 0, madrid), "Europe/Madrid",
			Presets{Hour: at(madrid, 22, 18, 0), Tomorrow: at(madrid, 23, 9, 0), Week: at(madrid, 28, 9, 0)},
		},
		{
			"the zone decides the day: 23:30 UTC is tomorrow in Madrid", time.Date(2026, 12, 22, 23, 30, 0, 0, time.UTC), "Europe/Madrid",
			Presets{Hour: at(madrid, 23, 1, 30), Later: at(madrid, 23, 18, 0), Tomorrow: at(madrid, 24, 9, 0), Week: at(madrid, 28, 9, 0)},
		},
		{
			"unknown zone falls back to Local", time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local), "Nowhere/Else",
			Presets{Hour: at(time.Local, 22, 11, 0), Later: at(time.Local, 22, 18, 0), Tomorrow: at(time.Local, 23, 9, 0), Week: at(time.Local, 28, 9, 0)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReminderPresets(tt.now.UnixMilli(), tt.zone); *got != tt.want {
				t.Fatalf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestToggleTaskLine(t *testing.T) {
	if got := ToggleTaskLine("# Plan\n- [ ] call", 1); got != "# Plan\n- [x] call" {
		t.Fatalf("got %q", got)
	}
}
