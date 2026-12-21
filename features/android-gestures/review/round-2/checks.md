# Round 2 checks (HEAD 8470449)

| Command | Exit | Notes |
|---|---|---|
| `make gen` | 0 | proto doc change regenerated (Go, TS, Kotlin, OpenAPI) |
| `make lint` | 0 | |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | |
| `make check` | 0 | clean tree |
| `make android-test` | 0 | JVM incl. GesturesAcceptanceTest 27/27 (ac9 now checks a start without a stop keeps the day) |
| device (dayplan-spike): GesturesTest ac9 ×3 (incl. new ac9_syncAndRotationKeepTheDay), ac1–ac3, ac22, ac24; GesturesA11yTest; TodayThemeTest; SyncEntryTest; RevealTest | 0 | 17 tests, 0 failures |
| `make test` (Go) | 0 (round 1) | no Go code changed in this round beyond generated docs |
