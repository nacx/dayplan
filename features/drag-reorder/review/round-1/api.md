## Reviewer: API
## Scope checked
I checked the API diff in bfa446f..HEAD: `api/dayplan/v1/planner.proto` (the MoveTask RPC and its request and response messages), the regenerated Go, TS and OpenAPI files, the handler in `internal/adapter/connectapi/{server,convert}.go`, `core.MoveTask` and `ErrPrecondition` in `internal/core/{core,planner}.go`, the UI call site in `ui/src/lib/stores/tasks.svelte.ts`, and the AC-10 acceptance tests in `test/acceptance/drag-reorder/errors_test.go`. I compared the API against the exemplar `planner.proto` (REST paths, `edit_session`/`after_task_id` naming, error mapping), the API/protobuf conventions, and design.md and settled.md.

I ran three commands from `api/` through `go tool -modfile=../tools/go.mod buf`, all read-only:
- `buf format -d --exit-code` exited 0.
- `buf lint` exited 0. It also printed a harmless setpgid sandbox message.
- `buf breaking --against '../.git#ref=bfa446f,subdir=api'` exited 0. The change only adds things, so there is no break.

I traced one request end to end:
1. The connect `validate.NewInterceptor()` applies the protovalidate rules: `client_id` is 1..64 characters, the three task IDs must be UUIDs, the neighbours may be empty, the two CEL rules reject a neighbour equal to the task or to the other neighbour, the date range is checked, and `move_session` is at most 64.
2. `dayFromProtoStrict` turns an impossible date such as 2026-02-30 into `ErrInvalid`.
3. The core checks the same things again: the client, the session length in characters, canonical UUIDs, self and equal neighbours.
4. The core then compares the neighbours with the stored order and returns `ErrPrecondition` when they don't fit.
5. `toConnectError` maps that to `FAILED_PRECONDITION`.

The codes match the RPC doc comment and the design's error table. The acceptance tests cover every listed code and show that a failed call changes nothing and records no undo step. The REST binding `POST /v1/tasks/{task_id}:move` with body `*` follows the existing `:complete`/`:start`/`:stop` bindings. The UI sends the request through the generated client and types. There is no list to paginate.

## Findings
### API-1 [minor] The RPC's error list leaves out the subtask case
- Where: `/Users/nacx/src/git-worktrees/dayplan-drag-reorder/api/dayplan/v1/planner.proto:109-120` (MoveTask RPC comment) vs `:52` (`task_id` field comment)
- Rule: conventions.md API/Protobuf "Docs (required)": each RPC documents the codes it returns. The protobuf stack Design checklist says the same: "document the codes each RPC returns".
- Evidence: The core returns `ErrInvalid` when the moved task is a subtask (`internal/core/planner.go:298-300`), which is `INVALID_ARGUMENT`. This matches the design (design.md:240). Only the `task_id` field comment says so ("A subtask is INVALID_ARGUMENT"). The RPC-level "Errors:" paragraph lists the `INVALID_ARGUMENT` causes as "bad UUID or date, a neighbour equal to the task, equal neighbours". That list doesn't mention a subtask, and a subtask is the one `INVALID_ARGUMENT` cause that depends on stored state. Someone reading the generated OpenAPI or the RPC docs gets an incomplete list of codes.
- Fix: Add "or a subtask as the task to move (subtask moves are not supported yet)" to the RPC comment's `INVALID_ARGUMENT` list.

## Learnings candidates
- conventions.md API/Protobuf could record the error split this feature introduced and that design.md and settled.md approved:
  - `INVALID_ARGUMENT` is for failures that don't depend on stored state.
  - `FAILED_PRECONDITION` is for a valid request against a stale view, where the client should refresh and retry.
  - `NOT_FOUND` is only for the resource the request is about, not for IDs it merely references.

  This is the first use of `ErrPrecondition`/`FAILED_PRECONDITION`. The conventions' only example so far is the hypothetical "a cycle in dependencies", so the next intent RPC that references other tasks (dependencies, subtasks #8) should follow this precedent.
