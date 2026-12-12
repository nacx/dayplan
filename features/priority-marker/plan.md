# Plan: Align the priority marker in every view
Branch: priority-marker · Worktree: /Users/nacx/src/git-worktrees/dayplan-priority-marker

All slices are UI only (`ui/`, `test/e2e`). A fresh worktree has no `ui/dist`, so run `make ui-build`
once before `make lint`. **Green** means `make lint`, `make test-unit`, `make test-e2e` and
`make check` all pass (clean tree; `make check` runs gen, license and format). Every new file carries
the Apache 2.0 header (`make license`). Since no API changes, the "acceptance tests" for this feature
are the e2e specs in `test/e2e/priority-marker.spec.ts`. They are written by the test writer after
slice 0, against the DOM contract in design.md. `test/acceptance/priority-marker/README.md` lists
every AC and where it is tested.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: the types, stubs and snippet wiring compile, with no behaviour change visible to the user.
- Files:
  - modify `ui/src/lib/priority.ts`: add `export type PriorityCounts = { high; medium; low }` and
    `priorityCounts(_tasks: Iterable<Task>): PriorityCounts`, a stub returning all zeros (unused
    parameters named `_`).
  - create `ui/src/lib/components/PriorityCounter.svelte`: takes `counts: PriorityCounts` and renders
    nothing yet.
  - modify `ui/src/lib/components/TaskList.svelte`:
    - the header prop type becomes `Snippet<[{ open: number; doing: number }, PriorityCounts]>`;
    - add `const priorities = $derived(priorityCounts(tasks))`;
    - render `{@render header({ open, doing }, priorities)}`.
  - modify `ui/src/lib/components/CalendarGrid.svelte`:
    - the header prop type becomes `Snippet<[PriorityCounts]>`;
    - add `periodUnique` (a Map of id → Task over `cells[].rows`) and set
      `periodTasks = periodUnique.size` (same value as today);
    - add `priorities = $derived(priorityCounts(periodUnique.values()))`;
    - render `{@render header(priorities)}`.
  - modify `ui/src/App.svelte`:
    - change the snippet to `head(counts, priorities)`, with both call sites passing the new
      argument;
    - place `<PriorityCounter counts={priorities} />` after `.count` in the list view, and right
      after `nav.days` in the week and month views.
  - create `test/acceptance/priority-marker/README.md`: the 13 ACs (ID, name, Given/When/Then) and
    where each one is tested (e2e spec, unit test).
- Done when: green. Existing tests are unchanged and pass.

## Slice E1 — Extract phase helpers
- ACs: none (refactor, no behaviour change)
- Goal: move `isDone` and `isDoing` into a pure `ui/src/lib/phase.ts`, so pure helpers needn't
  import the store.
- Files:
  - create `ui/src/lib/phase.ts` and `ui/src/lib/phase.test.ts` (a small table test).
  - modify `ui/src/lib/stores/tasks.svelte.ts`: replace the two functions (`:1084-1091`) with
    `export { isDone, isDoing } from "../phase"`, so existing importers (`actions.ts`, components,
    tests) don't change.
  - modify `ui/src/lib/order.ts`: replace its private copy (`:167-170`) with an import from
    `./phase`.
  - modify `ui/src/lib/priority.ts`: if needed, import `isDone` from `./phase` (it is only used
    once slice 2 lands).
- Existing call sites migrated: `order.ts`. The store re-exports, so other callers stay as they are.
- Done when: green, no behaviour change, all existing unit and e2e tests pass unchanged.
- Depends on: 0

