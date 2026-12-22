# Round 1 checks (HEAD 6e45bbc)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make test` (Go unit + acceptance) | 0 | no Go change in this feature |
| `make android-test` (JVM unit + APK checks) | 0 | includes PolishAcceptanceTest (29), SnapTargetTest, DropInPlaceTest, DateLadderTest, LandingTest, MonthTargetsTest, migrated GesturesAcceptanceTest |
| `make check` | 0 | clean tree |
| device: `connectedDebugAndroidTest` package `dev.nacx.dayplan.today` (not @Perf), 2 full runs at 4ee0fe4 | 1 / 1 | run 1: 5/122 failed, run 2: 2/122 (CalendarViewsTest ac21, ac9 — test aims, fixed in f037342; CalendarViewsTest then 19/19). Header/A11y re-run at 6e45bbc: PolishTest ac1/ac2, CalendarHeaderTest, PolishA11yTest 8/8 green. Intermittent batch-only failures (waits timing out, "Detected multithreaded access to SnapshotStateObserver", one SlotTable crash) — the multithreaded crash reproduces on base mobile d046b2f (see perf row). |
| `make android-perf` (benchmark build, AVD) | 2 | Budgets met: Day↔Week 44–62 ms median (≤ 100), drop composed in-app 11–13 ms (≤ 16.7), week step 61 ms, full scroll 0.4 % janky. Failing: 3 autoscroll drag-jank tests ("not reached by autoscroll": UiAutomation-injected touches don't lift rows on this AVD — known on origin/mobile per learnings; the Nord 4 ≤ 1 % is a human check) and CalendarPerfTest's "Detected multithreaded access" — reproduced on base mobile d046b2f (ac24_steppingAWeekWithin100ms, 2/2 runs). |
