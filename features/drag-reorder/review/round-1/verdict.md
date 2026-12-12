# Round 1 verdict: ESCALATE
All checks are green. I confirmed one real functional bug in the code myself (PRAC-1): reordering inside a carried-over block fails permanently when that earlier day also has tasks completed on it, and that is the normal case. I also confirmed a convention violation (ARCH-1/CONS-1) and an ADR number collision (ARCH-2). Fixing those two properly needs origin/main in the branch: dock-badge's helpers and ADR 0016 only exist there, and main also changes `test/acceptance/harness/harness.go`. Bringing main in is the human's call, so I'm escalating on that one question. Nothing is wrong with the design or the spec. Once the human answers, go straight back to the build phase with the fix brief below. No earlier phase needs revisiting.

## Fix brief

### FX-1 (from PRAC-1, PRAC-2) Moves within another day's block must use that day's full order
- **Where:** `ui/src/lib/order.ts` `planMove` (neighbour selection at lines ~86-93, the no-op check at ~95-100, the rank and `task.day!` at ~102-106). The input is `TaskStore.dayOrder` in `ui/src/lib/stores/tasks.svelte.ts:160-170` together with `inDay` at :775. The caller is in `TaskList.svelte` (drop and keyboard move).
- **Problem (verified):** `planMove` takes its neighbours from `store.dayOrder(viewDay, today)`. For an earlier day X, that list holds only X's unfinished tasks and X's tasks completed today. `inDay` drops X's tasks completed on X or on any other earlier day. The core's `siblings(day, "", id)` (`internal/core/planner.go:562`) checks adjacency against every top-level task with `Day == X`.
  - **Example:** yesterday's order is X1, X2, Y (completed yesterday), X3. The user drags X1 between X2 and X3, or presses Alt+Down twice. The UI sends after=X2, before=X3. The core sees X2, Y, X3, so the two neighbours are not adjacent and it returns FAILED_PRECONDITION. The UI rolls back and shows "Couldn't save". This happens every time.
  - **Same flaw elsewhere:** `at = "first"`/`"last"` within such a group (`group[0]` and `group.at(-1)` aren't the day's true ends), the no-op check, and the predicted rank. A later-day task completed today has the same problem.
- **Expected outcome:**
  - When the target day differs from the viewed day, `after`/`before`, the no-op check and the predicted rank come from that day's full top-level order: every loaded top-level task with `day === X`, done or not, sorted the way `compareTasks` sorts.
  - Keep `after` as the visible row the task was dropped below. `before` is the next task in X's full order, the same way hidden rows are handled today. Within-block reorders and Alt+Arrow then succeed against the real core.
  - The viewed day's own section works as it does now.
  - Carried-over tasks can come from days older than the loaded ±42-day range, and those days' completed tasks are not loaded. Make sure that case either works (for example, load that day before planning) or fails the way a stale view does. Record the choice in implementation-notes.
  - Also return null at the top of `planMove` when the task has no day, and drop the `task.day!` non-null assertion (PRAC-2).
  - **Tests:** add an `order.test.ts` case, plus a store-level case if the new order source lives in the store, with a task completed on the earlier day between two carried tasks. Add an e2e in `test/e2e/reorder-keyboard.spec.ts` (fake-clock setup) that reorders within such a block and checks the order after a reload.

### FX-2 (from ARCH-1, CONS-1) Move the shared acceptance helpers into the harness (needs main merged first)
- **Where:** `test/acceptance/drag-reorder/helpers_test.go`, `test/acceptance/today-list/helpers_test.go`, `test/acceptance/dock-badge/helpers_test.go` (only on main), `test/acceptance/harness/harness.go`.
- **Problem (verified):** conventions.md, Testing, "Shared acceptance helpers" says the next feature that needs these helpers moves them into the harness and migrates both existing copies. This feature added a third private copy instead: `dayOffset`, `add`, `complete`, `remove`, `undo`, `redo`, `snapshot`/`today`/`snapshotRange`, `watch`/`watcher` and `upserted`, with near-identical signatures to today-list's.
- **Expected outcome:**
  - The shared helpers are exported from `test/acceptance/harness` and take a client, on top of main's version of harness.go (`SettableClock`, `NewClientWith`).
  - drag-reorder, today-list and dock-badge all use them.
  - Feature folders keep only feature-specific helpers: `moveReq`/`move`/`wantOrder`/`addTasks` here, `pendingCount`/`watchCount` in dock-badge.
  - This is a mechanical refactor: no assertion in any acceptance test changes or weakens.
  - Update the conventions note afterwards: the copies are gone.

### FX-3 (from ARCH-2) Renumber this feature's ADR to 0017 (after main is merged)
- **Where:** `docs/adr/0016-explicit-neighbour-moves.md` and the references to it: `docs/adr/0007-pragmatic-dnd.md:4`, `ui/src/lib/order.ts:17` and :45, and any other `ADR 0016` mentions in this diff's code and comments (grep for them). Also the factory files `design.md` and `settled.md`.
- **Problem (verified):** main already has `docs/adr/0016-pending-count-and-background-lifetime.md`, and the brain uses "ADR 0016" for the dock-badge decision.
- **Expected outcome:** the file is `docs/adr/0017-explicit-neighbour-moves.md`. Every reference to the drag-reorder decision says 0017, and nothing that means the dock-badge ADR is touched.

