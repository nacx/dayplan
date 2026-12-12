# Round 3 verdict: DONE
All checks pass at 4b54029: make check, lint and test (vitest 804/804 plus acceptance), and the full e2e suite (289/289, @perf included). I checked the round-2 fix FX-1 in the code. `CommandBar.svelte:58` now declares `onclear: () => void` as required, and `:108` calls it directly. Both callers pass it: `TaskList.svelte:846` and `CalendarGrid.svelte:638`. The new e2e test "AC-13: Esc in the week's bar clears both filters" (`test/e2e/priority-filter.spec.ts:804`) covers the grid's bar-Esc path. None of the four reviewers (spec, test, consistency, practices) found anything. The spec reviewer rated AC-1 to AC-18 and the edge cases met over the full range, with no scope creep.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| (round 2) CONS-1 | minor | Footer entry for the 3/2/1/0 keys is duplicated in TaskList and CalendarGrid | It follows the existing per-view hint-array pattern. Export a shared constant if a third view appears. |
| (round 2) TEST-2 | minor | Existing AC-7, AC-12 and AC-14 e2e flows were changed to match the new Esc behaviour | Kept for traceability only. No assertion was lost, and AC-14 got stronger. |
| (round 1) CONS-1, CONS-2, CONS-3, ARCH-1, TEST-2 | minor | See the round-1 verdict | Unchanged. ARCH-1 (the ADR 0020 wording) belongs in the learn phase. |

## Rejected
| ID | Reason |
|----|--------|
| (none) | |

## Re-review scope for next round
None, the feature is done.

## Learnings candidates
Both are carried over from round 2. No reviewer proposed anything new this round.
- **Test practice:** when a behaviour is wired through a callback prop at each view's call site (for example CommandBar `onclear` in TaskList and in CalendarGrid), the e2e map needs one trigger per view. This gap happened twice in this feature: AC-12 in round 1 and AC-13 in round 2.
- **TS practice:** make a component's callback prop required when every caller must provide it for a spec'd behaviour. An optional `cb?.()` turns a missing wiring into a silent no-op.

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/CommandBar.svelte
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/test/e2e/priority-filter.spec.ts
- /Users/nacx/src/dayplan/.factory/features/priority-filter/review/round-3/
