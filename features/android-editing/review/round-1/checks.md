# Round 1 checks (head a179776, worktree /Users/nacx/src/git-worktrees/dayplan-android-editing)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | 0 issues |
| make test | 0 | unit + acceptance (incl. test/acceptance/android-editing) |
| make check | 0 | clean tree |
| make breaking BREAKING_BASE=origin/mobile | 0 | |
| make android-test | 0 | bridge Go tests, JVM unit (incl. EditingAcceptanceTest 20/20), check-apk ok |
| make test-e2e E2E_ARGS='--grep-invert @perf' | 0 | 407 passed |
| make android-test-device (dayplan-spike AVD, make android-peer running) | 0 | 79/79 |
| make android-perf (dayplan-spike AVD, benchmark build) | 0 | 7/7; check tap median 50.9 ms, priority 74.4 ms (guard 100 ms), full scroll 0.3 % janky, remote change 28.6 ms |

Human checks pending (settled): AC-22 one-frame budget (in-app timing on the AVD: tap → composed median 8 ms; repeat on the Nord 4); AC-21 TalkBack focus into/out of the sheet; AC-13/AC-19 on-screen failure texts.
