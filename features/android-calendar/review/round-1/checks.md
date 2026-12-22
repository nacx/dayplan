# Round 1 checks (at 5cade95)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make test` (unit + acceptance, incl. test/acceptance/android-calendar) | 0 | |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | |
| `make check` | 0 | "make check: clean" |
| `make android-test` (bridge Go tests, 228 JVM tests, APK checks) | 0 | SyncViewModelTest flakes ~1 in 3 under load (untouched by this feature; inbox) |
| `make android-test-device` on Medium_Phone_API_37.0 | 152/152 | the 19 sync tests need `make android-peer` (run separately: all pass) |
| `make android-perf`-style CalendarPerfTest on dayplan-spike (benchmark) | 5/6 | Day↔Week 70, week step 77, grid open 97, month page 61, pick 83 ms; cross-day drop 12 ms in-app. The week-drag jank run can't lift a row with UiAutomation-injected touches on this AVD — origin/mobile's GesturesPerfTest.ac30 fails identically (environmental) |
