# Implementation notes: unified-filters

- [slice 0] Android TodayTags names: `FILTER_BUTTON`, `FILTER_SHEET`, `FILTER_CLEAR`, `FILTER_SHOW_COMPLETED`, `NO_MATCHES` constants and `filterPriority(p)`, `filterStatus(s)`, `summaryPriority(p)`, `summaryStatus(s)` functions (the design's `filterChip(value)` / `filterSummary(value)` split per type, matching `sheetStatus`/`sheetPriority`).
- [slice 0] `TaskFilters` (TS) exposes a `grace` getter (the filter Grace) so views can read `grace.leaving` and pass it as keep; not in the design's contract list, needed by `shows`'s callers.
- [slice 0] Stubs throw "not implemented" (TS) / `TODO()` (Kotlin); `TaskFilters.active`/`count` are real (trivial).
- [slice 1] Until slice 3, a new task inherits the selected priority only when exactly one is selected (`inherited()` in TaskList, `level()` in CalendarGrid) so the old AC-12 e2e keeps passing; slice 3 removes both.
- [slice 1] `actions.rowActions`'s 4th param is now `{ filters, blocked, onhide }`; `cyclePriority` tests the next priority with `filters.matches({ ...task, priority: next })` (removed with the match diff in slice 3).
- [slice 1] Header snippet type unchanged (still `PriorityCounts`); counts come from `filterCounts(...).priority`. CalendarGrid's counts still read `periodUnique` (forDay, done excluded) — slice 2 must switch to dayOrder per day for Done counts.
- [slice 1] `filter-rules.test.ts` runs the fixture's `expectCounts`; slice 2 adds `expectShown`/`expectContext` through tree rows.
- [slice 2] The strip is outside `<header>`: the e2e `counter()` helper (test/e2e/calendar.ts) is now page-scoped. Tab order: header (… Show completed, view tabs) → strip (priority levels, statuses, Clear).
- [slice 2] PriorityCounter always renders (zeros included); priority-marker AC-12/AC-14 and priority-filter AC-9 assertions revised accordingly (design: always shown).
- [slice 2] The views' counts are `optionCounts` (FilterCounts); the header snippet is `Snippet<[StatusCounts, FilterCounts]>`; App passes `options` to FilterStrip.
- [slice 2] Real-app visual check deferred to the end of slice 3 (one launch for the mac track).
- [slice 3] `matched` on mac is `filters.matches` only (not the `/` query): a row leaving `/` hides as before; only the priority/status filters get the leave grace.
- [slice 3] `TaskFilters` drops the baseline on a selection change (`#changed`) as well as re-seeding on a new scope, so the old selection's matches never show for a frame.
- [slice 3] `actions.touch(id)` restarts a running filter grace on any action (status/priority) — keeps the old "several presses keep it" behaviour; the diff itself never restarts.
- [slice 3] App forgets added tasks when `shownSpan` (list day, or grid mode + period start) changes; CalendarGrid's `openLineIn` changes only the focused day, so a cell add keeps its added task.
