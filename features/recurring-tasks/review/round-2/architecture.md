## Reviewer: architecture
## Scope checked
I reviewed diff e55ab9b..HEAD (eae4df3, the round-1 fixes) in /Users/nacx/src/git-worktrees/dayplan-recurring-tasks, focusing on FX-1 and FX-2 and checking the core changes from FX-3 and FX-4 for placement. I read it against design.md, settled.md, implementation-notes.md ("Review round 1 fixes"), the brain files, learnings-inbox.md and round-2 checks.md, using git diff, grep and read. To confirm the one finding, I ran a throwaway probe test with `go test ./internal/core -run TestProbe` in a scratchpad copy of the worktree. I deleted the copy afterwards and left the worktree untouched.

What holds:
- **FX-1:** `mayNest` and `nestTarget` now take a `pinned` input: the task has subtasks or repeats (`tree.ts:79-101`). TaskList's `pinned` feeds both Tab (`indent`) and the drag make-child check (`nestable`). The grid offers no make-child zone (DayCell passes no `accepts`).
  - The store's `#expected` predicts nothing for `nest` or for a `move` under a parent when `inSeries(t, series)`. This matches the first loop of core `checkSeries` (`series.go:318-322`).
  - The tree tests cover a pinned subtask reordered under its own parent, which matches core `checkParent`.
  - There is an e2e for Tab nudging with no NestTask sent.
  - The abstractions.md update for `mayNest` is queued in learnings-inbox.md:32-33.
- **FX-2:** `TaskStore.mayRepeat` (through `mayRepeatIn`) exactly mirrors the core SetRecurrence gate: subtask rejected; active series allowed even when done; otherwise done rejected. It is now the only home for that rule, used by both `openRepeat`s, `#expected` and the rows' `onrepeat`. TaskRow no longer re-derives eligibility. `ruleOf` replaces all three `ruleFromProto(seriesOf(...))` copies; grep finds no copy left outside the store.
- **FX-3:** `domain.LastDay` and the `Series.Next` limit sit in domain, which only imports `time`. `generate` treats the zero Day as "no next occurrence". Dependency directions are unchanged.
- **FX-4:** the open-occurrence `SeriesID` check sits in `checkSeries`, and subtask copies made by `Occurrence` no longer carry a SeriesID. Both are placed correctly.

## Findings
### ARCH-1 [major] Undoing a stop after another client nested a past member succeeds, contrary to the design, and leaves that subtask and its parent stuck
- Where: `internal/core/series.go:310-343` (`checkSeries`)
- Rule:
  - design.md:601-604: Undo/Redo fail with FAILED_PRECONDITION "when … it would make a task of a repeating series a subtask (e.g. undoing a stop after another client deleted the open occurrence **or nested a former member**…)".
  - design.md:391-393: "every live task of the step whose `SeriesID` is an active series must be top-level".
  - Checklist item 7: the code matches design.md.
- Evidence:
  - The undo-of-stop step writes only the series row, so `st.after` holds no tasks. The first loop of `checkSeries` sees nothing, and the second loop checks only `ser.Open`. A nested past (done) member is therefore never examined.
  - Probe on the `nestFixture` state:
    1. c1 calls StopRecurrence on `open`.
    2. c2 nests `past` under `parent`. This is allowed because the series is stopped (AC-13, `errors_test.go:142`).
    3. c1 calls Undo. It returns `err=<nil>`: series s9 is active again, and `past` is a subtask with `SeriesID="s9"`.
  - From then on, every step that writes `past` while it stays a subtask hits the first loop and fails:
    - `UncompleteTask(past)` returns "failed precondition: task … of a repeating series can't be a subtask".
    - `MoveTask(parent, Day: tomorrow)` fails the same way, because the subtree moves with the parent. The user can't reschedule the parent.
    - Renaming `past` is rejected for the same reason.
    - Only `UnnestTask(past)` gets out of this state.
  - The existing tests cover only the open occurrence being nested (`series_test.go:869`) and a redo of a nest (`series_test.go:918`). Neither covers this sequence. implementation-notes FX-4 calls the nested former member "the accepted case", but that covers nesting while the series is stopped, not bringing the series back afterwards.
- Fix: when `st.seriesAfter` makes a series active that isn't active now (an undo of a stop or of a first set, or a redo of a set), fail with ErrPrecondition if any live task with that `SeriesID` is a subtask. Scanning members only on this rare reactivation path keeps the per-touched-task check for ordinary steps. If the scan should be avoided, a member index in `seriesIndex` (like the links index) does the same job. Add a core test case "undo a stop after a past occurrence was nested" to `TestUndoRedoChecksSeries`. It expects ErrPrecondition and that the step is kept. Rated major rather than blocking because it needs two clients, an undo, and a nest of a past occurrence, and Unnest is a way out. The approver may raise it, since it is a confirmed bug against the design contract.

## Learnings candidates
- A design rule stated "per touched task, no member scan" covers a step only if it writes those tasks. Steps that change a row many tasks depend on (an undo that brings a series back, like a link row) affect tasks the step never touches. A design that brings such a row back lists those reactivation paths and says how the invariant is re-checked for the dependents (a scan, or a member index).

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series_test.go
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/design.md
