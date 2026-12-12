# Round 1 verdict: FIX
All checks pass (lint, test, e2e, build, check), all 15 ACs are met, and the security and API reviews found nothing. One verified blocking finding remains: the acceptance snapshot reader was copied into the priority folder instead of moved into the harness. That breaks a confirmed convention, so the round can't close. A few small verified items ride along because they are cheap and touch the same files, including one spec wording point (the dot on completed rows is not dimmed).

## Fix brief

### FX-1 (from ARCH-1, CONS-1, CONS-2) Move the snapshot reader and setNotes into the shared harness
- **Where:** `test/acceptance/priority/helpers_test.go`. Copies of `snapshot`, `equal`, `find`, `ids`, `today` and `setNotes` are at about lines 44-136. The originals are in `test/acceptance/today-list/helpers_test.go` (`snapshot`, `equal`, `sameTasks`, `find`, `ids`, `today`, `snapshotRange`, `setNotes`).
- **Problem:** I confirmed the priority folder has a verbatim copy of today-list's `snapshot` type and methods, plus a paging loop that copies `snapshotRange` without the page-size parameter. `setNotes` is duplicated too, with a different return type. conventions.md, Testing, "Shared acceptance helpers" (confirmed) says to add generic helpers to `test/acceptance/harness/helpers.go`, and names `TodayList`, `SnapshotRange` → `Snapshot` with `Find`/`IDs`/`Titles`/`Equal`/`SameTasks`. Those names don't exist in the harness on this branch.
- **Expected outcome:**
  - `harness/helpers.go` exports these, taking `testing.TB` like the rest of the harness:
    - `Snapshot` (methods `Find`, `IDs`, `Titles`, `Equal`, `SameTasks`)
    - `SnapshotRange(t, c, from, to, pageSize)`
    - `TodayList(t, c)`
    - `SetNotes`, with one return type that both callers can use
  - Use exactly these names, so the later merge with the unmerged drag-reorder branch, which uses the same names, stays trivial.
  - Migrate today-list and priority to them and delete both local copies. The priority folder keeps only feature-specific helpers: the priority constants, `setPriorityReq`/`setPriority`, and `priorityOf`, rebuilt on `harness.TodayList`.
  - The migration changes no assertions. Acceptance results are the same before and after.
  - Add a line to implementation-notes.md.

### FX-2 (from SPEC-1, UX-1) Dim the priority dot on completed rows
- **Where:** `ui/src/lib/components/TaskRow.svelte`, done-row styles (about line 356) and `.priority` rules (about lines 484-505).
- **Problem:** The spec says completed tasks "show the dot when visible (dimmed, like the rest of the row)". Only `.row.done .title` is muted, so a done task's red or amber dot stays at full strength.
- **Expected outcome:**
  - A set dot on a `.row.done` row looks visibly dimmed. One way is `.row.done .priority:not(.quiet) { opacity: .5 }`, or a token.
  - The empty-ring hover and selected reveal still works on done rows.
  - No layout shift.

### FX-3 (from UI-1) Give a set priority dot a hover affordance
- **Where:** `TaskRow.svelte`, `.priority` rules.
- **Problem:** A set dot is not `.quiet`, so it gets no `--surface-hover` background, and it looks non-interactive even though a click cycles it.
- **Expected outcome:**
  - Hovering a set dot shows the same hover background as the sibling quiet controls.
  - Optional: while you are in this rule, merge the box model `.priority` shares with `.quiet` into one rule (PRAC-3).

### FX-4 (from PRAC-2) Reject an omitted priority in the handler, not only in the validator
- **Where:** `internal/adapter/connectapi/server.go`, in `SetPriority` (about line 145).
- **Problem:** `GetPriority()` turns an absent optional field into UNSPECIFIED. If the protovalidate interceptor is ever missing, an omitted priority silently clears the task, which contradicts the settled decision and convert.go's "never trusts the validator alone" comment.
- **Expected outcome:** When `req.Msg.Priority == nil`, the handler returns InvalidArgument (`core.ErrInvalid` through `toConnectError`) before mapping.

### FX-5 (from CONS-3) Remove the adapter unit test that conflicts with ADR 0010
- **Where:** `internal/adapter/connectapi/convert_test.go`.
- **Problem:** conventions.md (confirmed, ADR 0010) says adapter mapping is tested only through acceptance. The test was slice-0 scaffolding ("slice 1 may keep or fold it"). The AC-7 acceptance table already covers out-of-range and negative priorities.
- **Expected outcome:** Delete the file. If you believe the unreachable `ErrInvalid` branch needs a unit test, don't delete it. Record the exception in settled.md with the reason instead.

### FX-6 (from TEST-1) Test that a no-op set inside a run doesn't split it
- **Where:** `internal/core/planner_test.go` or `test/acceptance/priority/undo_test.go` (TestAC5).
- **Expected outcome:**
  - The case: set LOW, set LOW again (a no-op), set HIGH, then one Undo returns the task to its original priority.
  - It's a single test, and it passes against the current code.

### FX-7 (from ARCH-3, ARCH-2) Fix two stale comments and docs
- `internal/core/undo.go:45`: the `taskID` comment should read "the task the step changes, for coalescing". It is now part of the per-kind merge key, not session-only.
- `design.md:410-411`: replace "The only store change is the range check, which now calls `Priority.Valid()`" with "No store change". That matches the reuse analysis, settled.md and the code.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | A run that wraps back to its start priority leaves a do-nothing undo step | Verified in theory. It follows the spec ("returns to the priority before the first change of the run"). Popping the step would change the ADR 0013 rule and its TS twin, which is too much churn for an edge case. Note it in the final report as a possible follow-up. |
| PRAC-3 | minor | `.priority` repeats `.quiet`'s box model | Cosmetic. FX-3 may fold it in; it doesn't block. |

## Rejected
None. Every finding checked out against the code.

## Re-review scope for next round
- architecture and consistency (FX-1 blocking)
- practices (always)
- test (FX-1 moves acceptance helpers, so confirm acceptance assertions are unchanged; also FX-6)
- ux (FX-2 and FX-3, a light check)

## Learnings candidates
- **Brain drift on shared helpers.** conventions.md and abstractions.md describe `TodayList`/`SnapshotRange`/`Snapshot` in the harness as "migrated in drag-reorder round 1". That branch isn't on main, so branches cut from main don't have them. The brain should mark entries from unmerged branches as pending until merge. abstractions.md's "per-feature helpers | today-list/helpers_test.go" row is stale now that `harness/helpers.go` exists. (ARCH, CONS)
- **Design rule.** When a design picks helpers to extract, it lists every generic helper the new feature folder would otherwise copy, snapshot readers included, not just the ones an earlier note names. (ARCH)
- **Conventions update.** The "Prediction mirrors" entry and the ADR 0013 pointer still describe undo coalescing as session-only. They should now say kind-based merging (`stepKind` + `merges` + `sealed`), mirrored in `UndoMirror.#merges`. (CONS)

Paths:
- Feature: /Users/nacx/src/dayplan/.factory/features/priority-phase/
- Reviews and checks: /Users/nacx/src/dayplan/.factory/features/priority-phase/review/round-1/
- Worktree: /Users/nacx/src/git-worktrees/dayplan-priority-phase
