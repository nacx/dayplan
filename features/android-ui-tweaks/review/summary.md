# Review summary: android-ui-tweaks (lean mode)

| Round | Reviewers | Findings (blocking/major/minor) | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|
| 1 | combined, ux | 0 / 3 / 5 (UX-1 merged into PRAC-2) | PRAC-1 dividers slide with rows; PRAC-2 switch thumb inside the track; PRAC-3 full checks; CONS-1 dead members; CONS-2 guard note; TEST-1 wording (ff92829) | PRAC-4 subtask gap over "Add a subtask" | UX-1's suggested geometry |
| 2 | combined | 0 / 1 / 1 | FX-3 checks recorded; FX-7 indent (815e69d) | — | — |
| 3 | combined | 0 / 0 / 1 | — | PRAC-1 batch-only flakes | — |

## Deferred
- PRAC-4 (minor): the subtask gap covers "Add a subtask" and the card's clip cuts it for done tasks; revisit after the Nord4 check.
- Flakes and pre-existing failures, for a root-cause PR on mobile: PolishTest.ac1/ac6 and UiTweaksTest.ac5 (harness race "performMeasureAndLayout during measure" / SnapshotStateObserver), CalendarViewsTest.ac17, ThemeTest.ac18, ReminderSyncTest ×2, and the autoscroll perf drags GesturesPerfTest.ac30, CalendarPerfTest.ac24, PolishPerfTest.ac17 (fail or hang on mobile 656161a).

## Final checks (815e69d)
lint, JVM tests, `make check` pass; every Day-list device suite passes; UiTweaksTest 15/15 (ac5 alone); perf 22/22 minus the 3 pre-existing drags. AC-6 (Nord4 look) is the user's check.
