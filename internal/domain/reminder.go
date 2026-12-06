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
