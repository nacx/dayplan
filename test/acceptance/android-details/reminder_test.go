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

package androiddetails_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// madrid is the zone the presets' cases are read in (the user's).
func madrid(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// presetTimes renders the bridge's presets as local wall times ("-" for a choice not offered).
func presetTimes(p *bridge.Presets, loc *time.Location) [4]string {
	out := [4]string{}
	for i, ms := range []int64{p.Hour, p.Later, p.Tomorrow, p.Week} {
		if ms == 0 {
			out[i] = "-"
			continue
		}
		out[i] = time.UnixMilli(ms).In(loc).Format("Mon 2006-01-02 15:04:05")
	}
	return out
}

// AC-15: the presets at Tuesday 22 Dec 2026 10:20 are In 1 hour 11:20, Later today 18:00, Tomorrow
// Wed 23 Dec 09:00 and Next week Mon 28 Dec 09:00 (Go's rule, through the bridge the phone calls);
// at 17:30 Later today isn't offered. Seconds are dropped; on a Monday Next week is 7 days on; across
// the year end and the DST change the wall times hold.
func TestAC15_ReminderPresets(t *testing.T) {
	loc := madrid(t)
	at := func(y int, m time.Month, d, h, mi, s int) time.Time { return time.Date(y, m, d, h, mi, s, 0, loc) }
	f := func(x time.Time) string { return x.Format("Mon 2006-01-02 15:04:05") }
	cases := []struct {
		name string
		now  time.Time
		want [4]string // In 1 hour, Later today, Tomorrow, Next week
	}{
		{
			"Tuesday 10:20 (the spec)", at(2026, 12, 22, 10, 20, 0),
			[4]string{f(at(2026, 12, 22, 11, 20, 0)), f(at(2026, 12, 22, 18, 0, 0)), f(at(2026, 12, 23, 9, 0, 0)), f(at(2026, 12, 28, 9, 0, 0))},
		},
		{
			"Tuesday 17:30: no Later today", at(2026, 12, 22, 17, 30, 0),
			[4]string{f(at(2026, 12, 22, 18, 30, 0)), "-", f(at(2026, 12, 23, 9, 0, 0)), f(at(2026, 12, 28, 9, 0, 0))},
		},
		{
			"16:59:59 still offers Later today", at(2026, 12, 22, 16, 59, 59),
			[4]string{f(at(2026, 12, 22, 17, 59, 0)), f(at(2026, 12, 22, 18, 0, 0)), f(at(2026, 12, 23, 9, 0, 0)), f(at(2026, 12, 28, 9, 0, 0))},
		},
		{
			"17:00 exactly: no Later today", at(2026, 12, 22, 17, 0, 0),
			[4]string{f(at(2026, 12, 22, 18, 0, 0)), "-", f(at(2026, 12, 23, 9, 0, 0)), f(at(2026, 12, 28, 9, 0, 0))},
		},
		{
			"seconds are dropped", at(2026, 12, 22, 10, 20, 37),
			[4]string{f(at(2026, 12, 22, 11, 20, 0)), f(at(2026, 12, 22, 18, 0, 0)), f(at(2026, 12, 23, 9, 0, 0)), f(at(2026, 12, 28, 9, 0, 0))},
		},
		{
			"a Monday: next week is 7 days on", at(2026, 12, 21, 8, 0, 0),
			[4]string{f(at(2026, 12, 21, 9, 0, 0)), f(at(2026, 12, 21, 18, 0, 0)), f(at(2026, 12, 22, 9, 0, 0)), f(at(2026, 12, 28, 9, 0, 0))},
		},
		{
			"a Sunday: next week is the next day", at(2026, 12, 27, 20, 0, 0),
			[4]string{f(at(2026, 12, 27, 21, 0, 0)), "-", f(at(2026, 12, 28, 9, 0, 0)), f(at(2026, 12, 28, 9, 0, 0))},
		},
		{
			"the year end", at(2026, 12, 31, 23, 30, 0),
			[4]string{f(at(2027, 1, 1, 0, 30, 0)), "-", f(at(2027, 1, 1, 9, 0, 0)), f(at(2027, 1, 4, 9, 0, 0))},
		},
		{
			"the night before the spring DST change", at(2026, 3, 28, 12, 0, 0),
			[4]string{f(at(2026, 3, 28, 13, 0, 0)), f(at(2026, 3, 28, 18, 0, 0)), f(at(2026, 3, 29, 9, 0, 0)), f(at(2026, 3, 30, 9, 0, 0))},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := presetTimes(bridge.ReminderPresets(tc.now.UnixMilli(), "Europe/Madrid"), loc)
			if got != tc.want {
				t.Errorf("ReminderPresets(%s) =\n %v\nwant\n %v", f(tc.now), got, tc.want)
			}
		})
	}
}

