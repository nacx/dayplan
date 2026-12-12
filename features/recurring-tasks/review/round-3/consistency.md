## Reviewer: consistency & duplication
## Scope checked
I reviewed the round-3 diff eae4df3..HEAD: series.go (checkMembers and the extended checkSeries), the two new undo/redo tests, and the comment rewraps in core.go, planner.go and tasks.svelte.ts. I grepped internal/core for task scans and for similar check functions (checkTree, checkCycles, checkParent). I did not run builds or tests.
## Findings
No findings.

- `checkMembers` (internal/core/series.go:359) scans all tasks for live members of one series that are nested. The nearest existing checks are checkTree and checkCycles. They are index-driven and check different invariants. The other full `range s.tasks` loops (pending.go, planner.go) do unrelated work. So this is not a near-copy and no extraction is needed.
- The error wording follows the "%w: ..." ErrPrecondition pattern of the neighbouring checks.
- The two new tests reuse the existing `nestFixture`, `wantFail`, `assertTasks` and `assertSeries` helpers.
- The remaining changes are comment rewraps, and none of them diverges from the surrounding code.
## Learnings candidates
- none
