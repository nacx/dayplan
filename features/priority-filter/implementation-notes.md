# Implementation notes: priority-filter

## Slice 0 — Contracts
- `ui/src/lib/priority-filter.svelte.ts`: `PriorityFilter` stores the level in a private `#level = $state<Priority | null>(null)` and `onchange` in `#onchange` (not read yet). Stub params are `_`-prefixed (`_p`, `_t`, `_keep`); slice 2 drops the prefixes.
- `Grace.clear()` is an empty stub placed just above `dispose()`.
- `PRIORITY_KEYS` lives in `priority.ts` (keys "3"/"2"/"1"/"0"). `priorityCounts` returns `none: 0`; existing `priority.test.ts` / `PriorityCounter.test.ts` expectations gained `none: 0` (type only). Slice 2 must update the "no priority" cases when `none` starts counting.
- `rowActions` 4th param is named `_prio` for now; slice 3 renames to `prio`. `actions.test.ts`'s setup builds `{ filter: new PriorityFilter(), grace: new Grace(), onhide: vi.fn() }` — extend it there (it's not yet returned from the setup helper).
- TaskList and CalendarGrid: props `prio: PriorityFilter`, `prioGrace: Grace`; `hidePrio(_id)` is a no-op declared right above `const actions`. App creates `prioGrace` and `prio = new PriorityFilter(() => prioGrace.clear())` after `filter`, and disposes `prioGrace` on unmount next to `grace.dispose()`.
- `store.add(title, day?, after?, parent?, _priority = Priority.UNSPECIFIED)`: `Priority` is now a value import in tasks.svelte.ts (was `type Priority`). Slice 1 renames `_priority` and uses it.
- `store.rows(..., also?)` passes `also` into `RowOpts`; `tree.rows` doesn't read it yet (slice 2/3).
- Proto field 7 `priority` on AddTaskRequest plus `core.AddTask.Priority` are in; generated Go/TS/OpenAPI committed.

## Slice 1 — AddTask takes a priority
- Core: `Service.AddTask` checks `cmd.Priority.Valid()` right after the ID check (before the parent checks and the lock), with the same message as SetPriority (`unknown priority %d`), and sets `Priority` on the new task. Undo needs nothing: the add's inverse removes the whole task.
- connectapi: `Server.AddTask` maps with `priorityFromProto` before calling the core (an omitted field reads as UNSPECIFIED → none, unlike SetPriority which requires presence).
- UI store: `add(title, day?, after?, parent?, priority = Priority.UNSPECIFIED)` sets `priority` on the optimistic Task and `#call` "add" sends `priority` from `op.task`. Slice 3 just passes `prio.level ?? Priority.UNSPECIFIED` as the 5th argument.
- tasks.test.ts fake core: `addTask` now copies `req.priority` onto the created task (otherwise `matchesCore` diverges for any add with a priority).
- Unit tests: `TestAddTaskWithPriority` (table incl. subtask + one undo) and `TestAddTaskInvalidPriority` in planner_test.go; "add with a priority predicts it and sends it in the one add" in tasks.test.ts.

