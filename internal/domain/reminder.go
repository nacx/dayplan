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

import "time"

// Reminder is a task's one reminder: an instant, kept to the minute.
type Reminder struct {
	Task ID
	At   time.Time
}

// ReminderAt truncates at to the minute and reports whether it is later than now's minute.
func ReminderAt(at, now time.Time) (time.Time, bool) {
	at = at.Truncate(time.Minute)
	return at, at.After(now.Truncate(time.Minute))
}

// Snooze is a re-notify choice offered on a delivered reminder. The zero value is not a valid
// choice.
type Snooze int

// Snooze choices.
const (
	// SnoozeTenMinutes reminds again in 10 minutes.
	SnoozeTenMinutes Snooze = iota + 1
	// SnoozeOneHour reminds again in an hour.
	SnoozeOneHour
	// SnoozeTomorrow reminds again tomorrow at TomorrowMorning, in now's location.
	SnoozeTomorrow
)

// TomorrowMorning is the hour used by "tomorrow" choices (shared with the UI's quick choices).
const TomorrowMorning = 9

// SnoozeAt returns the instant a snooze choice sets, from now, truncated to the minute.
// The zero or an unknown choice returns the zero time.
func SnoozeAt(now time.Time, s Snooze) time.Time {
	switch s {
	case SnoozeTenMinutes:
		return now.Add(10 * time.Minute).Truncate(time.Minute)
	case SnoozeOneHour:
		return now.Add(time.Hour).Truncate(time.Minute)
	case SnoozeTomorrow:
		y, m, d := now.Date()
		return time.Date(y, m, d+1, TomorrowMorning, 0, 0, 0, now.Location())
	default:
		return time.Time{}
	}
}

// PresetKind is a quick reminder choice offered when setting a reminder.
type PresetKind int

// Preset kinds, in the order they are offered.
const (
	// PresetHour is "In 1 hour": now plus an hour, to the minute (as SnoozeOneHour).
	PresetHour PresetKind = iota
	// PresetLaterToday is "Later today" at LaterTodayHour, offered only before LaterTodayUntil.
	PresetLaterToday
	// PresetTomorrow is "Tomorrow" at TomorrowMorning.
	PresetTomorrow
	// PresetNextWeek is "Next week": next Monday at TomorrowMorning (seven days on a Monday).
	PresetNextWeek
)

// LaterTodayHour is the hour "Later today" sets; LaterTodayUntil is the hour from which it is no
// longer offered (shared with the UI's quick choices).
const (
	LaterTodayHour  = 18
	LaterTodayUntil = 17
)

// ReminderPreset is one quick reminder choice and the instant it sets.
type ReminderPreset struct {
	Kind PresetKind
	At   time.Time
}

// Presets are the quick reminder choices at now, in now's location, in PresetKind order; Later
// today is left out from LaterTodayUntil on. It mirrors ui/src/lib/time.ts quickChoices: both read
// test/fixtures/reminder-presets.json.
func Presets(now time.Time) []ReminderPreset {
	y, m, d := now.Date()
	at := func(days, hour int) time.Time { return time.Date(y, m, d+days, hour, 0, 0, 0, now.Location()) }
	out := []ReminderPreset{{Kind: PresetHour, At: SnoozeAt(now, SnoozeOneHour)}}
	if now.Hour() < LaterTodayUntil {
		out = append(out, ReminderPreset{Kind: PresetLaterToday, At: at(0, LaterTodayHour)})
	}
	// Monday is 1 day after Sunday and 7 after Monday: (8 - weekday) mod 7, or 7.
	toMonday := (8 - int(now.Weekday())) % 7
	if toMonday == 0 {
		toMonday = 7
	}
	return append(out,
		ReminderPreset{Kind: PresetTomorrow, At: SnoozeAt(now, SnoozeTomorrow)},
		ReminderPreset{Kind: PresetNextWeek, At: at(toMonday, TomorrowMorning)},
	)
}
