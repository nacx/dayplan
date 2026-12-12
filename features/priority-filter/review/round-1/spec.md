## Reviewer: spec compliance (SPEC)
## Scope checked
I traced each AC and edge case through the diff 5d6fa8e..HEAD. I read the full diffs of App.svelte, actions.ts, TaskList, CalendarGrid, PriorityCounter, priority-filter.svelte.ts, priority.ts, tree.ts and the connectapi/core AddTask changes. I read checks.md and did not re-run the checks. I did not execute the e2e specs; I only confirmed they exist for the listed ACs.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | PriorityCounter.svelte buttons with `aria-pressed`; `prio.toggle` in App.svelte; TaskList `rows` passes `prioHit` to `store.rows`. |
| AC-2 | met | `PRIORITY_KEYS` in priority.ts; the App.svelte keydown handler is skipped in text fields and with modifiers. |
| AC-3 | met | `PriorityFilter.toggle` clears the level when it is already active (priority-filter.svelte.ts). |
| AC-4 | met | `priorityCounts` has a `none` bucket; the fourth level is drawn as a ring after low. |
| AC-5 | met | CalendarGrid `cellsOf.rows` is `textRows.filter(prioHit)`, which feeds the cell cap and "+N more". The filter is App-owned, so it survives a view switch. |
| AC-6 | met | The filter lives in App and is not reset on navigation. |
| AC-7 | met | `tree.hit = matches(query) && also`; `/` and priority clear independently. |
| AC-8 | met | List `priorities = priorityCounts(all.filter(filter.matches))` and grid `periodUnique` are built from `textRows`, so neither depends on the level. |
| AC-9 | met | PriorityCounter shows when `total > 0 || active !== null`; the list's empty snippet shows "No matches." when `prio.level !== null`. |
| AC-10 | met | `tree.rows` applies `shown` (show completed or grace) first, then `hit`, so done rows are filtered by level. |
| AC-11 | met | actions.ts `cyclePriority` starts the grace on a shown row that stops matching, and `hidePrio`/`moveOff` handle the selection. Undo restores the priority, so the row matches again. |
| AC-12 | met | List `add` and grid `add`/`submitLine` pass `prio.level ?? UNSPECIFIED`; one AddTask means one undo step. |
| AC-13 | met | `filter.clear(); prio.clear()` when no row is selected, in both the list and the grid Esc handlers. |
| AC-14 | met | `isTextField` guard in the App.svelte keydown handler. |
| AC-15 | met | Native `<button>` elements, with the name "Filter by high priority: N open task(s)". |
| AC-16 | met | `priorityFromProto` in connectapi/server.go; `Valid()` check in core planner.go; `TestAddTaskWithPriority` and `TestAddTaskInvalidPriority`; acceptance tests in test/acceptance/priority-filter. |
| AC-17 | met | `tree.rows` uses the same `hit` for parents and children, so a non-matching parent becomes a context row and a matching parent keeps all its subtasks. Counts stay top-level. |
| AC-18 | met | TaskList `revealTask` calls `prio.clear()` only when the task is not among the filtered rows. Reveal exists only in the list, so the grid needs nothing. |

Edge cases: echoes, "+N more", carry-over, empty result, selection and swipe previews are all handled. The peeks use `prioHit` in both the list and the grid. Drag and drop uses `store.dayTasks`, the full order. The non-goals are respected: there is no filter syntax, no multi-select, no sort and no persistence. The one API change (the optional `priority` on AddTask) is sanctioned by settled.md (design gate).

## Findings
No findings.

Observations, not findings, because they match the spec or settled.md:
- implementation-notes.md says Esc inside the `/` bar still clears only `/`. The spec says "Esc on the rows with no row selected", so this is consistent.
- The level buttons have a `title` tooltip such as "High priority (3)". The spec doesn't mention it, but it is minor and shows the key hint.

## Learnings candidates
- none
