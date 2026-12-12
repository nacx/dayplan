## Reviewer: architecture
## Scope checked
I reviewed fc24da0..HEAD (a2d3cdc), the round-1 fix commit, against the round-1 verdict fix brief (FX-1 to FX-7), settled.md, implementation-notes.md ("Review round 1 fixes"), conventions.md (Testing, "Shared acceptance helpers"; ADR 0010 line), abstractions.md (Test helpers) and design.md:410. I read the full diff of `internal/`, `ui/src/lib/components/TaskRow.svelte`, `test/acceptance/harness/helpers.go` and both migrated helper files. I spot-read the priority `undo_test.go`. I grepped `test/` for leftover local `snapshot`/`today`/`snapshotRange`/`setNotes` copies and found none. The remaining raw `GetSnapshotRequest` calls are in the paging, error and harness self-tests, which exercise the RPC itself. I relied on round-2 checks.md for lint/test/e2e/build/check (all exit 0) and did not re-run them.

What I found:
- **FX-1 (ARCH-1) is resolved.**
  - `test/acceptance/harness/helpers.go` now exports `Snapshot` (`Find`/`IDs`/`Titles`/`Equal`/`SameTasks`), `TodayList`, `SnapshotRange(t, c, from, to, pageSize)` and `SetNotes`. They take `testing.TB` and use the names conventions.md and abstractions.md prescribe.
  - Both feature-folder copies are deleted.
  - The priority folder keeps only its constants, `setPriorityReq`/`setPriority` and `priorityOf`, which is now built on `harness.TodayList`.
  - The call-site changes are mechanical renames.
  - The harness imports only gen/proto packages, so the dependency direction is unchanged.
- **FX-4 is consistent with the boundary.** The nil-priority guard in `internal/adapter/connectapi/server.go` (`SetPriority`) routes `core.ErrInvalid` through `toConnectError`, so the adapter's error mapping stays the single path.
- **FX-5 is consistent with ADR 0010.** Deleting `convert_test.go` restores compliance. AC-7 acceptance covers the mapping.
- **FX-7 is applied.** The `internal/core/undo.go:46` comment and design.md:410 ("No store change") now match the code. ARCH-2 and ARCH-3 are closed.
- **The UI change is styling only.** It touches no dependency or placement rules.
- **FX-6 is covered.** The new subtest is in `test/acceptance/priority/undo_test.go`.

## Findings
None.

## Learnings candidates
- This round confirms the round-1 candidate, which is still open. conventions.md:78 and abstractions.md:54 list `Stop` among the harness helpers and mark the entry "migrated in drag-reorder round 1". On this branch (cut from main) the harness now has `TodayList`/`SnapshotRange`/`Snapshot`/`SetNotes`, but it may not have `Stop` until drag-reorder merges. `SetNotes` is a new shared helper that isn't listed in either brain file. Add `SetNotes` to both lists, and mark entries that come from unmerged branches as pending until they merge.

Paths:
- /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/harness/helpers.go
- /Users/nacx/src/git-worktrees/dayplan-priority-phase/internal/adapter/connectapi/server.go
- /Users/nacx/src/dayplan/.factory/conventions.md
- /Users/nacx/src/dayplan/.factory/abstractions.md
