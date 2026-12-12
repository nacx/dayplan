# Plan: Week and month views with drag and drop between days
Branch: calendar-views · Worktree: /Users/nacx/src/git-worktrees/dayplan-calendar-views

Green after every slice means `make check`, `make lint`, `make test` and (from slice 3 on) `make test-e2e` all pass. A fresh worktree runs `make ui-build` once first. Acceptance and e2e tests for ACs that aren't built yet compile but are marked `test.fixme` / `t.Skip("calendar-views: slice N")`. The slice that builds the AC removes the marker.

Conventions to honour in every slice:
- Contract stubs name unused parameters `_`, because revive rejects unused named ones.
- Run `make license`. ADRs need the HTML-comment header copied by hand.
- Check every new ARIA name against the existing e2e locators (design.md "E2E locator collisions").
- Seed e2e tasks through `page.request.post` under a separate client ID.
- Never reload between undo steps.
- Call `settled(page)` after moves.
- Under fake timers, use `vi.advanceTimersByTimeAsync`.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every new type, signature and file from design.md "Interfaces & contracts" exists and compiles, with no behaviour. That lets the test writer compile against them.
- Files:
  - create `ui/src/lib/view.svelte.ts` (`ViewMode`, `VIEW_PREF`, `Period`, `ViewState` with stub methods), `ui/src/lib/grace.svelte.ts`, `ui/src/lib/filter.svelte.ts`, `ui/src/lib/actions.ts` (`RowActions`, `rowActions` throwing "not implemented");
  - create empty-shell components `ViewTabs.svelte`, `CalendarGrid.svelte`, `DayCell.svelte`, `CommandBar.svelte`, `NewTaskLine.svelte` (props typed as in the design, render nothing);
  - modify `day.ts` (stubs `startOfWeek`, `addMonths`, `weekDays`, `monthGrid`, `longDay`, `weekLabel`, `monthLabel`), `prefs.ts` (`loadPrefChoice`/`savePrefChoice`), `dnd.ts` (widen `DragData`/`DropData`/`DropTarget` types and `onDrop(…, t | null)`; stub `dayDropTarget`; existing callers pass `day`/`from`/`done`), `order.ts` (stubs `planCellDrop`, `planAppend`), `flip.ts` (stub `relocated`), `tasks.svelte.ts` (`coverRange` stub);
  - `TaskRow.svelte` gains the props `compact`, `slot`, `echo`, accepted and still unused;
  - `internal/core/planner.go` gains a `descendants` stub;
  - write `docs/adr/0019-calendar-views.md`. Re-check the highest ADR number on main and on every in-flight branch first (`git ls-tree origin/<b> docs/adr/`; dependencies holds 0018). Update the status lines of ADRs 0007, 0008, 0013 and 0017, and `docs/architecture.md`'s move rule;
  - create `test/acceptance/calendar-views/` with `doc.go` and a `README.md` listing AC-1..AC-27 and where each is tested (acceptance, core unit for AC-24, or e2e).
- Done when: make check / lint / test green, and the existing e2e suite is unchanged and green.
- Depends on: —

## Slice T — Acceptance and e2e tests (test-writer)
- ACs: all (written, expected failing)
- Goal: the test writer writes the tests from the spec and the contracts only:
  - `test/acceptance/calendar-views/move_test.go`: a cross-day MoveTask onto an empty day, and an append after the last task of a non-empty day (the API side of AC-17/18);
  - e2e specs `calendar-views.spec.ts` (switching, content, periods, keys, add, show-completed, filter), `calendar-drag.spec.ts` (AC-17–23, AC-25), `calendar-perf.spec.ts` (`@perf`, AC-6).
  Each test carries a one-line `// AC-n:` comment and is marked fixme/skip with the slice that builds it.
