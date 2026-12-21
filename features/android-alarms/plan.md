# Plan: Android reminder alarms (exact alarms, notifications, snooze)
Branch: android-alarms · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-alarms

**Green** means all of these pass:
- `make lint`, `make test`, and `make check` (clean tree);
- `make android-test`: the bridge Go tests, the JVM unit tests and the APK checks (what CI's `android` job runs);
- `make breaking BREAKING_BASE=origin/mobile`, which is expected clean since there is no proto change.

Device slices also run their new instrumented tests on the AVD with `make android-test-device`, which is not in CI:
- Run one class with `-Pandroid.testInstrumentationRunnerArguments.class=…`.
- Tests that use the peer need `make android-peer`.
- After manual probing, run `adb shell pm clear dev.nacx.dayplan.debug` before a device run.

Setup and pushing:
- A fresh worktree needs `make ui-build` once.
- Before pushing, also lint for Linux (`GOOS=linux -tags=purego`).
- Contract stubs name unused Go parameters `_`.
- Every new file carries the license header; androidTest files use `/* … */`.

Acceptance homes:
- **README:** `test/acceptance/android-alarms/README.md` lists every AC with where it is tested.
- **Go:** `test/acceptance/android-alarms/` holds the `bridge.SnoozeAt` parity test against `domain.SnoozeAt` (AC-8, by hand like `android-skeleton`'s bridge tests).
- **JVM:** `android/app/src/test/.../remind/AlarmsAcceptanceTest.kt` runs `WakeRun`, `Rearm` and the follower over the real generated client with `FakeTransport` streams, `FakeWakeUps` and `FakeNotifications`. `today/ReminderNoteTest.kt` covers the notes and reveal.
- **Device:**
  - `android/app/src/androidTest/.../remind/AlarmsTest.kt`: real alarms, waits grouped per minute.
  - `remind/PermissionsTest.kt`, `today/RevealTest.kt`, `today/KeyboardTest.kt`.
  - `sync/ReminderSyncTest.kt`, which needs the peer.
  - Real-minute tests share waits: one minute serves AC-1, AC-2 and AC-3; one late case serves AC-6 and AC-7.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every signature in design → Interfaces & contracts compiles. Nothing behaves yet, except the moved code and the peer test endpoints.
- Files:
  - **Go bridge:**
    - `mobile/bridge/bridge.go`: `func SnoozeAt(choice string, nowMillis int64, zone string) (int64, error)` returns `errors.New("not implemented")`.
    - `CoreHandle.snoozeAt` in `core/CoreHandle.kt`, `GoCore.kt` (calls the bridge) and the test `FakeHandle` (`snoozes` recorder + `onSnoozeAt` hook).
  - **`core/` seams:**
    - Move `ForegroundSource` from `sync/SyncContracts.kt` to `core/Foreground.kt` and update its imports (`SyncDriver`, `ProcessForeground`, `DayplanApp`, tests).
    - New `core/BackgroundHooks.kt` (+ `NoHooks`), `core/ReminderStatus.kt` and `core/Reveal.kt` (`EXTRA_REVEAL`).
    - `core/Streams.kt`: `firstOf` stub (throws `NotImplementedError`).
  - **`ui/Times.kt`:** move `shortTime` here from `today/Labels.kt`, plus its test cases (no behavior change). Add a `lateText` stub that returns "".
  - **`remind/`:**
    - `ReminderContracts.kt`: `WakeUps`, `ReminderNotifications`, `ReminderNote`, `Arm`, `Snooze`, constants.
    - `Arming.kt`: `arm` returns `Arm.None`, `Rearm` is a no-op returning None, `settled` / `holdPass` return false.
    - Stubs: `WakeRun` (returns `WakeResult(0, false, None)`), `ReminderFollower : ReminderStatus` (`next` = `MutableStateFlow(null)`, `start()` no-op), `Withdraw.kt` (`finishedOrRemoved` is empty, `withdrawDuring` runs block), `AlarmWakeUps` and `SystemNotifications` (no-ops, `enabled()` false, `canExact()` true), `RemindHooks` (just runs `pass`).
    - `WakeReceiver`, `SnoozeReceiver`, `RearmReceiver`: empty `onReceive`.
  - **Test fakes:** `FakeWakeUps` and `FakeNotifications` in `android/app/src/test/.../remind/Fakes.kt`.
  - **Today:**
    - `ReminderNoteKind`, with `noteFor` / `clearedDismissals` stubs returning null / empty. `Ready.reminderNote` defaults to null.
    - `TodayViewModel(holder, prefs, status)` with no-op `revealIndex` (null), `dismissReminderNote` and `refreshAccess`. The factory in `MainActivity` passes `app.reminderStatus`.
    - `TodayScreen` gains `reveal`, `onRevealed` and `onNoteAction` (unused).
    - `ReminderNoteCard` composable with its final parameters (not placed yet).
    - `TodayTags`: `REMINDER_NOTE`, `NOTE_ACTION`, `NOTE_DISMISS`.
  - **Prefs:** `LocalPrefs` gains `notificationsAsked`, `setNotificationsAsked`, `dismissedNotes` and `setNoteDismissed`, implemented in `SharedLocalPrefs` and `FakePrefs`. These are real: a trivial storage seam.
  - **Shell:** `shouldAskNotifications` stub (false).
  - **`DayplanApp`:** exposes `scope`; composes `wakeUps`, `notifications`, `rearm`, `reminderStatus` (the follower, not started) and `backgroundHooks = NoHooks`. `SyncWorker` wraps its pass in `app.backgroundHooks.aroundSync`.
  - **Manifest:** the four permissions, the three receivers (`WakeReceiver` and `SnoozeReceiver` not exported; `RearmReceiver` exported with its three intent filters), and `windowSoftInputMode` unchanged until slice 7.
  - **`test/androidpeer` + `Peer.kt`:** `/remind` (task, at), `/clear-reminder`, `/complete`, `/reminder?id=` (current instant or none), fully working. This is test infrastructure the test writer needs.
  - **Docs:** `test/acceptance/android-alarms/README.md` with every AC and its planned home.
  - androidTest callers still compile (learnings: slice 0 reaches androidTest).
- Done when: green, and `./gradlew compileDebugAndroidTestKotlin` passes. Existing JVM and device tests are unchanged in behavior (`ForegroundSource` and `shortTime` only moved).

## Slice 1 — Wake-up delivers notifications (unpaired path)
- ACs: AC-1, AC-2, AC-3, AC-6, AC-14
- Goal: one exact alarm at the next instant; the receiver opens the core, consumes and posts, then re-arms. No hold passes yet, so an unpaired phone posts late reminders at once.
- Files:
  - `firstOf`.
  - `arm`: None, exact or inexact; a past `next` arms now (the `afterWake` retry comes in slice 2).
  - `Rearm` with a `Mutex`.
  - `AlarmWakeUps`: `setExactAndAllowWhileIdle`, `canExact` by SDK.
  - `SystemNotifications`:
    - The "Reminders" channel (IMPORTANCE_HIGH).
    - The option B look: check icon, accent `setColor`, "Reminder · HH:mm" sub-text, title or "Untitled task", `lateText`.
    - tag = task ID, PRIVATE visibility with a public version, `enabled()`.
    - The content intent is a placeholder that opens `MainActivity` (reveal comes in slice 5). No actions yet.
  - `lateText`; `WakeRun` (both streams, `settled` with `END_MARGIN_MS`, quiet drain, `WAKE_MAX_MS`, then rearm); `WakeReceiver` (`goAsync`, `OPEN_MS`).
  - Res: `ic_notify_check.xml` and strings.
  - Log lines (task IDs and instants only).
- Reuse: the `CoreHolder.ensureOpen` + `OPEN_MS` pattern (`SyncWorker`), `shortTime`.
- Unit tests:
  - Table tests for `arm`, `settled` and `lateText` (on time, late today, late on an earlier day, locale weekday).
  - `WakeRun` over `FakeTransport`:
    - two reminders posted;
    - next instant before the `DueReminder` → still posted (ARCH-1);
    - next 500 ms ahead, delivered at 700 ms → posted (r2 ARCH-1);
    - re-arm to T2;
    - nothing due → arm None.
- Acceptance tests to turn green: JVM AC-1/2/3/6/14; device `AlarmsTest` (a real alarm at the next minute with two reminders; the armed instant from `dumpsys alarm`; a late case with the alarm cancelled, then fired after T+1 min; no reminders → nothing armed).
- Done when: green, plus the device class on the API 37 AVD.
- Depends on: 0

## Slice 2 — Late-reminder hold on a paired phone (riskiest)
- ACs: AC-7
- Goal: on a paired phone, a late reminder waits for a sync attempt started by the wake-up; the consumption is pushed; a stuck run doesn't loop.
- Files:
  - `WakeRun`:
    - The hold loop: `holdPass` with paired-only `syncNow(HOLD_PASS_MS)` and `HOLD_PAUSE_MS`, stopping on not-paired or unauthorized.
    - A final `syncNow(PUSH_MS)` (skipped when unpaired).
    - `rearm(afterWake = !settled)`.
  - `arm` gains the `RETRY_MS` rule.
- **ARCH-8 check, first:** on the API 37 AVD, hold a wake-up about 20 s with the peer's `/hang`, then check `dumpsys activity broadcasts` and logcat for an ANR. Record the result in implementation notes. If alarm broadcasts run on the foreground queue, stop and escalate as a design deviation (move the run to expedited work).
- Unit tests:
  - `holdPass` table.
  - `WakeRun`: next stays past → `syncNow` called, then settles; unpaired → no `syncNow` loop; worker hangs → posted by `WAKE_MAX_MS`; unsettled → armed at now + `RETRY_MS`; push pass after posting.
- Acceptance tests to turn green: JVM AC-7 (a, b, c); device `ReminderSyncTest` with the peer: the peer clears or completes during the hold → nothing shown; the peer moves the reminder → shown at the new time; `/hang` → shown ≤ 10 s; the peer sees the consumption after the run.
- Done when: green, plus the device class with `make android-peer`.
- Depends on: 1

## Slice 3 — Keeping the alarm current: follower, sync job, boot, withdraw
- ACs: AC-4, AC-5, AC-9
- Goal: every re-arm source, and withdrawal of notifications for finished or deleted tasks. AC-9 is complete except its snooze case (slice 4).
- Files:
  - `ReminderFollower`: foreground × Ready, `keptStream(WatchNextReminder)` → `next` + `rearm.apply`, and `keptStream(WatchChanges)` → withdraw. `DayplanApp` starts it.
  - `finishedOrRemoved` and `withdrawDuring`.
  - `RemindHooks` (withdraw during the pass, then rearm), which replaces `NoHooks` in `DayplanApp`.
  - `RearmReceiver`: boot, package replaced, exact-alarm permission changed.
  - `WakeRun` withdraws during its run.
- Reuse: `keptStream`; `SyncDriver`'s combine/`collectLatest` shape.
- Unit tests:
  - `finishedOrRemoved` table.
  - Follower: re-arms on a new next instant; stops when backgrounded; withdraws on done or removed.
  - `RemindHooks`: re-arms after the pass.
- Acceptance tests to turn green:
  - JVM AC-4 and AC-9b.
  - Device:
    - The peer moves or clears the reminder while the app is open → the armed instant changes or is cancelled.
    - The sync job (run via `WorkManager` test driver or `SyncWorker` directly) picks up a new earlier reminder.
    - `RearmReceiver` invoked with each system intent re-arms; manifest registration is checked via `queryBroadcastReceivers`.
    - Completing a task with a shown notification removes it.
- Done when: green, plus the device classes.
- Depends on: 1

## Slice 4 — Snooze actions
- ACs: AC-8, AC-9
- Goal: the three snooze actions set the reminder through Go's rule, remove the notification and re-arm, all with the app closed.
- Files:
  - `bridge.SnoozeAt`, real: `domain.SnoozeAt` in the given zone, choice parsing, and a Go table test with the zone and an unknown choice.
  - `SystemNotifications` actions: immutable broadcast `PendingIntent`s carrying task ID and choice, one request code per task × choice.
  - `SnoozeReceiver`: validates extras, withdraws, `snoozeAt`, `SetReminder` (`REMINDER_CLIENT`), push, rearm. Errors are logged and nothing is shown.
- Unit tests: `SnoozeReceiver` logic over `FakeHandle`/`FakeTransport` (ok; NOT_FOUND → withdrawn, nothing else; an invalid extra is ignored).
- Acceptance tests to turn green:
  - Go: bridge/domain parity (AC-8).
  - JVM: AC-8 and AC-9a.
  - Device:
    - Send each action's `PendingIntent` from the posted notification: the reminder is at the expected instant (API/peer), the notification is gone, and the alarm is re-armed.
    - Delete the task, then snooze → nothing shown.
    - The snoozed reminder's re-post isn't waited for (10 min). AC-1's real-alarm test already covers posting at the armed instant, and the re-arm to the snoozed instant is checked through `dumpsys alarm`.
- Done when: green.
- Depends on: 1

## Slice 5 — Tap opens Today at the task
- ACs: AC-10
- Goal: the content intent reveals the task's row (or its collapsed parent's) with option B's one-time flash, and removes the notification.
- Files:
  - `DayplanApp` composes `openTask` (`MainActivity` + `EXTRA_REVEAL`, `FLAG_IMMUTABLE`, auto-cancel).
  - `MainActivity.take` accepts `EXTRA_REVEAL` → `screen = TODAY` + reveal state.
  - `TodayViewModel.revealIndex` (rows, then the parent from the view's subtasks).
  - `TodayScreen`: `animateScrollToItem` (centered), then the flash. Under reduced motion there is no flash.
- Unit tests: `revealIndex` table (top-level, visible subtask, subtask of a collapsed parent, absent).
- Acceptance tests to turn green: device `RevealTest` (the content intent with a far-down row → the row is visible; collapsed parent → the parent row is visible and still collapsed; unknown task → Today with no error; the notification is removed).
- Done when: green.
- Depends on: 1

## Slice 6 — Permissions and the quiet notes
- ACs: AC-11, AC-12, AC-13
- Goal: ask for notifications once when a reminder first matters; when notifications are off, nothing is armed or consumed and the card shows; on Android 12 without exact access, the alarm is inexact and the card shows.
- Files:
  - `shouldAskNotifications`.
  - `MainActivity`: a `RequestPermission` launcher keyed on `reminderStatus.next`, which sets `notificationsAsked`. `ON_RESUME` → `refreshAccess`.
  - `noteFor` and `clearedDismissals`; `TodayViewModel` combines status + prefs.
  - `ReminderNoteCard` placed above the list:
    - icons, texts and buttons;
    - Settings → `ACTION_APP_NOTIFICATION_SETTINGS`; Allow → `ACTION_REQUEST_SCHEDULE_EXACT_ALARM` (31–32);
    - TalkBack.
  - `WakeRun` checks `enabled()` before consuming; `arm` returns None when notifications are off.
  - `AlarmWakeUps.canExact` on 31–32, with the inexact `setAndAllowWhileIdle`.
- Unit tests:
  - Tables for `shouldAskNotifications`, `noteFor` and `clearedDismissals`.
  - `WakeRun` with notifications off → no `WatchReminders` and the alarm cancelled.
- Acceptance tests to turn green: device `PermissionsTest`.
  - **API 37 AVD:** a fresh install with no reminder → no dialog. The peer adds a reminder → the dialog shows once (deny via UiAutomator); relaunch → no dialog.
  - **Notifications revoked:**
    - `pm revoke` → the card shows and nothing is armed.
    - A reminder passes → the peer still sees it active.
    - Grant again → armed, and it is shown late.
  - **API 31/32 AVD:** `appops set … SCHEDULE_EXACT_ALARM deny` → inexact alarm (`dumpsys alarm`) and the MAY_BE_LATE card. If no API 31/32 system image is installed, this case is a human check listed in the review gate.
- Done when: green.
- Depends on: 1, 3

## Slice 7 — Keyboard stays closed on return
- ACs: AC-15
- Goal: the entry bar loses focus when the app leaves the foreground, and returning never opens the keyboard.
- Files:
  - `TodayScreen`'s `ON_STOP` effect also calls `LocalFocusManager.clearFocus()`.
  - Manifest: `adjustResize|stateAlwaysHidden`.
- Acceptance tests to turn green: device `KeyboardTest` (focus the field, press Home, relaunch → the IME is not shown and the field is not focused; also with the keyboard closed first; tapping the field opens it). android-editing's AC-10 test and the entry bar tests still pass.
- Done when: green, plus `EditingTest`.
- Depends on: 0

## Slice 8 — Docs, logs and wrap-up
- ACs: AC-16
- Goal: write the decision down, prove the log rule, and run everything.
- Files:
  - `docs/adr/0042-android-reminder-delivery.md` (design → Proposed ADRs). ADR 0031's status line gets "amended by 0042". ADR 0040 gets a "refined by 0042" note (bounded background streams).
  - `docs/architecture.md`: the Android section (the `remind/` package, its seams, and package dependency direction).
  - The acceptance README is complete.
  - A JVM test with a recording log seam: no line written by `remind/` contains the title.
- **Human checks (listed in the review gate):**
  - On the Nord 4: a reminder from the Mac shows on time with the phone idle and locked, snooze works, and a tap reveals the task.
  - On an Android 12 AVD or device, if slice 6 couldn't run it.
- Done when: green, plus a full `make android-test-device` run (all classes) reported.
- Depends on: 1–7

## Expected-failing tracker
| AC | Turned green in slice |
|----|----------------------|
| AC-1 | 1 |
| AC-2 | 1 |
| AC-3 | 1 |
| AC-4 | 3 |
| AC-5 | 3 |
| AC-6 | 1 |
| AC-7 | 2 |
| AC-8 | 4 |
| AC-9 | 3 (b: withdraw on finish/delete), 4 (a: snooze of a deleted task) |
| AC-10 | 5 |
| AC-11 | 6 |
| AC-12 | 6 (the `arm` None case is unit-tested in 1) |
| AC-13 | 6 (API 31/32 device case: human check if there's no image) |
| AC-14 | 1 |
| AC-15 | 7 |
| AC-16 | 8 (log lines added per slice; the guard test in 8) |

Build record (2026-12-21): slices 0 0f45abc, 1 f99d3f0, 2 da48709, 3 990e286, 4 89844b9, 5 2d2cbad, 6 b6d1934 (+ reveal fix), 7 60bb99c, 8 c13f70f (docs) + 676e808 (device-found fixes). Acceptance tests 80b8bb4 (+ test-side fixes 6dfcf0d, 7e052a8, 4d328d4, 8911123). All 16 ACs green on JVM/Go/device; full device run 100/103 (2 load timeouts in ReminderSyncTest, 6/6 alone; 1 pre-existing TodayA11yTest time bomb).
