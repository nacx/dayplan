# Round 2 checks (HEAD ff92829, dayplan-spike AVD)

| Command | Result |
|---|---|
| `make lint` | pass |
| `make android-test` (JVM) | pass |
| `make check` | pass (clean tree) |
| device: UiTweaksTest ac4 (thumb inside the track, both states) and ac8_day (no divider crossing a slid row) | pass; the divider check fails when the divider is moved back outside the slid box (mutation-checked) |
| `make android-test-device` (full, 229 tests) at ff92829 | IN PROGRESS when this round started; results appended below when it ends |
| `make android-perf` at ff92829 | queued after the device suite; the 3 autoscroll drags (GesturesPerfTest.ac30, CalendarPerfTest.ac24, PolishPerfTest.ac17) fail or hang on mobile 656161a too (shown in round 1) |
| AC-6 human check on the Nord4 | pending (phone not connected) |

## Full device suite at ff92829
Ran at ff92829 (815e69d differs only by whitespace in TodayScreen.kt). The watcher's 30-minute limit killed gradle in the last class (UiTweaksTest), after ~200 of 229 tests:
- Failed in the batch: ThemeTest.ac18 (background read right at its wait's timeout: "is #141416 … want one of [#141416, #202024]"), ReminderSyncTest.ac7c and ac1_ac7 (sync tests on the shared test peer). All three pass when rerun alone at HEAD (7 tests, 0 failures); ReminderSyncTest failed the same way in round 1's full run and passed alone.
- No other failure in the classes that ran (every Day-list suite: GesturesTest, GesturesA11yTest, PolishTest, PolishA11yTest, CalendarViewsTest, CalendarA11yTest, DetailsTest, DetailsA11yTest, EditingTest, TodayTest…).
- UiTweaksTest rerun in full at HEAD: 15 tests, 1 failed in the batch: ac5 ("performMeasureAndLayout called during measure layout", the test-harness race seen in PolishTest.ac1/ac6); ac5 passes twice alone.