- Done when: everything compiles, and green CI stays green (skipped tests don't fail).
- Depends on: 0

## Slice E1 — Extract Grace, Filter and CommandBar
- ACs: none (refactor, no behaviour change)
- Goal: move the grace set and timers (`TaskList.svelte:72-74,193-211,237-247`) into `Grace`, and the filter state (`:76-95`) into `Filter`. Move the bar markup and its key handling (`:371-391,511-554`) into `CommandBar`. `App` owns one `Grace` and one `Filter` and passes them to `TaskList`.
- Existing call sites migrated: `TaskList.svelte`, `App.svelte`.
- Unit tests to add: `grace.test.ts` (start, cancel, hide after `--grace` in ms or s, dispose), `filter.test.ts` (query trimming and case, title and notes matching, open/clear).
- Done when: the existing vitest suite and every e2e spec are green and unchanged (`complete.spec.ts`, `filter*`, `show-completed.spec.ts` in particular).
- Depends on: 0

## Slice E2 — Extract rowActions and NewTaskLine
- ACs: none (refactor, no behaviour change)
- Goal: move the row intents (`TaskList.svelte:150-234,336-350`) into `rowActions(store, grace, onhide)`, and the below-row new-task line (`:395-423,579-598`) into `NewTaskLine`. `TaskList` uses both.
- Unit tests to add: `actions.test.ts` over `startedStore`/`fakeCore`: status cycle, done with grace, priority ±, delete, commit of a blank title, notes session.
- Done when: the existing tests are green and unchanged (`add.spec.ts`, `edit.spec.ts`, `priority.spec.ts`, `delete.spec.ts`).
- Depends on: E1

## Slice 1 — Moves carry subtasks
- ACs: AC-24
- Goal:
  - `Service.MoveTask` moves every descendant on a day change, in one step.
  - `history.push` merges same-session steps as a union of the after maps, newer wins.
  - UI mirrors: the `move` prediction moves descendants, `Step`/`UndoMirror` become multi-task with the same union merge, and the move confirmation keeps the predicted descendants until the event arrives.
  - The `MoveTask` proto doc gets one sentence, then `make gen`.
- Files: `internal/core/planner.go`, `internal/core/undo.go`, `api/dayplan/v1/planner.proto` (doc only), generated code, `ui/src/lib/stores/tasks.svelte.ts`.
- Unit tests to add:
  - Go: `TestMoveTaskCarriesSubtasks` (move, event, undo, redo; seeded with `ParentID` through `memStore`), `TestUndoMoveSessionCascadeMerge`, and a `history.push` union test in `undo_test.go`.
  - TS twins in `tasks.test.ts`: predicted cascade, mirror merge, no snap-back between the response and the event.
- Existing tests that may break: `undo_test.go` merge expectations (`move(id, session)` pushes), and `planner_test.go` `TestUndoMoveSessionIsOneStep`. Update them only if they asserted replacement semantics.
- Acceptance tests to turn green: `move_test.go` (the cross-day API cases already pass on main and are un-skipped here). AC-24 is covered by the core unit test, as the README says.
- Done when: green, including `make breaking` (doc-only change).
- Depends on: 0

## Slice 2 — Store index, range cover, date and pref helpers
- ACs: AC-12 (store part), AC-13 (date math)
- Goal:
  - `TaskStore.#index` (byDay, byCompletion, unfinished; rebuilt lazily per `tasks` identity; carry cut at read time) behind `dayOrder`/`forDay`/`dayTasks`, with unchanged semantics.
  - `coverRange(from, to)`, with `cover` delegating to it.
  - Implement the `day.ts` helpers and `prefs` choice.
- Unit tests to add:
  - `tasks.test.ts`: the index gives the same result as the old scan, table-tested over carried, completed-elsewhere, completed-on-day, subtask, other-day and midnight-rollover shapes; `coverRange` queues only the missing slices.
  - `day.test.ts`: Monday start across Sunday, months starting Monday or Sunday, Jan 31 + 1 month = Feb 28 / Feb 29, Dec → Jan, labels.
  - `prefs.test.ts`: unknown value → fallback.
- Done when: green, and the existing list e2e is unchanged.
- Depends on: 0

## Slice 3 — ViewState, glyph selector, keys and period stepping
- ACs: AC-4, AC-5, AC-13
- Goal:
  - Implement `ViewState`: offset, mode pref, shared `selectedId`, period stepping with the month clamp.
  - `ViewTabs` glyph toggles ("List view", "Week view", "Month view"; tooltip with the key; current one in the accent tint).
  - App: the `w`/`m`/`L` keys; ←/→ without Shift step the period; `t`; ‹ › labels per mode; the `coverRange` effect.
  - `{#if}` mounts one view. The grid modes mount the `CalendarGrid` shell, which renders the header, period label and bar only.
  - `TaskList` reads offset and selection from `ViewState` and no longer clears the selection on a view switch.
  - `main.wide` in grid modes.
- Unit tests to add: `view.test.ts` (step per mode, clamp, selection kept, pref round-trip).
- Acceptance tests to turn green (e2e): AC-4, AC-5. AC-13 is checked through the header label after `→` in month view.
- Done when: green, and `days.spec.ts`, `smoke.spec.ts` and the strict `heading`/`header` locators are unchanged.
- Depends on: E2, 2

## Slice 4 — Week view (focus column)
- ACs: AC-1, AC-2, AC-3, AC-7, AC-8, AC-11
- Goal:
  - `CalendarGrid` week mode: seven columns, the focused one wide (flex 3.2) on a raised surface with full `TaskRow`s. The others show `compact` rows plus an open count in the header button. `flex-grow` transitions at `--motion`.
  - `DayCell` renders the rows from `forDay` ∩ `Filter`.
  - `TaskRow`: `compact` styling (single line, ellipsis, affordances `display:none` unless selected), and `echo`/`slot` twin renderings (suffixed ids, `data-echo`, still draggable).
  - Canonical/echo assignment per the design's "Twin renderings".
  - A click on a day header calls `focusDay`.
- Unit tests to add: a `DayCell`/twin-assignment test (carried twin, completed-elsewhere twin, canonical off-period); a `TaskRow` test that the echo ids are unique.
- Acceptance tests to turn green (e2e): AC-1 and AC-2 (week and list parts), AC-3 (week), AC-7, AC-8, AC-11 (week).
- Done when: green.
- Depends on: 3

## Slice 5 — Month view (soft cards)
- ACs: AC-9, AC-10, AC-12
- Goal:
  - Month mode: a week-number column, `repeat(5,1fr) repeat(2,.7fr)` card cells, outlined out-of-month cards, a today outline plus a "Today" label, and the large month title.
  - Compact rows with the check glyph and priority dot. `MONTH_CAP = 4`, then the "+N more" button (`aria-expanded`). `expandedWeek` lifts the cap for its row. Esc collapses it.
  - New tokens `--card-shadow`, `--surface-weekend` and `--grid-gap` (light and dark).
- Unit tests to add: the cap and N count after show-completed and the filter.
- Acceptance tests to turn green (e2e): AC-1, AC-2 and AC-3 (month parts), AC-9, AC-10, AC-11 (month), AC-12 (tasks seeded at ±2 months; `answers` shows them fetched before the step), AC-13.
- Done when: green.
- Depends on: 4

## Slice 6 — Grid selection, row actions, add in a cell, completed and filter
- ACs: AC-14, AC-15, AC-16, AC-26, AC-27
- Goal:
  - One `svelte:window` key table in `CalendarGrid`: j/k/↑/↓ within the focused cell, stopping at "+N more"; Shift+←/→/↑/↓ (↑/↓ month only); Enter, Shift+Enter, x, s, Space, p/P, Cmd+Backspace through `rowActions`; Alt+↑/↓ through `keyboardDrop` + `planMove` within the cell; n; /; Esc.
  - `NewTaskLine` at the end of a cell (a click on the empty area, or `n`), with chained adds.
  - The grace period and filter shared through App's instances.
  - Grid footer hints.
- Unit tests to add: key-dispatch tests for the grid navigator (ends, the week/month difference for Shift+↑/↓, the Shift+→ at Sunday period step).
- Acceptance tests to turn green (e2e): AC-14, AC-15, AC-16, AC-26, AC-27.
- Done when: green.
- Depends on: 5

## Slice 7 — Drag and drop between days
- ACs: AC-17, AC-18, AC-19, AC-20, AC-21, AC-22, AC-23, AC-25
- Goal:
  - `dnd.ts`: `dayDropTarget`, the `canDrop` done/day rule, `resolve` preferring the row then the day, and the widened hover dedupe.
  - `order.ts`: `planCellDrop` (own day → `planMove`; otherwise always the cell's day, at the nearest end of its own section) and `planAppend`.
  - `flip.ts`: `relocated` over `dayKey|id`.
  - `CalendarGrid` wiring: one monitor, the drop indicator through the row's `drop` prop, a day-target highlight, `flip.before/play` around `store.move`.
- Unit tests to add:
  - `order.test.ts`: `planCellDrop` table over every group shape (carried block, completed-elsewhere block, own section, empty own section, each boundary, already-there no-op) and `planAppend` (empty day, last-already no-op).
  - `dnd.test.ts`: `canDrop` and `resolve`.
  - `flip.test.ts`: `relocated`.
- Acceptance tests to turn green (e2e): AC-17–AC-23, AC-25.
- Done when: green. Real-app drag smoothness (60 fps) and drags in the installed app are a **human step** at the review gate: agents can't drive the mouse in Wails.
- Depends on: 6, 1

## Slice 8 — Performance budget, docs and the real app
- ACs: AC-6
- Goal:
  - `calendar-perf.spec.ts` `@perf`: 1,000 tasks seeded through the API, list → week → month switches each measured to the next frame, under 50 ms. Fix anything over budget (the fallback is in the design's Risks).
  - `docs/design.md`: the grid section (month cards, week focus column and its flex-grow exception, glyph selector, the 720 px exception) and the view keys.
  - Build `bin/dayplan.app` and launch the worktree's own bundle against a scratch DB to check the views render and switch. Mouse drag and the window width checks are a human step.
- Acceptance tests to turn green (e2e): AC-6.
- Done when: green, with the `@perf` spec passing locally (excluded from CI per convention if load-sensitive).
- Depends on: 7

## Slice 9 — Window fits the view (added during build)
- ACs: AC-28
- Goal: `ui/src/lib/windowfit.ts` per design "Window fit"; `App` refits on mode change (and month week count) and before the first `Window.Show()`; docs/design.md records the per-view sizes; the 720 px/window-width risk is closed.
- Unit tests: `windowfit.test.ts` (each mode's size; 5 vs 6 week month; centre kept; clamped to a small work area and off-screen origin; same-mode no-op; runtime error swallowed).
- e2e: a stubbed-runtime check that a switch requests the fitted size is optional; the real check is the app: launch the worktree bundle against a scratch DB, switch L/w/m, screenshot each, tune the constants until each view fits nicely.
- Done when: green (lint, unit, full e2e incl. AC-6 `@perf` still under budget), real-app screenshots of the three views at their fitted sizes.
- Depends on: 8

## Slice 10 — Scroll regions (added after review)
- ACs: AC-29
- Goal: per design "Scroll regions" in App, TaskList, CalendarGrid, DayCell, CommandBar, Hints and windowfit.
- Tests: e2e in calendar-views.spec.ts (and a list case): with many rows, scroll the region; the command bar, header (and weekday row) keep their positions and the footer stays visible at the bottom; with few rows the footer sits right under the last row; the document itself never scrolls; a keyboard selection below the fold scrolls the region; a drag near the bottom edge reaches an off-screen row/day. Existing scroll-reset and AC-6 perf stay green.
- Real app: screenshots of each view scrolled, chrome in place under the traffic lights.
- Depends on: 9

## Expected-failing tracker
| AC | Turned green in slice |
|----|----|
| AC-1 | 4 (week/list), 5 (month) |
| AC-2 | 4, 5 |
| AC-3 | 4, 5 |
| AC-4 | 3 |
| AC-5 | 3 |
| AC-6 | 8 |
| AC-7 | 4 (week), 5 (month) |
| AC-8 | 4 |
| AC-9 | 5 |
| AC-10 | 5 |
| AC-11 | 4 (week), 5 (month) |
| AC-12 | 5 |
| AC-13 | 5 (e2e; date math unit in 2) |
| AC-14 | 6 |
| AC-15 | 6 |
| AC-16 | 6 |
| AC-17 | 7 |
| AC-18 | 7 (API side passes from T) |
| AC-19 | 7 |
| AC-20 | 7 |
| AC-21 | 7 |
| AC-22 | 7 |
| AC-23 | 7 |
| AC-24 | 1 (core unit test) |
| AC-25 | 7 |
| AC-26 | 6 |
| AC-27 | 6 |
| AC-28 | 9 |
| AC-29 | 10 |
