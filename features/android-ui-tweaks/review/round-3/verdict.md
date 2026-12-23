# Round 3 verdict: DONE
## Rationale
- Round 3 changes whitespace only; `git diff -w` is empty.
- The open item from rounds 1-2, FX-3, is now met. The full device suite and the perf run are recorded in checks.md: every Day-list suite passed, and every perf budget holds apart from the three drags that already fail on mobile.
- The remaining batch-only failures pass alone. None of them is caused by this feature's changes, so they are deferred to the root-cause flake PR on mobile the user asked for, not fixed here. FX-7 is resolved. AC-1 to AC-5 and AC-7 to AC-10 pass. AC-6 is a human check and stays open for the user.

## Fix brief
- None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-4 (r1) | minor | The subtask gap covers "Add a subtask" and is cut by the card's clip for done tasks | Revisit after the user's Nord4 check. |
| PRAC-1 (r3) | minor | ThemeTest.ac18, ReminderSyncTest ×2 and UiTweaksTest.ac5 fail in the batch and pass alone | None of them is caused by this feature's changes. ac5 has the same harness race as PolishTest.ac1/ac6. Per the user's rule, these get a root-cause fix in the separate flake PR on mobile, never a rerun. |
| Pre-existing (r1) | — | PolishTest.ac6/ac1, CalendarViewsTest.ac17, GesturesPerfTest.ac30, CalendarPerfTest.ac24, PolishPerfTest.ac17 | They also fail on mobile 656161a. They go in the separate PR on mobile, with a follow-up issue. |

## Rejected
- None.

## Still open (human)
- AC-6: the user checks the switch (36 dp thumb, D/W letters) on the Nord4 against the approved prototype, in light and dark.

## Learnings candidates
- If a full-suite run is killed partway, it still counts when checks.md records where it stopped and the unfinished class is then run in full. Say this explicitly so the next round doesn't re-run the whole suite.
- A test added by a feature that copies a pattern already known to hit a harness race (here `waitForIdle` and then reading bounds) inherits that flake. Name the shared root cause in the follow-up flake PR rather than treating the new test as a regression.

Relevant files:
- /Users/nacx/src/git-worktrees/dayplan-android-ui-tweaks/android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt
- /Users/nacx/src/git-worktrees/dayplan-android-ui-tweaks/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt
- /Users/nacx/src/git-worktrees/dayplan-android-ui-tweaks/android/app/src/androidTest/java/dev/nacx/dayplan/ThemeTest.kt
- /Users/nacx/src/dayplan/.factory/features/android-ui-tweaks/review/round-2/checks.md
- /Users/nacx/src/dayplan/.factory/features/android-ui-tweaks/review/round-3/checks.md
