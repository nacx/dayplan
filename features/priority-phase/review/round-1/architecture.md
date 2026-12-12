## Reviewer: architecture
## Scope checked
I reviewed the Go diff for b449b40..HEAD line by line: proto, connectapi, core (core.go, planner.go, undo.go), domain, harness, the priority, today-list and dock-badge acceptance folders, and the ADR 0013, architecture.md and design.md doc edits. I also read the UI diff (tasks.svelte.ts UndoMirror, TaskRow, TaskList, priority.ts, tokens.css). I compared all of it with design.md, settled.md, implementation-notes.md, the brain files (architecture, abstractions, conventions, learnings) and ADRs 0011, 0013 and 0014. I checked main's state with git log and git show; main has no `harness/helpers.go`. I relied on checks.md for lint, test and e2e and did not re-run them.

The dependency rules hold:
- Domain stays pure.
- The core takes domain types only.
- Proto mapping (`priorityFromProto`) stays in connectapi.
- Errors go through `toConnectError`.
- The UI reaches the core only through the generated client.

Placement follows the Add-a-command recipe. Every write goes through `Service.apply`. The core `history.merges` and the TS `UndoMirror.#merges` match the design's merge rule exactly. The ADR 0013 amendment landed in the same change as `push`.

## Findings
### ARCH-1 [blocking] The snapshot paging helper is copied into a second feature folder instead of moved into the harness
- Where: test/acceptance/priority/helpers_test.go:73-136 (`snapshot`, `equal`, `find`, `ids`, `today`); also `setNotes` at :45-57
- Rule: conventions.md, Testing, "Shared acceptance helpers" (confirmed: dock-badge learn 2026-12-02). It says "Add a new generic helper to the harness, not to a feature folder." Severity table: "duplicates an existing abstraction" counts as blocking.
- Evidence: The `snapshot` type and its `equal`/`find`/`ids` methods are a verbatim copy of test/acceptance/today-list/helpers_test.go (`snapshot`, `equal`, `find`, `ids`). The `today()` paging loop copies today-list's `snapshotRange`, without the page-size parameter. `setNotes` is a second copy of today-list's `setNotes`, differing only in the return type. In slice E1 the branch created `test/acceptance/harness/helpers.go` and moved `start`/`remove`/`dayOffset` there because they were generic, yet the most generic helper of all was copied. After this change there are two copies of the snapshot reader. The brain also records drag-reorder moving this same reader into the harness as `TodayList`/`SnapshotRange` → `Snapshot{Find, IDs, Equal, SameTasks}`.
- Fix: Move `snapshot` and `snapshotRange`/`today` from today-list into `harness/helpers.go` as `Snapshot` (with `Find`, `IDs`, `Titles`, `Equal`, `SameTasks`), `SnapshotRange(t, c, from, to, pageSize)` and `TodayList(t, c)`. These are the names conventions.md already lists, which keeps the later merge with drag-reorder trivial. Migrate both folders to them. Keep only `priorityOf` (built on `harness.TodayList`) in the priority folder. A shared `SetNotes` can go into the harness in the same move.

### ARCH-2 [minor] design.md's data-model section contradicts its reuse analysis, and implementation-notes don't record which one the code follows
- Where: /Users/nacx/src/dayplan/.factory/features/priority-phase/design.md:410-411 vs :419
- Rule: learnings.md, "Design precision: prose, diagrams and contracts must agree" (confirmed), and the item about updating design.md when a slice deviates.
- Evidence: Line 410 says "The only store change is the range check, which now calls `Priority.Valid()`". Line 419 (and settled.md) says the store keeps its own int check because the int8 conversion wraps first. The code follows line 419: there is no store diff. implementation-notes.md doesn't mention it.
- Fix: Change design.md:410-411 to "No store change" (or add a line to implementation-notes saying the code follows the reuse analysis).

### ARCH-3 [minor] The comment on `step.taskID` still describes it as session-only
- Where: internal/core/undo.go:45
- Rule: Accurate doc comments. `taskID` is now part of the per-kind merge key (`merges`, undo.go:103).
- Evidence: The comment reads `// the task the session edits, for coalescing`. `taskID` is set for every step by `change()` and now also decides whether priority runs merge.
- Fix: Change it to `// the task the step changes, for coalescing`.

## Learnings candidates
- conventions.md (Testing, shared acceptance helpers) and abstractions.md (test helpers table) describe a harness that contains `TodayList`/`SnapshotRange`/`Snapshot`, "migrated in drag-reorder round 1". That branch hasn't merged into main, so a feature branched from main doesn't have those helpers. The brain should mark this entry as pending until drag-reorder merges. Or, better, the first branch that needs the snapshot helper extracts it under those exact names. abstractions.md's "per-feature helpers | test/acceptance/today-list/helpers_test.go" row is also stale now that `harness/helpers.go` exists.
- Proposed design rule: when a design picks helpers to "extract", it lists every generic helper the new feature folder would otherwise copy (snapshot readers included), not just the ones named by an earlier note.
