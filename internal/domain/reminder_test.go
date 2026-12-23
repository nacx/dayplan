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

package domain

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReminderAt(t *testing.T) {
	now := time.Date(2026, time.December, 1, 9, 30, 45, 0, time.UTC)
	tests := []struct {
		name   string
		at     time.Time
		want   time.Time
		wantOK bool
	}{
		{"next minute", now.Add(15 * time.Second), time.Date(2026, time.December, 1, 9, 31, 0, 0, time.UTC), true},
		{"later, truncated", time.Date(2026, time.December, 1, 10, 0, 59, 999, time.UTC), time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC), true},
		{"current minute, later second", now.Add(10 * time.Second), time.Date(2026, time.December, 1, 9, 30, 0, 0, time.UTC), false},
		{"current minute, start", time.Date(2026, time.December, 1, 9, 30, 0, 0, time.UTC), time.Date(2026, time.December, 1, 9, 30, 0, 0, time.UTC), false},
		{"past", now.Add(-time.Hour), time.Date(2026, time.December, 1, 8, 30, 0, 0, time.UTC), false},
		{"zero", time.Time{}, time.Time{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ReminderAt(tt.at, now)
			if !got.Equal(tt.want) || ok != tt.wantOK {
				t.Errorf("ReminderAt(%v) = %v, %v; want %v, %v", tt.at, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestReminderAtOtherZone(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Skip(err)
	}
	now := time.Date(2026, time.December, 1, 9, 30, 45, 0, madrid)
	// The same instant in UTC: the current-minute boundary doesn't depend on the location.
	if _, ok := ReminderAt(now.UTC().Add(5*time.Second), now); ok {
		t.Error("an instant in the current minute (other location) is valid")
	}
	if got, ok := ReminderAt(now.UTC().Add(time.Minute), now); !ok || !got.Equal(time.Date(2026, time.December, 1, 9, 31, 0, 0, madrid)) {
		t.Errorf("next minute (other location) = %v, %v", got, ok)
	}
}

func TestSnoozeAt(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Skip(err)
	}
	at := func(y int, m time.Month, d, h, mi int) time.Time { return time.Date(y, m, d, h, mi, 0, 0, madrid) }
	tests := []struct {
		name string
		now  time.Time
		s    Snooze
		want time.Time
	}{
		{"10 minutes", at(2026, time.December, 1, 9, 0).Add(42 * time.Second), SnoozeTenMinutes, at(2026, time.December, 1, 9, 10)},
		{"1 hour", at(2026, time.December, 1, 9, 5).Add(42 * time.Second), SnoozeOneHour, at(2026, time.December, 1, 10, 5)},
		{"1 hour across midnight", at(2026, time.December, 1, 23, 30), SnoozeOneHour, at(2026, time.December, 2, 0, 30)},
		{"tomorrow", at(2026, time.December, 1, 9, 5), SnoozeTomorrow, at(2026, time.December, 2, 9, 0)},
		{"tomorrow late at night", at(2026, time.December, 1, 23, 59), SnoozeTomorrow, at(2026, time.December, 2, 9, 0)},
		{"tomorrow at month end", at(2026, time.November, 30, 18, 0), SnoozeTomorrow, at(2026, time.December, 1, 9, 0)},
		{"tomorrow at year end", at(2026, time.December, 31, 18, 0), SnoozeTomorrow, at(2027, time.January, 1, 9, 0)},
		// DST ends in Madrid on 2026-10-25 at 03:00 CEST (02:00 CET): the day has 25 hours.
		{"tomorrow is the DST day", at(2026, time.October, 24, 22, 0), SnoozeTomorrow, at(2026, time.October, 25, 9, 0)},
		{"tomorrow from the DST day", at(2026, time.October, 25, 1, 0), SnoozeTomorrow, at(2026, time.October, 26, 9, 0)},
		{"1 hour across the DST change", time.Date(2026, time.October, 25, 0, 30, 0, 0, time.UTC), SnoozeOneHour, time.Date(2026, time.October, 25, 1, 30, 0, 0, time.UTC)},
		// DST starts in Madrid on 2026-03-29 at 02:00 CET (03:00 CEST).
		{"10 minutes across the DST start", at(2026, time.March, 29, 1, 55), SnoozeTenMinutes, at(2026, time.March, 29, 3, 5)},
		{"tomorrow is the DST start day", at(2026, time.March, 28, 12, 0), SnoozeTomorrow, at(2026, time.March, 29, 9, 0)},
		{"unknown", at(2026, time.December, 1, 9, 0), Snooze(0), time.Time{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SnoozeAt(tt.now, tt.s)
			if !got.Equal(tt.want) {
				t.Errorf("SnoozeAt(%v, %d) = %v, want %v", tt.now, tt.s, got, tt.want)
			}
			if tt.s == SnoozeTomorrow && got.Location() != madrid {
				t.Errorf("SnoozeAt tomorrow location = %v, want %v", got.Location(), madrid)
			}
		})
	}
}

// presetsFixture is the shared quick-choice cases (test/fixtures/reminder-presets.json, ADR
// 0045), read by ui/src/lib/time.test.ts too, so the Mac's quickChoices and Presets agree.
type presetsFixture struct {
	Cases []struct {
		Name string            `json:"name"`
		Zone string            `json:"zone"`
		Now  string            `json:"now"`
		Want map[string]string `json:"want"`
	} `json:"cases"`
}

func TestPresets(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "test", "fixtures", "reminder-presets.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f presetsFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	keys := map[PresetKind]string{PresetHour: "hour", PresetLaterToday: "later", PresetTomorrow: "tomorrow", PresetNextWeek: "week"}
	for _, tt := range f.Cases {
		t.Run(tt.Name, func(t *testing.T) {
			loc, err := time.LoadLocation(tt.Zone)
			if err != nil {
				t.Fatal(err)
			}
			now, err := time.ParseInLocation("2006-01-02T15:04:05", tt.Now, loc)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			last := PresetKind(-1)
			for _, p := range Presets(now) {
				if p.Kind <= last {
					t.Errorf("kinds out of order: %v after %v", p.Kind, last)
				}
				last = p.Kind
				if p.At.Location() != loc {
					t.Errorf("%s in %v, want %v", keys[p.Kind], p.At.Location(), loc)
				}
				got[keys[p.Kind]] = p.At.Format("2006-01-02T15:04")
			}
			if !maps.Equal(got, tt.Want) {
				t.Errorf("Presets(%s) = %v, want %v", tt.Now, got, tt.Want)
			}
		})
	}
}
