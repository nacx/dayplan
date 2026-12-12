## Reviewer: consistency & duplication
## Scope checked
I read the diff b449b40..HEAD for Go core, adapter, domain, harness, acceptance tests and UI. I searched the codebase with grep and listing for each added helper or type (snapshot, setNotes, priority converters, history merging, the TS mirror). I did not run the test suite.

## Findings
### CONS-1 [major] Acceptance `snapshot` type and paging helper copied into the priority folder
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/priority/helpers_test.go:68-130 (`snapshot`, `equal`, `find`, `ids`, `today`); original in /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/today-list/helpers_test.go:75-135
- Rule: conventions.md, Testing, "Shared acceptance helpers": generic helpers go in `test/acceptance/harness/helpers.go` (`TodayList`, `SnapshotRange` → `Snapshot` with `Find`/`IDs`/`Equal`/`SameTasks`), never in a feature folder.
- Evidence: this change moves `Add`, `Start`, `Watch` and similar into the harness, and today-list also deletes helpers (-120 lines). `snapshot` with `equal`/`find`/`ids` and the paging `today` loop are still in today-list. The priority folder adds a second near-identical copy. `harness/helpers.go` has no `Snapshot`, `TodayList` or `SnapshotRange`, even though conventions.md says it does.
- Fix: extract `Snapshot`, `SnapshotRange` and `TodayList` into `harness/helpers.go` and migrate today-list and priority to them. Delete both local copies.

### CONS-2 [minor] `setNotes` duplicated across feature folders with different return types
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/priority/helpers_test.go:44 and /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/today-list/helpers_test.go:64
- Rule: conventions.md, Testing, shared acceptance helpers belong in the harness.
- Evidence: both build an `UpdateTaskRequest` with the `notes` mask. The priority copy returns `*Task` and the today-list copy returns `*UpdateTaskResponse`.
- Fix: if CONS-1 is done, move one `SetNotes` into the harness and use it in both folders.

### CONS-3 [minor] Adapter unit test covers mapping that ADR 0010 says is tested only through acceptance
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/internal/adapter/connectapi/convert_test.go:25
- Rule: conventions.md, "Adapter mapping (field masks, error codes) is tested only through test/acceptance, never by adapter unit tests (ADR 0010)".
- Evidence: `TestPriorityFromProto` asserts the `ErrInvalid` mapping of an unknown enum value in a package-level unit test. It is the first test file in the adapter package. An out-of-range value can't be sent through the client if protovalidate rejects it first, which may be why the author wrote a unit test. If so, record that as a settled decision.
- Fix: cover it through `test/acceptance/priority/errors_test.go` if the validator lets the value through. Otherwise note the exception.

## Learnings candidates
- conventions.md lists `TodayList`, `SnapshotRange` and `Snapshot` in the harness helpers, but they don't exist there. Either finish the migration (CONS-1) or correct the convention.
- conventions.md says history coalescing is by session only. It now has `stepKind` and a `sealed` flag in `history.merges`, mirrored in `UndoMirror.#merges`. Update the "Prediction mirrors" entry and the ADR 0013 pointer.
- Priority-dot color tokens are named `--priority-low`, `--priority-med` and `--priority-high`. This is a naming nit (`med` vs `medium`), too small for a rule.

The core and UI logic otherwise follows the canonical patterns. These include the sentinel errors, the `toConnectError` path, intent RPCs, the optimistic overlay with a mirror twin that has cross-checked tests, and the tokens. I found no duplication of an existing abstraction.
