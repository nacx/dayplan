## Reviewer: API
## Scope checked
I reviewed the API changes in ca09ddf..HEAD in /Users/nacx/src/git-worktrees/dayplan-task-statuses. The files were `api/dayplan/v1/planner.proto` (the new `SetPhase` RPC, its request and response, and three new `Phase` values), the regenerated Go, TS and OpenAPI output, `internal/adapter/connectapi/{server,convert}.go`, `internal/core/{core,planner}.go`, `internal/domain/task.go` and the phase bound in `internal/store/sqlite/store.go`. I checked them against the closest existing RPCs: `SetPriority`, `CompleteTask`, `StartTask`, `StopTask` and `SetCollapsed`.

I ran these read-only from `api/`, with buf from `go tool -modfile=tools/go.mod` as the project does:
- `buf format -d --exit-code`: exit 0
- `buf lint`: exit 0
- `buf breaking --against '../.git#ref=ca09ddf,subdir=api'`: exit 0. The change only adds things: three enum values, one RPC and two messages.

I followed one `SetPhase` request end to end:
1. The validate interceptor runs first (`server.go:47`). It checks the request against the proto rules: client_id 1–64, task_id a UUID, and phase `defined_only` and not 0.
2. `phaseFromProto` rejects anything it can't map with `ErrInvalid`.
3. `core.SetPhase` checks the client and `Phase.Valid()` again, then goes through the shared `setPhase` helper. Setting the phase a task already has returns early with the unchanged revision. Otherwise the change goes through `apply`, which runs the subtask rules.
4. The response has the same shape as `CompleteTask` (task, revision, upserted).

The behaviour matches the doc comments:
- **Error codes:** INVALID_ARGUMENT and NOT_FOUND, as documented. `test/acceptance/task-statuses/errors_test.go` covers them: unspecified, out-of-range and negative phases, client_id bounds, malformed, empty, unknown and deleted task ids.
- **Subtask rules:** `internal/core/tree_test.go` covers setting a parent to done or to waiting, a done subtask to waiting, and a waiting subtask to doing.
- **Existing RPCs on a waiting task:** `StartTask` and `CompleteTask` change it. `StopTask` and `UncompleteTask` leave it unchanged, which matches the updated doc comments.

The design is consistent with the project's existing RPCs:
- **REST path:** `POST /v1/tasks/{task_id}:setPhase` with `body: "*"`, the same shape as `:setPriority` and `:setCollapsed`.
- **Messages:** the request and response are dedicated messages, not shared with other RPCs.
- **New enum values:** appended with new numbers; no existing number is reused.
- **Phase field:** not `optional`, unlike `SetPriority`. That is right here: for priority, 0 means "clear", but for phase, 0 is invalid.
- **Docs:** every new RPC, message, field and enum value has a doc comment. The `Phase` enum doc now says that every value except DONE is open (carries over, counts as pending, keeps blocking dependents), which the existing pending and blocked docs rely on.
- **Generated code:** the OpenAPI output includes `/v1/tasks/{taskId}:setPhase`. The `make check` run listed in checks.md passed (exit 0).

## Findings
None.

## Learnings candidates
- none
