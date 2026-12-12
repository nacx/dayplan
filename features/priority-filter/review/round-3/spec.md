## Reviewer: spec compliance (SPEC)
## Scope checked
Full range 5d6fa8e..HEAD (4b54029). I read the spec, settled.md and implementation-notes.md. I traced the UI and API code (priority-filter.svelte.ts, tree.ts, actions.ts, TaskList, CalendarGrid, CommandBar, PriorityCounter, App, tasks.svelte.ts, core and connectapi AddTask, proto). I checked that an e2e or acceptance test exists for each AC. I did not run the tests; checks.md reports make check, lint, test and the full e2e (289 passed) all green.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | PriorityCounter.svelte buttons with `aria-pressed`; TaskList.svelte `rows` passes `prioHit` into `store.rows`, and tree.ts `hit()` applies it |
| AC-2 | met | App.svelte keydown: `Object.hasOwn(PRIORITY_KEYS, e.key)` runs `prio.toggle`; text fields are skipped by `isTextField`; keys defined in priority.ts |
| AC-3 | met | `PriorityFilter.toggle` sets null when the same level is toggled again |
| AC-4 | met | `priorityCounts` has a `none` count (priority.ts); the 4th level in `LEVELS` is drawn as a ring |
| AC-5 | met | CalendarGrid `cellsOf` returns `rows = textRows.filter(prioHit)`, which feeds the cap and "+N more"; the filter is App-owned, so it survives view switches |
| AC-6 | met | The filter is App-owned and independent of day navigation |
| AC-7 | met | `hit = matches(query) && prioHit`; the two filters clear independently (Backspace clears `/` alone, per settled review decision) |
| AC-8 | met | List: `priorityCounts(all.filter(filter.matches))`. Grid: `periodUnique` is built from `textRows`, so counts ignore the level |
| AC-9 | met | PriorityCounter `{#if total > 0 \|\| active !== null}`; the empty snippet shows "No matches." when `prio.level !== null` |
| AC-10 | met | `shown()` in tree.ts still gates done rows on show completed or grace; `also` is applied on top |
| AC-11 | met | actions.ts `cyclePriority` starts or cancels the grace; `hidePrio` and `moveOff` handle the end of the grace; undo is the existing setPriority path |
| AC-12 | met | TaskList `add` passes `prio.level ?? UNSPECIFIED`; CalendarGrid `level()` is used in `add` and `submitLine`; one RPC, so one undo step |
| AC-13 | met | Esc with no row selected runs `filter.clear(); prio.clear()` in both views; bar Esc also clears the level through `onclear` (settled, review round 1) |
| AC-14 | met | The App keydown skips text fields; CommandBar and the title inputs handle their own keys |
| AC-15 | met | Native `<button>` elements with `aria-pressed` and `aria-label` "Filter by high priority: N open tasks" (singular for 1) |
| AC-16 | met | proto field 7 with `defined_only`; connectapi `priorityFromProto`; core validates with `Valid()` and sets `Priority`; acceptance tests in test/acceptance/priority-filter/add_test.go |
| AC-17 | met | tree.ts: a matching parent shows all its children; a non-matching parent with matching children becomes a context row, even when collapsed; counts use top-level `all`, so context rows are excluded |
| AC-18 | met | TaskList `revealTask` clears the level only when the target is not among the filtered rows |

Edge cases are all covered:
- Echoes and "+N more": met through the grid `rows`.
- Carried-over tasks: met.
- No matches: the list shows "No matches." and cells are empty.
- Selected row hidden by the filter: handled by `moveOff`, the same as for `/`.
- Swipe previews: `peekRows` passes `prioHit`; the grid peeks read `c.rows`. An e2e test exists for each.
- Grid revealTask: CalendarGrid has no reveal path, and the spec only requires the list/reminder case.

Non-goals: none were implemented. There is no `/` syntax, no multi-select, no sorting and no persistence. The only API change is the optional priority on AddTask, which the design gate approved (settled).

Deviations in implementation-notes.md: the bar-side Esc extension is covered by the settled [review] entry. The remaining notes (grid `n` opens the cell line, the AC-15 Alt+Tab e2e approach) don't change user-visible behaviour.

## Findings
No findings. Scope creep: none beyond the settled items. The button tooltip, for example "High priority (3)", is part of the counter UI the design gate approved.

## Learnings candidates
- none
