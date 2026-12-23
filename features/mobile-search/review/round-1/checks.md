# Round 1 checks (worktree at 66ec5d6)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | Go (incl. depguard), buf lint/format, svelte-check, prettier |
| `make test` | 0 | Go unit (-race) + api module + vitest + acceptance (incl. test/acceptance/mobile-search, 11 tests) |
| `make check` | 0 | gen + license + format: "make check: clean" |
| `make android-test` | 0 | bridge Go tests, Android JVM unit tests (incl. SearchAcceptanceTest 13/13, SearchModelTest 4/4), APK checks |
| `make docs-build` | 0 | docs site builds (new website/docs/android/search.md) |
| `connectedDebugAndroidTest` (SearchTest, RevealTest) on dayplan-spike AVD | 0 | SearchTest 16/16, RevealTest 3/3 |
| `make android-test-device` (full instrumented suite) | running | result folded into this round when it lands |
| benchmarks | — | BenchmarkSearchTasks 4.0 ms (all titles) / 7.0 ms (notes only); BenchmarkSearchTasksRPC 4.2 ms (200-match page); budget well under 16 ms |

`make test-e2e` (desktop Playwright) not run: the desktop UI is unchanged (only regenerated TS types in `ui/src/gen`; svelte-check passes in lint).
