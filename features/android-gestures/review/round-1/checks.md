# Round 1 checks (HEAD 04cc4a1)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | Go (golangci-lint, depguard), buf lint/format, svelte-check, prettier |
| `make test` | 0 | Go unit `-race` + acceptance (incl. test/acceptance/android-gestures, 23 tests) + vitest (order.test.ts reads test/fixtures/drops.json) |
| `make check` | 0 | gen + license + format: clean tree |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | additive: DropTask RPC/messages, WatchDayRequest.day |
| `GOOS=linux go vet -tags=purego ./internal/... ./test/...` | 0 | |
| `make android-test` | 0 | bridge Go tests, JVM unit tests (GesturesAcceptanceTest 27/27, DropsTest, DropTargetTest, PredictTest, LabelsTest), APK checks |
| `./gradlew :app:lintDebug` | 0 | Android lint (NewApi etc.) |
| `make test-e2e E2E_ARGS='--grep-invert @perf'` | 0 | 407 passed |
| `make android-test-device` (dayplan-spike AVD, android-peer running) | 2 | 126 tests, 2 failures, both pre-existing: TodayA11yTest.ac20 (fixed 14:30 reminder, fails after 14:30), AccessTest.ac12 (Back out of Settings lands on the launcher; fails 2 of 3 runs on the slice-0 build too) |
| `@Perf` GesturesPerfTest, TodayPerfTest, EditingPerfTest (benchmark build) | 0 (alone) | in-app release→composed: drops ~8 ms, swipes ~16.1 ms (≤ 16.7 ms); drag with autoscroll 0.1–0.2 % janky; day change ~55–68 ms; drop end-to-end guard ~110–125 ms (≤ 150 ms); the in-app swipe check is noisy at load ≥ 7 (passed alone) |
| `go test -bench 'BenchmarkDayView|BenchmarkDropTask' ./internal/core/` | 0 | DayView/today ~540 µs (base ~530), /tomorrow ~230 µs, DropTask ~830 µs |

Human checks pending (review gate): the drag on the Nord 4 (≤ 1 % janky), gestures and back-edge swipes on the phone, Remove animations on the phone, TalkBack on the AVD.