// AC-15: the phone's zone is the one the presets are read in, whatever the process's zone; an
// empty or unknown zone falls back to the process's local zone (as SnoozeAt).
func TestAC15_PresetsReadThePhonesZone(t *testing.T) {
	auckland, err := time.LoadLocation("Pacific/Auckland")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 22, 10, 20, 0, 0, auckland)
	p := bridge.ReminderPresets(now.UnixMilli(), "Pacific/Auckland")
	if want := time.Date(2026, 12, 23, 9, 0, 0, 0, auckland).UnixMilli(); p.Tomorrow != want {
		t.Errorf("Tomorrow in Auckland = %s, want %s", time.UnixMilli(p.Tomorrow).In(auckland), time.UnixMilli(want).In(auckland))
	}
	local := now.In(time.Local)
	wantLocal := time.Date(local.Year(), local.Month(), local.Day()+1, 9, 0, 0, 0, time.Local).UnixMilli()
	for _, zone := range []string{"", "Not/AZone"} {
		if got := bridge.ReminderPresets(now.UnixMilli(), zone).Tomorrow; got != wantLocal {
			t.Errorf("Tomorrow with zone %q = %s, want the local %s", zone, time.UnixMilli(got), time.UnixMilli(wantLocal))
		}
	}
}

// AC-15: a preset picked in the detail (Tomorrow) is the task's reminder: the view and the row read
// it.
func TestAC15_APickedPresetIsTheReminder(t *testing.T) {
	c := harness.NewClient(t) // harness.Now is Tuesday 1 Dec 2026 09:00 local
	id := add(t, c, "T", nil)
	w, _ := first(t, c, id)
	tomorrow := time.UnixMilli(bridge.ReminderPresets(harness.Now.UnixMilli(), time.Local.String()).Tomorrow)
	if want := time.Date(2026, 12, 2, 9, 0, 0, 0, time.Local); !tomorrow.Equal(want) {
		t.Fatalf("Tomorrow at harness.Now = %s, want %s", tomorrow, want)
	}

	harness.SetReminder(t, c, phone, id, tomorrow)
	untilTask(t, w, "the reminder in the view", func(v *dayplanv1.WatchTaskResponse) bool {
		got, ok := harness.RemindAt(v.GetTask())
		return ok && got.Equal(tomorrow)
	})
	if got, ok := harness.RemindAt(mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), id).GetTask()); !ok || !got.Equal(tomorrow) {
		t.Errorf("the row's reminder = %v (%v), want %v", got, ok, tomorrow)
	}
}

// AC-16: with T reminded at 2 Dec 09:00, a custom 9 Dec 14:15 replaces it; a time in the current
// minute or before is refused (the editor disables Set) and changes nothing; Remove reminder leaves
// none in the view and on the row. A completed task's reminder can't be set (read-only).
func TestAC16_CustomReminderChangeAndRemove(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "T", nil)
	harness.SetReminder(t, c, seed, id, time.Date(2026, 12, 2, 9, 0, 0, 0, time.Local))
	w, _ := first(t, c, id)

	custom := time.Date(2026, 12, 9, 14, 15, 0, 0, time.Local)
	harness.SetReminder(t, c, phone, id, custom)
	untilTask(t, w, "the custom reminder", func(v *dayplanv1.WatchTaskResponse) bool {
		got, ok := harness.RemindAt(v.GetTask())
		return ok && got.Equal(custom)
	})

	before := current(t, c, id)
	for name, past := range map[string]time.Time{
		"the current minute": harness.Now.Add(30 * time.Second),
		"earlier today":      harness.Now.Add(-time.Hour),
	} {
		_, err := c.SetReminder(context.Background(), connect.NewRequest(&dayplanv1.SetReminderRequest{
			ClientId: phone, TaskId: id, RemindAt: timestamppb.New(past),
		}))
		harness.WantCode(t, name, err, connect.CodeInvalidArgument)
	}
	if after := current(t, c, id); after.GetRevision() != before.GetRevision() {
		t.Errorf("refused reminders changed the view (revision %d → %d)", before.GetRevision(), after.GetRevision())
	}

	harness.ClearReminder(t, c, phone, id)
	untilTask(t, w, "no reminder", func(v *dayplanv1.WatchTaskResponse) bool {
		_, ok := harness.RemindAt(v.GetTask())
		return !ok
	})
	if _, ok := harness.RemindAt(mustDayTask(t, harness.WatchDayOn(t, c, today).Next(t), id).GetTask()); ok {
		t.Errorf("the row still has a reminder after Remove reminder")
	}

	done := add(t, c, "Done", nil)
	harness.Complete(t, c, seed, done)
	_, err := c.SetReminder(context.Background(), connect.NewRequest(&dayplanv1.SetReminderRequest{
		ClientId: phone, TaskId: done, RemindAt: timestamppb.New(custom),
	}))
	harness.WantCode(t, "a reminder on a completed task", err, connect.CodeFailedPrecondition)
}
