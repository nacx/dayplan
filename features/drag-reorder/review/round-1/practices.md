## Reviewer: correctness & best-practices (PRAC)
## Scope checked
I reviewed the diff bfa446f..HEAD (e13839d). On the Go side that was core MoveTask, undo coalescing, domain.MoveTo, the connect adapter and the proto. On the UI side it was order.ts, dnd.ts, flip.ts, motion.ts, the TaskStore move/UndoMirror changes, TaskList.svelte and TaskRow.svelte. I checked them against conventions.md, settled.md and the go, typescript and protobuf review checklists. I ran `go vet ./internal/...` and it exited 0. For `make lint` I relied on round-1 checks.md (exit 0); I did not re-run it.

## Findings
### PRAC-1 [blocking] Reordering inside a carried-over block fails when that day has tasks the view doesn't show
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/order.ts:86-93 (and :95-100, :106); the source is `TaskStore.dayOrder` at /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/stores/tasks.svelte.ts:160-170 together with `inDay` (:775).
- Rule: spec "Within the carried-over block" / AC-6, the "Hidden rows" rule (AC-18), and the core contract that neighbours must be adjacent in the target day's full order (internal/core/planner.go `siblings(day, "", old.ID)`).
- Evidence: `planMove` takes the neighbours from `group = rest.filter(t => groupOf(t) === day)`, where `rest` is `store.dayOrder(viewDay, today)`. For an earlier day X, that order only has X's unfinished tasks and X's tasks completed today (`inDay`). Tasks of X completed on X (or on any other day before today) are left out. The core checks adjacency against every top-level task of X. The same gap breaks the no-op check (:99) and the predicted rank (:106).
  - Example: yesterday has X1 (rank "V", open), X2 ("c", open), Y ("l", completed yesterday) and X3 ("s", open). Today's view shows X1, X2, X3 as carried over. The user drags X1 between X2 and X3, or presses Alt+Down twice.
  - planMove sends after=X2, before=X3. The core's yesterday order without X1 is X2, Y, X3, so X2 and X3 are not adjacent and the core returns FAILED_PRECONDITION.
  - The UI then rolls the move back and shows "Couldn't save — change reverted".
  - The failure is permanent, so this is not a stale-neighbour case that a refresh fixes. It happens whenever an earlier day had work completed on that day between the carried tasks, which is the normal way tasks get carried over.
  - The same applies to a later-day block, such as a task of a later day completed today: its day's other tasks are missing too.
  - The order.test.ts cases only cover done tasks completed on the viewed day, so this case isn't tested.
- Fix: when the target day is not the viewed day, compute the neighbours (and the no-op check and the rank) from that day's full top-level order. For example, give planMove an `orderOf(dayKey)` that comes from a new store method returning every loaded top-level task with `t.day === X`. The ±42-day snapshot range (`RANGE_DAYS`) already holds them. Keep `after` as the visible row the task was dropped below, and take `before` as the next task in X's full order, as you already do for hidden rows today. Add an order.test/store test, and ideally an acceptance or e2e test, with a task completed on the earlier day sitting between two carried tasks.

### PRAC-2 [minor] Non-null assertion on the task's day in planMove
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/order.ts:103 (`task.day!`)
- Rule: typescript checklist, "no `any`/non-null `!`/`as` casts to silence errors".
- Evidence: if `task.day` is unset, `groupOf(task)` is `""`. The code then reaches `day: task.day!` and the store sends a request with no day, which the core reads as "current day". Nothing crashes today, but the assertion hides that case.
- Fix: return null at the top of planMove when `!task.day`, then use `task.day` without `!`.

## Learnings candidates
- Brain gap: tasks from an earlier day shown as carried over are a partial view of that day, because tasks completed on that day are not in today's view. Any UI logic that reasons about another day's order (neighbours, ranks, no-ops) must read that day's full order from the store, not the viewed day's projection. This could go under "Prediction mirrors" or near the `inDay` ↔ `Task.InRange` note in conventions.md.
- For the subtasks feature (#8): `Service.MoveTask` changes only the parent's Day. Subtasks are filtered by `t.Day == day && t.ParentID == parent`, so once subtasks exist, moving a parent to another day (for example adopting a carried task) would leave its subtasks on the old day. No subtasks can be created through the API yet, so this is not a finding now.
