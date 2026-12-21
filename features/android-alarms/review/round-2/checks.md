# Round 2 checks (head 6724c6d)

| Command | Exit | Notes |
|---------|------|-------|
| `make lint` | 0 | at 6724c6d |
| `make check` (clean tree) | 0 | at 6724c6d |
| JVM unit tests (`:app:testDebugUnitTest`, all classes incl. the new `ac16_theSystemReArmIsLogged`) | 0 | at 6724c6d |
| `make test`, `make breaking BREAKING_BASE=origin/mobile` | 0 | round 1; no Go or proto change since |
| `make android-test-device` at e483b75 (full, API 37 AVD, peer running) | 2 | 103 tests, 101 pass: ReminderSyncTest 6/6 now green within the full run (FX-2). Failures: TodayA11yTest.ac20 (pre-existing time bomb, deferred in r1) and AlarmsTest.ac6 "shown with no wake-up": a fixture race (the test's own activity keeps the process foreground, the follower's re-arm for the just-set reminder landed after `phoneOff()` cancelled; log 16:12:13.083 "armed at 15:14Z" then on-time fire). Fixed in 6724c6d (`phoneOff()` lets a pending re-arm land; no assertion changed); AlarmsTest alone 9/9. |
| `make android-test-device` at 6724c6d (full) | 2 | 103 tests, 101 pass. AlarmsTest 9/9 and ReminderSyncTest 6/6 green in the full run. Failures: TodayA11yTest.ac20 (pre-existing, deferred) and AccessTest.ac12 "back in the app: launcher is on top" — a fixture flake (the test sent Back every second; a landed-but-not-yet-visible Back was followed by another that left the app). Manual check: Back from the app's notification settings returns to dayplan. AccessTest alone at 6724c6d: 1 of 3 runs failed the same way, 2 passed. |
| AccessTest fixture fix (565d7ff, test-only, after this round's range) | 0 | AccessTest alone ×2 after the fix: 3/3 each |
