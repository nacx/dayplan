# Round 2 checks (HEAD c91dba4)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | 0 issues |
| `make test` | 0 | unit + acceptance |
| `go test ./test/androidpeer` | 0 | peer smoke incl. /clear; peer now on 127.0.0.1 |
| `make android-test` | 0 | JVM incl. SyncDriverTest.backgroundDuringStartStillStops; check-apk ok |
| sync instrumented package (AVD API 37, peer on loopback) | 0 | 23/23 incl. SyncScreenTest.ac28_allowAfterAFailedScan |
| `make check` | 0 | clean |

Not re-run this round (no change in their scope since round 1, where they were green): `make test-e2e` (407 passed), full `android-test-device` (49/50, pre-existing TodayA11yTest.ac20), `android-perf` (5/5).
