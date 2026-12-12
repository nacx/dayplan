# Round 2 verdict: FIX
All eight round-1 fixes check out: the security, UI and spec reviewers found nothing blocking, and the architecture and practices reviewers confirmed FX-1 to FX-4. The checks meet the round-1 DONE condition. The only failure is the `reorder-perf @perf` flake, and checks.md records a rerun (pass, pass, fail) next to a main baseline (fail, fail, pass). One real bug is left, and two reviewers found it independently. Here is the sequence: one client stops a series and nests a former member, then another client's undo restores the series. The undo succeeds, but design.md says it must fail. Afterwards the nested task and its parent can't be completed, moved or renamed. This is a code fix, not a design problem: the code and the ADR drifted from the approved design.md contract. There's no oscillation, because this issue is new and not a reappearance of a round-1 item.

## Fix brief

### FX-1 (from ARCH-1, PRAC-1) Undo or redo that brings a series back must fail when a member of that series is a subtask
- **Where:** `internal/core/series.go:303-343`, `checkSeries` and its doc comment. Tests go in `internal/core/series_test.go`, `TestUndoRedoChecksSeries`.
- **Problem (verified in the code):**
  - The undo of a StopRecurrence (and the redo of a first SetRecurrence) writes only the series row, so `st.after` holds no tasks.
  - The first loop of `checkSeries` looks only at `st.after`. The second loop checks only `ser.Open`.
  - So the undo succeeds even when another client nested a former (done) member while the series was stopped. That member is now a subtask with an active `SeriesID`.
  - From then on, any command step that carries the member fails the first loop with FAILED_PRECONDITION. `apply` widens command steps with carried subtasks through `s.tree`. The steps that fail:
    - completing or moving its parent
    - renaming, completing or reordering the member itself
  - Only Unnest or Delete gets the user out, and nothing in the UI hints at that.
  - design.md:601-604 (and the Undo/Redo FAILED_PRECONDITION doc) says this undo must fail: "undoing a stop after another client … nested a former member".
- **Expected outcome:**
  - When a step makes a series active that is not active now (a non-nil `seriesAfter` row whose id isn't in the active index), the step fails with ErrPrecondition if any live task with that `SeriesID` is a subtask. The failed undo or redo keeps its step, like the other undo rejections.
  - Scanning the members only on this reactivation path is fine, and so is a member index in `seriesIndex`. Ordinary steps keep the per-touched-task check.
  - With this guard in place the stuck state can't be reached. Leave the first loop's after-only check as it is.
  - Add core tests:
    1. Stop, another client nests a past occurrence, undo the stop: expect ErrPrecondition and the step kept.
    2. The same sequence for a redo of a first set, if it is reachable.
  - Correct the stale "accepted" wording so the docs match the behaviour:
    - the `checkSeries` doc comment
    - ADR `docs/adr/0022-recurring-series.md:77-80` (Consequences)
    - the comment in `internal/domain/task_test.go:270` if it implies the undo is accepted
    - implementation-notes.md line 65 (factory note)
  - The UI needs no change once the state can't be reached.

### FX-2 (from PRAC-3) Rewrap the `generate` doc comment
- **Where:** `internal/core/series.go:205` (about 155 columns).
- **Expected outcome:** the paragraph is wrapped to about 100 columns like the rest of the file. It costs nothing because FX-1 touches the same file. Also rewrap the long lines in the `apply` doc comment at `internal/core/planner.go:839` and `:846` if they are part of this feature's edits.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1 | major (downgraded) | Private `wantCode`/`dayKey`/`get`/`wantLinks` copies remain in the subtasks and dependencies acceptance packages | Round 1 put this out of scope on purpose (FX-5: "Migrating the older packages is not required this round"; CONS-2 deferred), and abstractions.md says "migrates when next touched". The real decision is cross-branch: `Snapshot.Get` here versus `Snapshot.Task` on the reminders branch. It belongs to whichever branch merges second. Raising it now would move the goalposts set in round 1. |

## Rejected
| ID | Reason |
|---|---|
| PRAC-2 | It only happens in the nested-member-of-a-reactivated-series state, which FX-1 makes unreachable. With no such state, `pinned`'s use of `seriesOf` is correct. |
| SPEC-1 | The LastDay clamp is the approved round-1 FX-3 fix for a real overflow, not scope creep. The reviewer says no fix is needed. |
| SPEC-2 | The ADR and proto mention snooze only as a record of its removal, and the spec requires the reserved name. The reviewer says no fix is needed. |

## Re-review scope for next round
architecture (FX-1), practices (FX-1, FX-2), plus consistency and practices as always. Security, UI, spec and api aren't needed: the change is core-only, with docs.

## Learnings candidates
- **Rows that many tasks depend on (ARCH).** When a step brings back a row other tasks depend on (an undo or redo that brings a series or a link back), a "check only the touched tasks" invariant doesn't cover the dependents. The design lists these reactivation paths and says how the invariant is re-checked for them: a scan on that path, or a member index.
- **Guards against becoming something (PRAC).** A guard meant to stop a task from becoming something should compare `before` with `after`, or make sure the state can't arise at all. `apply` widens command steps with carried subtasks, so an after-only check also blocks unrelated edits to tasks that are already in that state.
- **Implementation drift (approver).** If the implementation decides on its own that a design-contract case is "accepted" (here in implementation-notes and the ADR), that is a deviation. Record it as a question at the build gate rather than writing it into the ADR.
- **Computed days stay in range (SEC, carried from round 1, still unrecorded).** Days the core computes must stay within year 1..9999, now enforced by `domain.LastDay`. Belongs in learnings.md.
- **abstractions.md harness row (CONS).** Add `Snapshot.Get`/`Children`, `TaskIDs`, `WantIDs`, `DayKey`, `WantDay`, `WantPhase`, `LinksOf`/`WantLinks` and `WantCode`. Also add the e2e `animates`/`shakes` fixtures, `TaskStore.ruleOf`/`mayRepeat`, and `tree.ts` `mayNest(…, pinned)`. Note that `Snapshot.Get` and `Snapshot.Task` (reminders) do the same job, so one goes when the branches merge.

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series_test.go
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/docs/adr/0022-recurring-series.md
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/design.md (lines 391-393, 601-604)
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/review/round-2/
