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

# 31. Reminders across devices: every device notifies, consumption syncs

**Status:** accepted (2026-12-19); amends [0024](0024-reminders-and-notifications.md) and
[0016](0016-pending-count-and-background-lifetime.md), builds on [0028](0028-android-shell.md) and
[0029](0029-sync-model.md); refined by [0037](0037-late-reminder-hold.md): the hold waits for a sync
attempt that starts after it (launch and wake alike), the core `Syncer` port; amended by
[0042](0042-android-reminder-delivery.md): exact alarms granted at install on Android 13+
(`USE_EXACT_ALARM`), the notification prompt when a reminder first matters, how the phone's run ends

**Context.** ADR 0024 delivers a reminder at most once: while someone watches `WatchReminders`, the
core consumes each due reminder (a tombstone write since ADR 0032) and hands it to the watchers. Reminders due while the
app was quit are consumed, late, at the next launch. With several replicas (ADR 0029), the reminder
is a synced register, and every device has its own core and scheduler. On Android the app process
is usually not running when a reminder comes due, so the core's scheduler can't be what wakes the
phone. A notification on both the Mac and the phone at the same moment is expected; one that shows
on the Mac two hours late, after the phone already showed it, is noise.

**Decision.**
- **Every device notifies on its own.** Each replica delivers the reminders it knows, through its
  own shell: Wails notifications on the Mac (unchanged), Android notifications on the phone.
  Devices don't coordinate delivery at the moment a reminder comes due, so the Mac and the phone
  may both show it then.
- **Consumption is a synced write.** Consuming a due reminder writes the `reminder` group with
  `present = false` (ADR 0029), instead of deleting a row. It spreads like any change. A device that
  learns a reminder was consumed elsewhere before its own time comes never shows it.
- **Late reminders wait for one sync.** On a device that has a sync worker, a reminder that is a
  minute or more overdue (the app was quit, the Mac slept) is held until the device has tried to
  sync once, for at most 10 seconds. If another device consumed it meanwhile, it is dropped. Fresh
  reminders are delivered at once.
- **Android schedules through the OS.** The core gains a latest-value stream, `WatchNextReminder`
  (following ADR 0016): the instant of the earliest active reminder, or none.
  - The Android adapter keeps **one exact alarm** set to that instant (`setExactAndAllowWhileIdle`).
  - When the alarm fires, the receiver opens the core (ADR 0028), watches `WatchReminders` long
    enough to consume what is due, posts a notification per reminder, and sets the next alarm.
  - Snooze actions call `SetReminder` through the same bridge.
  - Any change to reminders, including one arriving through sync, reschedules the alarm.

  The phone's battery cost is one alarm per reminder, not a running process.
- **Android permissions.** Android 13 and later asks for `POST_NOTIFICATIONS` the first time the
  user sets a reminder on the phone, as the Mac does (ADR 0024). Exact alarms use
  `SCHEDULE_EXACT_ALARM`. If the user denies it, the app falls back to an inexact alarm and says
  once, quietly, that reminders may be a few minutes late.

**Alternatives.**
- *One device delivers, chosen by the worker:* the chosen device is often asleep or away, and the
  worker would need to understand reminders.
- *Push notifications from a cloud worker:* adds Google services and a server that reads reminder
  titles, which conflicts with end-to-end encryption (ADR 0030).
- *Keep the Android process alive to run the core's scheduler:* costs battery, and Android kills it
  anyway.

**Consequences.**
- A reminder can show on two devices at the same moment. A late duplicate is avoided only when the
  consuming device synced first, which is the usual case but not guaranteed (two devices offline).
- The core API gains `WatchNextReminder`. Delivery, lateness and consumption stay testable through
  the API on a fake clock, as in ADR 0024.
- The 10-second hold only applies to late reminders, which are late already.
