## Reviewer: correctness & best-practices (PRAC)
## Scope checked
Diff 9947ad3..HEAD (round 2). Files: TaskRow.svelte glyph onclick, TaskRow.test.ts, the e2e notesSaved move into fixtures.ts, and notes-glyph.spec.ts. I traced the glyph click into `end()`, `oncommit` and `onexpand` in TaskList.svelte (commit/expand/leave) and CalendarGrid.svelte (commit/expand/leave), and into `actions.commit` in ui/src/lib/actions.ts. I did not re-run lint or tests. round-2/checks.md shows `make lint`, `make test` and `make check` all exit 0, and the e2e run's only failure is the reorder-perf flake already in settled.md.

## Findings
### PRAC-1 [major] Glyph click on an expanded row with a blank title edit selects the task it just deleted
- Where: /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte:412-415
- Rule: Bugs first (reviewer brief). Project rule "A blank title deletes the task: the selection moves off it first" (TaskList.svelte:173, CalendarGrid.svelte:243).
- Evidence: The new branch runs `end("none"); onexpand();` with no conditions. Scenario:
  1. A task has notes and its row is expanded.
  2. The user clicks the title to edit it and deletes all the text.
  3. The user clicks the notes glyph. `mousedown` is prevented, so the title does not blur and the row is still there for the click.
  4. `end("none")` calls `commit` with a blank title. `leave(id)` moves `view.selectedId` to the neighbour row, and `actions.commit` deletes the task (actions.ts:93, `remove(task)`).
  5. `onexpand()` then runs in the same tick. It calls `expand(id)` (TaskList.svelte:319-323, CalendarGrid.svelte:215-218), which sets `view.selectedId = id` back to the deleted task's ID.

  Result: the selection points at a task that no longer exists, instead of the neighbour `leave` chose. Roving focus and j/k have no selected row to start from. The old `end("notes")` path avoided this because `commit` returns early on a blank title before it touches the selection or expansion. The disclosure avoids it too, because its click arrives after the blur has already removed the row.
- Fix: Only call `onexpand()` if the task survives the commit. One option is `const blank = !draft.trim(); end("none"); if (!blank) onexpand();`. A cleaner option is a `"collapse"` value for `then` that the parent's `commit` handles after its blank-title early return, by setting `expandedId = null` there. Add a unit test where the expanded row is edited to a blank title and the glyph is clicked: `onexpand` must not be called (or must have no effect).

### PRAC-2 [minor] `notesSaved` in fixtures.ts counts every UpdateTask, not just notes saves
- Where: /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/fixtures.ts:79-90
- Rule: Simplification / naming.
- Evidence: The helper is now shared, but it resolves on any UpdateTask. That includes title commits and priority changes, so the name overstates what it checks. Moving it into fixtures removed the copies, which is the right change. This finding is only about the name and doc comment for future callers.
- Fix: Rename it, for example to `updatesSettled`, or say in the doc comment that it waits for all UpdateTask requests.

## Learnings candidates
- When a row callback does two things in sequence (a commit, then a parent toggle), check the case where the commit deletes the task (blank title). Parent handlers such as `expand(id)` re-select the ID without checking that the task still exists. Worth a conventions note: `expand`/`select` handlers should ignore IDs that are no longer in the store.
