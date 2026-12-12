## Reviewer: consistency & duplication
## Scope checked
I read the diff b7ca2f4..HEAD (UI: ScrollRegion, dnd.ts scrollOnDrag/edgeSpeed, DayCell, TaskList, CalendarGrid, App, CommandBar; e2e helpers and specs). I grepped the UI for existing scroll, sticky, rAF and scrollIntoView code, and compared the new e2e helpers with the existing drag helpers in `calendar-drag.spec.ts`. I did not read the checks.md output.

## Findings
### CONS-1 [major] New e2e drag helpers copy dragTo's pointer and target math
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/calendar-drag.spec.ts:319-355 (`holdAtBottom`, `dropAt`), against `dragTo` at :52-73
- Rule: the duplication rule (two or more near-copies exist and nothing was extracted → extract). No convention or abstraction entry covers it.
- Evidence:
  - `dropAt` repeats `dragTo`'s Spot-to-(x, y) computation: `Math.min(44, …)`, `edge === "top" ? box.y + 4 : box.y + box.height - 4`, and `box.y + box.height - 12` for an empty area. It differs only in using `Math.min(44, box.width / 2)` for the empty-area x, where `dragTo` uses `box.width / 2`.
  - It also repeats the final "move, then one more pixel for WebKit's late move" step.
  - `holdAtBottom` repeats the press sequence: move to the row, `mouse.down`, a 4-step nudge, then a 12-step move.
  - The two copies can drift apart. The WebKit one-move-late workaround is the likeliest place.
- Fix:
  - In `calendar-drag.spec.ts`, extract `spotPoint(to: Spot): Promise<{x, y}>` and `pickUp(page, row)`.
  - Rebuild `dragTo` as `pickUp`, then the move to `spotPoint`, then the extra move.
  - Rebuild `dropAt` as the move to `spotPoint`, then the extra move and `mouse.up`.
  - Use `pickUp` in `holdAtBottom`.
  - The empty-area x differs between the two copies, so confirm the shared one does not change `dragTo`'s behaviour.

### CONS-2 [minor] `scrollTop`, `scrollTops` and `tops` are split between two files
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/calendar-views.spec.ts:162-185; /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/calendar.ts:107-122
- Evidence: `region`, `columnRegion` and `scrollTops` are exported from `calendar.ts`, which is the shared UI-contract helper file. The related `scrollTop` and `wheelDown` are local to `calendar-views.spec.ts`.
- Fix: no action needed unless another spec needs them. If one does, move them to `calendar.ts`.

The rest is consistent with the codebase:
- `ScrollRegion` is the one scroll primitive, and no existing abstraction covers it.
- `scrollOnDrag` follows the existing `Attachment` and `monitorForElements` pattern in `dnd.ts`.
- Using `scrollIntoView({block: "nearest"})` in `DayCell` matches `App.svelte` and `LinkPopover`.
- No "Do NOT imitate" pattern was copied.

## Learnings candidates
- conventions.md:52 (Svelte 5 gotchas) says "The document scroll survives an `{#if}` view swap … reset after both". After this change the document never scrolls. Only `[data-region]` elements scroll, and App's `top()` resets them via `REGION`. The gotcha should be updated, and the "scroll regions, not the document" layout should be added as a convention. Specifically: a window-high flex column in `main`, a `ScrollRegion` per scrolling part, `fill` for week columns, and `scrollOnDrag` because WebKit's native drag doesn't auto-scroll inner overflow.
- The abstractions catalogue should list `ScrollRegion`, `REGION` and `scrollOnDrag`/`edgeSpeed`.
- The e2e helpers `region`, `columnRegion`, `scrollTops` and `hints` in `calendar.ts` should also be listed.
