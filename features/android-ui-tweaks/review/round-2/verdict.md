# Round 2 verdict: FIX

## Rationale
- All the code fixes from round 1 hold: I checked FX-1, FX-2, FX-4, FX-5 and FX-6 against the code. FX-2's 36 dp thumb is a valid alternative to the brief's 40 dp, and the notes record it.
- The checks gate still isn't met. FX-3 asked for the full device suite and perf runs at the new HEAD, and both are unreported: the device run is in progress and perf is queued.
- ff92829 changes the root layout of every Day list item, so AC-10 can't be assumed. That blocks DONE whatever the code review says.
- This should be a check-only round unless the suite shows a new failure. The indent nit is cheap, so it rides along.
- AC-6 stays a human check.

## Fix brief
- **FX-3 (PRAC-1, major, carried from r1):** let `make android-test-device` finish at ff92829 (or at the new HEAD if FX-7 lands first; whitespace only), then run `make android-perf`. Record per-suite results in `review/round-2/checks.md` (or round 3's).
  - Any failure not in r1's pre-existing list, or failing differently than on mobile 656161a, is a regression: fix it at its cause and re-run that suite.
- **FX-7 (CONS-1, minor):** in `TodayScreen.kt` `TaskList`, indent the body of the new `Column(Modifier.gapSlid(drag.slide, row.id))` (the divider, the `Box` and its closing braces) one level.

## Deferred
- **PRAC-4 (r1, minor):** the subtask gap covers "Add a subtask" and is cut by the card's clip for done tasks. Still deferred until the user's Nord4 check.
- **Pre-existing failures (r1):** PolishTest.ac6/ac1, CalendarViewsTest.ac17, GesturesPerfTest.ac30, CalendarPerfTest.ac24, PolishPerfTest.ac17. They get a root-cause fix in a separate PR on mobile, with a follow-up issue.

## Rejected
- None.

## Still open (human)
- AC-6: the user checks the switch (36 dp thumb, D/W letters) on the Nord4 against the approved prototype, in light and dark.

## Learnings candidates
- A fix brief's "re-run the full device suite" item is met when its results are recorded in checks.md, not when the run has started. A conductor that opens the review round before the suite ends forces a check-only round.

Relevant files:
- /Users/nacx/src/git-worktrees/dayplan-android-ui-tweaks/android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt
- /Users/nacx/src/git-worktrees/dayplan-android-ui-tweaks/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt
- /Users/nacx/src/dayplan/.factory/features/android-ui-tweaks/review/round-2/checks.md
- /Users/nacx/src/dayplan/.factory/features/android-ui-tweaks/implementation-notes.md
