# Plan: Filter tasks by priority
Branch: priority-filter · Worktree: /Users/nacx/src/git-worktrees/dayplan-priority-filter

**Base:** main 5d6fa8e, which includes priority-marker #41, subtasks #40, swipe #38,
markdown-notes #39 and reminders #42. The plan was revised on 2026-12-06 for the revised design:
the tree-based list, AddTask field 7, peeks, reveal, AC-17 and AC-18.

**Green** means `make check` (clean tree), `make lint` and `make test` pass, and the feature's e2e passes:
- Command: `E2E_PORT=4797 make test-e2e`, with Playwright filtered to the exact spec file names.
- Run `make ui-build` first in a fresh worktree.
- When a slice touches shared flows, run the full e2e suite once before committing.
- Every source file carries the license header (`make license`).
- Each e2e test carries a `// AC-n:` comment.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type, signature and field the design names exists and compiles, with no behaviour.
  After this slice the test writer can compile the AC-16 acceptance tests against it.
- Files:
  - `api/dayplan/v1/planner.proto`: `AddTaskRequest.priority = 7` with
    `(buf.validate.field).enum.defined_only = true` and the doc comment from design → API design.
    Then `make gen`, and commit the generated Go, TS and OpenAPI.
  - `internal/core/core.go`: `AddTask.Priority domain.Priority`, with its doc comment. It is not
    read yet.
  - `ui/src/lib/priority-filter.svelte.ts` (new). `PriorityFilter` with:
    - the constructor `(onchange?)`;
    - the `level` getter backed by `$state(null)`;
    - `toggle`, `clear` and `leaves`, with bodies that do nothing or return the inert default
      (`leaves` → false);
    - `matches` → true.

    Doc comments are from the design.
  - `ui/src/lib/grace.svelte.ts`: a `clear()` stub with its doc comment (no-op).
  - `ui/src/lib/priority.ts`:
    - `PriorityCounts` gains `none` (#32's `priorityCounts` returns `none: 0` for now);
    - `PRIORITY_KEYS` is declared with its final values (a constant, not behaviour).
  - `ui/src/lib/actions.ts`:
    - `rowActions` gains the required 4th parameter `prio: { filter; grace; onhide }`;
    - `cyclePriority` ignores it for now;
    - TaskList and CalendarGrid pass `{ filter: prio, grace: prioGrace, onhide: hidePrio }`, with
      `hidePrio` a no-op;
    - App creates `prioGrace` and `prio` and passes both as props.

    Nothing renders differently.
  - `ui/src/lib/stores/tasks.svelte.ts`:
    - `add(title, day?, after?, parent?, priority = Priority.UNSPECIFIED)`, with the parameter
      accepted but not used yet;
    - `rows(day, keep, today, query, also?)`, passing `also` through.
  - `ui/src/lib/tree.ts`: `RowOpts.also?: (t: Task) => boolean` (the type and its doc comment). `rows`
    doesn't read it yet.
  - `test/acceptance/priority-filter/README.md` (stub header) is written by the test writer.
- Done when: green; no behaviour change (the existing unit, acceptance and e2e tests pass unchanged).
- Depends on: base 5d6fa8e.

## Slice 1 — AddTask takes a priority
- ACs: AC-16
- Goal: `AddTaskRequest.priority` works end to end in the API and in the store's optimistic add.
  Nothing in the UI passes a level yet.
- Files:
  - `internal/core/planner.go` (`Service.AddTask`): `cmd.Priority.Valid()` → `ErrInvalid` among the
    stateless checks, before taking the lock, and set `Priority` on the new `domain.Task`.
  - `internal/adapter/connectapi/server.go` (`Server.AddTask`): `priorityFromProto(req.Msg.GetPriority())`,
    with an error through `toConnectError`.
  - `ui/src/lib/stores/tasks.svelte.ts`: put `priority` on the optimistic Task in `add`, so
    `#expected` predicts it, and send `priority: op.task.priority` in `#call` "add", next to
    `parentTaskId`.
- Reuse: `priorityFromProto`, `Priority.Valid`, the existing `add` intent and undo inverse.
- Unit tests to add:
  - `internal/core/planner_test.go`: table for AddTask with each priority (none, low, medium,
    high), including a subtask with a priority, an invalid value → `ErrInvalid` with nothing stored, and one undo removing the task.
  - `ui/src/lib/stores/tasks.test.ts`: `add(..., Priority.HIGH)` predicts the priority and sends it.
    The default sends UNSPECIFIED.
- Acceptance tests to turn green: AC-16 (`test/acceptance/priority-filter/`).
- Done when: green, plus `make breaking` is clean against main.
- Depends on: 0

## Slice 2 — Filter the day list from the counter and the digit keys
- ACs: AC-1, AC-2, AC-3, AC-4, AC-8, AC-9, AC-10, AC-14, AC-15, AC-17
- Goal: the counter is the filter control in the list view.
- Files:
  - `priority-filter.svelte.ts`: real `toggle`, `clear`, `matches` and `leaves`, and `onchange`
    called on every change.
  - `priority.ts`: `priorityCounts` counts `none`.
  - `PriorityCounter.svelte`:
    - four levels, each a button with `aria-pressed` and an `aria-label` of the form
      `Filter by high priority: 2 open tasks` (singular form, and "no priority" for none);
    - `role=group aria-label="Filter by priority"`, and the `active` / `ontoggle` props;
    - render when `total > 0 || active !== null`;
    - option-1 CSS per design → Interfaces.
  - `App.svelte`:
    - the digit keys in `keydown` next to `h`, via `PRIORITY_KEYS` and `prio.toggle`;
    - the head passes `active`/`ontoggle`;
    - `prioGrace.dispose()` on teardown.
  - `tree.ts`: `rows` uses `hit(t) = matches(t, o.query) && (o.also?.(t) ?? true)` in both
    places.
  - `TaskList.svelte`, per design → TaskList row:
    - `prioHit`;
    - `priorities = priorityCounts(all.filter(filter.matches))`;
    - `rows = store.rows(…, filter.query, prioHit)`;
    - `peekRows` with the same `prioHit`;
    - `hit`, used by both `matching` and `firstMatch`;
    - the `empty` snippet shows "No matches." when `filter.filtering || prio.level !== null`;
    - the hints gain `3 2 1 0 priority`.
  - `docs/design.md`:
    - global key table: `3 2 1 0`;
    - header: the counter filters.
  - Update #32's tests whose behaviour this supersedes:
    - not interactive (#32 AC-13);
    - hidden when only none (#32 AC-12);
    - accessible names (`priority-marker.spec.ts:181`, `:189-191`, `:685`, `:720`; AC-14
      top-level counts at `:785` stays).

    Add a comment pointing at priority-filter. The SVG dot stays; `span role=img` becomes `button`,
    and the none level is an unfilled circle with a `--text-faint` stroke.
  - Update `keyboard.spec.ts` (key table) and `priority.spec.ts:194` (hints) if they enumerate keys.
  - Add `test/e2e/priority-filter.spec.ts`.
- Reuse:
  - the App header-button idiom and `aria-pressed` (show completed);
  - `isTextField`;
  - #32's counter.
- Unit tests to add:
  - `priority-filter.test.ts`: `toggle` on, same level off, another level replaces; `clear`;
    `matches` with and without `keep`; `leaves`; `onchange` calls.
  - `priority.test.ts`: counts with `none`.
  - `PriorityCounter.test.ts`: roles, names (singular and plural), `aria-pressed`, click →
    `ontoggle`, render condition.
  - `tree.test.ts`: an `also` table covering:
    - a context parent with only its matching children;
    - a matching parent with all its children;
    - a collapsed parent with matching children;
    - both `query` and `also`;
    - no `also`, unchanged.
- E2E to add: AC-1, AC-2, AC-3, AC-4, AC-8, AC-9, AC-10, AC-14, AC-15 and AC-17 in the list
  view, plus one swipe-preview check (the peek shows the filtered rows) using the `swipe` helpers
  in `fixtures.ts`.
- Done when: green.
- Depends on: 0 (and 1 is not needed).

## Slice 3 — Re-prioritise grace and adding while filtered
- ACs: AC-11, AC-12
- Goal: the riskiest behaviour (two graces, selection, undo) lands while there is only one view
  to check. The grid gets the same calls in slice 4.
- Files:
  - `grace.svelte.ts`: real `clear()`.
  - `actions.ts` (`cyclePriority`): start `prio.grace` only for a task shown as a match before
    the change (`task.priority === level || prio.grace.leaving.has(id)`) whose new priority
    doesn't match. Otherwise cancel it (design ARCH-1, r2).
  - `TaskList.svelte`:
    - `prioHit` already reads `prioGrace.leaving` (slice 2);
    - `hide` and `hidePrio` share `moveOff`, and each recomputes `store.rows` with only its own
      grace's `keep` minus the id. `prioGrace.leaving` is never a `store.rows` `keep`;
    - the add paths (`add(title, after?, parent?)` and `submitBelow`) pass
      `prio.level ?? Priority.UNSPECIFIED` as the 5th argument of `store.add`.
  - `CalendarGrid.svelte`: its add paths (`add`, `submitLine`) pass the level too, so AC-12 holds
    wherever a task is added. Its row filtering comes in slice 4.
- Reuse: `Grace` (second instance), `store.add(..., priority)` from slice 1.
- Unit tests to add:
  - `grace.test.ts`: `clear` cancels timers, empties `leaving` and never calls `onhide`.
  - `actions.test.ts`, with fake timers and `vi.advanceTimersByTimeAsync`:
    - a level active and a non-matching next starts the grace;
    - a matching next cancels it;
    - no level, no grace;
    - repeated `p` restarts it;
    - `p` on a context parent (its priority never matched) starts no grace.
  - `priority-filter.test.ts`: a level change triggers `onchange`, which App wires to
    `prioGrace.clear`.
- E2E to add, with `page.clock.runFor` and no sleeps:
  - AC-11: `p` on a filtered row, the grace, repeated `p`, then ⌘Z after it hid. No reload between
    steps. Also `p` on a context parent: its non-matching subtasks never appear.
  - AC-12: `n` with the medium filter, then the none filter. A single ⌘Z removes the new task.
- Done when: green.
- Depends on: 1, 2

## Slice 4 — Week and month views, Esc, navigation, `/` and reminder reveal
- ACs: AC-5, AC-6, AC-7, AC-13, AC-18
- Goal: the same filter in the grids, Esc clearing both filters, persistence across navigation,
  and combining with `/`.
- Files:
  - `CalendarGrid.svelte`:
    - `cellsOf` returns `{date, day, textRows, rows}`, where `rows` is the priority-filtered list.
      Every existing `c.rows` reader follows: DayCell cap, "+N more", open count, echoes,
      `onScreen`, `dropTask`, flip keys and the peek cells;
    - `periodUnique` built from `textRows`;
    - `priorities` from that map, and `periodTasks` = the map's values that pass `prio.matches`
      (design ARCH-1);
    - `hidePrio`: `if (t && prio.leaves(t)) leave(id)`;
    - Esc with no selection runs `filter.clear(); prio.clear()`;
    - the hints gain the digits.
  - `TaskList.svelte`:
    - Esc with no selection runs `filter.clear(); prio.clear()`;
    - `revealTask` clears the priority filter only when `store.rows(…, prioHit)` would not show the
      task (AC-18).
  - `docs/design.md`, rows and grid key table: Esc clears both filters.
  - `docs/architecture.md`: App ownership sentence (App also owns `PriorityFilter` and
    `prioGrace`; ADR 0020 intent).
  - Update `command.spec.ts` (Esc) and `calendar-views.spec.ts:936`, `:992-1008` (the grid filter and the
    AC-27 counts) only where they assert behaviour this spec changes. With no priority filter
    active they should pass unchanged.
- Reuse: #32's `periodUnique` (no second dedupe), and `prio.matches`.
- Unit tests to add: CalendarGrid/view helpers, if any helper changes (`view.test.ts` for the cap).
- E2E to add:
  - AC-5: week, then month, with "+N more" counting only matching rows.
  - AC-6: ← and → keep the filter.
  - AC-7: `/deploy` combined with high, both ways round.
  - AC-13: Esc clears both filters.
  - AC-18: a reminder reveal with a hiding filter clears it, and with a matching task (or a
    subtask shown under a matching parent) the filter stays. Use the reminders fixtures.
  - A week swipe preview is filtered.
  - AC-11 once more in the week view: one `p` on a filtered cell row.
- Done when: green, with the full e2e suite run once, and `make bench` within budget
  (`calendar-perf.spec.ts` @perf, run on a quiet machine).
- Depends on: 2, 3

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 2 ✓ 0e27f43 |
| AC-2 | 2 ✓ 0e27f43 |
| AC-3 | 2 ✓ 0e27f43 |
| AC-4 | 2 ✓ 0e27f43 |
| AC-5 | 4 ✓ a82f709 |
| AC-6 | 4 ✓ a82f709 |
| AC-7 | 4 ✓ a82f709 |
| AC-8 | 2 ✓ 0e27f43 |
| AC-9 | 2 ✓ 0e27f43 |
| AC-10 | 2 ✓ 0e27f43 |
| AC-11 | 3 ✓ 8def056 (list), 4 ✓ a82f709 (week) |
| AC-12 | 3 ✓ 8def056 |
| AC-13 | 4 ✓ a82f709 |
| AC-14 | 2 ✓ 0e27f43 |
| AC-15 | 2 ✓ 0e27f43 |
| AC-16 | 1 ✓ 84fbb5d |
| AC-17 | 2 ✓ 0e27f43 |
| AC-18 | 4 ✓ a82f709 |

The `test/acceptance/priority-filter/README.md` lists AC-1…AC-18. AC-16 points at its acceptance
test, and every other AC points at its e2e test in `test/e2e/priority-filter.spec.ts`.
