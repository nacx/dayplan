# Round 1 checks (head 9584705)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | at 0768116 (9584705 only changes an androidTest file) |
| `make test` (unit + acceptance, incl. test/acceptance/android-details) | 0 | at 0768116 |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | additive WatchTask |
| `make check` | 0 | clean at 9584705 |
| `make android-test` (bridge Go tests, JVM unit tests, APK checks) | 0 | at 0768116 |
| `make android-test-device` (with `make android-peer`) | 2 | 211 tests, 205 green. Failures not in this feature's code: `CalendarViewsTest.ac9` (date time bomb; fixed in side PR #84), `ReminderSyncTest` ×3 (sync-timing flake, a different case fails per run; ac8 alone in a rerun), `CalendarA11yTest.ac22_headingsAndCellsRead` (passed alone). `EditingA11yTest.ac21_theRowOffersEditTask` failed on the old "Edit task" label and was retargeted to "Open details" in 9584705 (passes). |
| `@Perf DetailsPerfTest` (benchmark build, dayplan-spike) | 0 | twice green: in-app open 10k 19–26 ms, 100k 43 ms; edits 2.7–3.1 ms; search 21 ms |
| Real app (AVD, adb uiautomator) | ok | tap opens the detail; Add subtask; Back shows the row's 0/1 |
