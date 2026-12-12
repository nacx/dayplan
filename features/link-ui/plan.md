# Plan: Link tasks by click and color the link glyphs
Branch: link-ui · Worktree: /Users/nacx/src/git-worktrees/dayplan-link-ui

Green for every slice (project.md → Toolchain), run in the worktree:
- **Once per fresh worktree:** `make ui-build`.
- **Every slice:** `make lint`, `make test`, `E2E_PORT=<free port> make test-e2e`, then `make check`
  (a clean tree).
- Lint includes svelte-check `--fail-on-warnings` and prettier.
- E2E specs for ACs not yet built may fail, but they must compile and be listed as expected-failing.
- All ACs are UI ACs, so their tests are e2e. `test/acceptance/link-ui/README.md` lists them (no Go
  acceptance tests, as with notes-icon-opens).

## Slice 0 — Contracts
- ACs: none
- Goal: the types and props from design.md "Interfaces & contracts", with no behavior. The
  test writer can then write `test/e2e/link-click.spec.ts` against them.
- Files:
  - **Create `ui/src/lib/linking.svelte.ts`** with `LinkTarget`, `Linking` (`current`, `open`, `toggle`,
    `close`), `LINK_TOGGLE` and `isLinkToggle`.
    - The `Linking` methods and `isLinkToggle` throw `new Error("not implemented")`.
    - `current` starts as `null`.
  - **Modify `ui/src/lib/components/TaskRow.svelte`:** add the required prop
    `onlink: (anchor: HTMLElement) => void`, not used yet. Update `TaskRow.test.ts`'s prop objects
    to pass it.
  - **Modify `ui/src/lib/components/DayCell.svelte`:** add the prop `onlink: (id, anchor) => void`, and
    forward it to TaskRow as `(el) => onlink(task.id, el)`.
  - **Modify `ui/src/lib/components/TaskList.svelte` and `CalendarGrid.svelte`:** pass `NOOP` for
    `onlink`. In CalendarGrid that covers both the live and the peek DayCells.
  - **Modify `ui/src/lib/components/Popover.svelte`:** add the optional prop
    `inside?: (target: Node) => boolean`, accepted but not used yet.
  - **Modify `test/e2e/fixtures.ts` and `test/e2e/links.spec.ts`:** move `seedLink` and the `glyphs()`
    helper into fixtures unchanged (still `img`). links.spec imports them.
  - **Create `test/acceptance/link-ui/README.md`:** every AC (ID, name, Given/When/Then), each tested
    in e2e `test/e2e/link-click.spec.ts`. AC-11 is tested by the existing `links.spec.ts`.
- Done when: the green commands pass, and the existing suites are unchanged and green.

## Slice E1 — Extract Linking and the unknown-ID guard
- ACs: none (no behavior change)
- Goal:
  - Implement `Linking` and `isLinkToggle`, with unit tests.
  - Migrate TaskList's inline `linking` `$state` onto `new Linking()`.
  - Do the conventions.md "Do NOT imitate" duty: the ID-based row entry points ignore IDs that are no
    longer in `store.tasks`.
    - TaskList: `expand`, `edit`, `openLink`.
    - CalendarGrid: `select`, `expand`, `edit`.
    - Then remove TaskRow's notes-glyph blank-title guard (`const blank = …; end("none"); if (!blank) onexpand();`
      becomes `end("none"); onexpand();`).
- Files:
  - `ui/src/lib/linking.svelte.ts`
  - Create `ui/src/lib/linking.test.ts`, table-driven:
    - `open` sets current; `toggle` on the open id closes; `toggle` on another id moves; `close` clears.
    - `isLinkToggle` is true for an element with `LINK_TOGGLE` inside the anchor, and for the glyph's
      SVG child. It is false for the anchor's title, a toggle in another row, and a non-Element node.
  - `TaskList.svelte`: `linking.current` is used in `linkTask`, in the offset effect and in the close
    effect.
  - `CalendarGrid.svelte`
  - `TaskRow.svelte`
- Existing call sites migrated: TaskList `linking` (state, `linkTask`, the offset effect, the close
  effect, `openLink`, the LinkPopover `onclose`).
- Unit tests to add: `linking.test.ts`.
- Done when: the green commands pass. `links.spec.ts`, `notes-glyph.spec.ts` (including its
  blank-title case) and `calendar-views.spec.ts` stay green with no change.
- Depends on: 0

## Slice 1 — Colored link glyph button
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-17
- Goal: the link glyph becomes the single `<button>` described in design.md, in all three states.
  - It carries `LINK_TOGGLE`, `aria-label` = `linkName`, and `title` = "<name> · link (l)".
  - It has no `aria-expanded` and no `aria-haspopup`.
  - It has the `.quiet` none state, and the `mousedown` `preventDefault` while editing.
  - Its click calls `stopPropagation`, ends the edit if one is open, and calls `onlink(row)`. The views
    still pass NOOP.
  - Colors come from the new `--link-blocked` and `--link-linked` tokens, in light and dark. The hit
    area joins the `.quiet, .priority, .notes-glyph` rule, and done rows dim the SVG to 0.5.
  - The `.glyph.blocked` muted rule is removed.
  - Update the `docs/design.md` Glyphs bullet: link glyphs are colored, rose for blocked and blue for
    linked, and the glyph opens the link popover.
