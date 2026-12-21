## Reviewer: combined
## Scope checked
- Round range 676e808..6724c6d (4 files): `RearmReceiver.kt`, `AlarmsAcceptanceTest.kt` (new `ac16_theSystemReArmIsLogged`), `RemindSupport.kt` (`phoneOff`), `ReminderSyncTest.kt` (`pull` retry).
- Round 1's verdict (FX-1, FX-2) and the deferred list.
- The round-2 `checks.md`.
- The AndroidManifest receiver entry.
- The callers of `phoneOff()` (`AlarmsTest.kt:199,214`, `ReminderSyncTest.kt:162,197`) and `minuteAhead()` (60–120 s ahead).
- The existing `ac16_logsWithoutTitles` fixture.
- The spec AC list. The AC table is carried over from round 1 on the full feature range and updated where this round changed code.
- Commands: `cat`, `grep` and `sed` over the worktree and the factory feature folder. I didn't run any build or test.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 to AC-4 | met | Unchanged since round 1 (`WakeReceiver`/`Receivers.onCore`/`WakeRun`, tag = task ID, `rearmSafely`, the follower, the sync hook). |
| AC-5 | met | `RearmReceiver` still filters on `ACTIONS` and now goes through `rearmFor(action, app.rearm, core.planner)`, which calls the same `Rearm`. The device test `AlarmsTest.ac5` is unchanged and uses the explicit no-action broadcast, which is still accepted (SEC-1 deferred). |
| AC-6, AC-7 | met | Product code unchanged. Only the fixtures changed (`phoneOff` settle, `pull` retry), and no assertion bound was loosened: ≤ 5 s, ≤ 11 s and `FIRE_AHEAD_MS` are all intact. |
| AC-8 to AC-15 | met | Unchanged since round 1. |
| AC-16 | met | FX-1 resolved. `RearmReceiver.kt:49-53` `rearmFor` logs `"reminder re-arm: <trigger>"` with the trigger from `rearmTrigger(action)`: boot, app updated, exact-alarm access changed, or explicit request. The line carries no title, only a constant plus the trigger. `ac16_theSystemReArmIsLogged` covers all three system actions against the same function the receiver calls, and it fails if the `Log.d` is removed. |

FX-1: resolved. The trigger-naming debug line is written for every `RearmReceiver` run that reaches the core, and it is tested.

FX-2: resolved in code. `ReminderSyncTest.pull()` retries once, with a 30 s budget, only when the error message contains "timed out"; any other error is rethrown. No product assertion changed. `checks.md` records the full device run at e483b75 with ReminderSyncTest 6/6 green. That run had one other failure besides the deferred `TodayA11yTest.ac20`: `AlarmsTest.ac6`, a fixture race. 6724c6d addresses it, but the full device run at head 6724c6d still shows as **"running"** in `checks.md`. The checks gate needs that result before a DONE.

### TEST-1 [minor] The new AC-16 test's "no title" assertion is vacuous
- **Where:** `android/app/src/test/java/dev/nacx/dayplan/remind/AlarmsAcceptanceTest.kt:798-812` (`ac16_theSystemReArmIsLogged`).
- **Rule:** Learning "Nothing recorded asserts first prove the fixture was recorded".
- **Evidence:** `secret` is declared, but no task with that title is ever put in the `FakeCore`. `LogLines.lines.none { it.contains(secret) }` therefore passes whatever is logged.
- **Fix:** Give the fake core a due or next reminder titled `secret`, or drop the assertion. The line is a constant plus the trigger, so the real risk is nil.

### TEST-2 [minor] `phoneOff()` settles with a fixed 1.5 s sleep; the `pull` retry can stretch setup past a reminder 60 s ahead
- **Where:**
  - `android/app/src/androidTest/java/dev/nacx/dayplan/remind/RemindSupport.kt:183-189`
  - `ReminderSyncTest.kt:114-124`, used by `ac1_ac7…`, which makes five `fromMac` calls before `phoneOff()` with `t = minuteAhead()`, 60–120 s ahead.
- **Rule:** Practices: wait on an observed state rather than sleep.
- **Evidence:** Each `pull` can now take up to 15 s plus 30 s. With two slow pulls in `ac1_ac7`'s setup, `t` can pass before `phoneOff()`. The wake-up then fires on time, and the test fails at "Was due" for a fixture reason. Likewise, a re-arm slower than 1.5 s still races `phoneOff`.
- **Fix:** Have `phoneOff` wait until `armed()` reflects the just-set reminder (or a short timeout) before cancelling. Take `t` after setup, or with more margin, in the multi-pull test. This only matters if the full head run shows a flake; defer otherwise.

### CONS-1 [minor] A stale KDoc is left above the new `phoneOff` KDoc
- **Where:** `RemindSupport.kt:177-182`.
- **Evidence:** The old `/** The phone was off over the reminder: no wake-up armed … */` now sits directly above the new KDoc. It is dangling and repeats it. This is the same kind of issue as round 1's CONS-2.
- **Fix:** Delete the old line.

No ARCH or PRAC findings at blocking or major. `rearmFor` and `rearmTrigger` are top-level public functions in the `remind` package, exposed for the JVM test. That is consistent with how the package's other testable seams (`Rearm`, `onCore`) are shaped.

Security specialist note, seen in passing: an explicit no-action broadcast is logged as "explicit request". The deferred SEC-1 surface is unchanged.

## Learnings candidates
- A device-test fixture that retries a slow sync pass extends setup time. Any test that fixes a reminder time before its setup (`minuteAhead()`) must budget the retry too, or take the time after setup.
- Fixture "settle" steps should wait on the observed state (the wake-up armed) rather than a fixed sleep. A full device run is slower than a class run alone.

(Specialists this round: security. Verdict follows once I'm continued with the specialist reports. As things stand, I have no fix items from my own review. A DONE depends on the full `make android-test-device` run at 6724c6d being recorded green in `checks.md`, apart from the deferred `TodayA11yTest.ac20`.)
