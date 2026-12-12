## Reviewer: correctness & best-practices (PRAC)
## Scope checked
Round-2 diff e55ab9b..HEAD (eae4df3, the round-1 fix commit): core `generate`/`checkSeries`, `domain.Series.Next`/`LastDay`, `Task.Occurrence`, UI `TaskStore.mayRepeat`/`ruleOf`/`inSeries` and the nest/move predictions, `tree.ts` `pinned`, TaskList/DayCell/CalendarGrid/TaskRow repeat wiring, RepeatPopover `digits`, the token CSS, and the acceptance harness and e2e helpers. For context I read the surrounding `apply`/`CompleteTask`/`StopRecurrence` code, ADR 0022, and round-1 practices.md and verdict.md. I ran `make lint` in the worktree: exit 0, no violations, tree left clean. The other check results come from checks.md (make test, gen and check are green; the only e2e failure is the known perf flake, which also fails on main).

The round-1 fixes I checked hold up:
- When no cadence day is left before LastDay, the completion still succeeds and nothing is generated. An invalid rule also no longer reaches `RankBetween` on a zero day.
- `checkSeries` now rejects an open occurrence whose task has a different series ID, and the test covers undo after the other client's undo.
- Subtask copies no longer carry a series ID.
- `mayRepeatIn` matches core SetRecurrence: top-level, and not done unless its series is active.
- The UI nest/move predictions use the same `inSeries` test as core `checkSeries`.
- The non-digit write-back in `digits` behaves as its test expects.

## Findings
### PRAC-1 [major] A nested former member of a series that comes back blocks every change to its parent, including completing it
- Where: /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go:318-321 (first loop of `checkSeries`). This code is older than this diff range.
- Rule: settled.md [design] "Any task of an active series ... can't **become** a subtask"; ADR 0022 Consequences (docs/adr/0022-recurring-series.md:77-80) accepts that "a former member nested while its series was stopped stays nested if another client's undo brings the series back". Checklist: wrong edge-case behavior.
- Evidence: The loop fails any step whose `after` contains a subtask whose series is active. It does not check whether the task was already a subtask before the step. `apply` first widens a command step with the subtasks it carries along (`s.tree`, planner.go:850), so a step that touches the parent also includes the nested member. Concrete scenario:
  1. Series S is daily, with old occurrence X.
  2. Client 1 stops S and drags X under task P.
  3. Client 2 had stopped S earlier (or client 1 undoes its own stop): the undo restores only the series row, and the stop step contains no tasks, so `checkSeries` never looks at X.
  4. The user now completes P. The cascade puts X into `st.after` with ParentID=P and SeriesID=S (active), so CompleteTask fails with FAILED_PRECONDITION "task X of a repeating series can't be a subtask". Moving P to another day fails the same way.
  5. So do renaming X, completing X, and reordering X among its siblings (the UI move prediction at tasks.svelte.ts:1005 also predicts nothing there). Only deleting X, or unnesting it, gets the user out, and nothing in the UI hints at that (seriesOf hides the label on a subtask).
  
  The ADR's reason covers "stays nested". It does not cover "its parent and the subtask become unchangeable".
- Fix: Make the first loop fail only when the step makes the task a subtask of an active series, i.e. `before` is nil, top-level, in another series, or its series was inactive before. That keeps blocking nest, move-with-parent and undo/redo across another client's change, and lets edits pass on a task that was already nested. Mirror the same condition in the UI `move` prediction: block only when `op.parent` changes `t.parentId`, not whenever `next.parentId` is set. Add a core test for the scenario above: stop, nest the former member, undo the stop from another client, then complete the parent.

### PRAC-2 [minor] Drag offers re-parenting a nested former member that core then rejects
- Where: /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/ui/src/lib/components/TaskList.svelte:367-370 (`pinned`)
- Rule: Checklist item: the UI predicts what the core does (settled [design]: the UI mirrors core rules).
- Evidence: `pinned` asks `store.seriesOf(t)`, which returns undefined for any subtask (tasks.svelte.ts:627). So a nested former member whose series is active again counts as not pinned, and `mayNest` accepts dropping it under another parent. The `move` prediction then returns NONE because `inSeries` ignores parentId, and core rejects the move, so the drop target lights up and the drop does nothing (or shows a rollback/error). This is the same rare state as PRAC-1. If PRAC-1 is fixed by allowing edits but still blocking re-parenting, `pinned` should use `inSeries` semantics (series ID present and active, whatever the parent) instead of `seriesOf`.
- Fix: In `pinned`, test `!!t?.seriesId && store.series.has(t.seriesId)` (or expose the `inSeries` helper), so the drag affordance matches the prediction and core.

### PRAC-3 [minor] `generate` doc comment line far exceeds the file's comment width
- Where: /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go:205
- Rule: Local style. The surrounding comments wrap at about 100 columns; gofmt doesn't rewrap them.
- Evidence: The edited line "are. Any other task, or a series with no cadence day left by domain.LastDay, leaves st as it is. Undo and Redo never call it: ..." runs to about 150 columns.
- Fix: Rewrap the paragraph.

## Learnings candidates
- A core guard that is meant to stop a task from *becoming* something (here, a subtask of an active series) should compare `before` with `after`, not test `after` alone. `apply` widens command steps with carried subtasks, so an after-only check also blocks unrelated edits to tasks that were already in that state. Worth adding to learnings.md next to the subtask tree rules.
