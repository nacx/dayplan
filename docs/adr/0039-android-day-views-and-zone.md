<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 39. Android reads screen views from the core; the bridge sets the process time zone

**Status:** accepted (2026-12-20); amended by [0044](0044-android-calendar-period-views.md): period views (`WatchDays`, `WatchDayCounts`); amended by [0045](0045-android-task-detail.md): an entity view (`WatchTask`), bounded by one task's fan-out; refined by [0047](0047-unified-task-filters.md): in-memory presentation filters and their counts computed in Kotlin; refines [0028](0028-android-shell.md) (what the Android store
holds), amends [0011](0011-api-pagination-and-intent-rpcs.md) and
[0014](0014-optimistic-overlay-client-ids.md) (how a view stream is bounded; a view preference's
rollback) and [0038](0038-android-composition-and-build.md) (`Open` takes the zone); refined by
[0041](0041-android-editing-and-targeted-undo.md) (the overlay is an ordered list of pending edits
sent by one serial writer); amended by [0043](0043-android-gestures-drops-and-day-views.md):
`WatchDayRequest.day` selects the day, and nothing carries into a day other than today

**Context.** The Android Today screen shows one day as the desktop does: today's tasks, unfinished
ones carried over from any earlier day and ones completed today, in core order, with every subtask's
progress, a blocked glyph and the header counts. The desktop builds this view in TS from a ±42-day
snapshot plus the change stream, mirroring the core's range rule, order, prerequisite check and
counts for its optimistic store. ADR 0028 forbids a second copy of product rules in Kotlin, and a
one-day `GetSnapshot` can't feed the view on its own: a carried parent's subtasks completed on an
earlier day are out of its range, so progress would undercount. Separately, Go's `time.Local` is
always UTC on Android (`time/zoneinfo_android.go` ignores `TZ` and the system property), so every
"today" the core computed on the phone (the pending count, completed-today, the default day of a new
task, series generation, midnight) was the UTC day.

**Decision.**
- **Screens read views, not changes.** The core serves a screen's content as a latest-value stream
  (the [0016](0016-pending-count-and-background-lifetime.md) shape): `WatchDay` sends the local
  day's view (top-level tasks by the snapshot range rule in core order, each with every live
  subtask, carried over, blocked by a prerequisite, has notes, the live series, the counts, the
  revision) first, then the latest whenever a commit (local or a sync merge) or the midnight
  rollover changes it; an unchanged view sends nothing. Kotlin filters by display preferences and
  formats; the Android overlay (ADR 0014's port) holds only pending writes, shown until a view at
  the write's revision confirms them.
- **A view stream is bounded by shape and a cap, not pages** (amends 0011/0014 for views): the
  view leaves the notes body out (`has_notes`) and holds at most 2000 tasks, keeping whole top-level
  entries in order and counting the rest in `omitted`; the counts still cover every task. Paging a
  value that is re-sent whole would need a revision handshake across pages, the snapshot protocol
  again.
- **A view preference reverts silently** (amends 0011's inline notice): a failed collapse returns
  the row to the core's state and logs it. Intent writes (Android editing) keep the notice.
- **The bridge sets the process time zone** (amends 0038): `Open(dbPath, deviceName, zone, log)`
  sets `time.Local` to the device's IANA zone once per process, before the store loads its times,
  and embeds `time/tzdata` (Go only looks for zone data in `/system/usr/share/zoneinfo` and
  `/data/misc/zoneinfo`; current Android ships it in an APEX). An empty or unknown zone keeps UTC
  and logs a warning.

**Consequences.**
- The day's rules stay in Go and are tested there; navigation adds an optional `day` to
  `WatchDayRequest` (the names are day-neutral) and later screens add views of their own.
- Every commit rebuilds each watched view in its own goroutine (about 0.5 ms for 10,000 tasks with
  ~500 in the day); a write never waits for it.
- The day watcher serves the pending count and the day views, with its own record of the day.
- A zone change while the app runs takes effect at the next process start.
- The client must not time out server streams: connect-kotlin's default 10 s timeout is replaced
  for them.
