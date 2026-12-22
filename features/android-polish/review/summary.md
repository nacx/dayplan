# Review summary: android-polish

Mode: lean (max 5 rounds). Verdict DONE in round 3.

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | combined, ux | 2 (SPEC-1 collapsed parent's card count; PRAC-1 list line + hovered cell while autoscrolling) | 1 (TEST-1 no tests for both) + FX-3 checks gate | 7 (CONS-1, ARCH-1, PRAC-2, PRAC-3, UX-1, UX-2, perf harness) | FX-1, FX-2 (+ regression tests that fail without the fix), CONS-1 — 181058f | ARCH-1, PRAC-2, PRAC-3, UX-1, UX-2, AVD perf harness | — |
| 2 | combined | 0 | 1 (TEST-1: EditingTest.ac8 device failure unexplained) | 2 (TEST-2, TEST-3) | FX-3 cause written (outside tap dropped before the sheet's window took input; pre-existing helper race), TEST-3 — 486e74c | TEST-2 | — |
| 3 | combined | 0 | 0 | 0 | — | — | — |

## Deferred
- TEST-2: the one-indicator autoscroll test covers Day only (Week's readCell has the same shape).
- UX-1: the pinned label's polite live region rewrites per target change (TalkBack users move with actions).
- UX-2: the label's ellipsis can cut the moved title at large text.
- ARCH-1: snap band with nothing after E uses E's height, not 48 dp.
- PRAC-2: header width ignores horizontal safe-drawing insets (landscape not targeted).
- PRAC-3: the 140 ms lift glide can briefly overlap a line on a very fast first move.
- Pre-existing device-harness failures, to fix at their cause in a separate PR on mobile: AVD drag-jank perf tests (injected touches don't lift rows); "Detected multithreaded access to SnapshotStateObserver" (Espresso's TestLooperManager drawing off the main thread; CalendarPerfTest/PolishTest); EditingSupport.tapOutsideSheet injecting before the dialog window takes input.

## Final checks (HEAD 486e74c)
make lint, make test, make android-test, make check green; device package dev.nacx.dayplan.today 123/0 at 486e74c; android-perf budgets met (Day↔Week 44–62 ms, drop composed 11–13 ms); the Nord 4 ≤ 1 % week-drag jank stays a human check.