- Files:
  - `ui/src/styles/tokens.css`
  - `ui/src/lib/components/TaskRow.svelte`
  - `ui/src/lib/components/TaskRow.test.ts`
  - `test/e2e/fixtures.ts`: the `glyphs()` locators change `img` → `button`. Names keep "Blocked" and
    "Linked".
  - `docs/design.md`
- Reuse: the row glyph button idiom, `.quiet`, the `.row.done .priority` dimming pattern, and the
  `blockedTip` name.
- Unit tests to add, in `TaskRow.test.ts`:
  - The three states render one button with the right name.
  - Blocked wins over linked.
  - Each state has a different SVG.
  - The click calls `onlink` with the row `<li>` and doesn't call `onselect`/`onexpand`.
- Acceptance tests to turn green: AC-1, AC-2, AC-3, AC-4, AC-5 and AC-17 in `link-click.spec.ts`.
  `links.spec.ts` stays green through the fixtures change.
- Done when: the green commands pass.
- Depends on: E1

## Slice 2 — Click to link in the day list
- ACs: AC-6, AC-7, AC-8, AC-9, AC-10, AC-11
- Goal:
  - Popover uses `inside` in its outside-press check.
  - LinkPopover passes `inside={(t) => isLinkToggle(t, anchor)}`.
  - TaskList adds `linkFromRow(id, el)`: ignore an unknown id, `closeBelow()`, select, then
    `linking.toggle(id, el)`. It wires `onlink={isLive ? (el) => linkFromRow(task.id, el) : NOOP}`.
  - Clicking the glyph while editing the same row commits the edit and opens the popover. A blank
    title deletes the task and nothing opens.
  - Clicking the glyph while editing another row ends that edit like any row click, then opens.
- Files:
  - `ui/src/lib/components/Popover.svelte` and `Popover.test.ts` (a press where `inside` is true
    doesn't close, other outside presses still do)
  - `ui/src/lib/components/LinkPopover.svelte`
  - `ui/src/lib/components/TaskList.svelte`
- Reuse: `Linking`, `isLinkToggle`, `LinkPopover`, `Popover`.
- Unit tests to add: `Popover.test.ts` (`inside`), and the `LinkPopover.test.ts` case where a press on
  the anchor's glyph keeps it open.
- Acceptance tests to turn green: AC-6, AC-7, AC-8, AC-9 and AC-10. AC-11 means `links.spec.ts`
  stays green.
- Done when: the green commands pass.
- Depends on: 1
- Risk: the riskiest slice. It covers the pointerdown capture vs click race (AC-9), the editing-row
  click (glyph shift, blank title) and focus return on Esc.

## Slice 3 — Linking in the week and month views
- ACs: AC-12, AC-13, AC-14, AC-15, AC-16
- Goal: CalendarGrid gains everything the day list has:
  - `const linking = new Linking()`.
  - `linkTask` (`selectedTask?.id === linking.current?.id`) and the close effect.
  - `linking.close()` in the `shownPeriod` effect.
  - `l` in `keydown` (plain `l`; `L` stays the view key). The anchor is
    `live.querySelector('li[aria-selected="true"]')`, and nothing happens when there is none.
  - `linkFromRow(day, id, el)`: ignore an unknown id, `select(day, id)`, then `linking.toggle`. The
    live DayCells get it, the peek keeps NOOP.
  - `<LinkPopover … day={view.focused}>` rendered after `<PageTrack>`.
  - `{ keys: ["l"], label: "link" }` in the hints, after `p` priority.
- Update the `docs/design.md` Keys section: `l` moves from "The list also has" into the shared
  row-key table.
- Files:
  - `ui/src/lib/components/CalendarGrid.svelte`
  - `ui/src/lib/components/DayCell.svelte` (only if wiring changes beyond slice 0)
  - `docs/design.md`
- Reuse: `Linking`, `LinkPopover`, the TaskList pattern from slice 2.
- Unit tests to add: none (CalendarGrid has no component tests. The e2e tests cover it).
- Acceptance tests to turn green: AC-12 (week and month, including an echo row of a carried-over task
  as the anchor), AC-13, AC-14, AC-15 and AC-16.
- Done when:
  - The green commands pass.
  - The `@perf` list and calendar specs (`reorder-perf`, `calendar-perf`, `swipe-perf`) run once on a
    quiet machine and stay within budget (the design's quiet-glyph mount-cost risk). Record the
    numbers in the slice report.
  - A **human step:** click the link glyph in the real app (list and week), with this worktree's
    bundle (learnings: real-app clicks can't be automated).
- Depends on: 2

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 1 ✓ (fb740f6) |
| AC-2 | 1 ✓ (fb740f6) |
| AC-3 | 1 ✓ (fb740f6) |
| AC-4 | 1 ✓ (fb740f6) |
| AC-5 | 1 ✓ (fb740f6) |
| AC-6 | 2 ✓ (33f29a1) |
| AC-7 | 2 ✓ (33f29a1) |
| AC-8 | 2 ✓ (33f29a1) |
| AC-9 | 2 ✓ (33f29a1) |
| AC-10 | 2 ✓ (33f29a1) |
| AC-11 | 0 (existing behavior; must stay green throughout) |
| AC-12 | 3 ✓ (98ca091) |
| AC-13 | 3 ✓ (98ca091) |
| AC-14 | 3 ✓ (98ca091) |
| AC-15 | 3 ✓ (98ca091) |
| AC-16 | 3 ✓ (98ca091) |
| AC-17 | 1 ✓ (fb740f6) |
