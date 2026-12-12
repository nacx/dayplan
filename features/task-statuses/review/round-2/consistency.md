## Reviewer: consistency & duplication (CONS), round 2
## Scope checked
I read the round-2 diff (dac8f18..HEAD, 6 files) and `settled.md`. I compared the new `StatusMenu` keydown handling with `Popover` and `LinkPopover`. I grepped the `.check` CSS in `StatusMenu.svelte` and `TaskRow.svelte`. I did not re-run the checks.

## Findings
### CONS-1 [minor] Check-glyph CSS is now an acknowledged copy in two components
- Where: /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.svelte:150-190 and /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/TaskRow.svelte:868-920
- Rule: duplication check (two near-copies and no extraction). Only minor, because the copy is deliberate and the round adds a "change both together" comment on each side.
- Evidence: the `.check` rules for done, doing and the waiting trio (dashed border, glyph, `::after`) exist in both files. The comments say they must change together, so the risk of drift is known. The row's button keeps its own border because AC-17 reads it, and `StatusMenu`'s item checks are inert. That gives the two copies a real reason to differ, so this is not an existing abstraction that was missed.
- Fix: if a third consumer appears, or the glyph looks change again, pull the shared look into a `StatusCheck` component or a shared stylesheet keyed on `data-status`. Nothing is needed for this round.

The other round-2 changes are consistent with the codebase:
- `StatusMenu` now stops propagation of every key except Esc. `Popover` owns Esc, as in its existing keydown handler. `LinkPopover` stops propagation only for the keys it handles, because it has a text input and needs typing to pass through. The menu has no text input, so the different rule fits.
- The new e2e test follows the existing helpers and naming in `test/e2e/task-statuses.spec.ts`.
- The rest of the diff is comment re-wrapping only.

## Learnings candidates
- Consider a convention for modal overlays: while an overlay is open, no key but Esc reaches window-level handlers, and the overlay prevents only the keys it uses. `StatusMenu` now follows this and `LinkPopover` partly does. It is worth recording the pattern for the date popover that comes later.
