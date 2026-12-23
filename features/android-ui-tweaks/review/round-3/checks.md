# Round 3 checks (HEAD 815e69d; 815e69d = ff92829 + whitespace in TodayScreen.kt)

| Command | Result |
|---|---|
| `make lint`, `make android-test`, `make check` | pass |
| `make android-test-device` (full) at ff92829 | ~200 of 229 ran before the watcher's limit killed gradle in UiTweaksTest; failures in the batch: ThemeTest.ac18, ReminderSyncTest.ac7c + ac1_ac7 — all 7 tests of those pass alone at HEAD. Every Day-list suite (Gestures, GesturesA11y, Polish, PolishA11y, CalendarViews, CalendarA11y, Details, DetailsA11y, Editing, Today) passed. Details: review/round-2/checks.md |
| UiTweaksTest (full) at HEAD | 15 tests, 14 pass in the batch; ac5 failed once with the harness race "performMeasureAndLayout called during measure layout" and passes twice alone |
| `make android-perf` at HEAD minus the 3 pre-existing autoscroll drags | 22 tests, 0 failed, BUILD SUCCESSFUL |
| GesturesPerfTest.ac30, CalendarPerfTest.ac24, PolishPerfTest.ac17 | fail or hang on mobile 656161a too (base worktree, round 1): pre-existing, deferred to a separate PR on mobile |
| AC-6 human check on the Nord4 | pending (phone not connected) |
