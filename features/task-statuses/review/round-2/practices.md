## Reviewer: correctness & best-practices (PRAC)
## Scope checked
I read the round-2 diff dac8f18..579e2bf against settled.md, the round-1 PRAC findings and verdict, and conventions.md "Popover keys". The diff covers StatusMenu.svelte and its test, Popover.svelte, TaskRow.svelte, TaskList.svelte and test/e2e/task-statuses.spec.ts. For context I also read Popover's Escape handler (Popover.svelte:92-97) and App.svelte's window keydown. I ran `make lint` in the worktree: exit 0, and the tree is still clean. I checked the added lines for width: none is over 100 characters. StatusMenu.svelte:21 shows 102 when counted in bytes, but it is 96 characters because of the multibyte arrows.

## Findings
None.

FX-1 / PRAC-1 is fixed correctly in /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.svelte:77-92:
- **Escape still closes the menu.** The handler returns before calling `stopPropagation`, so Escape bubbles up to Popover's root handler. That handler calls preventDefault, stops propagation and closes the menu, so Escape doesn't reach TaskList's step-back either.
- **Every other key stops at `.items`.** That includes modified keys, because the metaKey/ctrlKey/altKey and isComposing early return now comes after `stopPropagation`.
- **Both hosts are covered.** All view handlers (App, TaskList, CalendarGrid) listen on window in the bubble phase, and none of them uses keydown capture.
- **`preventDefault` is limited to the keys the menu uses** (1–6, arrows, Home, End, Enter, Tab), and the unit tests assert this (`defaultPrevented` false for j, x, Space, Shift+S, ⌘⌫, ⌘Z, ⌘1).
- **⌘Z and the App-level view keys are blocked while the menu is open.** The verdict allows this.
- **E2E coverage:** a new test checks that ⌘⌫, `x` and `p` with the menu open in the day list leave the task untouched. The week-view test now presses ⌘⌫ before choosing.

The round-1 PRAC-3 width issue is also fixed: the comment paragraphs are re-wrapped at 100 columns.

## Learnings candidates
- none new. The round-1 candidate still stands: add to conventions.md "Popover keys" that a child menu under a Popover root that owns Escape stops propagation of every key except Escape, modified keys included. The fix in StatusMenu.svelte:78-81 is a good reference implementation to cite.
