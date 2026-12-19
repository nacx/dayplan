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


# 24. Reminders and notifications

**Status:** accepted (2026-12-06), amends [0001](0001-wails-as-shell.md) and extends
[0016](0016-pending-count-and-background-lifetime.md); amended by [0027](0027-theme-choice.md): the
theme's shell facts, `theme:set` and `theme:system`; amended by
[0031](0031-reminders-across-devices.md) and [0037](0037-late-reminder-hold.md): consumption is a
synced write, and a late reminder on a paired device waits for one sync attempt

**Context.** A task can carry a reminder: a date and time, on top of its day, at which macOS
shows a notification with the task's title. The reminder must survive restarts, go away when the
task is completed or deleted and come back when that is undone, and be delivered at most once,
late rather than never when its time passed while the app was quit or the Mac slept. A click on
the notification shows the task, and its Snooze actions set the reminder again. Undo steps hold
whole task values (ADR 0013), so a reminder kept on the task would come back with any older task
step and be delivered twice. The core is headless and does no background work unless someone
watches (ADR 0016). The UI reaches the core only through the API and the shell only through the
Wails runtime, which ADR 0001 limits to the window. A notification click, the permission status
and opening System Settings are facts of this app on this Mac, not planner data. dayplan has an
unused day-level "snooze" (hide a task until a day) that no command or view ever set.

**Decision.**
- **A separate entity.** A reminder is a row per task (`reminders`: `task_id`, `remind_at`, Unix
  ms), stored beside the tasks and kept in the core's memory like links (ADR 0018), not a field
  of `domain.Task`. An instant is kept to the minute and must be after the current one. A task
  has at most one reminder; setting replaces it. A reminder is **active** while its task is live
  and unfinished: completing or deleting the task hides it with no write, and reopening it or
  undoing the delete shows it again. Reads carry only the active reminder, in the per-task
  derived state (`core.Relations.Reminder`, `Task.remind_at` in the API), so every read path has
  it. Only `SetReminder` and `ClearReminder` are reminder undo steps; task steps never carry a
  reminder. Moving a task keeps its reminder.
- **The core schedules (extends 0016).** `Planner.WatchReminders` streams due reminders. While at
  least one consumer watches, a scheduler sleeps until the next active reminder, capped by
  `DefaultReminderCheck` (30 s, `WithReminderCheck`) so sleep and wall-clock jumps are caught,
  and woken early by any applied change. It **consumes** the due reminders in an unrecorded
  `apply` (the reminder is consumed, the change is published, the row's glyph disappears) and sends each
  watcher a `DueReminder` (task, title, day, the instant, `Late` when a minute or more overdue).
  Consumption is the at-most-once guarantee: reminders due while nobody watched (the app was
  quit) are consumed on the first watch, marked late, and never delivered again. Reminders are
  consumed only as they fit every watcher's 64-reminder buffer (the rest wait for room), so a
  burst is never lost; a watcher still full after a short drain is dropped (ABORTED in the API)
  and watches again. A restored reminder whose time has passed (undo of a complete or a delete)
  is due at once, late.
- **The shell delivers.** `internal/adapter/notify` is an output adapter like `dockbadge`: it
  watches `WatchReminders` and `Subscribe` through a narrow interface and drives a `Notifier`
  port (`Authorize`, `Send`, `Withdraw`) that `main.go` implements over Wails' notifications
  service. A notification shows the title only (never the notes), with "Was due <time>" when
  late, and carries the task's ID and day. Completing or deleting the task withdraws it. Snooze
  (10 minutes, 1 hour, until tomorrow 09:00) is a `SetReminder` from the shell's own client ID.
  Permission is asked the first time a reminder is set or comes due, never at launch, and never
  blocks; the reminder is kept whatever the answer. *(Amended by ADR 0016, issue #47: the Dock
  badge asks at launch, since macOS hides it without the permission; the reminder flow still
  asks too, and macOS answers it without a second prompt.)* The bundles default to the Alerts style
  (`NSUserNotificationAlertStyle`). Notifications are optional: when the service can't start (no
  bundle ID, a raw binary) the shell logs it and runs without them.
- **The UI ↔ shell boundary (amends 0001).** Besides the window, the UI and the shell exchange
  **shell facts** as Wails custom events: a task ID and day to reveal after a notification click
  (`reveal`, kept by the shell until the UI says `shell:ready`, so a launch by a click works),
  the notification permission (`notifications:check` → `notifications:status`), and a request to
  open System Settings → Notifications (`notifications:settings`). These events never carry
  planner data: tasks and reminders are read and written through the API only. The UI reaches
  the events only through its `ShellBridge` seam (`ui/src/lib/shell.ts`), which tests and the
  browser replace with a fake.
- **"Snooze" means re-notifying a reminder.** The day-level snooze is retired: the domain field is
  gone, the store no longer reads or writes `snoozed_until_day` (the column stays; shipped
  migrations are never edited), and the API field `Task.snoozed_until` is marked deprecated and
  never set, so existing clients still build and run. *(Superseded by ADR 0022: migration 0005
  drops the column and field 9 is reserved by number and name.)*

**Consequences.** Reminders are delivered only while dayplan runs (closing the window keeps it
running, ADR 0016); a reminder whose time passes while it is quit shows, late, at the next
launch. The OS never holds scheduled notifications, so there is nothing to reconcile after a
crash, and delivery, lateness and consumption are testable through the API on a fake clock. The
API gains `SetReminder`, `ClearReminder` and `WatchReminders`, and a phone or web UI would get
reminders from the same stream and deliver them its own way. `main.go` owns all of the macOS
specifics (categories, the settings URL from the bundle ID, the plist); notification behaviour
on the real OS (the prompt, the Alerts default, clicks while quit) can only be checked by hand.
A new shell fact follows the same rule: a custom event behind `ShellBridge`, never planner data.
