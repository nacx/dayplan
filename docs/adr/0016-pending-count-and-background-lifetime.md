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

# 16. Pending count and background lifetime

**Status:** accepted (2026-12-02); extended by [0024](0024-reminders-and-notifications.md): the
reminder scheduler also runs only while watched; amended 2026-12-06 (issue #47): the badge asks
for the notification permission at launch

**Context.** The Dock icon shows how many tasks are pending today, and it must stay right while
the window is closed and when the local day rolls over at midnight. Until now the core only
reacted to commands, had no background work, and closing the window quit the app. The count
is a derived value that also changes with no task change (at midnight), so it doesn't fit the
revisioned change stream, whose every event is an applied change the UI store reconciles by
revision.

**Decision.**
- The core owns the pending count (`domain.Task.Pending`, `Planner.PendingCount`) and streams it
  with `Planner.WatchPendingCount`, exposed as the `GetPendingCount` and `WatchPendingCount` RPCs.
- Derived values get **latest-value streams**, separate from `WatchChanges`: the current value
  first, then each new value; a slow reader gets the latest value and is never dropped. No
  revision is involved, and `WatchChanges` is unchanged.
- The core gets its first background goroutine, a **day watcher**: a timer to the next local
  midnight, capped by a periodic check (`DefaultDayCheck`, 30 s, configurable with
  `WithDayCheck`), which also covers sleep/wake and wall-clock changes. It runs only while
  someone watches the count, so `core.New` stays free of side effects and the core needs no
  lifecycle API.
- The Dock badge is an output adapter, `internal/adapter/dockbadge`, that reads the count stream
  and drives a `dockbadge.Badge` port. `main.go` implements the port over Wails' dock service,
  so Wails stays in the composition root.
- **The badge needs the notification permission** (amended 2026-12-06, issue #47). Recent
  macOS (seen on 27) draws an app's Dock badge only once the app is allowed to send
  notifications; setting the badge still succeeds, it just isn't shown. So the adapter also
  drives a `dockbadge.Authorizer` port (`main.go` hands it the same notifier as reminders): at
  launch it asks once, in its own goroutine, never delaying the badge. Once permission is
  granted it applies the latest count again, so the badge shows at once; a refusal is logged
  once at Info and the app runs on with the badge hidden.
- Closing the window hides it; the app keeps running so the badge stays current. A Dock click
  shows the window as it was left, and only Quit (Cmd+Q) exits.

**Consequences.** The badge, and any future consumer, gets the count and its timing from the
core, with no polling and no logic in the shell. Every published change recounts the pending
tasks while someone watches (O(tasks), guarded by a benchmark). Go reads the local time zone
once per process, so after a system time-zone change the core's "today" can differ from the
UI's until the app restarts; this is a known limitation. Quitting relies on Wails running
`OnShutdown` before it closes the windows. A new install sees the macOS notification prompt on
first launch, before any reminder exists. If the user leaves that prompt unanswered for longer
than Wails' 3-minute wait and then allows it, the badge shows from the next count change.
