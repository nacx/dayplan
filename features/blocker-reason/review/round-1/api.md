## Reviewer: API
## Scope checked
I reviewed the API changes in 2a69f65...HEAD in /Users/nacx/src/git-worktrees/dayplan-blocker-reason:
- `api/dayplan/v1/planner.proto`: `PHASE_BLOCKED = 7`, `Task.status_note = 20`, `Task.reopen_phase = 21`, `SetPhaseRequest.note = 4`, the new `SetStatusNote` RPC and its messages, and the rewritten docs for UncompleteTask, StartTask, StopTask, SetPhase and the service conventions block.
- `internal/adapter/connectapi/{convert.go,server.go,validate_test.go}`
- `internal/core/{core.go,planner.go}`, `internal/domain/task.go`
- `internal/store/sqlite/store.go` and migration 0006

I compared everything against the project's API conventions in /Users/nacx/src/dayplan/.factory/conventions.md, using the existing `SetPriority`, `SetCollapsed` and `UpdateTask` messages as the pattern.

I ran these read-only from `api/`, with the project's `go tool -modfile=../tools/go.mod buf`:
- `buf lint`: exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '<git-common-dir>#ref=2a69f65,subdir=api'`: exit 0

Generated code being up to date relies on `make check` passing in checks.md; I did not re-run it.

## Findings
None.

These are the points I checked and found correct:
- **Wire compatibility**: every change only adds something: a new enum value appended at the end, two new Task fields at the next free numbers, a new optional request field and a new RPC. `buf breaking` is clean.
- **Validation**:
  - `SetStatusNoteRequest.note` is `optional` with `required = true`, so leaving it out is INVALID_ARGUMENT rather than silently clearing the note.
  - `SetPhaseRequest.note` keeps presence, so "unset" (use the default rule) and "" (clear the note) are different.
  - Both fields have `max_len: 200` and the one-line CEL rule.
  - `validate_test.go` checks this against the pinned protovalidate runtime, including astral characters, every line-break character and the 201st character before trimming.
- **Second layer of checks**: the adapter rejects a missing note again on its own (`statusNoteFromProto`), and the core repeats both rules (`validStatusNote`, which counts characters and checks line breaks before trimming). `phaseFromProto` rejects unmapped values.
- **One request traced end to end** (SetStatusNote): protovalidate, then `statusNoteFromProto`, then `Service.SetStatusNote`, then the store write.
  - Errors follow the doc: a bad client or note is ErrInvalid (INVALID_ARGUMENT), an unknown task is ErrNotFound (NOT_FOUND).
  - Setting the note the task already has returns the unchanged revision and records no undo step.
- **SetPhase with a note**: the phase and note change as one undo step. SetPhase(DONE) with a note goes through the shared `complete` path, so the series rule still applies.
- **Consistency with existing services**:
  - The REST path `/v1/tasks/{task_id}:setStatusNote` with `body: "*"` follows the lowerCamelCase custom-verb pattern.
  - `SetStatusNoteResponse` has the same shape as `SetPriorityResponse` and `SetCollapsedResponse` (task, revision, series).
  - The new and changed RPCs list their error codes.
  - Every new element has a doc comment, and there are no ADR numbers in proto comments.
- **`reopen_phase`**: it is only sent while the task is done, and is UNSPECIFIED otherwise, as documented. The store rejects an out-of-range or DONE value on load, so PHASE_DONE can't reach the wire.
- **Changed RPC behaviour**: the docs for UncompleteTask, StartTask, StopTask and SetPhase and the service conventions block were rewritten. ADRs 0018, 0019 and 0022 got back-references to ADR 0025.

## Learnings candidates
- none
