## Reviewer: consistency & duplication (CONS)
## Scope checked
I read the whole diff (ui/src/lib, tokens.css, docs/design.md, e2e fixtures and specs). I read conventions.md grep hits and the link-ui design.md reuse table. I grepped the codebase for `tasks.has`, the link SVG path, `seedComplete`, `seedPriority` and `row()` helpers, and the writes/rpc-counter helpers. I did not run a build or the tests.

## Findings
### CONS-1 [major] `known()` is copied into TaskList and CalendarGrid, and the older inline `store.tasks.has(...)` guards were left in place
- Where: /Users/nacx/src/git-worktrees/dayplan-link-ui/ui/src/lib/components/TaskList.svelte:237-240, /Users/nacx/src/git-worktrees/dayplan-link-ui/ui/src/lib/components/CalendarGrid.svelte:240-243 (also TaskList.svelte:263 and CalendarGrid.svelte:303)
- Rule: design.md reuse analysis row "Blank-title guard on row toggles: extract (pending duty)", which says a third copy of the guard must not appear. conventions.md "Do NOT imitate" carries the same pending duty. The criterion for a major is two or more near-copies where the design did not extract.
- Evidence: both views now define an identical `known(id)` (`return store.tasks.has(id)`), each with the same doc comment. `commit()` in both views still guards with `if (!store.tasks.has(task.id)) return;`, so there are four spellings of one check. `actions.ts:104` has a fifth inline `store.tasks.has`. The design promised an extraction, but the diff only duplicated a one-liner.
- Fix: put the check in one shared place. Either add a `has(id)` method to `TaskStore` (`ui/src/lib/stores/tasks.svelte.ts`) or add an exported helper next to `Linking`/`actions`. Use it from both views, and switch the existing `commit()` guards over to it. Document the guard once.

### CONS-2 [minor] Near-identical link-popover wiring in TaskList and CalendarGrid
- Where: TaskList.svelte:221-225, 438-454 and CalendarGrid.svelte:188-191, 199-202, 262-280
- Rule: duplication check (two near-copies).
- Evidence: each view repeats the `linkTask` derived, the `$effect.pre` that closes the popover when `linkTask` is gone, `openLink`, `linkFromRow` and the `<LinkPopover>` block. The anchor lookup differs (`getElementById` versus the `aria-selected` query), and so does the select step. `Linking` already pulled the state out, so what is left is thin and partly view-specific.
- Fix: no change needed now. If a third view (or a calendar variant) needs linking, extract the derive-and-close part into `Linking`, for example `linking.sync(selectedTask)`.

### CONS-3 [minor] e2e helpers copied between specs
- Where: /Users/nacx/src/git-worktrees/dayplan-link-ui/test/e2e/link-click.spec.ts:50, 279 and /Users/nacx/src/git-worktrees/dayplan-link-ui/test/e2e/calendar-views.spec.ts:54
- Rule: duplication check. The diff did move `seedLink` and `glyphs` into `fixtures.ts` for reuse, which is the right pattern.
- Evidence: `seedComplete` is defined identically in link-click.spec.ts and calendar-views.spec.ts, and `rpc(page, "CompleteTask", …)` is inlined in `calendar-drag.spec.ts:214` and `reorder-keyboard.spec.ts:226`. `row(page, title)` is defined identically in link-click.spec.ts and links.spec.ts (the latter via `rows`). The `writes()` counter in link-click.spec.ts:249 duplicates the local one in notes-glyph.spec.ts:49.
- Fix: move `seedComplete` (and `seedPriority`) into `fixtures.ts` next to `seedLink`. The `row` and `writes` helpers can follow when convenient.

## Learnings candidates
- The "pending duty" for a shared unknown-ID guard was met by a per-view `known()` copy, not by one shared implementation. Add to conventions.md: "Row-entry guards live in one place (the store or `actions`), not per view."
- The e2e fixtures convention should say where shared seed helpers go. `seedLink` and `glyphs` were moved to `fixtures.ts` in this diff, but `seedComplete` and `seedPriority` were not.
- Otherwise the diff follows the established patterns. It reuses `LinkPopover` and `Popover`, the `.quiet` and `.priority` hover and selected reveal, the done-row dimming, the glyph-button idiom, and the token layout in tokens.css (light and dark).
