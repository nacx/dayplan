## Reviewer: PRAC (correctness & best practices)
## Scope checked
Diff eae4df3..HEAD (b122034, the round-2 fix): `internal/core/series.go` (checkSeries plus the new checkMembers), `series_test.go`, and comment and doc changes in core.go, planner.go, ADR 0022 and tasks.svelte.ts. I also read SetRecurrence and seriesIndex.isUsed for context. In the worktree I ran `go vet ./internal/core/` (clean) and `go test ./internal/core/ -run 'Series|Recurrence|Undo' -count=1` (ok). checks.md reports `make lint`/`make check` at exit 0, and I did not re-run them. Go stack review checklist applied.

## Findings
### PRAC-1 [minor] The member scan also runs on every first SetRecurrence, which contradicts its doc comment
- Where: /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go:347-351 (the call), :359-361 (the checkMembers doc)
- Rule: Simplification / accurate contracts (agent brief item 5). The checkMembers doc says "checkSeries calls it only for a series st makes active again, so the scan stays off every other step".
- Evidence: the guard is `if _, ok := s.series.active(id); !ok`. A brand-new series is not active before the step either. So every user-initiated SetRecurrence that creates a series (series.go:154-166, `seriesBefore = {id: nil}`) runs checkMembers, which walks all of `s.tasks`: about 10k tasks under the project's benchmark size, on a primary interactive command. The scan can never find anything here. SetRecurrence rejects a used id (`s.series.isUsed`), so no task can carry a fresh id except the one being set, and SetRecurrence has already checked that it is top-level. This is not a correctness bug, and the cost is well within the 16 ms budget (checks.md measures about 62 µs for the comparable Stop/Undo scan). But the comment is wrong, and no benchmark covers the first-set path's new cost.
- Fix: skip the scan when the id has never been used, e.g. `if _, ok := s.series.active(id); !ok && s.series.isUsed(id) { … }`. A redo of a first set still scans, as long as `used` keeps ids after an undo (the round-2 "redo a first set" test would confirm this). Or make the comment match the behaviour.

No other findings. I checked these points:
- checkMembers reads the state after the step correctly: st.after overrides s.tasks, and tombstoned (nil) entries are skipped.
- Only live tasks are scanned (`s.tasks` is the live map, the same assumption the open-occurrence check uses).
- A failure returns before persist, so the step is kept. Both new tests confirm this, and they also confirm that the step succeeds after the nest is undone.
- The stale-SeriesID case of SetRecurrence makes a new series, so it cannot bring back a series that has a nested member.
- Map iteration order only changes which task the error message names.

## Learnings candidates
- none
