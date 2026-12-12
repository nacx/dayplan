# Round 3 verdict: DONE
FX-1 from round 2 is fixed. I read the beffc40 diff myself. The proto, core.go and planner.go comments now limit the ALREADY_EXISTS promise to retries while the task is still live. For a task that has been deleted, they say the parent and after_task_id checks run first. That matches `internal/core/planner.go:171-218`: the self-parent check runs before the lock, then the live `s.tasks[id]` conflict, then `checkParent`/`newRank`, then the store insert inside `apply`. The new tests cover the two cases the brief asked for ("parent equal to a live task id" gives ErrInvalid; "parent deleted" retry gives ErrPrecondition). All four round-3 reviewers (api, practices, consistency, full-range spec) found nothing. The spec reviewer marked AC-1 to AC-32 as met. Every check passed: `make lint`, `make test`, `make check`, `make breaking`, and e2e with 223 passed including @perf. Nothing is left to fix or ask, and the design and spec hold.

## Fix brief
None.

## Ask the human
None.

## Deferred (all rounds, for the final report)
| ID | Round | Severity | Title | Reason |
|---|---|---|---|---|
| API-1 | 1 | minor | AddTask/MoveTask don't expand a collapsed parent; only NestTask does | The UI meets the spec via `expandFor`. Moving this into the core changes response shapes and needs its own decision. The current contract is documented in the proto (round 1 FX-3). Revisit when a second API client appears. |
| ARCH-1 | 1 | minor | "May nest" rule duplicated between tree.ts and TaskList | Partly fixed: `mayNest` in tree.ts is now the shared gate. The core is still the authority, so any mismatch rolls back. |
| ARCH-2 | 1 | minor | `childIndex` vs `childrenIn` in the store | Each has a reason (live view vs hypothetical view). At most a comment is needed. |
| CONS-2 | 1 | minor | `done`/`isDone` helper repeated | Trivial one-liner. The order.ts copy predates this feature. |
| CONS-3 | 1 | minor | Repeated `{Task, Revision, Upserted}` response construction in the handlers | Each response is a different generated type, so a helper would save little. |
| UI-1 | 1 | minor | `.guide` hairline CSS duplicated in TaskRow and NewTaskLine | Only a cosmetic drift risk. Turn it into a token the next time the check size changes. |
| UX-2 | 1 | minor | Hint row width not measured | Mostly handled by round 1 FX-7. Nothing more needed. |
| UX-3 | 1 | minor | Screen readers get no depth cue for subtasks | Known accessibility limitation of a keyboard-first, single-user macOS app. |
| SPEC-1 | 1 | minor | Alt+Up/Down at a subtask's sibling edge plays the nudge | Harmless and changes no state. The spec reviewer confirms settled.md accepts it. |
| SPEC-2 | 1 | minor | `⇥ nest`/`c subtasks` hints and `Task.completed_with_parent` go beyond the spec | Additive, and needed for reopen. The spec reviewer confirms settled.md accepts it. |
| CONS-1 | 2 | minor | The "previous open top-level task" rule appears in both `nestTarget` (via `mayNest`) and `parentAbove` in tree.ts | Two copies in the same file, and `lineNestTarget` has no source task to pass. A `prevOpenTop` helper can be added later. |
| UX-1 | 2 | minor | The `⇥ ⇧⇥ nest` hint puts one label on two opposite keys | Follows the existing paired-hint pattern (`←→ day`, `⌥↑↓ move`). The Keys doc spells out un-nest. |

Round 1 also rejected the @perf e2e failures: settled.md makes those a quiet-machine human step. They passed in round 3 anyway.

## Rejected
None this round.

## Oscillation check
No fix item has come back. Round 1 FX-4 (conflict checked before the parent) produced the round 2 doc-accuracy finding. Round 2 FX-1 narrowed the doc without changing any behaviour, so the fixes converged.

## Re-review scope for next round
None, since the verdict is DONE. Two human steps are still open:
- A manual drag check (implementation-notes slice 11).
- Launching the installed app before calling it done (memory: verify-real-app-launch).

## Learnings candidates (merged across rounds)
- **abstractions.md is stale after this feature.** Changes needed:
  - Replace `Service.descendants` with `Service.children`/`put`/`remove`/the `subtasks` index (internal/core/tree.go), plus the rule that every writer of `s.tasks` goes through `put`/`remove`.
  - Add `Service.tree`/`checkTree`/`checkParent` as the single home for subtask cascades and invariants.
  - Reword `Service.siblings` to "live children of a parent on a day".
  - Update the TaskStore row: drop `descendants`/`carriedBy`/`#carry`, add `childrenOf`/`rows`/`nest`/`unnest`/`setCollapsed`.
  - Add the tree.ts helpers `rows`, `matches` (the single filter predicate), `progress`, `nestTarget`, `lineNestTarget`, `blockEnd` and `mayNest` (the shared nest/reorder gate).
  - Add `subtasks.ts` `cascade`, marked as a prediction mirror of `Service.tree` that must change together with it.
  - Add `motion.ts` `shake`, the `--indent`/`--nudge` tokens, and the new TaskRow props.
- **architecture.md runtime model.** The Moves line should cite ADR 0019. Add a "Subtasks (ADR 0019)" bullet: `checkTree` runs on every write; `collapsed` is view state that undo doesn't touch, preserved by `keepView`.
- **Core invariant.** `Service.tasks` holds only live tasks, so the core can't know an ID was used by a deleted task until the store's Insert. Any contract or early check about IDs "ever used" has to allow for this.
- **API doc convention.** When a fix reorders checks, the doc should state exactly which cases the new order guarantees, and a test should pin the case it doesn't cover. Avoid "always" or "whatever happened" wording.
- **API convention.** Every RPC that can re-parent a task (add, move, nest) documents what it does to the parent's view state, or applies the same side effects as the others.
- **UI rule parity.** A UI gate that mirrors a core precondition copies the core's "changes the parent vs keeps it" distinction. Test the keyboard and drag paths together. A UI prediction mirror says so in its header comment.
- **Checklist.** Features that touch `forDay`/`dayOrder` or add per-task structure also test the week/month cells.
- **Checklist.** A new key or gesture updates the docs/design.md Keys section and the HINTS bar together.
- **Hygiene.** `complete.spec.ts` still uses `waitForTimeout`, against the "never wall-clock sleeps" convention. Fix it or record it as an exception.

## Files
- Round-3 reports and checks: /Users/nacx/src/dayplan/.factory/features/subtasks/review/round-3/
- Earlier verdicts: /Users/nacx/src/dayplan/.factory/features/subtasks/review/round-1/verdict.md, /Users/nacx/src/dayplan/.factory/features/subtasks/review/round-2/verdict.md
- Code I checked: /Users/nacx/src/git-worktrees/dayplan-subtasks/internal/core/planner.go, /Users/nacx/src/git-worktrees/dayplan-subtasks/internal/core/core.go, /Users/nacx/src/git-worktrees/dayplan-subtasks/api/dayplan/v1/planner.proto, /Users/nacx/src/git-worktrees/dayplan-subtasks/internal/core/planner_test.go
