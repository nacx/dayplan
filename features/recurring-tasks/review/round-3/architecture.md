## Reviewer: architecture
## Scope checked
I reviewed diff eae4df3..HEAD (b122034, the round-2 fixes) in /Users/nacx/src/git-worktrees/dayplan-recurring-tasks: `internal/core/series.go` (`checkSeries`, the new `checkMembers`, the rewrapped `generate` doc), the `apply` doc rewrap in `planner.go`, the Planner Undo doc in `core.go`, ADR 0022 Consequences, the `seriesOf` comment in `tasks.svelte.ts`, and the two new cases in `TestUndoRedoChecksSeries`. I read them against round-2 verdict FX-1/FX-2, design.md (lines 380-395 and 601-606), settled.md, implementation-notes.md and round-3 checks.md, using git diff, grep and sed. I didn't run any tests; checks.md shows `make test`/`make check` green at HEAD.

FX-1 holds:
- **Where the check sits and what it scans.** The reactivation check sits in `checkSeries`, the single write-path guard, so commands, undo and redo all go through it. `checkMembers` fires only when a non-nil `seriesAfter` row names a series that isn't in the active index. It reads state after the step the same way the rest of `checkSeries` does: `st.after` overrides `s.tasks`, and `s.tasks` holds only live tasks.
- **No other route back to the stuck state.** Re-nesting while the series is active is still caught by the first loop. A client-chosen id that was already used is rejected (`UsedSeriesID`). A new rule on a stopped series creates a new series rather than reactivating the old one.
- **Dependencies, events and docs.** Dependency directions are unchanged, and the event is still never widened to members. The ADR, the Planner doc, the `checkSeries` doc and the UI comment now agree with design.md:601-604.
- **Tests.** Both new tests check that the failed step is kept and that it succeeds after the unnest.

FX-2 holds: the rewraps don't change anything architecturally.

## Findings
### ARCH-1 [minor] A first SetRecurrence on a fresh series now scans every task
- Where: `internal/core/series.go:348-352` (`checkSeries` calling `checkMembers`)
- Rule: ADR 0022 Consequences: series work is "constant-size, guarded by benchmarks with 10k tasks". Round-2 FX-1 asked for the scan "only on this reactivation path".
- Evidence: the condition is "the series isn't active now". A first `SetRecurrence` with a new series id meets that condition too, so this ordinary command now walks all of `s.tasks` (10k in the benches). That's pointless: the id was just checked as unused (`seriesIndex.used`), so the task is its only possible member. implementation-notes.md:131 admits this case. Undo of a stop also went from about 4µs to about 62µs (checks.md). That is the accepted cost of the scan and stays far inside the 16ms budget, so this is not a correctness problem.
- Fix: run `checkMembers` only for ids the index has seen before (`s.series.used` contains the id before the step). That still covers an undo of a stop and a redo of a first set, and skips a fresh set. Or add a member index to `seriesIndex`, which the verdict already allowed. Optional.

### ARCH-2 [minor] design.md still says checkSeries does "no member scan"
- Where: /Users/nacx/src/dayplan/.factory/features/recurring-tasks/design.md:394
- Rule: checklist item 7 (code matches design.md; deviations are listed). The round-2 approver also noted that implementation drift should not be left unreconciled.
- Evidence: design.md:394 still says "It is a per-touched-task check (the task carries `SeriesID`, no member scan)". The code (`checkMembers`), the ADR and implementation-notes.md:131 now describe the scan on reactivation. design.md:601-604 already needs that behaviour, so design.md now contradicts itself. The deviation is recorded in implementation-notes, which is why this is minor.
- Fix: amend design.md:391-395 to say "per touched task, plus a scan of a series' live members when a step makes it active again (undo of a stop, redo of a first set)".

## Learnings candidates
- A guard that runs only when a series becomes active again should key on "this id was seen before" (`used`/`lastOpen`), not on "the id isn't active now". Otherwise a brand-new row (a first set) takes the slow reactivation path too.

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series_test.go
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/docs/adr/0022-recurring-series.md
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/design.md
