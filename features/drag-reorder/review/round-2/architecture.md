## Reviewer: architecture
## Scope checked
I reviewed e13839d..HEAD in /Users/nacx/src/git-worktrees/dayplan-drag-reorder. That covers the merge 88b2d72 and the fix commit 57eb783. I also reviewed the feature as a whole against main (`git diff origin/main...HEAD`).
- **Merge:** I checked how it combined with main in `internal/core/planner.go` (MoveTask → `apply` → `publish` → `notifyPending`), `core.go`, `undo.go` (stepKind), the connectapi server and convert files, the proto, and the regenerated code.
- **Fixes:** I read the FX-1 UI changes (`ui/src/lib/order.ts`, `ui/src/lib/stores/tasks.svelte.ts`, `ui/src/lib/components/TaskList.svelte`) and the FX-2 harness move (`test/acceptance/harness/helpers.go` plus the three feature helper files). For FX-3 and FX-4 I checked the ADR files and references: `docs/adr/0017-explicit-neighbour-moves.md`, the 0007 link, the 0013 amendment, and that main's 0016 stays intact. For FX-5 I checked design.md.
- **Inputs:** I read the brain, settled.md, implementation-notes.md, round-2 checks.md, and the round-1 architecture review and verdict.
- **Commands:** git diff, git grep, ls and grep only. I did not rerun builds; checks.md reports lint, test, test-e2e, build and check green.

Round-1 findings are resolved:
- **ARCH-1:** the shared helpers now live in `test/acceptance/harness/helpers.go`. The feature folders keep only their own helpers: drag-reorder has `addTasks`, `moveReq`, `move`, `wantOrder` and `sameDay`; today-list has `isToday` and the update helpers; dock-badge has the count readers.
- **ARCH-2:** the ADR is now 0017, main's `0016-pending-count-and-background-lifetime.md` is untouched, and no stale 0016 reference to this feature remains.
- **ARCH-3:** design.md now matches the code: `play(still)`, `reordered`, the keyboardDrop boundary step, `DayTasks`/`dayTasks` and `#coverEarlierDays`.

The merge kept both sides correctly. MoveTask goes through the single write path, so pending-count watchers are notified on moves for free. Dependency directions are unchanged:
- `order.ts` stays pure and gets a day's full order through the injected `DayTasks` function, not by importing the store.
- `TaskStore.dayTasks` reuses the same sort as `dayOrder` (`compareTasks`).
- The earlier-day loads go through the existing `#queueLoad`, which pages its snapshot loads.
- The harness depends only on generated API code, which test code is allowed to import.

## Findings
None.

## Learnings candidates
- `abstractions.md` is stale after this feature. The "per-feature helpers | `test/acceptance/today-list/helpers_test.go`" row should point to `test/acceptance/harness/helpers.go` (`Add`/`Complete`/`Undo`/`SnapshotRange`/`Watch`…), as conventions.md already does. The catalogue also lacks the new reusable pieces, to add in the learn phase:
  - `order.ts` (`planMove`/`keyboardDrop`/`DayTasks`)
  - `TaskStore.dayTasks`/`dayOrder`
  - `flip.ts` (`createFlip`/`reordered`)
  - `motion.ts` (`cssVar`/`cssMs`)
  - `dnd.ts` attachments
  - `core.ErrPrecondition` (→ FAILED_PRECONDITION)
  - `stepKind`
  - `Service.siblings`/`compareTasks`/`canonicalUUID`
  - `dayFromProtoStrict`
  - e2e `settled`/`answers`/`fakeClock`
- The architecture.md error-sentinel line should also list `ErrPrecondition` → FailedPrecondition.
