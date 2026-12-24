# Round 3 checks (HEAD 5e1edbdc, 2026-12-24)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test | 0 | |
| make check | 0 | |
| make docs-build | 0 | |
| make test-e2e | 0 | 432 passed (incl. the new AC-13 icon test) |
| make android-check | 0 | |
| connectedDebugAndroidTest FiltersTest, TodayTest, TodayA11yTest (emulator only) | 0 | 28/28 |
| calendar-drag.spec.ts on Linux WebKit (playwright:v1.65.1-noble, CI=1, 4 workers, x5) at bf553832 | 0 | 65/65 (main 65/65). With the strip forced open: month bottom-edge drag fails 3/3 on WebKitGTK only (macOS WebKit 9/9); probes: height alone passes, removing the priority group from layout passes — deferred root cause |
