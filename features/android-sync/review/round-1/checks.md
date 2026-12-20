# Round 1 checks (HEAD 0eede0e, run 2026-12-20 in the worktree)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | 0 issues |
| `make test` (unit + acceptance, Go -race, vitest) | 0 | incl. test/acceptance/android-sync, android-skeleton, mac-hub-pairing, sync-client |
| `make test-e2e E2E_ARGS='--grep-invert @perf'` | 0 | 407 passed |
| `make android-test` (bridge Go tests, JVM unit tests, check-apk) | 0 | check-apk: ok |
| `make android-test-device` (AVD dayplan-spike, API 37, `make android-peer` running) | 2 | 49/50; the one failure is pre-existing: `TodayA11yTest.ac20` sets a reminder at a fixed 14:30 today and fails after 14:30 local time (base 760e9e3 fails the same way; noted in learnings-inbox) |
| `make android-perf` (benchmark build) | 0 | 5/5 |
| `make check` | 0 | clean tree |

Manual (adb on the AVD): AC-28 prompt/deny/Allow/pair flow, AC-6 real camera denial, AC-30 seed broadcast finds no receiver, AC-29 cold start ~885 ms unpaired vs ~930 ms paired to a hanging peer.
