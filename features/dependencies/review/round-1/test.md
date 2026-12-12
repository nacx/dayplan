## Reviewer: test quality
## Scope checked
I checked AC-1..23, the listed edge cases and the design's test-level map against `test/acceptance/dependencies`, `test/e2e/links.spec.ts`, core/domain/store tests and vitest. I read the acceptance-test history (`git log`, and the diff of refactor commit 6c5236a). I looked for sleeps and randomness. I did not re-run tests; `checks.md` reports `make test` (Go -race, vitest, acceptance) and `make test-e2e` (50 passed, 0 skipped) as passing.
## Findings
### TEST-1 [minor] Link-only undo/redo with replace is covered only at acceptance and core level, not by the real e2e popover for the "stale cycle" rollback
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/test/e2e/links.spec.ts`
- Rule: spec › Undo, optimism and sync (rejected change is rolled back with the notice)
- Evidence: Cycle rollback is covered by vitest (`ui/src/lib/stores/tasks.test.ts:804`) and by core unit tests (`internal/core/links_test.go:277,317`). No e2e test shows the notice for a core-rejected link. The spec gives no AC for this, so this is not an AC gap.
- Fix: Optional. Add one e2e case that uses the existing fault or seed hooks to reject a LinkTasks call and checks the quiet notice. This is low priority.
## Learnings candidates
- none

Details behind the verdict:
- **AC coverage**: AC-1..15 each have a named acceptance test. AC-16..23 each have an e2e test, in order, in `links.spec.ts`. Edge cases are covered:
  - Undo or redo that recreates a cycle: core tests that keep the step.
  - Deleted ends: `TestRelationsHideDeletedEnds` and `TestDeleteHidesLinksAndUndoStreamsDependent`.
  - Links outside the loaded range, including after a resync: vitest `tasks.test.ts:858`.
  - "No matching tasks": `LinkPopover.test.ts:175`.
  - Candidate limit and ordering, and a store round-trip.
  - Benchmarks for complete-with-dependents and candidate search.
- **Test strength**: the e2e tests assert real outcomes and negatives. Examples:
  - The cycle-disabled candidate stays disabled after Enter, and the request counter stays at 0.
  - After Esc, the selection remains on the same row, and list keys work again.
  - Rejected and idempotent operations compare the full snapshot before and after, including the revision.
- **Acceptance integrity**: the acceptance tests were committed in 8fa5d13, before the implementation. The only later change is the helper-extraction refactor 6c5236a. I diffed it: it only renames helpers (`add` → `harness.Add`, `equal` → `Equal`). The count of assertion lines is unchanged at 59, with no removed assertions and no skips.
- **Conventions**: tests are named per AC, and the harness helpers were extracted as the design required, with today-list and dock-badge migrated.
- **Flakiness**: I found no `time.Sleep`, `waitForTimeout` or unseeded randomness. Tests use the fixed `harness.Now`, and e2e uses `expect.poll`. The e2e log shows `SearchLinkCandidates status=499` errors from the client cancelling superseded searches. That is expected behaviour and not a test defect.
