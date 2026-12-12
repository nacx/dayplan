## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md, implementation-notes.md and the round-2 checks (lint, test, build and e2e all exit 0, 117 e2e passed). I read the diff stat for f81452d..HEAD and the proto and core MoveTask diffs. I traced the App key table (ui/src/App.svelte:93-112). I confirmed that every AC-1..AC-28 is named in a test: e2e in calendar-views, calendar-drag and calendar-perf, plus acceptance tests for AC-17, 18 and 24. I did not re-read every component line by line.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | App.svelte:110-112 (`L`, `w`, `m`) and e2e calendar-views AC-1 |
| AC-2 | met | ViewTabs.svelte (role=tab, marks the current view), e2e AC-2 |
| AC-3 | met | ViewState.focusDay keeps the focused day across modes (view.svelte.ts). CalendarGrid's selection effect selects the focused cell (notes slice 4). |
| AC-4 | met | App's global keys ignore text fields (App.svelte:93-112), e2e AC-4 |
| AC-5 | met | `loadPrefChoice` in prefs.ts, the last mode is remembered, and the focused day starts at today. e2e AC-5. |
| AC-6 | met | calendar-perf.spec.ts, measured 15-35 ms. The Reveal and trimmed-row changes (notes slice 8) are non-visible and were accepted in settled.md. |
| AC-7 | met | DayCell and CalendarGrid use the same `forDay` ordering as the list (notes slice 2 and 4) |
| AC-8 | met | Twin rendering (`echoes`, notes slice 4). The test wording was amended per settled.md. |
| AC-9 | met | `monthGrid` and the `outside` class, e2e AC-9 |
| AC-10 | met | `capRows` with MONTH_CAP=4, "+N more" button, expandedWeek, Esc collapses (notes slice 5 and 6) |
| AC-11 | met | `view.step` (week ±7, month via `addMonths`), `coverRange` prefetch, e2e AC-11 |
| AC-12 | met | The cover effect uses span 42, e2e AC-12 |
| AC-13 | met | `addMonths` clamps the day, e2e AC-13 |
| AC-14 | met | `rowStep` and `dayStep` (notes slice 6). Shift+↑/↓ is month-only. e2e AC-14. |
| AC-15 | met | `rowActions` is shared by the list and the grid (actions.ts), e2e AC-15 |
| AC-16 | met | `.space` filler, `adding`/`addAfter`, `n` key, chained lines (notes slice 6) |
| AC-17 | met | `planCellDrop` in order.ts, `dayDropTarget`, acceptance move_test, e2e calendar-drag |
| AC-18 | met | `planAppend`, `.space` and "+N more" as day drop targets (notes slice 7) |
| AC-19 | met | `planCellDrop` delegates to `planMove` for the same day |
| AC-20 | met | Month cells use the same drop targets, e2e AC-20 |
| AC-21 | met | The Go undo `overlay` merge and TS `Step.also` union. `history.push` merges the cross-day step into one undo step. e2e AC-21 covers undo after a view switch. |
| AC-22 | met | `canDrop` in dnd.ts (`!done` or same day), e2e AC-22 |
| AC-23 | met | The day a carried task lands on becomes its day. The completed-task drag rule (settled.md) overrides the old line 61. e2e AC-23. |
| AC-24 | met | `Service.descendants` and MoveTask carry subtasks in the same step (planner.go). Tests: planner_test.go, acceptance move_test.go, proto doc updated additively. |
| AC-25 | met | The store rolls back a rejected move, e2e AC-25 |
| AC-26 | met | One shared `showCompleted` setting, and Grace keeps a just-completed row for the grace period (grace.svelte.ts) |
| AC-27 | met | One shared `Filter` instance, and CommandBar `matches={periodTasks}` counts only matching tasks (round-1 fix FX-4) |
| AC-28 | met differently | The behaviour matches the AC: fit on switch and launch, centre kept, clamped to the work area, no-op without the runtime, and a manual resize is not remembered. A 6-week busy month can still need a scroll on a 994 pt work area. That is covered by settled.md line 22 ("accepted"). The window-fit wiring is checked by hand rather than in e2e. |

Edge cases: all are covered. These are blur-commit on a view switch, empty cells, no-op drop, a rejected stale drop, a month step from day 29-31, fast steps, a remote change, reduced motion, a small screen, switching to the same view and running without the runtime.

Non-goals: none implemented. There is no dedicated move-day key, no postpone counting, no infinite scroll, no jump-to and no `l` link popover in the grid.

Deviations in implementation-notes.md: the visible ones are each covered by settled.md.
- The month ISO week numbers, the weekend card width and the wide week focus column are design-gate decisions (settled.md lines 12-13).
- The window fit and the scroll reset are settled.md lines 20-23.
- Starting the Reveal rendering and trimming hidden compact-row controls changes nothing visible. It is conductor-accepted (settled.md line 21).
- The list no longer focuses the bar on re-mount when the day is empty (notes slice 4). The notes call it a "minor user-visible change" and no settled entry covers it. It is not a spec violation, because the list "unchanged" refers to its launch behaviour, which is kept. See SPEC-1.

## Findings
### SPEC-1 [minor] List stops focusing the bar on an empty day after the first mount
- Where: ui/src/lib/components/TaskList.svelte (module-level `shown` flag), implementation-notes slice 4
- Rule: spec.md line 35, "list (today's single-day list, unchanged)"
- Evidence: Before this change, an empty day focused the command bar every time the list mounted. Now it does so only on the first mount in the page. Without that, Shift+L onto an empty day swallowed ←/→ as typed text. This is a small, deliberate behaviour change that no settled entry records.
- Fix: Add a one-line settled.md entry, or leave it as is. It is not blocking.

## Learnings candidates
- none
