# Round 2 checks (HEAD 366bbf90, 2026-12-24)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test (unit + acceptance) | 0 | |
| make check | 0 | clean tree |
| make docs-build | 0 | |
| make android-check | 0 | FiltersAcceptanceTest 24 (+ ac11_aReturnToTheForegroundForgetsTheAddedTask), TodayViewModelTest 7, FiltersTest 4 |
| make test-e2e (shortcut-help, priority-filter, unified-filters, priority-marker, list-inline-add …) | 2 | 430 passed, 1 failed: priority-filter "the swipe preview shows the filtered rows" (peek not caught during a short slide, load 20); passes 3/3 alone — timing flake, passed in both earlier full runs |
| connectedDebugAndroidTest FiltersTest, TodayTest, TodayA11yTest (AVD) | 0 | 28/28 |
