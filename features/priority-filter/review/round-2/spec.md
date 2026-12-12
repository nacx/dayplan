## Reviewer: spec compliance
## Scope checked
I read the spec, `settled.md` and `implementation-notes.md`. I traced the code on the full range 5d6fa8e..HEAD: `tree.ts`, `priority-filter.svelte.ts`, `actions.ts`, `CommandBar`, `App`, `TaskList`, `CalendarGrid` and `PriorityCounter`. I took the AddTask API path (AC-16) and the e2e coverage from the diff stat, `implementation-notes.md` and `checks.md`. I did not re-run any commands. `checks.md` shows `make check`, `make lint` and `make test` clean. In the full e2e run, one @perf timing test failed once and passed on rerun, and the notes attribute it to machine load.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | `App.svelte:131` `prio.toggle`; `TaskList.svelte` passes `prioHit` to every `store.rows` call; `tree.ts:hit`. Counter buttons have `aria-pressed` (`PriorityCounter.svelte:67`). |
| AC-2 | met | `PRIORITY_KEYS` 3/2/1/0 via `Object.hasOwn` at `App.svelte:131`. |
| AC-3 | met | `PriorityFilter.toggle` clears when the same level is chosen again (`priority-filter.svelte.ts`). |
| AC-4 | met | `priorityCounts` counts `none`; the `LEVELS` table has four levels in order. |
| AC-5 | met | `CalendarGrid` `cellsOf` returns `rows = textRows.filter(prioHit)`, which feeds the cap and "+N more". The filter lives in `App`, so it survives the view switch. |
| AC-6 | met | The filter is owned by `App` and survives navigation. |
| AC-7 | met | `hit = matches(query) && also`; clearing `/` alone works through Backspace (`CommandBar`). |
| AC-8 | met | `priorities = priorityCounts(all.filter(filter.matches))` in the list; `periodUnique` is built from `textRows` in the grid. |
| AC-9 | met | `PriorityCounter.svelte:55` `{#if total > 0 || active !== null}`; the empty-state text shows "No matches." when a level is active. |
| AC-10 | met | The `shown` rule in `tree.ts` is unchanged and `hit` is applied after it. |
| AC-11 | met | `actions.ts` `cyclePriority` starts or cancels the grace; `hidePrio` and `moveOff` move the selection; undo needs nothing extra. |
| AC-12 | met | `add` and `submitLine` pass `prio.level ?? UNSPECIFIED` as the single optional field on AddTask, so there is one undo step. |
| AC-13 | met | Esc with no selection clears both filters in the list and the grid. The bar's Esc also clears the priority filter (`onclear`), as settled in item 28. |
| AC-14 | met | The digit handler sits after the text-field guard in `App.svelte`. |
| AC-15 | met | Buttons carry `aria-label` "Filter by high priority: N open task(s)" and `aria-pressed` (`PriorityCounter.svelte:48-68`). |
| AC-16 | met | Core `AddTask` validates priority and sets it. `connectapi` maps it with `priorityFromProto`. An acceptance test and unit tests exist. |
| AC-17 | met | `tree.ts` applies `hit` to parents and to children of context parents. Counts are top-level only. |
| AC-18 | met | `revealTask` clears the level only when the task is not among the filtered rows. |

## Findings
No findings.

- **Scope creep:** none beyond `settled.md`. The bar-side Esc is covered by settled item 28, and the AddTask `priority` field by settled item 21.
- **Non-goals:** none implemented. There is no filter syntax, no multi-select, no sorting and no persistence.
- **Deviations in `implementation-notes.md`:** the notes call out one: bar Esc is CommandBar's own handler. The round-1 FX-5 fix then added `onclear`, which settled item 28 covers. No unsettled change to user-visible behaviour.

## Learnings candidates
- none
