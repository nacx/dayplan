## Reviewer: architecture
## Scope checked
I reviewed the diff ca09ddf..HEAD (7 commits, 17 files) in /Users/nacx/src/git-worktrees/dayplan-link-ui against design.md, implementation-notes.md, settled.md, architecture.md, abstractions.md, conventions.md and the ADR list in docs/adr. I read the full source diff of linking.svelte.ts, Popover, LinkPopover, TaskRow, TaskList, CalendarGrid, DayCell, tokens.css, docs/design.md and fixtures.ts. I used `git grep` to compare the parallel branches `task-statuses` and `origin/reminders`, which touch the same views. I ran no build or test commands. checks.md reports lint, test, e2e and build all green.

Dependency rules, placement and contracts all hold:
- **Layers:** the change stays in the UI layer. Nothing changes in the core, store or proto.
- **`Linking` holder:** it sits in `ui/src/lib` as a rune holder, like `grace` and `pager`, and imports no store (conventions.md:62).
- **Popover:** it stays content-agnostic. `inside?` is a generic predicate, and only LinkPopover knows about the link toggle.
- **Peek and mount order:** the peek gets NOOP callbacks. The calendar popover mounts after `PageTrack`.
- **Tokens:** light and dark values are both present.
- **Match with design.md:** the code follows the contracts, including the method names, the prop signatures and the `LINK_TOGGLE`/`isLinkToggle` pair. The deviations in implementation-notes.md are sound: the `live` → `known` rename, the `linking` declaration order, and AC-15 being redefined by a user decision.

## Findings
### ARCH-1 [minor] A second mechanism for the "click the trigger again closes the popover" race, next to the brain's confirmed menu-host recipe
- Where: ui/src/lib/components/Popover.svelte:41-71, ui/src/lib/linking.svelte.ts:30-35, ui/src/lib/components/LinkPopover.svelte:170
- Rule: abstractions.md:122, `StatusMenu` "Row-anchored menu host recipe" (confirmed in the task-statuses learn of 2026-12-06): "a window-capture `pressedOn` guard registered before the menu mounts (so a second click on the trigger closes instead of reopening) ... Extract a shared controller when a third host appears".
- Evidence:
  - This branch handles the race with a stateless `inside?` predicate on Popover plus a `Linking` holder.
  - The `task-statuses` branch handles the same race in the same two views with view-local `pressedOn` state and `onpointerdowncapture` (task-statuses:ui/src/lib/components/TaskList.svelte:218,565,833 and CalendarGrid.svelte:149,310,669).
  - Once both merge, TaskList and CalendarGrid will each hold two row-anchored popover hosts that solve one problem in two different ways. Add the reminders popover and that is three row-anchored popovers per view, which is the brain's own trigger for extracting a shared controller.
  - settled.md approved "Popover inside?" for this feature, and it works on its own, so this is not a defect here. It is a divergence that only shows up across branches.
- Fix: no code change on this branch. When the second of these branches merges, pick one mechanism. `inside?` plus a holder is the stateless one the design argued for (design.md "Alternatives: closed by this press flag ... rejected"). Move the other host onto it, or extract the shared row-anchored popover controller that the recipe calls for. Record the choice in abstractions.md so the recipe and `Linking` don't both stand as canonical.

### ARCH-2 [minor] The unknown-ID guard duty is implemented a second time in parallel with the reminders branch
- Where: ui/src/lib/components/TaskList.svelte:234-240,255,443,507 and ui/src/lib/components/CalendarGrid.svelte:237-279
- Rule: conventions.md:126 "Do NOT imitate" row, which already says "**Resolved on branch reminders** (slice 8: TaskList/CalendarGrid guards; TaskRow guard dropped)".
- Evidence:
  - The reminders branch already guards the same entry points with inline `store.tasks.has(id)` (origin/reminders: CalendarGrid.svelte:260,266,287; TaskList.svelte:274,586).
  - This branch adds a `known(id)` helper to both views and removes the same TaskRow guard. design.md's reuse analysis treats this as a pending duty and doesn't mention that it was already resolved elsewhere.
  - The result is overlapping edits to the same functions on two branches, written in two styles: a `known()` helper here and inline checks there.
- Fix: at merge time, keep one form: `known()` in both views, or inline checks everywhere. Then drop the conventions.md:126 row, since both branches resolve it.

## Learnings candidates
- abstractions.md:121 `Popover` lists its props as `{ anchor, onclose, label, role?, restore?, children }`. That list should gain `inside?` ("a press the predicate claims isn't an outside press; used for an anchor's own toggle"). abstractions.md should also list `Linking` / `LINK_TOGGLE` / `isLinkToggle` (`ui/src/lib/linking.svelte.ts`) as the per-view holder for the link popover's state.
- When a feature takes on a "Do NOT imitate" duty or adds a cross-view recipe, the design phase should check the in-flight branches named in the brain (`branch: …` annotations) and reconcile with them. Two branches did the same duty here, and two branches invented different trigger-toggle mechanisms.
