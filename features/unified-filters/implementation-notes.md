# Implementation notes: unified-filters

- [slice 0] Android TodayTags names: `FILTER_BUTTON`, `FILTER_SHEET`, `FILTER_CLEAR`, `FILTER_SHOW_COMPLETED`, `NO_MATCHES` constants and `filterPriority(p)`, `filterStatus(s)`, `summaryPriority(p)`, `summaryStatus(s)` functions (the design's `filterChip(value)` / `filterSummary(value)` split per type, matching `sheetStatus`/`sheetPriority`).
- [slice 0] `TaskFilters` (TS) exposes a `grace` getter (the filter Grace) so views can read `grace.leaving` and pass it as keep; not in the design's contract list, needed by `shows`'s callers.
- [slice 0] Stubs throw "not implemented" (TS) / `TODO()` (Kotlin); `TaskFilters.active`/`count` are real (trivial).
