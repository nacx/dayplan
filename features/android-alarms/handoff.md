# Handoff: android-alarms

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 13 of the mobile roadmap: reminders notify on the phone, per ADR 0031 (and 0037, the late-reminder hold).

- **One exact alarm** set to the core's `WatchNextReminder` instant (`setExactAndAllowWhileIdle`). Any change to
  reminders, including one arriving through sync, reschedules it. Battery: one alarm per reminder, no running process.
- **When it fires:** the receiver opens the core (one core per process, CoreHolder), watches `WatchReminders` long
  enough to consume what is due (consumption is a synced tombstone write), posts one notification per reminder,
  sets the next alarm. Late reminders wait for one sync attempt (≤ 10 s, ADR 0037) — check how the core `Syncer`
  port and android-sync's SyncDriver/SyncWorker fit a receiver context.
- **Snooze** actions on the notification call `SetReminder` through the bridge.
- **Permissions:** `POST_NOTIFICATIONS` asked the first time a reminder matters on the phone (spec decides when,
  since the phone can't set reminders yet — detail views are 16); `SCHEDULE_EXACT_ALARM` / `USE_EXACT_ALARM`
  per current Android rules; denied → inexact alarm + one quiet note that reminders may be a few minutes late.
  Reboot and app update must re-arm the alarm (BOOT_COMPLETED / MY_PACKAGE_REPLACED).
- Tapping a notification opens the app (Today). Mac and phone may both show a reminder at its time (accepted, ADR 0031).
- Check what device-reminders (#73) settled (WatchNextReminder, hold, Syncer port).

## Small fix to include (user request)
**Keyboard pops up on reopening the app.** If the "New task" entry bar at the bottom of Today (android-editing)
had focus when the app went to the background, the keyboard opens again on its own when the app comes back,
even when the user had closed the keyboard first. Expected: returning to the app never opens the keyboard; the
entry bar loses focus when the app leaves the foreground (or on return), and the keyboard opens only when the user
taps the field. Likely fix: clear focus on lifecycle ON_STOP (LocalFocusManager.clearFocus) and/or
`stateHidden` in the activity's `windowSoftInputMode` (manifest has only `adjustResize`). Give it an AC and a
device test. Don't break android-editing's AC-10 (the status-note field in the sheet keeps its autofocus).

## UI design rule (user preference)
UI-visible bits (notification layout and actions, permission prompts/notes): present **3 visual design options
in an interactive HTML prototype** (phone-sized) and let the user pick before the design gate. Stay consistent
with Today's "Desk list" and android-editing's option A (docked bar, Material sheet, snackbar).

## Context
- Read `.factory/features/device-reminders/`, `android-sync/`, `android-editing/` (settled, design), ADRs 0024,
  0031, 0037, 0038, 0040, 0041.
- The user's phone is a OnePlus Nord 4 (OxygenOS 16 / Android 16; aggressive battery management — consider
  how exact alarms behave there); 17+ paths are checked on the AVD.

## Out of scope
Setting/editing reminders on the phone (detail views, 16), drag/swipe (14), calendar (15), widget (17).

First step: Run the spec phase.