## Slice 1 — Leading dot and visible empty ring in every row
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7
- Files:
  - modify `ui/src/lib/components/TaskRow.svelte`:
    - Move the priority button to right after `button.check`.
    - Render it on every row when not editing (drop the `full ||` condition).
    - When the level is none, use class `empty` instead of `quiet`: always visible, with a
      `--text-faint` stroke and no fill. Keep the `.priority` hit-area and hover rules, which are
      shared with the quiet controls.
    - While editing, render `<span class="glyph slot" aria-hidden="true">`, `flex: none`, with the
      same outer box as the button.
    - Set `.notes` `padding-left: calc(17px + var(--glyph) + 2 * var(--space-3))`.
    - Update the comments that say the dot sits after the title, and the comment on the mousedown
      guard if it no longer applies.
  - modify `ui/src/lib/components/TaskRow.test.ts`: add a test that a compact unselected row with
    priority none renders `button.priority.empty` (AC-5), and that an editing row renders
    `span.slot` and no priority button (AC-7).
  - modify `test/e2e/priority.spec.ts`:
    - `:17`: "after the title" becomes "after the checkbox".
    - `:56`, `:168`: `quiet` becomes `empty`.
    - AC-11 (`:92-127`): the empty ring is now always visible, superseded by priority-marker AC-5.
      Keep the other assertions (a set dot stays at opacity 1; a click doesn't start an edit or move
      the selection), and add a comment pointing at priority-marker AC-5.
- Reuse: the existing priority button idiom, `rowActions.cyclePriority`, and the `--priority-*`
  tokens. DayCell is unchanged.
- Unit tests to add: as listed above, in `TaskRow.test.ts`.
- Acceptance (e2e) tests to turn green: `priority-marker.spec.ts` AC-1 to AC-7.
- Done when: green, including `test/e2e/calendar-perf.spec.ts` within budget. If it isn't, use the
  design's fallback: a plain `span` in unselected compact rows without a priority, which becomes the
  button on hover or selection. Report it as a deviation.
- Depends on: 0
- Risk: highest. It changes the row every view uses, edits existing tests on purpose, and touches the
  calendar perf budget. Hence it comes first after the contracts.

## Slice 2 — Per-priority counter
- ACs: AC-8, AC-9, AC-10, AC-11, AC-12, AC-13
- Files:
  - modify `ui/src/lib/priority.ts`: implement `priorityCounts` (skip done tasks via `isDone` from
    `./phase`, skip `UNSPECIFIED`).
  - modify `ui/src/lib/priority.test.ts`: a table test for `priorityCounts`.
    - Cases: empty input, only "none", done tasks excluded, in-progress counted, a mix.
  - modify `ui/src/lib/components/PriorityCounter.svelte`: implement it per the design contract.
    - Markup: `span.priorities[role=group][aria-label="Open tasks by priority"]` holding three
      `span.level[data-priority]`, in the order high, medium, low.
    - Each level has a dot (`--priority-high|med|low`) and a number (tabular-nums, `--text-sm`,
      `--text-muted`).
    - Each level's `aria-label` and `title` read "N high priority open task(s)", singular for 1.
    - It renders nothing when the total is 0.
    - No tabindex and no handlers.
  - create `ui/src/lib/components/PriorityCounter.test.ts`: hidden at zero, zeros shown alongside
    a non-zero level, accessible names (singular and plural), not focusable.
  - modify `ui/src/App.svelte` only for styling or spacing, if the counter needs it inside `.head`.
- Reuse: `periodUnique` and the snippet wiring from slice 0, and `isDone` from E1.
- Unit tests to add: as listed above.
- Acceptance (e2e) tests to turn green: `priority-marker.spec.ts` AC-8 to AC-13.
- Done when: green. Then build and launch the installed app (`make build`, open `bin/dayplan.app`)
  and check the list, week and month views in light and dark.
- Depends on: 0, E1

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 1 ✓ (d28ce01) |
| AC-2 | 1 ✓ (d28ce01) |
| AC-3 | 1 ✓ (d28ce01) |
| AC-4 | 1 ✓ (d28ce01) |
| AC-5 | 1 ✓ (d28ce01) |
| AC-6 | 1 ✓ (d28ce01) |
| AC-7 | 1 ✓ (d28ce01) |
| AC-8 | 2 ✓ (92f9728) |
| AC-9 | 2 ✓ (92f9728) |
| AC-10 | 2 ✓ (92f9728) |
| AC-11 | 2 ✓ (92f9728) |
| AC-12 | 2 ✓ (92f9728) |
| AC-13 | 2 ✓ (92f9728) |
