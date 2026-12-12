## Reviewer: correctness & best-practices
## Scope checked
Diff 56790b0..HEAD (round 3): /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte, TaskRow.test.ts and /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/fixtures.ts. I traced the glyph click handler through `end()` into the parent `commit` handlers in TaskList.svelte (lines 170-198) and CalendarGrid.svelte (lines 240-261), and checked the change against the typescript stack review checklist and settled.md. I did not re-run lint or tests myself. Round-3 checks.md records `make lint`, `make test` and `make check` at HEAD 8fb4819, all with exit 0.

## Findings
### PRAC-1 [minor] The child repeats the parent's "blank title deletes" rule
- Where: /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte:415-417
- Rule: Simplification / single source of truth (correctness checklist item 5)
- Evidence: `const blank = !draft.trim(); end("none"); if (!blank) onexpand();` copies the deletion rule that already exists in TaskList.svelte:174 and CalendarGrid.svelte:244 (`const blank = !title.trim(); if (blank) leave(task.id); ... if (blank) return;`). The fix is correct today. I traced the expanded+blank case (no toggle, selection stays where `leave` moved it) and the collapsed+blank case (`end("notes")`, which the parent stops early). But if the parent's deletion rule changes, for example to trim differently or to stop deleting on blank, TaskRow will quietly disagree with it. I found no failure in the current code, so this is minor.
- Fix (optional): have the parent own the decision. Either add a `then` value such as `"collapse"` that the parent handles after its blank check, or make the parents' `onexpand` ignore a task that `store.tasks` no longer has or that isn't selected. Then the glyph can call `end("none"); onexpand();` with no copied rule.

No other findings. Other points I checked:
- `ended` re-entry: `end()` does nothing on a second call, but the `editing` branch can only run before the commit, because the parent clears `editingId` first. So `onexpand` can't fire twice.
- The new unit test uses role and label queries and checks both the `oncommit` arguments and that `onexpand` is not called. That matches the checklist.
- The e2e fixture change only edits a doc comment.

## Learnings candidates
- none
