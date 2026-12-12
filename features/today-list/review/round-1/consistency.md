## Reviewer: consistency & duplication
## Scope checked
I listed the new units in the diff: the core `apply`/`undo`/`page`, the domain `Complete`/`Reopen`, the UI `rank`/`day`/`prefs`/`keys`/`today`/`TaskStore`/`TaskRow`/`Notice`, the acceptance helpers, and the e2e server. I searched the codebase for near-copies with grep and by reading the files, and compared the change against conventions.md and abstractions.md. I ran no tests or linters.

I found no blocking or major duplication. The notes below cover what I checked.
- **`ui/src/lib/rank.ts` vs `domain.RankBetween`:** this is a deliberate cross-language mirror, documented in its header and tied to ADR 0006. It is not a reuse miss.
- **TS rank helpers vs Go `newRank`/`nextRank`/`lastRank`:** `#rankAfterLast` and `#rankAfter` in `tasks.svelte.ts` mirror the Go helpers for the same reason (optimistic prediction).
- **Date handling:** `isSameDay` and `msUntilNextDay` were added to `ui/src/lib/day.ts`, where the other date helpers live. Nothing else in the UI reimplements them.
- **Key handling:** `isTextField` is shared between `App.svelte` and `TaskList.svelte`. `localStorage` is touched only in `prefs.ts`.
- **`fixedClock`:** the `harness.go` extraction did not add a fourth copy. The e2e `testClock` is mutable, so it is not the same thing.
- **Core write path:** every command goes through the single `Service.apply`, and `toConnectError` is the single place that maps errors to Connect codes. Pagination follows ADR 0011 and the convention.
- **Acceptance layout:** `test/acceptance/today-list/` with a README and `harness.NewClient` follows the confirmed convention. The `helpers_test.go` helpers are local to that feature.

## Findings
### CONS-1 [minor] CompleteTask and UncompleteTask are near-copies
- Where: `internal/core/planner.go`, `CompleteTask` and `UncompleteTask` (about lines 187-225)
- Rule: duplication check in the review method (two near-copies, and the design did not extract).
- Evidence: the two methods differ only in the `Done()` guard and in calling `Complete` instead of `Reopen`. Both run validClient, lock, get, no-op guard, transition, change, apply, and wrap the error as "persist task". `UpdateTask` repeats the get/change/apply tail as well.
- Fix: optionally add a private helper such as `s.transition(ctx, client, id, func(domain.Task) (domain.Task, bool))`. This is only worth doing if a third transition arrives. Two copies is borderline, so it is not blocking or major.

## Learnings candidates
- abstractions.md is stale. It lists `newClient(t)` and `now` in `test/acceptance/harness_test.go`, which has moved to the importable package `test/acceptance/harness` (`harness.NewClient`, `harness.Now`). It also omits the new abstractions. Add these in the learn phase:
  - `Service.apply`, the single write path
  - the `history`/`step` undo types in `undo.go`
  - `page`/`pageSize` in `page.go`
  - the `rank.ts` mirror
  - `Today`, `prefs.ts` and `keys.ts`
  - the `TaskRow` and `Notice` components
  - the e2e server and its fixtures
- The "Do NOT imitate" table still lists the await-first `add` and the unpaginated `GetSnapshot`. Both are fixed in this feature, so remove those rows. Also update the `fixedClock` note: the copies are now in `planner_test`, `bench_test` and `harness.go`.
- A TS mirror of a Go algorithm (`rank.ts`) is a convention worth recording. A change to `domain.RankBetween` must be mirrored in `rank.ts`, and its tests should pin both.
