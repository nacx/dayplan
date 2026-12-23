## Reviewer: combined
## Scope checked
Round 2 range 170908e2..366bbf90 (one commit, "review round 1"). It applies the round-1 deferred minors PRAC-1, PRAC-2, CONS-1, UX-1, UX-2, UX-3 and UX-4. PRAC-3, TEST-1 (CalendarViewsTest#ac3) and UI-1 are still deferred, as recorded.

What I read and checked:
- The full `diff.patch`, `spec.md`, the implementation notes, the round-1 verdict and the round-2 `checks.md`.
- `TodayViewModel.kt`:
  - `leaveDiff`, scope construction (l.285/317), `add` (l.537), `go`, `goToday`, `showMode`, `pick`, `onForeground` and `revealOnToday`.
  - The `toggleFilter`/`clearFilters` added-set handling.
- `task-filters.svelte.ts` in full (`track`, `#changed`, `clear`, `shows`), and the new and neighbouring tests in `task-filters.test.ts`.
- `FilterSheet.kt` (`SummaryChip`, `Section`).
- `App.svelte`, checked against the ADR 0020 amendment.
- `priority-filter.spec.ts` (the e2e test that failed in checks), and its history on `origin/main`.
- Codebase-wide greps for stale "PriorityFilter" / "priority filter" wording and for the Esc help and docs.

Commands: `grep`/`sed` over the worktree, `git log -S`/`--grep` on `origin/main`, and `git diff b35c95cb..366bbf90 -- test/e2e/priority-filter.spec.ts`.

## Findings
The AC table covers the full feature range. Round 1 traced every AC on both platforms; this round I re-traced the ACs the fixes touch and carried the rest forward.

| AC | verdict | evidence |
|---|---|---|
| AC-1–AC-9, AC-25 | met (r1; untouched) | `filter-rules.ts`, `TaskFilters.matches`/`shows` unchanged in r2 |
| AC-10 | met | mac `track` still diffs and re-seeds `#baseline` whenever a filter is active. The new `if (this.active)` guard only skips the write while inactive. Android `leaveDiff`'s active path is unchanged. |
| AC-11 | met, now also on the foreground and reveal routes | `leaveDiff` drops `added` when the scope's mode and day/week part changes (`moved`). This covers `onForeground` (l.679, which has no `forgetAdded`), `revealOnToday` and midnight. A selection change still clears `added` in `toggleFilter`/`clearFilters` (l.947/952/961). Week adds to another section keep `week\|from` and stay shown. New JVM test `ac11_aReturnToTheForegroundForgetsTheAddedTask` depends on the fix, because `onForeground` never calls `forgetAdded`. |
| AC-12 | met | Esc behaviour unchanged. The help label is now "back, clear filters" (`shortcuts.ts`, unit and e2e tests updated). |
| AC-13–AC-16, AC-19–AC-24 | met (r1; untouched) | |
| AC-17, AC-18 | met | Summary chips are unchanged in behaviour. The touch target is now 48 dp (`minimumInteractiveComponentSize` first in the chain, the Material pattern). Sheet section titles now have `heading()`. |

### TEST-1 [minor] The new mac test "keeps no baseline while no filter is on" passes without the fix
- **Where:** `ui/src/lib/task-filters.test.ts` (new test after "starts nothing when no filter is active").
- **Rule:** a regression test must fail with its fix removed.
- **Evidence:** the test calls `togglePriority(HIGH)` after `track`. `togglePriority` → `#changed()` sets `this.#baseline = new Set()`. So with the old unconditional `this.#baseline = matched`, `shows(a)` is still false. The fix (`if (this.active) this.#baseline = matched`) only avoids a `$state.raw` write, and so a re-derive, while inactive. The test cannot observe that.
- **Fix:** none needed for behaviour. Either drop the test or reword it as a regression guard for the selection-change seeding. The PRAC-2 change is performance-only and is fine without its own test.

### TEST-2 [minor] e2e "the swipe preview shows the filtered rows" failed once in the full run
- **Where:** `test/e2e/priority-filter.spec.ts:454`, first peek assertion (l.465). `checks.md`: `make test-e2e` exited 2 with 430 passed and 1 failed. It passed 3/3 alone and in both earlier full runs.
- **Evidence:**
  - The failing step runs with the high filter active. That part of the test is not changed by this feature (the feature's edit to it is l.469, after the failing step).
  - The round-2 code changes only touch the inactive-filter path, so they cannot affect this step.
  - The test's own comment already records the timing sensitivity ("two in a row can outlive a short slide on a slow runner"), dating from #46 on main.
  - The feature does add derivation work to the peek's rows (`TaskFilters.shows`), so a heavier render making a short slide miss the peek is possible. It has not been shown to happen on main under load.
- **Fix:** per the project's flake rule, find the root cause in a separate PR: make the assertion independent of how long the slide lasts, e.g. hold the swipe until the peek is asserted. Don't re-run it away. This is the checks-gate item for the verdict.

### CONS-1 [minor] Three comments still describe Esc and reveal as clearing only "the priority filter"
- **Where:**
  - `ui/src/lib/components/CommandBar.svelte:55-56` (the `onclear` doc: "(the priority filter) clear too")
  - `CommandBar.svelte:95` ("also runs `onclear` (the priority filter)")
  - `ui/src/lib/components/TaskList.svelte:591` (`revealTask`: "clearing a `/` filter or a priority filter that hides it")
- **Rule:** comments match the code. `onclear` and reveal now clear the priority and status filters (`filters.clear()`).
- **Evidence:** round-1 CONS-1 named "two Esc comments". The round fixed those two, in `TaskList.svelte:1037` and `CalendarGrid.svelte:820`, but the same wording remains in these three.
- **Fix:** replace "the priority filter" with "the priority and status filters" in each. This is doc polish only.

No ARCH or PRAC findings.
- The Android `moved` check (`scope.split('|').take(2)`) compares mode and day/week-start correctly for both scope formats. The selection key in the third segment can't skew it.
- The inactive branch resets `keep`, `baseline` and `added` once, then stays idle because the scope is `""`. Turning a filter on afterwards seeds from an empty baseline, the same as before, since the old inactive scope's key never matched an active one.
- Moving `added` clearing into the one place a scope change is seen matches round 1's learnings candidate (one choke point). The explicit `forgetAdded` calls in `go`, `goToday`, `showMode` and `pick` are now redundant but harmless.

## Learnings candidates
- A regression test for a fix must be checked to fail with the fix removed. Here, a later call (`togglePriority` → `#changed`) reset the same state, so the new test was green on both sides.
- When a round renames a concept in comments (priority filter → priority and status filters), grep for every occurrence, not only the ones the finding cited.
