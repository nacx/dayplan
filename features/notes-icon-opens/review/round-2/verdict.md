# Round 2 verdict: FIX
The round-1 fixes worked: FX-2 (the `notesSaved` duplication) is resolved and FX-1 now collapses the row. But the FX-1 branch I suggested in round 1 (`end("none"); onexpand();`) introduces a real bug, PRAC-1, which I confirmed in the code. Checks are green. The only e2e failure is the reorder-perf @perf budget, which settled.md already accepts as a pre-existing flake. Round 2 of 10, so there is room for a FIX round.

## Fix brief
### FX-1 (from PRAC-1) A glyph click after blanking the title of an expanded row re-selects the task it just deleted
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte`, notes glyph `onclick` (around lines 407-415), in the `else if (expanded) { end("none"); onexpand(); }` branch.
- **Problem (confirmed):** The scenario is an expanded row whose title is being edited down to a blank, then a click on the glyph.
  1. `end("none")` calls the parent's `commit`.
     - TaskList.svelte:170-177 and CalendarGrid.svelte:240-247 call `leave(id)`, which moves `view.selectedId` to the neighbour row.
     - `actions.commit` then deletes the task (actions.ts:93), and `commit` returns.
  2. `onexpand()` runs straight after. `expand(id)` sets `view.selectedId = id` again (TaskList.svelte:321; CalendarGrid.svelte:216 through `select`), so the selection now points at a task that no longer exists.

  Neither the disclosure nor the old `end("notes")` path has this problem: the parent's `commit` returns early on a blank title before it touches the selection or the expansion.
- **Expected outcome:**
  - On an expanded row whose title edit is blank, a glyph click deletes the task and leaves the selection on the neighbour that `leave` picked. Nothing may re-select the deleted ID.
  - With a non-blank title, the row still commits and collapses, as in round 1.
  - The collapsed-row path (`end("notes")`) and the `mousedown` `preventDefault` stay as they are.
  - Suggested approach: skip `onexpand()` when the draft is blank, e.g. `const blank = !draft.trim(); end("none"); if (!blank) onexpand();`. A `"collapse"` value for `then` that the parent handles after its blank-title early return is also fine. Either way, keep TaskList and CalendarGrid consistent.
  - Add a unit case in `ui/src/lib/components/TaskRow.test.ts`: `editing` and `expanded` both true, a blank draft, and a glyph click. Expect `oncommit("", "none")` (or the chosen `then`) once and `onexpand` not called, unless the parent-side approach is chosen and tested at the parent instead.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-2 | minor | `notesSaved` in fixtures.ts waits on every UpdateTask, not only notes saves | The name is imprecise but the behaviour is correct for its current callers. Optionally reword the doc comment while in the area. |
| SPEC-1 | minor | Drag-then-click suppression is not applied to the glyph | I checked: the `dragged` guard sits in the row's bubble-phase `click` (TaskRow.svelte:251-252), so `stopPropagation` on the glyph skips it. The existing disclosure and delete buttons have exactly the same pattern, so the glyph behaves "like the disclosure". Native HTML5 DnD also does not fire a click on drop, so in practice this is a latent consistency gap across all row buttons, not a regression from this feature. |
| CONS-2, CONS-3, TEST-1 | minor | Carried from round 1 | Unchanged reasons (see round-1 verdict). |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Re-review scope for next round
practices (PRAC-1), test (new unit case), consistency (always).

## Learnings candidates
- **TaskRow/parent callbacks:** when a row handler runs a commit followed by a parent toggle in the same tick, the commit may have deleted the task (blank title). Parent handlers like `expand(id)` and `select(id)` re-select the ID without checking that it still exists. Either guard in the row, or make `expand`/`select` ignore IDs that are not in the store. Worth a conventions note in the brain. (PRAC)
- **Approver self-lesson:** a fix brief's "suggested approach" must be checked against the parent's early-return paths (blank-title delete). The round-1 suggestion introduced this bug.
- **Row buttons and drag suppression:** buttons inside a row stop propagation, so they bypass the row's `dragged` click guard. If a drag-then-click problem is ever seen, fix it for all row buttons at once (e.g. a capture-phase guard on the row).

## Files
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.test.ts
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskList.svelte
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/CalendarGrid.svelte
