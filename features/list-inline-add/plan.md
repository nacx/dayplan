# Plan: Add a task in place by clicking below the last task in the list view
Branch: list-inline-add · Worktree: /Users/nacx/src/git-worktrees/dayplan-list-inline-add

Green = `make lint`, `make test`, `make test-e2e` (perf specs re-run alone if they flake, per learnings),
and `make check` (clean tree). A fresh worktree needs `make ui-build` first. To run only this feature's
e2e specs, use `E2E_ARGS=list-inline-add.spec.ts` (never a bare slug).

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: the new component, helper and method exist with their final signatures. Nothing is wired in
  yet and there is no behavior change.
- Files:
  - create `ui/src/lib/focus.ts`: `focusEnd(el)` (focus, caret at the end of a text field) and the
    `focusOnMount` attachment built on it, with the Apache header.
  - create `ui/src/lib/components/AddArea.svelte` with the design's props `open`, `hint`, `min`, `fit`,
    `drop` and `children`, and the markup (`div.area[data-add-area]`, click → `open?.()`,
    `{@attach drop}`, children, `.ghost` aria-hidden). It has the base area CSS (`flex: 1`, the min
    heights). No ghost visibility CSS yet: `.ghost { display: none }`.
  - modify `ui/src/lib/components/NewTaskLine.svelte`: `export function focus()` (stub body:
    `focusEnd(input)`).
  - create `test/acceptance/list-inline-add/README.md`: the 14 ACs (ID, name, Given/When/Then), each
    with "e2e: test/e2e/list-inline-add.spec.ts". No Go tests: the feature has no API change.
- Done when: `make lint`, `make test` and `make check` pass.

## Slice E1 — Extract AddArea from DayCell, focus helper into NewTaskLine
- ACs: none (refactor, no behavior change)
- Goal: DayCell's `.space` div becomes
  `<AddArea open={onaddopen} hint={false} min={month ? "tight" : "gap"} fit drop={dayDropTarget({ day: () => key })} />`.
  The `.space` and `.month .space` CSS move into AddArea's `min` variants. NewTaskLine's local
  `focusOnMount` is replaced by `focus.ts`'s.
- Call sites migrated: `DayCell.svelte:292-298` (+ CSS :362-365, :405-407), `NewTaskLine.svelte:69-72`.
  The popovers' `focusOnMount` copies stay as they are: their bodies differ (no caret), and they are
  left for when they are next touched. Add a learnings-inbox entry to update the conventions debt row.
- Unit tests: `ui/src/lib/focus.test.ts` (vitest, jsdom): caret at the end after `focusEnd`.
- Done when: green. The existing week/month add and drop e2e (`calendar-views.spec.ts` AC-16,
  `priority-filter.spec.ts:784`, `calendar-drag.spec.ts`) pass unchanged.
- Depends on: 0

## Slice 1 — Click below the list opens the line at the end of the day
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-10, AC-11, AC-12
- Files: `ui/src/lib/components/TaskList.svelte`, `ui/src/lib/components/NewTaskLine.svelte` (the
  `focus()` body if the stub needs it), `docs/design.md` (list section: a click below the rows opens
  the line at the end; Tab/Shift+Tab note).
- Work:
  - The live page renders `<ScrollRegion fill>` and `<PageTrack fill>`.
  - After the list, `<AddArea open={filter.filtering ? null : openEnd} hint={!filter.filtering && !line}>`,
    holding the empty message when `tasks.length === 0 && !line`. The message keeps `p.empty`.
  - The `line` doc comment documents the end-of-day form. Add the `lineAtEnd` derived, and render the end
    line after the `each` (live page only).
  - `openEnd` (clears the selection; focuses the existing end line, else `line = { parent: null }`,
    keeping `lineDraft`).
  - `endKeydown` (delegates to `lineKeydown(e, tasks.length - 1)` when there are rows; with none, Tab
    nudges, ↑/↓ do nothing, Esc blurs).
  - `indentLine` outdent: return to `{ parent: null }` when the parent's block is the last shown.
- Reuse: NewTaskLine, `submitBelow`/`closeBelow`, `add`, `blockEnd`, `lineNestTarget`, `ScrollRegion fill`, `PageTrack fill`.
- Unit tests: none new (TaskList has no unit harness). The behavior is covered by e2e.
- Acceptance tests to turn green: `list-inline-add.spec.ts` AC-1 … AC-12. AC-12 is also covered by the
  existing `add.spec.ts` and `edit.spec.ts`, which must stay green.
- Risk: the riskiest slice. The list's region switches to `fill`, so re-run `swipe*.spec.ts`,
  `reorder-perf`, `shortcut-help` and `priority-filter` (it reads `p.empty`).
- Done when: green.
- Depends on: E1

## Slice 2 — The "+ Add a task" hover hint in the list, week and month
- ACs: AC-13, AC-14
- Files: `ui/src/lib/components/AddArea.svelte` (ghost CSS), `ui/src/lib/components/DayCell.svelte`
  (`hint={!adding && !over}`), `docs/design.md` (the hint, one line).
- Work: the ghost shows only under `@media (hover: hover)` on `.area.hint:hover`, with an opacity
  transition of `--motion-fast`. Text in `--text-faint`, plus in `--accent`. Its geometry matches
  NewTaskLine's row. `.area.fit` gets `container-type: size` and
  `@container (min-height: calc(16px + 1.45em))`.
- Acceptance tests to turn green: `list-inline-add.spec.ts` AC-13 (list: shows, hides, same box as
  the line's plus, none while filtering or while the line is open) and AC-14 (a week column hover and
  click; a month card with room; none on a card with "+N more").
- Human check (from the plan, at build end): hover in the installed app at real scale, light and dark
  (`make install`, then launch). This verifies the hint visually.
- Done when: green, and the installed app was checked.
- Depends on: 1

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 … AC-12 | 1 ✓ 13ca365 |
| AC-13, AC-14 | 2 ✓ 475e6c2 |