## Slice 2 — Filter the day list from the counter and the digit keys
- `PriorityFilter`: `toggle` always calls `onchange` (on, replace, off); `clear` only when a level was on. `matches` is an arrow (`level === null || t.priority === level || keep.has(t.id)`); `leaves` is `level !== null && t.priority !== level`.
- `priorityCounts` counts open tasks without a priority into `none` (done ones still skipped).
- `tree.rows`: `hit(t) = matches(t, o.query) && (o.also?.(t) ?? true)` in both places.
- TaskList: `prioHit = (t) => prio.matches(t, prioGrace.leaving)` (a plain arrow, not `$derived`), passed to every `store.rows` call: live `rows`, `peekRows` **and the existing `hide`'s recompute** (so a completion grace ending under an active level judges selection against the filtered rows). `priorities = priorityCounts(all.filter(filter.matches))` (`all` = top-level `forDay`, i.e. #32's "depth 0, not context" set without the priority step). `hit` feeds `matching` and `firstMatch`. Slice 3's `moveOff` split starts from this `hide`.
- PriorityCounter: `LEVELS` table carries level/priority/label ("no" for none)/title/key; title is `High priority (3)` / `No priority (0)`. The none ring is `r=2.75` with a 1.5 stroke so it stays inside the dots' 7px box (r 3.5 + stroke would clip). Fade rules use `:not([aria-pressed="true"])` so a hovered pressed level stays at full opacity.
- App: digits via `Object.hasOwn(PRIORITY_KEYS, e.key)` → `prio.toggle`, next to `h`. `prioGrace.dispose()` was already in from slice 0.
- e2e shared helpers moved (per the "first spec that needs them" rule): `Level`, `seedPriority`, `seedWith` → `fixtures.ts`; `counter`, `counterLevel`, `levelName` → `calendar.ts`. priority-marker.spec.ts now imports them (its `level(page, …)` calls became `counterLevel`). Slice 4's grid tests should reuse them.
- priority-marker.spec.ts updates (with comments pointing at priority-filter): header contract comment; `expectCounts` checks role `button` and takes an optional `none`; AC-8 asserts `none: 1`; AC-12 now expects the counter (none 1) on a day of only no-priority tasks and four ordered levels; AC-13 keeps only names + colours (the click/Tab "quiet" half is superseded by AC-15).
- Hints: `3 2 1 0 priority` added to the list's HINTS (renders as "3210 priority"). The grid's hints come in slice 4.
- docs/design.md: Layout bullet describes the counter as the filter; global key table row `3 / 2 / 1 / 0`.
- AC-15 e2e: WebKit's Tab visits only text fields (and Tab from the bar is caught by the list's new-task line), so the test focuses "Next day" and uses `Alt+Tab` (Option+Tab, Safari's every-control traversal) to reach the high level.

## Slice 3 — Re-prioritise grace and adding while filtered
- `Grace.clear()` = `dispose()` (timers) + `#leaving.clear()`; never calls onhide.
- `cyclePriority`: `shown = task.priority === level || prio.grace.leaving.has(id)` read from the task **before** `setPriority`; `start` only if `shown && level !== null && next !== level`, else `cancel`. Repeated `p` on a grace row keeps restarting it (it stays in `leaving`).
- TaskList: `hide(id)` and `hidePrio(id)` both build their `after` rows and call `moveOff(after: Row[])` (the selection move). `hidePrio` passes `also = (t) => prio.matches(t, prioGrace.leaving minus id)` with `grace.leaving` unchanged as forDay's keep. `add()` passes `prio.level ?? Priority.UNSPECIFIED` (submitBelow goes through `add`, so it's covered). `Priority` is now a value import in TaskList and CalendarGrid.
- CalendarGrid: a `level()` arrow (`prio.level ?? Priority.UNSPECIFIED`) feeds `add` and `submitLine` (`store.add(trimmed, day, after, undefined, level())`). Its `hidePrio` is still the slice-0 no-op: slice 4 adds the `leaves`-based one. Until then a `p` in the grid with a level active starts a harmless grace (the grid doesn't filter rows yet).
- actions.test.ts: `setup` now returns `prio` (`{ filter, grace, onhide: vi.fn() }`); the new describe "rowActions re-prioritise grace" uses fake timers like the completion grace's describe.
- e2e (priority-filter.spec.ts): local helpers `dot(page, title)` (row's "Priority: x" button) and `corePriority(page, title)` (GetSnapshot on TUE; JSON omits none → undefined). AC-11 also asserts the selection moves to the next row when the grace ends (moveOff). Slice 4's week AC-11 can reuse `dot`'s pattern with `cellRow`.

## Slice 4 — Week and month views, Esc, navigation, `/` and reminder reveal
- CalendarGrid: `prioHit = (t) => prio.matches(t, prioGrace.leaving)` (plain arrow, like the list). `cellsOf` returns `{date, day, textRows, rows}` (`rows = textRows.filter(prioHit)`), so every `c.rows` reader (DayCell cap/"+N more"/open count, echoes, flip keys, `onScreen`, `dropTask`, peeks) is priority-filtered with no other change. `periodUnique` is built from `textRows`; `priorities` reads it; `periodTasks` (the bar's "N matching") = its values passing `prioHit`.
- CalendarGrid `hidePrio(id)`: `focusedRows.find(id)` then `prio.leaves(task) && leave(id)` — `onhide` runs while the id is still in `prioGrace.leaving`, so `focusedRows` still holds it (mirrors the done-only `hide`).
- Esc (list and grid): with no row selected, `filter.clear(); prio.clear()`. Esc *inside the bar* is CommandBar's own handler and clears only `/` (unchanged; CommandBar isn't in the design's file list). So "two Escs from a selected row" = leave the row (focus goes to the bar), then the bar's Esc clears `/` only; the priority filter clears from the rows (focus outside a text field). AC-13's e2e presses Esc with the bar blurred.
- TaskList `revealTask`: after the parent un-collapse and the `/` clear, `store.rows(day, grace.leaving, today, filter.query, prioHit)`; `prio.clear()` when the id isn't among the rows.
- Grid hints gain `3 2 1 0 priority` (same entry as the list's).
- docs: design.md grid/list Esc row extended; architecture.md gains an App-ownership paragraph (ADR 0020 intent + PriorityFilter/prioGrace, step order). No existing e2e needed changes (command.spec Esc, calendar-views AC-27 pass unchanged with no level active).
- e2e added: AC-5 (week→month, "+N more" counts medium only, expand shows all medium, off → "+4 more"), AC-6, AC-7 (both orders), AC-13 (list incl. selected-row first Esc, and week), AC-18 (matching task, low subtask under high parent, hiding task from another day), AC-11 week, week swipe preview.

## Review round 1 (fix)
- FX-1: e2e "AC-12: a task added in the week takes the level" covers all three grid add paths: the command bar (`add`), `n` on the focused day's line and a click on another cell's empty area (both `submitLine`). Note: in the grid `n` opens the cell line (`submitLine`), not the bar; the verdict's mapping of `n` → `add` was off, so the bar path is tested via typing in the bar. `corePriority(page, t, day = TUE)` gained a day.
- FX-2: the digit hint label is "filter priority" in both views (`p` stays "priority"); e2e asserts "3210 filter priority".
- FX-3: `moveOff(after: () => Row[])` takes a thunk; with no selection the rows are never built.
- FX-4: revealTask JSDoc rewrapped to 100 cols.
- FX-5: CommandBar gains `onclear?: () => void`, run after Esc clears a `/` filter or an empty bar (not when it held a new task's text: `typing = !filter.filtering && filter.draft !== ""` read before `filter.clear()`). TaskList and CalendarGrid pass `onclear={() => prio.clear()}`. Backspace ending a filter does not run it, so `/` can still be cleared alone (AC-7 e2e now clears `/` with Meta+A, Backspace, Backspace). Tests that pressed Esc in an empty bar while a level was on were adjusted: list AC-12's add helper just blurs; AC-14 now asserts the level clears with the `/` Esc and re-presses 3. New e2e "AC-13: Esc in the bar clears both filters" (incl. a draft keeps the level). docs/design.md Esc row mentions the bar.
- TEST-2: `// spec: Swipe previews` on both swipe-preview tests.

## Review round 2 (fix)
- FX-1: CommandBar's `onclear: () => void` is now required (called directly); TaskList and CalendarGrid already pass `() => prio.clear()`. New e2e "AC-13: Esc in the week's bar clears both filters": low + `/plants`, a TUE cell row selected, Esc → bar, Esc → both cleared and the cell shows every row; Esc on a typed draft keeps the level. No CommandBar component test (optional, skipped: the component has no unit test file yet).
