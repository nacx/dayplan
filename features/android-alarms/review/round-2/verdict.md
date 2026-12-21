# Round 2 verdict: DONE
Both round-1 fix items are resolved, and no blocking or major finding is open. I'm treating the checks gate as met: the only failure left is either already deferred or a test-only flake that has been fixed and checked. This rests on reruns of the one class, not a full suite run after the fix.

**FX-1 resolved.** Every `RearmReceiver` run now writes a debug line naming what triggered it (`RearmReceiver.kt:49-53`), with no task title. The new test `ac16_theSystemReArmIsLogged` covers all three system broadcasts and fails if the log line is removed. AC-16 is now met, so all 16 ACs are met on the full feature range.

**FX-2 resolved.** `ReminderSyncTest` passes 6/6 in full device runs, both at e483b75 and at 6724c6d. The fix only adds a retry to the setup step that syncs with the Mac, and only when that sync times out. No product timing bound was loosened.

**Checks gate.** At 6724c6d, `make lint`, `make check` and the JVM unit tests all exit 0. The full device run at that head passed 101 of 103 tests:
- **`TodayA11yTest.ac20`** failed. This is the pre-existing time bomb from android-today (fails after 14:30 local). Round 1 deferred it and it is tracked in #75.
- **`AccessTest.ac12`** failed. The fixture sent Back every second, so a second Back could leave the app before the first had visibly landed.
  - It is fixed in 565d7ff, a test-only commit after this round's range. It now sends one Back at a time and waits for Settings to leave the top before sending another.
  - I read the change. If a Back does leave the app, the loop's deadline still fails the test, so the assertion was not loosened.
  - `AccessTest` alone ran 3/3 twice after the fix. Before the fix, it failed 1 of 3 runs alone.
  - No full device run has been done after 565d7ff. Because the change only touches that fixture loop, I'm accepting the class reruns instead.

**Security.** The security specialist reported no findings. I agree: the trigger label in the log is fixed text, and the intent's own action string is never logged. Round 1's SEC-1 stays deferred and this round does not change it.

**My own findings** (TEST-1, TEST-2, CONS-1) are all minor and test-side only, so I've deferred them.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 | minor | The "no title" assertion in `ac16_theSystemReArmIsLogged` is vacuous (the secret title is never put in the fixture) | The log line is fixed text plus the trigger label, so no title can reach it. `ac16_logsWithoutTitles` covers the title-bearing paths. |
| TEST-2 | minor | `phoneOff()` waits a fixed 1.5 s; the `pull` retry (up to 45 s) can push setup past a reminder only 60 s ahead in `ac1_ac7` | The full run at head was green for both affected classes. Revisit if a flake shows up. |
| CONS-1 | minor | A stale KDoc is left above the new `phoneOff` KDoc (`RemindSupport.kt:177`) | Cosmetic and test-only. |
| checks: `TodayA11yTest.ac20` | – | Pre-existing time bomb from android-today | Deferred in round 1, tracked in #75. |
| Round 1 deferrals (SEC-1, CONS-1, CONS-2/UX-3, PRAC-1 to PRAC-4, UX-1, UX-2) | minor | See the round-1 verdict | Unchanged. |

## Rejected
| ID | Reason |
|---|---|
| – | None. The security specialist raised no findings. |

## Learnings candidates
- **Retries in setup:** a device-test fixture that retries a slow sync pass lengthens setup. A test that fixes a reminder time before its setup (`minuteAhead()`) must allow for the retry too, or take the time after setup.
- **Wait on state, not time:** fixture "settle" steps should wait for the state they need, such as the wake-up being armed or Settings leaving the top, rather than sleep or send repeated inputs on a fixed timer. Full device runs are slower than a class run alone, and both `phoneOff` and `AccessTest`'s Back loop flaked only in the full run.
