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

// Presets are the quick reminder choices' instants, in Unix milliseconds; 0 for a choice not
// offered (Later today from 17:00).
type Presets struct {
	Hour     int64
	Later    int64
	Tomorrow int64
	Week     int64
}

// ReminderPresets returns domain.Presets at nowMillis, read in zone (an IANA name; empty or
// unknown falls back to the process's local zone, as SnoozeAt). The phone uses Go's rule rather
// than a copy because the instant is stored and synced (docs/adr/0045-android-task-detail.md).
func ReminderPresets(_ int64, _ string) *Presets {
	return &Presets{} // contract stub (slice 2)
}

// ToggleTaskLine is domain.ToggleTaskLine for the phone: the toggled notes are stored and synced,
// so the phone uses Go's rule rather than a copy.
func ToggleTaskLine(md string, _ int) string {
	return md // contract stub (slice 2)
}
