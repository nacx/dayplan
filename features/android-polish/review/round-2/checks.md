# Round 2 checks (HEAD 181058f)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make android-test` (JVM unit + APK checks) | 0 | |
| `make check` | 0 | clean tree |
| `make test` | 0 | at 6e45bbc; round 1 fixes touch Android code only |
| device: `connectedDebugAndroidTest` package `dev.nacx.dayplan.today` (not @Perf), run 1 at 181058f | 1 | 123 tests, 1 failed: EditingTest.ac8_theSheetOpensFromTheRowAndClosesWithNothingWritten ("the sheet closed: not within 15000 ms", ComposeTimeoutException). The action sheet is untouched by this feature; the test passed in the 4 earlier full runs on this branch. |
| device: same, run 2 at 181058f | 1 | 123 tests, 1 failed: PolishTest.ac12 waitForGrid. Cause (logcat): `Espresso.onIdle` → `UiControllerImpl.loopMainThreadUntilIdle` → `TestLooperManager.execute` → `ViewRootImpl.draw` → `AndroidComposeView.dispatchDraw` → "performMeasureAndLayout called during measure layout": Espresso drives the main looper's frames from the instrumentation thread on this API 37 AVD, so Compose sees layout/draw on two threads (the same "Detected multithreaded access to SnapshotStateObserver" reproduced on base mobile d046b2f in CalendarPerfTest, 2/2 runs). Test-harness, pre-existing; to fix at its cause in a separate PR on mobile. |
| regression tests (FX-1, FX-2) | — | PolishTest.ac11 (collapsed parent) and PolishTest.ac8_oneIndicatorWhileAutoscrollingUnderTheGrid: both fail with the round-1 code restored ("the collapsed parent's card says nothing of the 2 subtasks moving"; "frame 58: a line and a month cell both show (label "→ 29 december")") and pass at 181058f. |
| `make android-perf` | 2 | unchanged from round 1 (budgets met; AVD drag-jank and the CalendarPerfTest multithreaded race pre-existing). |

## FX-3 (round 2): cause of EditingTest.ac8's run-1 failure (fix commit 486e74c)
- Timeline (fx3 run 1 logcat): Back closed the first sheet at 22:15:07.514; the loop reopened it with `openSheet` (a **tap**, `performClick` — not the long-press/drag path); the sheet's dialog window got its surface at 22:15:07.648; `tapOutsideSheet()` (`input tap` at 1/10 of the height) followed at ~22:15:07.728, when InputDispatcher logged its state dump with the injected pointer (DeviceId -1) on the system spy windows only (PointerEventDispatcherOverlay, gesture monitors) and **not** on the dialog window e819672 — the tap was dropped ~80 ms after the window appeared, before it took touches. No dismissal followed; `waitForSheetClosed` timed out 15 s later.
- Cause: a race in the existing test helper (`openSheet` waits for the sheet's semantics, not for its dialog window to accept input; `tapOutsideSheet` injects right after). The sheet and EditingSupport are unchanged by this feature; the failing step doesn't go through the drag detector (the long-press step comes after it, at EditingTest.kt:290, and wasn't reached). Pre-existing class: to fix at its cause in a separate PR on mobile (wait for the dialog window to be focused/drawn before injecting the outside tap).
- TEST-3 hardening: ac8_oneIndicatorWhileAutoscrollingUnderTheGrid asserts a frame hovered a cell; it passes at 486e74c.
