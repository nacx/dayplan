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

package androidalarms_test

import (
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/mobile/bridge"
)

// zones the parity is checked in: the phone passes its own zone's IANA name, which need not be the
// process's local zone (the Go core on the phone runs with whatever time.Local gomobile gives it).
var zones = []string{"Europe/Madrid", "America/Los_Angeles", "Asia/Kolkata", "Pacific/Auckland", "UTC"}

// instants to snooze from: mid-minute, just before midnight, and across a DST change in Madrid.
var instants = []string{
	"2026-12-01T09:00:00Z",
	"2026-12-01T09:07:42.517Z",
	"2026-12-01T22:55:30Z",
	"2026-12-31T23:59:59.999Z",
	"2026-03-29T00:30:00Z", // Madrid springs forward at 01:00 UTC
	"2026-10-24T23:30:00Z", // Madrid falls back at 01:00 UTC the next day
}

var choices = []struct {
	choice string
	snooze domain.Snooze
}{
	{"10m", domain.SnoozeTenMinutes},
	{"1h", domain.SnoozeOneHour},
	{"tomorrow", domain.SnoozeTomorrow},
}

// AC-8: each snooze action's instant is domain.SnoozeAt from now in the phone's zone (now + 10 min / now + 1 h truncated to the minute, tomorrow 09:00 local).
func TestAC8_SnoozeAtMatchesTheDomainRule(t *testing.T) {
	for _, name := range zones {
		loc, err := time.LoadLocation(name)
		if err != nil {
			t.Fatalf("LoadLocation(%q): %v", name, err)
		}
		for _, at := range instants {
			now, err := time.Parse(time.RFC3339Nano, at)
			if err != nil {
				t.Fatalf("parse %q: %v", at, err)
			}
			for _, c := range choices {
				t.Run(name+"/"+at+"/"+c.choice, func(t *testing.T) {
					want := domain.SnoozeAt(now.In(loc), c.snooze)
					got, err := bridge.SnoozeAt(c.choice, now.UnixMilli(), name)
					if err != nil {
						t.Fatalf("SnoozeAt(%q, %d, %q): %v", c.choice, now.UnixMilli(), name, err)
					}
					if got != want.UnixMilli() {
						t.Fatalf("SnoozeAt(%q, %s, %q) = %s, want %s", c.choice, at, name,
							time.UnixMilli(got).In(loc).Format(time.RFC3339), want.Format(time.RFC3339))
					}
				})
			}
		}
	}
}

// AC-8: the spec's values written out, so the parity can't pass on a shared mistake: 10 minutes and 1 hour truncate to the minute, Until tomorrow is 09:00 the next local day.
func TestAC8_SnoozeAtValues(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	auckland, err := time.LoadLocation("Pacific/Auckland")
	if err != nil {
		t.Fatal(err)
	}
	// 2026-12-01 23:37:42.5 in Madrid (22:37:42.5 UTC), which is already 2026-12-02 11:37 in Auckland.
	now := time.Date(2026, 12, 1, 23, 37, 42, 500_000_000, madrid)
	tests := []struct {
		choice string
		zone   string
		want   time.Time
	}{
		{"10m", "Europe/Madrid", time.Date(2026, 12, 1, 23, 47, 0, 0, madrid)},
		{"1h", "Europe/Madrid", time.Date(2026, 12, 2, 0, 37, 0, 0, madrid)},
		{"tomorrow", "Europe/Madrid", time.Date(2026, 12, 2, 9, 0, 0, 0, madrid)},
		{"tomorrow", "Pacific/Auckland", time.Date(2026, 12, 3, 9, 0, 0, 0, auckland)},
		{"10m", "Pacific/Auckland", time.Date(2026, 12, 1, 23, 47, 0, 0, madrid)},
	}
	for _, tt := range tests {
		t.Run(tt.zone+"/"+tt.choice, func(t *testing.T) {
			got, err := bridge.SnoozeAt(tt.choice, now.UnixMilli(), tt.zone)
			if err != nil {
				t.Fatalf("SnoozeAt(%q): %v", tt.choice, err)
			}
			if got != tt.want.UnixMilli() {
				t.Fatalf("SnoozeAt(%q, %q) = %s, want %s", tt.choice, tt.zone,
					time.UnixMilli(got).UTC().Format(time.RFC3339), tt.want.UTC().Format(time.RFC3339))
			}
		})
	}
}

// AC-8: an empty or unknown zone reads now in the process's local zone (the bridge's documented fallback).
func TestAC8_SnoozeAtUnknownZoneUsesLocal(t *testing.T) {
	now := time.Date(2026, 12, 1, 22, 55, 30, 0, time.UTC)
	want := domain.SnoozeAt(now.In(time.Local), domain.SnoozeTomorrow).UnixMilli()
	for _, zone := range []string{"", "Not/AZone"} {
		got, err := bridge.SnoozeAt("tomorrow", now.UnixMilli(), zone)
		if err != nil {
			t.Fatalf("SnoozeAt(tomorrow, %q): %v", zone, err)
		}
		if got != want {
			t.Fatalf("SnoozeAt(tomorrow, %q) = %s, want %s (local)", zone,
				time.UnixMilli(got).Format(time.RFC3339), time.UnixMilli(want).Format(time.RFC3339))
		}
	}
}

// AC-8: an unknown snooze choice is an error, never an instant (the receiver ignores it, nothing is set).
func TestAC8_SnoozeAtUnknownChoice(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC).UnixMilli()
	for _, choice := range []string{"", "5m", "10M", "tomorrow ", "snooze-1h"} {
		if got, err := bridge.SnoozeAt(choice, now, "Europe/Madrid"); err == nil {
			t.Fatalf("SnoozeAt(%q) = %d, want an error", choice, got)
		}
	}
}
