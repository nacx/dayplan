## Summary

Reminders set on the Mac reached the phone by sync but never notified there: Android can't show a notification at a set time on its own, and no dayplan process runs between reminders. Now the phone shows each reminder on the minute, with snooze, a tap that opens the task, and nothing kept running in between. Also fixes the keyboard reopening by itself when you come back to the app.

**How:**
- One exact AlarmManager wake-up at the core's `WatchNextReminder` instant, re-armed by the foreground follower, the background sync job, every wake-up and snooze, boot/app update and resume. A short `goAsync` receiver consumes through `WatchReminders`, posts one notification per reminder, releases a late reminder's hold with its own paired-only sync passes, pushes the consumption and re-arms. Recorded in ADR 0042 (amends 0031, refines 0037 and 0040).
- No core or API change. The one Go addition is `bridge.SnoozeAt`, so the snooze instant (stored and synced) comes from `domain.SnoozeAt`, not a Kotlin copy.
- New `remind/` package behind seams (`WakeUps`, `ReminderNotifications`), with cross-feature seams in `core/` (`ForegroundSource` moved there, `BackgroundHooks`, `ReminderStatus`) so sync, reminders and Today never import each other.
- Notifications are asked for once, when a reminder first matters (`USE_EXACT_ALARM` needs no prompt on Android 13+). Today shows a quiet note card when notifications are off or alarms may be late; tapping a notification scrolls Today to the task and flashes it once.

## Review

2 review rounds; 15 findings raised, 2 fixed, 13 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (architecture, consistency, practices, tests, spec) | Opus 5.5 | 1, 2 | Every AC traced through the receivers, wake run, follower, sync hook, snooze, reveal and notes; stream contracts; duplicates; test strength and fixture changes | 2 / 9 / 0 |
| Security | Opus 5.5 | 1, 2 | Exported receivers and PendingIntents, the reveal extra, lock-screen visibility, log content, `SnoozeAt` input, the test peer | 0 / 1 / 0 |
| UX | Sonnet 5.5 | 1 | Notification, permission prompt, note card, reveal, focus handling and copy | 0 / 3 / 0 |

### Reviewer verdict: **DONE** (round 2, Opus 5.5)

> Both round-1 fixes are resolved: the boot/update re-arm logs its trigger, and the Mac-sync device test tolerates a slow setup pass. All 16 ACs are met; checks are green apart from a pre-existing time-dependent Today test, and a test-only fixture flake was fixed and rerun.

<details><summary>Deferred items (13)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | The exported re-arm receiver also accepts an action-less broadcast from any app | It can only re-arm from the core: no consumption, posting or snooze |
| minor | Re-arm and sync-pass try/catch blocks repeated across files | Small blocks; consolidation is polish |
| minor | Orphaned KDoc for `take()` in MainActivity | Cosmetic |
| minor | The note card destructures an untyped list | Correct as written; type-safety refactor |
| minor | PendingIntent request codes from `String.hashCode()` | Collision ≈ 2^-32 per pair; put the ID in the intent data later |
| minor | "Withdrawn" is logged for every finished task, notification or not | Debug-log noise |
| minor | Note dismissals aren't saved atomically | Rare and cosmetic |
| minor | "Was due" text isn't a string resource | The app is English-only today |
| minor | The reveal doesn't announce itself to TalkBack | Not in the spec; for an accessibility pass |
| minor | The re-arm log test's "no title" check is vacuous | The line is fixed text; the title paths are covered elsewhere |
| minor | Device fixture waits use a fixed settle time | Green in the full run; revisit on a flake |
| minor | Stale KDoc above a test helper | Cosmetic, test-only |
| – | `TodayA11yTest.ac20` fails after 14:30 local (fixed-time reminder) | Pre-existing in the Today tests, not touched here |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt#L98) | At a reminder's time, with no app open, a notification shows with the title and the reminder is consumed |
| [AC-2](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt#L98) | Two reminders in one minute show two notifications; a newer one replaces its task's |
| [AC-3](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt#L98) | After a wake-up the next reminder is armed, not consumed, and shows at its own time |
| [AC-4](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/sync/ReminderSyncTest.kt#L209) | A reminder moved or cleared by sync (open app or background job) re-arms the wake-up |
| [AC-5](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt#L185) | The re-arm receiver is registered for boot, update and exact-alarm changes and re-arms |
| [AC-6](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt#L210) | On an unpaired phone a late reminder shows at once with "Was due HH:MM" |
| [AC-7](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/sync/ReminderSyncTest.kt#L149) | On a paired phone a late reminder waits for one sync: dropped if finished/cleared elsewhere, moved if moved, else shown ≤ 10 s |
| [AC-8](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt#L231) | The three snoozes set now+10 min / now+1 h / tomorrow 09:00 with the app closed ([Go parity](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/test/acceptance/android-alarms/snooze_test.go#L49)) |
| [AC-9](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/sync/ReminderSyncTest.kt#L246) | A task finished or deleted (here or on the Mac) loses its notification; snoozing a deleted task shows nothing |
| [AC-10](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/today/RevealTest.kt#L103) | Tapping a notification opens Today with the task's row (or its collapsed parent's) in view |
| [AC-11](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AccessTest.kt#L174) | Notifications are asked once, when a reminder first matters, never again after a denial |
| [AC-12](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AccessTest.kt#L214) | With notifications off nothing is armed or consumed, and Today shows one note with Settings |
| [AC-13](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/test/java/dev/nacx/dayplan/remind/AlarmsAcceptanceTest.kt#L715) | Without exact alarms the wake-up is inexact and Today says reminders may be late |
| [AC-14](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt#L289) | With no active reminder nothing is armed |
| [AC-15](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/androidTest/java/dev/nacx/dayplan/today/KeyboardTest.kt#L109) | Coming back to the app never opens the keyboard by itself |
| [AC-16](https://github.com/nacx/dayplan/blob/565d7ffc51721afb9bc4dce962767943c93c5355/android/app/src/test/java/dev/nacx/dayplan/remind/AlarmsAcceptanceTest.kt#L817) | Every listed event is logged with task IDs and instants, never a title |

Human checks: the Nord 4 with the phone idle and locked (on time, snooze, tap), Android 12's inexact path (AC-13 on a device), a real reboot or app update (AC-5), and an alarm with the app's process dead (AC-1).

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
