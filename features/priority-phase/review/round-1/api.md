## Reviewer: API
## Scope checked
I reviewed the API diff from b449b40 to HEAD: `api/dayplan/v1/planner.proto` (the new `SetPriority` RPC, `SetPriorityRequest` and `SetPriorityResponse`, and the doc change on `UpdateTaskRequest.edit_session`), the regenerated Go, TS and OpenAPI files, `internal/adapter/connectapi/{server,convert}.go`, the core `SetPriority`, the coalescing in `undo.go` and `test/acceptance/priority/errors_test.go`. I compared everything against the exemplar RPCs (`StartTask`, `StopTask`, `CompleteTask`) and the API / Protobuf section of conventions.md.

Commands I ran read-only in `api/`, through the pinned `go tool -modfile=tools/go.mod buf`:
- `buf lint` (STANDARD and COMMENTS): exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '../.git#ref=b449b40…,subdir=api'`: exit 0

I did not run `buf generate` myself, because it writes files. I relied on `make check` passing (exit 0) in round-1/checks.md, which fails when generated code is stale.

I traced one request end to end. protovalidate runs in the interceptor: `client_id` is 1..64, `task_id` must be a uuid, and `priority` is `optional` + `required` + `defined_only`. The handler then calls `priorityFromProto`, which turns an unmapped value into `core.ErrInvalid`. `Service.SetPriority` checks `validClient` and `Priority.Valid()`, and `s.get` returns `ErrNotFound`, which also covers deleted tasks because they are removed from `s.tasks`. `toConnectError` maps these to InvalidArgument and NotFound, matching the codes the RPC's doc comment lists. Setting the priority a task already has returns the current revision without recording an undo step, as documented.

Consistency with the project's conventions:
- It is an intent RPC that maps 1:1 to a core command and an undo entry.
- The REST binding `post: "/v1/tasks/{task_id}:setPriority"` with `body: "*"` has the same shape as `:start`, `:stop` and `:complete`, and the custom verb is lowerCamelCase.
- The response is its own `{task, revision}` message, like `StartTaskResponse`.
- The existing `Priority` enum, with `PRIORITY_UNSPECIFIED = 0`, is reused.
- Every new element has a doc comment.

`settled.md` records the choice of an optional, required field where an explicit UNSPECIFIED clears the priority. It works as described: presence is kept in JSON and binary, and the AC-7 acceptance test covers omitted, out-of-range and negative values.

The `edit_session` doc change describes a behaviour change: Undo and Redo now seal the history. It does not affect the wire format, and ADR 0013 was amended to match.

## Findings
None.

## Learnings candidates
- none
