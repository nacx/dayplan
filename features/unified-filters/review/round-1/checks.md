# Round 1 checks (HEAD 170908e2, run 2026-12-23 23:00–23:55)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test (unit + acceptance) | 0 | vitest, Go -race, acceptance |
| make check | 0 | clean tree |
| make docs-build | 0 | |
| make test-e2e | 0 | 431 passed; @perf 6 passed |
| make android-check | 0 | JVM tests incl. FiltersAcceptanceTest 23, FiltersTest (shared fixture), APK checks |
| make android-test-device (Medium_Phone_API_37.0 AVD) | 2 | 251/256. Re-runs: AccessTest, AccessDetailsTest pass on a fresh install (a manually installed APK had notifications granted); CalendarViewsTest#ac3 passes alone (timing under load); CalendarA11yTest#ac23 fails on origin/main b35c95cb too (2/2, same assertion "this month's cells still drawn with the next month's") — pre-existing, not this feature |