### FX-4 (from API-1) Document the subtask error in the MoveTask RPC comment
- **Where:** `api/dayplan/v1/planner.proto:109-120`.
- **Expected outcome:** the RPC's `INVALID_ARGUMENT` list includes "the task to move is a subtask". Regenerate the outputs; `make check` stays clean.

### FX-5 (from ARCH-3) Bring design.md's contracts in line with the code
- **Where:** `/Users/nacx/src/dayplan/.factory/features/drag-reorder/design.md`: the flip.ts contract (~:565) and the keyboardDrop paragraph (~:590-592).
- **Expected outcome:** the design shows `play(still?: string | null)` and the exported `reordered(prev, next)`, and says the boundary step names only the row crossed into. If FX-1 changes `planMove`'s signature or input, document that too.

### Merge conflicts (if the human approves the merge)
Twelve files are changed on both sides: the proto, the generated Go/TS/OpenAPI, `server.go`, `core.go`, `planner.go`, `planner_test.go`, `domain/task.go`, `task_test.go` and `TaskRow.svelte`. After resolving them, regenerate the generated code rather than hand-merging it, and rerun the whole `make lint test test-e2e build check` suite.

## Ask the human
- **Should main come into the branch now, before the round-2 fixes?** origin/main is 15 commits past the branch base bfa446f (dock-badge merged), and 12 files are changed on both sides. FX-2 (migrating dock-badge's helpers, building on main's changed harness.go) and FX-3 (the ADR collision) can only be done properly once main is in.
  - **(a) Merge or rebase main now,** then run FX-1 to FX-5 in round 2. Conflicts get resolved once and round-2 review covers the merged result.
  - **(b) Don't bring main in yet.** Round 2 does FX-1, FX-4 and FX-5, plus a partial FX-2 (harness extraction for today-list and drag-reorder only). The dock-badge migration and the ADR renumbering are left to whoever merges. Partial extraction on the old harness will conflict with main's harness.go changes, so the work gets done twice.
  - **Recommendation: (a).**

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-2 | minor | Rank-tie rule decided in both order.ts and TaskStore.move | Harmless duplicate of a one-line predicate, and settled.md accepts the guard. FX-1 can treat `rank === ""` as the tie signal if it's convenient. |
| CONS-3 | minor | Rollback notice built inline twice | Cosmetic; extract `#notify()` the next time the store is touched. |
| TEST-1 | minor | Wall-clock mean-time bound in order.test.ts | 2 ms mean for an O(n) pass over 1000 rows leaves a wide margin. Not seen flaking; revisit if it does. |
| TEST-2 | minor | No e2e dragging a today task into the carried-over block (AC-5) | Covered by the order.ts unit test and acceptance test, as the design planned. |
| UI-1 | minor | Hard-coded `.dragging` opacity 0.4 | There's no opacity token to reuse; low impact. |
| UX-1 | minor | Keyboard moves not announced to screen readers | Real accessibility gap but outside the ACs. Candidate follow-up: `aria-posinset`/`aria-setsize` or a live region. |

## Rejected
| ID | Reason |
|---|---|
| (none) | Every finding held up when I checked it. |

## Re-review scope for next round
practices (FX-1), architecture (FX-2, FX-3, and the merge if (a)), test (the new FX-1 tests, and that the FX-2 refactor leaves acceptance assertions intact), api (FX-4, plus the merged proto and generated code if (a)), consistency and practices (always). If main is merged, include spec as well, so the merged core/proto changes are checked against the ACs.

## Learnings candidates
- **Carried-over rows show only part of their own day** (PRAC-1): UI logic about another day's order (neighbours, ranks, no-ops) must read that day's full order, not the viewed day's `dayOrder`/`inDay` view. Proposed home: conventions.md "Prediction mirrors", next to the `inDay` ↔ `Task.InRange` note.
- **ADR numbers collide across parallel branches** (ARCH-2): the contracts slice should take the next free number from `main` (`git ls-tree main docs/adr/`), not from the branch base, and check it again at merge or rebase.
- **The "next feature extracts" rule didn't reach the design's reuse analysis** (CONS-1): designs should list any pending extraction duties from conventions.md when the feature touches that area.
- **Error-code split precedent** (API-1): INVALID_ARGUMENT for failures that don't depend on stored state; FAILED_PRECONDITION for a valid request against a stale view (the client refreshes and retries); NOT_FOUND only for the resource the request is about. Add it to the API/Protobuf conventions, together with the `ErrPrecondition` → `FailedPrecondition` mapping and the strict date round-trip helper (`dayFromProtoStrict`).
- **abstractions.md is stale** (CONS, UI): add `Service.siblings`, `compareTasks`, `canonicalUUID`, `dayFromProtoStrict`, `core.ErrPrecondition`, `stepKind`, `TaskStore.move`/`dayOrder`, `order.ts` (`planMove`, `keyboardDrop`), `dnd.ts`, `flip.ts`, `motion.ts` (`cssVar`/`cssMs`), and the e2e `answers`/`settled` fixtures.
- **For subtasks (#8):** `MoveTask` changes only the parent's Day, so moving a parent across days would leave its subtasks behind.

Still not verified: dragging a row in the real built app. checks.md says the agent lacked macOS Accessibility access, so the human needs to check this before DONE.

Files: verdict inputs are in /Users/nacx/src/dayplan/.factory/features/drag-reorder/review/round-1/. The key code is /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/order.ts and /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/stores/tasks.svelte.ts.
