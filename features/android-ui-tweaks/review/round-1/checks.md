# Round 1 checks (HEAD 358cf1c, dayplan-spike AVD)

| Command | Result |
|---|---|
| `make lint` | pass |
| `make android-test` (JVM unit + APK checks) | pass |
| `make check` | pass (clean tree) |
| `make android-test-device` (full, at d64a2e3 minus the last two fixes) | 229 tests, 3 failed: ReminderSyncTest ×2 (pass when rerun alone; they share another session's test peer), DetailsA11yTest.ac24 (fixed in d64a2e3, then passing) |
| device: UiTweaksTest, PolishTest, DetailsTest, CalendarViewsTest at 358cf1c | 73 tests, 2 failed in the batch (PolishTest.ac6: "multithreaded access to SnapshotStateObserver" harness race; CalendarViewsTest.ac17 waitForRow timeout); both pass twice when rerun alone |
| `make android-perf` at 358cf1c | 25 tests, 22 pass (budgets hold). 3 fail: GesturesPerfTest.ac30, CalendarPerfTest.ac24, PolishPerfTest.ac17, all autoscroll drags, which also fail or hang on mobile 656161a (run on a base worktree): pre-existing |
| AC-6 human check on the Nord4 | pending (phone not connected) |
