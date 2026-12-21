# Round 1 checks (head 676e808, worktree /Users/nacx/src/git-worktrees/dayplan-android-alarms)

| Command | Exit | Notes |
|---------|------|-------|
| `make lint` | 0 | at 676e808 |
| `make test` (Go unit + acceptance incl. test/acceptance/android-alarms) | 0 | at c13f70f; 676e808 changes Kotlin only |
| `make check` (gen + license + format, clean tree) | 0 | at 676e808 |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | no proto change |
| `make android-test` (bridge Go tests, JVM unit 159 incl. AlarmsAcceptanceTest/ReminderNoteTest, APK checks) | 0 | at b6d1934; remind/today JVM classes rerun green at 676e808 |
| `make android-test-device` (API 37 AVD dayplan-spike, `make android-peer` running) | 2 | 103 tests, 100 pass. ReminderSyncTest ac7c + ac1_ac7 failed on a fixture `syncNow` "sync pass timed out" during the 15-min run; the class reran alone 6/6 green. TodayA11yTest.ac20 (android-today, pre-existing, untouched) sets a reminder at a fixed 14:30 today and fails after 14:30 local: "reminder time … is not after the current minute". |
| KeyboardTest, RevealTest, AccessTest, AlarmsTest (single-class runs) | 0 | 3/3, 3/3, 3/3, 9/9 |

Human checks pending (not automatable here): the Nord 4 (idle/locked: on time, snooze, tap), Android 12 (AC-13 inexact; no API 31/32 image), a real reboot/app update (AC-5), a dead process at the alarm (AC-1).
