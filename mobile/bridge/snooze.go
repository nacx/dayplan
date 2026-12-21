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

import "errors"

// SnoozeAt returns the instant, in Unix milliseconds, that a reminder notification's snooze action
// sets: domain.SnoozeAt from nowMillis, read in zone (an IANA name; empty or unknown falls back to
// the process's local zone). choice is "10m", "1h" or "tomorrow"; anything else is an error. The
// phone uses Go's rule rather than a copy because the instant is stored and synced
// (docs/adr/0042-android-reminder-delivery.md).
func SnoozeAt(_ string, _ int64, _ string) (int64, error) {
	return 0, errors.New("not implemented")
}
