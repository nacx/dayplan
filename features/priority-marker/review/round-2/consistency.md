## Reviewer: consistency & duplication (CONS)
## Scope checked
Round-2 diff 832926d..HEAD: the e2e helpers hoisted into fixtures.ts (seedComplete, seedLink, selectRow), the PriorityCounter `role="img"` change, and the TaskRow comment rewrap. I grepped test/e2e and ui/src for other copies of these helpers and of the same RPC calls, and for the `role="img"` pattern. I did not run lint or tests.
## Findings
### CONS-1 [minor] Inline CompleteTask RPC calls remain next to the new shared seedComplete
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/calendar-drag.spec.ts:251, /Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/reorder.spec.ts:201, /Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/reorder-keyboard.spec.ts:227
- Rule: conventions.md says to reuse the existing abstraction. `seedComplete` is now exported from fixtures.ts, so these three call sites are near-copies of it.
- Evidence: each file calls `rpc(page, "CompleteTask", { clientId: SEED, taskId: ... })` directly. reorder-keyboard.spec.ts already imports from fixtures in this diff.
- Fix: switch these to `seedComplete`. This is optional, because the lines are outside the feature's scope and the duplication is one line each.

The other items hold up:
- `selectRow` and `seedLink` now have a single definition in fixtures.ts, and the old per-spec copies are gone.
- `role="img"` with `aria-label` on a span matches the existing glyph pattern in TaskRow.svelte:375-390.
- No other `selectRow` or `selectedText` helpers remain.
- `seedStart` has only one use, so it stays local.
## Learnings candidates
- Shared e2e seeding helpers (`seedTask`, `seedComplete`, `seedLink`, `selectRow`) belong in test/e2e/fixtures.ts. Specs should not redefine them or call `rpc` inline for the same operation. This is worth adding to conventions.md.
