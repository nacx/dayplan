## Reviewer: consistency & duplication
## Scope checked
I read the diff of `d0e8f45..HEAD` for `ui/src` and the e2e specs. I grepped the UI and e2e code for phase predicates, `Phase.DONE`, `--priority-*` tokens, the seed helpers and `selectRow`. I did not run the test suite.

## Findings
### CONS-1 [major] Seed and selection helpers copied across e2e specs instead of living in the shared fixtures
- Where: `/Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/priority-marker.spec.ts:74` and `:84`. The `selectRow` at `:217` also belongs here.
- Rule: no brain rule applies. Duplication of the same helper across at least 2 files, with a shared home already available in `test/e2e/fixtures.ts`, which exports `rpc`, `seedTask` and `SEED`.
- Evidence:
  - `seedComplete` in `priority-marker.spec.ts:74` is identical to `seedComplete` in `calendar-views.spec.ts:54`.
  - Inline copies of the same `CompleteTask` rpc call are in `reorder-keyboard.spec.ts:226`, `reorder.spec.ts:201` and `calendar-drag.spec.ts:251`.
  - `seedLink` in `priority-marker.spec.ts:84` is identical to `seedLink` in `links.spec.ts:31`.
  - `selectRow` in `priority-marker.spec.ts:217` repeats `selectRow` in `reorder-keyboard.spec.ts:30`. The new one is the improved version, since it walks both up and down.
- Fix:
  - Move `seedComplete`, `seedLink` (and probably `seedStart`) into `test/e2e/fixtures.ts` next to `seedTask`.
  - Move the bidirectional `selectRow` there too.
  - Import them from `calendar-views.spec.ts`, `links.spec.ts`, `reorder-keyboard.spec.ts` and `priority-marker.spec.ts`.
  - If the author prefers not to touch the other specs now, at least extract the helpers and leave the old copies for a follow-up.

### CONS-2 [minor] Header snippet signature differs between the two views
- Where: `/Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/App.svelte:154-162`
- Rule: naming and structure consistent with neighbouring code.
- Evidence: `CalendarGrid` takes `Snippet<[PriorityCounts]>` and `TaskList` takes `Snippet<[counts, PriorityCounts]>`. This follows the existing split, where the grid had no counts argument, so it is acceptable. If a third header argument is added later, switch to a single object.
- Fix: none needed now.

### CONS-3 [minor] `links.ts` still compares `Phase.DONE` directly
- Where: `/Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/links.ts:54`
- Rule: the diff extracts `isDone` into `lib/phase.ts` to avoid duplicates, as it did for `order.ts`.
- Evidence: `links.ts:54` has `prereq.phase !== Phase.DONE`. This is pre-existing code. It is the only remaining inline copy of the predicate.
- Fix: use `!isDone(prereq)` and import it from `./phase`. Optional.

## Learnings candidates
- Convention candidate: e2e seed helpers (`seedComplete`, `seedLink`, `seedStart`, `selectRow`) belong in `test/e2e/fixtures.ts`, not per spec.
- Convention candidate: pure phase predicates live in `ui/src/lib/phase.ts`. The store re-exports them, and pure helpers import from `phase.ts` and not from the store.
