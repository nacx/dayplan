## Reviewer: combined
## Scope checked
I read the whole feature range a973567..676e808: context.md, diff.patch, spec, settled, implementation notes, checks, and design.md (after writing the AC table). I read every new or changed main-source file in full: `remind/*`, `core/*`, `prefs/*`, `MainActivity`, the `today/*` changes, `ui/Times.kt`, the manifest, `SyncWorker`, `mobile/bridge/snooze.go` against `domain.SnoozeAt`, ADR 0042, and the `WatchChanges`/`WatchReminders`/`WatchNextReminder` contracts in `api/dayplan/v1/planner.proto`. I listed `AlarmsAcceptanceTest`. I ran `git log`/`git show` on the acceptance and device test files to check for weakening (4d328d4 and 8911123 are justified: AlarmManager's ~5 s minimum futurity, plus an added fixture assertion; nothing was loosened). I grepped the codebase for duplicates (`syncNow(`, re-arm try/catch, UUID checks, stream-first helpers) and traced each Observability log line. I didn't re-run lint or tests: `checks.md` covers them. I reviewed the security and UX surfaces only in passing, because specialists own them.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `WakeReceiver.kt:22` → `Receivers.kt:31` (goAsync, ensureOpen) → `WakeRun.run` watches `WatchReminders` and posts (`WakeRun.kt:104-107,200-204`); push pass `WakeRun.kt:136`; foreground variant through the follower arming (`ReminderFollower.kt:86`) |
| AC-2 | met | tag = task ID `SystemNotifications.kt:82`; one post per `DueReminder` |
| AC-3 | met | `rearmSafely` at the end of the run `WakeRun.kt:137`; `arm()` `Arming.kt:33` |
| AC-4 | met | (a) follower `keptStream(WatchNextReminder)` → `rearm.apply` `ReminderFollower.kt:81-92`; (b) `RemindHooks.aroundSync` → `rearm` `RemindHooks.kt:28-37`, wired in `SyncWorker.kt:723` |
| AC-5 | met | `RearmReceiver` with BOOT_COMPLETED/MY_PACKAGE_REPLACED, manifest receiver exported. Only device-checked with an explicit intent; a real reboot is a pending human check |
| AC-6 | met | `lateText` `ui/Times.kt`; unpaired late reminder posted at once (the core doesn't hold; at most one NOT_PAIRED pass, `holdPass`) |
| AC-7 | met | `holdPasses` `WakeRun.kt:145-160` (paired only, stops on NOT_PAIRED/UNAUTHORIZED, bounded by `WAKE_MAX_MS`); the core's hold decides (a)/(b)/(c) |
| AC-8 | met | `SnoozeReceiver.kt:41-47` withdraws, `snoozeTask` through `bridge.SnoozeAt` (Go rule), push, re-arm; not exported, immutable PendingIntents |
| AC-9 | met | (a) a snooze failure only logs `SnoozeReceiver.kt:78-84`; (b) `finishedOrRemoved`/`withdrawFinished` `Withdraw.kt:33-42` in the follower, the sync hook and the wake-up |
| AC-10 | met | `EXTRA_REVEAL` → `MainActivity.take` → `TodayScreen` reveal effect → `TodayViewModel.revealIndex` (collapsed parent's row); `setAutoCancel(true)` |
| AC-11 | met | `shouldAskNotifications` + `ReminderAccess` `MainActivity.kt:575-589` (asked recorded before launch, defaults to asked until read) |
| AC-12 | met | `arm()` None when notifications are off; `WakeRun.kt:71-74` consumes nothing; `noteFor` NOTIFICATIONS_OFF; ON_RESUME `accessChanged` re-arms |
| AC-13 | met | `AlarmWakeUps.canExact/arm` (inexact fallback, SecurityException caught); MAY_BE_LATE note; RearmReceiver on the access-change broadcast. Android 12 path is human-check only |
| AC-14 | met | `arm(null)` → cancel `Arming.kt:77-79` |
| AC-15 | met | `TodayScreen` ON_PAUSE `clearFocus(force = true)`; `stateAlwaysHidden`; KeyboardTest 3/3 |
| AC-16 | **partially met** | no line for "re-arm on boot/update" (SPEC-1); every other listed line is present and carries IDs and instants only |
| Edge: core fails to open | met | `Receivers.kt:41` logs, runs nothing |
| Edge: fresh + late mix, TZ change, snooze twice, Doze | met | the hold applies per reminder; zone read at snooze and post time; the first snooze withdraws the notification; `setExactAndAllowWhileIdle` |

Scope creep: none found. The row flash on reveal is settled (option B).

### SPEC-1 [blocking] No log line for the re-arm on boot or app update (AC-16 / Observability)
- Where: `android/app/src/main/java/dev/nacx/dayplan/remind/RearmReceiver.kt:26`
- Rule: spec Observability lists "re-arm on boot/update". AC-16 requires a debug line for every listed event. Learning "Observability lines are traced like ACs".
- Evidence: `RearmReceiver` passes its label `"reminder re-arm (${intent.action})"` to `onCore`, and `onCore` uses the label only in the "core not ready" warning (`Receivers.kt:41`). On success the only output is `Rearm.set`'s generic "reminder wake-up armed at …" or "cancelled", the same text the follower, the sync hook, the wake-up and resume all write. So a boot or update re-arm can't be told apart in logcat. A grep of `main/` for boot/re-arm `Log.` calls finds only failure lines. `ac16_logsWithoutTitles` doesn't exercise this path.
- Fix: log `reminder re-arm: <boot|package replaced|exact access changed>` (action only, no titles) in `RearmReceiver` before or after `app.rearm(...)`, and extend the AC-16 log test to cover it.

### TEST-1 [major] The feature's own device tests failed in the full device run
- Where: `android/app/src/androidTest/java/dev/nacx/dayplan/sync/ReminderSyncTest.kt:111` (`pull()` → `syncNow(15_000)`), cases `ac7c_…` and `ac1_ac7_…`
- Rule: checks gate (`checks.md`: `make android-test-device` exit 2); checklist §3.5 (flakiness)
- Evidence: in the 15-minute full run, both cases failed on the fixture's `syncNow` "sync pass timed out". The class passed 6/6 when re-run alone. These tests are new in this feature, so the suite isn't green as it stands. The third failure, `TodayA11yTest.ac20`, belongs to android-today: it is untouched and time-dependent (fails after 14:30 local).
- Fix: make the fixture's pull tolerate a slow pass (retry once, or wait on the peer's state instead of a single 15 s `syncNow`) without loosening the product assertions (the ≤ 10–11 s bounds). Then record a green `ReminderSyncTest` within a full `make android-test-device` run, or document the flake source if it's the peer.

### CONS-1 [minor] The "re-arm and log on failure" and "syncNow to error string" blocks are copied across files
- Where: `WakeRun.kt:206-213`, `RemindHooks.kt:30-36`, `ReminderFollower.kt:85-91`, `MainActivity.kt:597-602` (re-arm); `WakeRun.kt:163-174`, `SnoozeReceiver.kt:87-95`, `SyncWorker.kt:724-729` (syncNow)
- Rule: checklist §2.3
- Evidence: four near-identical try/rethrow-cancellation/log blocks around `rearm`, and three around `handle.syncNow`.
- Fix: a `Rearm.safely(...)` (or have `Rearm` itself never throw) and a small `core/` helper returning the pass's error message. Not worth a round on its own.

### CONS-2 [minor] Orphaned KDoc in MainActivity
- Where: `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt:265-266`
- Evidence: `/** Takes a dayplan://pair or dayplan://setup link from a VIEW intent. */` now sits directly above the new `ReminderAccess` KDoc, so `take()` has lost its doc and a dangling comment is left behind.
- Fix: move the comment back onto `take()`.

### PRAC-1 [minor] Type-unsafe destructuring in ReminderNoteCard
- Where: `android/app/src/main/java/dev/nacx/dayplan/today/ReminderNoteCard.kt:47-50,61,68-69,76`
- Evidence: `listOf(Glyphs.BellOff, R.string…, …)` produces a `List<Any>`, which is then cast back (`icon as ImageVector`, `title as Int`). A wrong order compiles and crashes at runtime.
- Fix: a small private data class, or one `when` per value.

### PRAC-2 [minor] PendingIntent request codes from `String.hashCode()` can collide across tasks
- Where: `SystemNotifications.kt:96` (`(taskId + s.action).hashCode()`), `DayplanApp.openTask` (`taskId.hashCode()`)
- Evidence: PendingIntent identity is the request code plus `Intent.filterEquals`, which ignores extras. Two tasks whose strings collide share one PendingIntent, and `FLAG_UPDATE_CURRENT` rewrites its extras. A snooze or tap on task A would then act on task B. The probability is about 2^-32 per pair, but the outcome is the wrong task.
- Fix: put the task ID in the intent's data (`setData(Uri.parse("dayplan-task:$taskId"))`) so the intents differ under `filterEquals`. The request code becomes irrelevant.

### PRAC-3 [minor] "Withdrawn" is logged for every completed or deleted task, notification or not
- Where: `android/app/src/main/java/dev/nacx/dayplan/remind/Withdraw.kt:37-41`
- Evidence: `withdrawFinished` logs "reminder notification withdrawn: <id>" for every DONE upsert and every removal on `WatchChanges`, even with no notification showing. The Observability line then overstates what happened.
- Fix: log only when a notification with that tag is active (`NotificationManager.activeNotifications`), or reword the line to "withdraw requested".

### PRAC-4 [minor] `setNoteDismissed` read-modify-write isn't serialized
- Where: `android/app/src/main/java/dev/nacx/dayplan/prefs/SharedLocalPrefs.kt:58-65`
- Evidence: the dismissal-clearing collector (`TodayViewModel` init) and `dismissReminderNote` can run concurrently on `calls` for different kinds. Each reads the set, edits it and `apply()`s, so one change can be lost (a dismissal reappears, or a cleared one sticks). Rare.
- Fix: guard it with a Mutex, or store each kind under its own boolean key.

### Noted in passing (specialists own these)
- Security: `RearmReceiver` is exported and also accepts no-action intents from any app (`RearmReceiver.kt:25`). It only re-arms from the core, but it lets any app wake the process and open the core.
- UX: the permission prompt pauses the activity, so the ON_PAUSE focus clear drops the entry bar's focus if the user is typing when the first reminder appears (a one-time event).

## Learnings candidates
- A spec's Observability list keeps getting a line missed when the event is handled by a shared code path whose only log is generic (here the boot re-arm reuses `Rearm`'s "armed" line). The build step should trace each listed event to a line whose text names that event, not a shared downstream line. This extends the existing "Observability lines are traced like ACs" learning.
- Android PendingIntents keyed by `String.hashCode()` request codes plus extras: put the entity ID in the intent's data so `filterEquals` separates them. Candidate for an Android stack review item.
