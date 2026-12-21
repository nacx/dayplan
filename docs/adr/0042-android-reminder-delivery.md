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

# 42. Android reminder delivery: one wake-up, a bounded run, Go's snooze

**Status:** accepted (2026-12-21); amends [0031](0031-reminders-across-devices.md) (the phone's
permissions: exact alarms granted at install on Android 13+, the notification prompt when a reminder
first matters) and refines [0040](0040-android-sync-triggers-and-discovery.md) (bounded streams may run
during a background run) and [0037](0037-late-reminder-hold.md) (how a loop-less phone releases a hold)

**Context.** ADR 0031 says the phone keeps one exact alarm at the core's `WatchNextReminder` instant,
and a receiver consumes what is due and posts it. Several things are left open:
- **The run's end.** The core consumes a reminder when it sends it to the watchers registered at that
  moment. It announces the next instant before it delivers the reminder of that instant, and the two
  arrive on separate streams. So a run that ends as soon as the next instant moves can cancel its
  watcher while a consumed reminder is still on its way, and that reminder is never shown anywhere.
- **The hold.** In the background the sync loop is stopped, so `core.Syncer.Attempt` only signals a
  loop that isn't there, and a held reminder would always wait the full 10 s.
- **Snooze.** The snooze instant is stored and synced, but its rule (`domain.SnoozeAt`) is Go-only.
- **Permissions.** The phone can't set reminders yet, so "ask when the user sets one" never happens.
  On Android 14+, `SCHEDULE_EXACT_ALARM` is off by default.

**Decision.**
- **One wake-up, from the core.** `AlarmManager` holds one `PendingIntent` to `WakeReceiver`, armed with
  `setExactAndAllowWhileIdle` when exact alarms are allowed, else `setAndAllowWhileIdle` (never
  `setAlarmClock`, which shows as the user's next alarm). The instant is `WatchNextReminder`'s value.
  It is re-armed, under one process-wide lock, from:
  - the foreground follower (any change, a synced one included);
  - the background sync job (through a `BackgroundHooks` seam the app composes);
  - every wake-up and snooze;
  - boot, app update and exact-alarm access changes (`RearmReceiver`);
  - the app resuming.

  Notifications off → nothing is armed and nothing is consumed, so the other devices still show every
  reminder.
- **A bounded run in a `goAsync` receiver.** The run:
  - opens the process's one core (≤ 10 s);
  - watches `WatchReminders` and `WatchNextReminder`, posting one notification per due reminder;
  - ends only once the next instant is more than 2 s ahead (or there is none) **and** the due stream
    has been quiet for 750 ms, checked again just before the streams close (at most 15 s);
  - posts anything already delivered when the streams close;
  - pushes the consumption with one short `SyncNow` pass, then re-arms.

  A run that ends unsettled (a stuck reminder) re-arms two minutes later, never in the past, so it
  can't loop. Alarm broadcasts get the background receiver timeout: a 40 s run showed no ANR on API 37.
- **The hold on a loop-less phone.** While the next instant is a minute or more in the past (a reminder
  held by ADR 0037), the run starts bounded `SyncNow` passes, paired only and paced. A pass that starts
  after the hold registered releases it with any outcome. The core's 10 s deadline still bounds it.
- **Go's snooze.** `bridge.SnoozeAt(choice, nowMillis, zone)` applies `domain.SnoozeAt` in the phone's
  current zone. Kotlin mirrors Go only for presentation (the late text, like `notify.Body`), never for
  a value that is stored.
- **Withdrawal.** While the phone's core runs (foreground, the sync job's pass, a wake-up), a
  `WatchChanges` watcher removes the notification of a task completed or deleted, here or through sync
  (the Mac's rule). A change stream that aborts during a large pull loses those withdrawals.
- **Background streams.** Refining ADR 0040, a background run may hold bounded in-process streams: the
  wake-up for at most 15 s, and the change watcher around the sync job's pass. Long-lived streams still
  run only in the foreground.
- **Permissions.**
  - **Exact alarms:** `USE_EXACT_ALARM` on Android 13+ (no prompt). On Android 12,
    `SCHEDULE_EXACT_ALARM` (`maxSdkVersion` 32); if the user revokes it, the phone arms an inexact
    alarm and Today shows one quiet note.
  - **Notifications:** `POST_NOTIFICATIONS` is asked once, in the foreground, the first time the core
    has an active reminder (for example one synced from the Mac); never from the background. When
    notifications are off, Today shows one quiet note.
  - Both notes are dismissible, and come back only if their problem clears and returns.

**Alternatives.**
- *Expedited WorkManager work instead of the receiver:* quotas can defer it, and it adds a hop.
- *Start the sync loop for the run:* stopping it races the foreground sync driver, and `Stop` cancels
  the pass that pushes the consumption.
- *`Attempt` starts a pass when the loop is stopped:* changes `syncclient`'s contract for one caller.
- *A Kotlin copy of `SnoozeAt`:* a drift would become synced data.
- *`setAlarmClock`:* shows an alarm icon and the user's next alarm.

**Consequences.**
- The phone shows a reminder on the minute with no process alive in between. On OEM builds with
  aggressive battery management (the user's Nord 4) this is checked by hand.
- The phone's process lives at most about 30 s for a wake-up. A late reminder on a paired phone shows
  within about a second when the worker answers, at most 10 s otherwise.
- Google Play accepts `USE_EXACT_ALARM` only for alarm, calendar and reminder apps, which dayplan is.
