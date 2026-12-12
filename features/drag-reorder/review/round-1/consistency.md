## Reviewer: consistency & duplication
## Scope checked
Diff bfa446f..HEAD: Go core/adapter/domain additions, the new TS modules (dnd.ts, flip.ts, motion.ts, order.ts, store changes) and the acceptance and e2e helpers. I compared them against conventions.md, abstractions.md and settled.md, and grepped the codebase for near-copies (uuid, sort/compare, css token readers, notice creation, acceptance helpers).

## Findings
### CONS-1 [blocking] Acceptance helpers copied again instead of moving into the harness
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/test/acceptance/drag-reorder/helpers_test.go:39-130, 183, 235 (`dayOffset`, `add`, `complete`, `remove`, `undo`, `redo`, `today`, `watch`)
- Rule: conventions.md "Shared acceptance helpers" (Testing section): "`today-list` and `dock-badge` still have private near-copies: the next feature that needs one moves them into the harness and migrates both." <!-- the section says harness exports take a client -->
- Evidence: `test/acceptance/today-list/helpers_test.go` has `dayOffset`, `add`, `complete`, `remove`, `undo`, `redo`, `today` and `watch` at lines 39, 51, 90, 110, 120, 130, 187 and 224. drag-reorder now has the same set (same signatures except `remove`, which returns nothing). The harness has none of them: `grep` finds only `NewClient` and `fixedClock` there. This feature adds another copy of the exact helpers the rule says to extract. I did not check dock-badge for the same helpers.
- Fix: Move `dayOffset`, `add`, `complete`, `remove`, `undo`, `redo`, `today` and the watch reader into `test/acceptance/harness` as exported functions that take a client. Migrate drag-reorder, today-list and dock-badge. Keep `moveReq`/`move`, `snapshot` and `wantOrder` feature-local, or extract them if today-list needs the same snapshot type.

### CONS-2 [minor] Rank-tie rule decided in two places in the UI
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/stores/tasks.svelte.ts:373 and /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/order.ts:~97 (`tied = after.rank >= before.rank`)
- Rule: no duplicate logic (the `rank.ts` mirror pattern).
- Evidence: `planMove` computes `tied` and returns `rank: ""`. `TaskStore.move` re-derives the same predicate with `after.rank >= before.rank`. settled.md records the guard as an accepted design.
- Fix: Optional. Expose a `isTied(target)` helper from order.ts, or treat `rank === ""` as the tie signal in `move`.

### CONS-3 [minor] Rollback notice built inline a third time
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/stores/tasks.svelte.ts:377 (also at line 433)
- Rule: conventions.md "Notices": transient notices are distinct values `{ text, id }`.
- Evidence: `{ text: ROLLBACK_NOTICE, id: ++this.#noticeId }` now appears twice in the store. The new copy is at line 377.
- Fix: Add a private `#notify()` method on `TaskStore` and use it at both sites.

No Go duplication was found. `canonicalUUID` is new. `AddTask` still uses lenient `uuid.Parse` at planner.go:114, which predates this diff; the convention requires canonical form for client-chosen IDs, so that is a follow-up and not this diff's fault. `cssMs` and `cssVar` were correctly extracted into `motion.ts` and `TaskList.svelte` uses them. `compareTasks` is shared with `sortTasks`. No "Do NOT imitate" pattern was copied.

## Learnings candidates
- abstractions.md is stale. It needs entries for `Service.siblings`, `compareTasks`, `canonicalUUID`, `dayFromProtoStrict`, `core.ErrPrecondition` (mapped to FailedPrecondition), `stepKind`, `TaskStore.move`/`dayOrder`, `order.ts` (`planMove`, `keyboardDrop`), `dnd.ts`, `flip.ts`, `motion.ts` (`cssVar`/`cssMs`), and the e2e `answers` and `settled` fixtures.
- conventions.md should say that `ErrPrecondition` maps to `FailedPrecondition`, and that a strict date round-trip helper exists for date inputs.
- The acceptance helper extraction was due this feature and was skipped (CONS-1). The "next feature" wording evidently did not reach the design's reuse analysis.
