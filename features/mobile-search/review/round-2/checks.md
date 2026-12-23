# Round 2 checks (worktree at 9df8678)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make test` | 0 | incl. test/acceptance/mobile-search with harness.SetStatusNote |
| `:app:testDebugUnitTest --tests SearchAcceptanceTest` | 0 | 13/13 |
| AC-6 mutation check | fails as expected | `flatMapLatest` → `flatMapMerge` in SearchModel: `ac6_liveResultsLatestQueryWins` FAILED; restored |
| `make android-test-device` (full instrumented suite, started at 66ec5d6; the fix touches JVM/Go tests only) | running | result folded in when it lands |
