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
	"log/slog"
	"sync"
	"time"

	// Go looks for zone data only in /system/usr/share/zoneinfo/tzdata and
	// /data/misc/zoneinfo/current/tzdata on Android, and current releases ship it in an APEX:
	// the embedded database makes LoadLocation work on every device.
	_ "time/tzdata"
)

// zoneOnce makes the first Open's zone the process's: time.Local is read by every goroutine of
// the core, so it is written once, before the first store loads its times.
var zoneOnce sync.Once

// setZone sets time.Local to zone once per process (docs/adr/0039-android-day-views-and-zone.md).
// Go's local zone is always UTC on Android (its initLocal ignores TZ and the system property), so
// without it every "today" the core computes would be the UTC day. An empty or unknown zone keeps
// the current one and logs a warning; later calls do nothing.
func setZone(zone string, log *slog.Logger) {
	zoneOnce.Do(func() { applyZone(zone, log) })
}

// applyZone sets time.Local to zone, or logs why it can't.
func applyZone(zone string, log *slog.Logger) {
	if zone == "" {
		log.Warn("no time zone: keeping " + time.Local.String())
		return
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		log.Warn("unknown time zone: keeping "+time.Local.String(), "zone", zone, "error", err)
		return
	}
	time.Local = loc
	log.Info("time zone", "zone", zone)
}
