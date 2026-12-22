# Round 3 checks (HEAD 486e74c)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | at 181058f; round 2 changed one androidTest file |
| `make android-test` | 0 | at 181058f |
| `make check` | 0 | at 181058f |
| device: `connectedDebugAndroidTest` package `dev.nacx.dayplan.today` (not @Perf) at 486e74c | 0 | **123 tests, 0 failed** |
| device: ac8_oneIndicatorWhileAutoscrollingUnderTheGrid (hardened, TEST-3) | 0 | asserts a hovered-cell frame |
| earlier runs at 181058f | 1 / 1 | one failure each, both root-caused in round-2/checks.md: PolishTest.ac12 (Espresso TestLooperManager drawing off the main thread, reproduced on base), EditingTest.ac8 (shell tap dropped before the sheet's dialog window took input; existing test-helper race) — pre-existing classes, separate PR on mobile |
| `make android-perf` | 2 | unchanged: budgets met (Day↔Week 44–62 ms, drop composed 11–13 ms); AVD drag-jank and the CalendarPerfTest multithreaded race pre-existing on base |
