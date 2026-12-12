## Reviewer: PRAC
## Scope checked
Round-2 diff 9d448a8..81b2c03 in /Users/nacx/src/git-worktrees/dayplan-swipe-navigation. Changed files: ui/src/lib/swipe.ts, ui/src/lib/swipe.test.ts, ui/src/lib/components/TaskList.svelte, test/e2e/swipe.spec.ts. I read them against the TypeScript stack's review checklist, settled.md, and the code they rely on (ViewState.neighbour/offset and dayName in ui/src/lib/view.svelte.ts, and the swipeable timer paths). I ran `make lint` in the worktree and it exited 0 with no violations. The unit, e2e and check results come from checks.md; I did not re-run them.

## Findings
No findings.

What I checked:
- **`#abandoned` in SwipeGesture** (ui/src/lib/swipe.ts:76-125). I traced every timer path:
  - A short swipe followed by a new gesture that is vertical or still pending: the old timer still fires, and idle() returns cancel, which settles the page.
  - A new gesture that starts tracking resets the timer, and idle() then cancels it as before.
  - A new gesture that commits (including a jump straight from pending to commit) clears both the timer and `#abandoned`, and calls `pager.go` with its own travel.
  - The flag can stay set after an earlier idle has already run, for example when a vertical gesture follows a short swipe that has already settled. This is harmless: idle() only runs from a timer armed by a "track", and at that point the result is cancel anyway, or the flag is legitimately set.
- **Peek empty message** (TaskList.svelte:120-123, 498-514). `view.offset + pager.peek` gives the right day offset in list mode, which is the only mode TaskList renders. The shared `empty` snippet keeps the live text and the peek text the same, including "No matches." while filtering, because peekTasks applies the same filter.
- **Tests.** The new unit tests cover the vertical and still-pending cases and the commit case, for both SwipeGesture and the swipeable attachment. The AC-11 e2e now checks the page after each swipe, which closes the known test gap recorded in settled.md.

## Learnings candidates
- none
