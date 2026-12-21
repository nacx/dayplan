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


# Android reminder alarms (exact alarms, notifications, snooze): acceptance criteria

Every acceptance criterion of the android-alarms feature (spec: `.factory/features/android-alarms/spec.md`,
design: docs/adr/0042-android-reminder-delivery.md) and where it is tested:

- **Go acceptance**: this folder (`snooze_test.go`), the bridge's `SnoozeAt` against `domain.SnoozeAt` (the
  snooze instant is Go's rule, not a Kotlin copy).
- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/remind/AlarmsAcceptanceTest.kt` (`WakeRun`, `Rearm`,
  the follower and the hooks over the real generated client with `FakeTransport` streams, `FakeWakeUps` and
  `FakeNotifications`; AC-16 reads the app's log lines through the recording `android.util.Log` in
  `android/app/src/test/java/android/util/Log.java`) and
  `android/app/src/test/java/dev/nacx/dayplan/today/ReminderNoteTest.kt` (notes, reveal, the permission rule,
  the late text).
- **Device**: `android/app/src/androidTest/java/dev/nacx/dayplan/` — `remind/AlarmsTest.kt` (real alarms on
  the AVD, waits grouped per minute), `remind/AccessTest.kt` (notification and exact-alarm access: it needs
  notifications not granted, so it runs on a fresh install before any test grants them),
  `today/RevealTest.kt`, `today/KeyboardTest.kt`, and `sync/ReminderSyncTest.kt` (with `make android-peer`);
  helpers in `remind/RemindSupport.kt`.
- **Human checks**: a real reboot and app update (AC-5), the app's process dead at the reminder's time (AC-1:
  the instrumentation shares the process), Android 12 with "Alarms & reminders" off (AC-13), notifications
  turned off on Android 12 and below (AC-12), and a core that fails to open during a wake-up (AC-1 edge).

| AC | Name | Given / When / Then (short) | Tested in |
|----|------|-----------------------------|-----------|
| AC-1 | Notification at the reminder's time, app not running | A reminder at T, notifications and exact wake-ups allowed → at T a notification with the title shows and the reminder is consumed (synced) | JVM, device (`AlarmsTest`, `ReminderSyncTest`); human: process dead, core fails to open |
| AC-2 | One notification per due reminder | Two reminders in one minute → two notifications; a later one replaces that task's | JVM, device (`AlarmsTest`) |
| AC-3 | Next reminder re-armed after a wake-up | T1 < T2 → T2 not consumed at T1, shown at T2 | JVM, device (`AlarmsTest`) |
| AC-4 | Reminder changes re-arm the wake-up | Moved/cleared by sync while open; a new earlier one from the background sync job → shown at the new time / never / at T0 | JVM, device (`ReminderSyncTest`) |
| AC-5 | Reboot and update re-arm | Reboot or update without opening the app → still shown at T | device (`AlarmsTest`: registration + explicit delivery); human: real reboot and update |
| AC-6 | Late reminder after downtime, unpaired | Woken after T+1 min → shown at once, "Was due HH:MM" / "Was due Ddd HH:MM" | JVM, device (`AlarmsTest`) |
| AC-7 | Late reminder on a paired phone waits for one sync | Consumed/cleared/finished elsewhere → not shown; moved → at the new time; otherwise shown late when the attempt ends, ≤ 10 s | JVM, device (`ReminderSyncTest`) |
| AC-8 | Snooze actions | 10 minutes / 1 hour / Until tomorrow with the app closed → removed, app not opened, reminder at now+10m / now+1h / tomorrow 09:00, shown again then | Go, device (`AlarmsTest`, `ReminderSyncTest`) |
| AC-9 | Snooze of a deleted task, and withdraw on finish/delete | Snooze after a delete → removed, nothing else; completed or deleted while the core runs → removed | JVM, device (`AlarmsTest`, `ReminderSyncTest`) |
| AC-10 | Tap opens Today at the task | Tap → Today with the row (or the collapsed parent's) in view, collapse unchanged, notification removed; not on Today → Today, no error | JVM, device (`RevealTest`) |
| AC-11 | Notification permission asked once, when a reminder matters | Android 13+: nothing asked without an active reminder; asked once when one appears; never again after a denial; nothing asked on ≤ 12 | JVM, device (`AccessTest`) |
| AC-12 | Notifications off: nothing armed or consumed, one quiet note | Denied/off → no notification, not consumed, the note once with settings; allowed again → armed, shown late | JVM, device (`AccessTest`; Android 12 and below: human) |
| AC-13 | Exact wake-ups not allowed: inexact plus one quiet note | Android 12 without access → inexact wake-up, the note once; 13+ needs no step | JVM, device (`AccessTest`: Android 13+ needs no step); human: Android 12 without access |
| AC-14 | No reminder, no wake-up | No active reminders → nothing armed | JVM, device (`AlarmsTest`) |
| AC-15 | Keyboard stays closed on return | Entry bar focused, app backgrounded and reopened → keyboard not shown, field not focused; tapping opens it; editing AC-10 unchanged | device (`KeyboardTest`) |
| AC-16 | Logs without titles | Every listed event logged with task IDs and instants, never a title | JVM |
