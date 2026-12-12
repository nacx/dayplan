## Reviewer: correctness & best-practices (PRAC)
## Scope checked
I read the whole diff ca09ddf..HEAD (proto, connectapi, core, domain, sqlite store, acceptance harness and tests, UI store/actions/status, StatusMenu, Popover, TaskRow, TaskList, CalendarGrid, DayCell) against the brain conventions, settled.md and the go stack checklist. I ran `make lint` in the worktree: exit 0, no new violations, and the tree is still clean.

## Findings
### PRAC-1 [blocking] The status menu lets every key it doesn't handle reach the window handlers, so row keys act on the task behind the open menu
- Where: /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.svelte:74-87. The tests make this behaviour official: /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.test.ts:139-144 ("leaves other keys alone").
- Rule: conventions.md › TypeScript › "Popover keys" (confirmed, reminders learn 2026-12-06). The window key handlers skip only text fields. A popover whose focus sits on a non-text element must stop key propagation itself, "or `x`, ⌘⌫ etc. act on the row behind".
- Evidence: focus inside the menu is on a `div role="menuitemradio"`, which is not a text field. `keydown` returns early on `metaKey/ctrlKey/altKey` and on every key it doesn't handle, without calling `stopPropagation`. TaskList's window `keydown` (TaskList.svelte:632-) only bails on `defaultPrevented`, `isComposing` or `isTextField`. Concrete failures while the menu is open on task T:
  - ⌘⌫ deletes T (TaskList.svelte:636-641; CalendarGrid has the same path).
  - `x` or Space completes or cycles T while the menu stays open. Its tick then jumps to the new status.
  - `p` changes T's priority.
  - `l` opens the link popover on top of the status menu, so two popovers are open.
  - `n` or `/` moves focus to the command bar and leaves the menu open with no focus inside it.
  - Shift+S re-runs openStatus.
  settled.md doesn't cover this. The design only lists the keys the menu handles, and it predates neither this convention nor contradicts it.
- Fix: in `keydown`, stop propagation for every key except Escape. Escape must still bubble to Popover's root handler, which is an ancestor of `.items`. preventDefault only the keys the menu uses. For example, after the handled-key branch, call `if (e.key !== "Escape") e.stopPropagation()` for all other keys, modified ones included. Then change the "leaves other keys alone" test to assert that `j`, `x` and Meta+Backspace don't reach the window.

### PRAC-2 [minor] Redundant client validation in Service.SetPhase
- Where: /Users/nacx/src/git-worktrees/dayplan-task-statuses/internal/core/planner.go:357-359
- Rule: Simplification (reviewer brief, item 5).
- Evidence: `SetPhase` calls `validClient(cmd.Client)` and then hands off to `setPhase`, which calls `validClient(client)` again (planner.go:373). StartTask and StopTask rely on the helper's check alone. Behaviour is unchanged either way.
- Fix: drop the first `validClient` call in `SetPhase` and keep only the `Phase.Valid()` check before `setPhase`. The optional alternative is to leave it as is; the duplicate costs nothing.

### PRAC-3 [minor] New header-comment lines are over the 100-column width
- Where: /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/Popover.svelte:20 (159 cols) and :36 (103); /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/TaskRow.svelte:19 (117) and :23 (122); /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/TaskList.svelte:25 (118)
- Rule: conventions.md › TypeScript › Tooling (prettier, print width 100).
- Evidence: prettier doesn't reflow HTML comments, so lint passes. The surrounding prose in each file is wrapped at 100 and these edited lines weren't re-wrapped.
- Fix: re-wrap those comment paragraphs at 100 columns.

## Learnings candidates
- The "Popover keys" convention could say how to apply it when the popover root is the Escape handler: a child menu should stop propagation of everything except Escape. A design that lists only the keys a menu handles reads as "everything else passes through", and that is how PRAC-1 got past the design gate. It would also help if the design checklist named this convention for any new non-text-focus popover.
