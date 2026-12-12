## Reviewer: API
## Scope checked
I reviewed the round-2 diff c00cde2..HEAD: `/Users/nacx/src/git-worktrees/dayplan-today-list/api/dayplan/v1/planner.proto` (rpc doc comments), the regenerated `dayplanv1connect/planner.connect.go`, `ui/src/gen/dayplan/v1/planner_pb.ts` and `api/openapi/dayplan.v1.openapi.yaml`, and the core changes in `internal/core/{core,planner}.go` and `internal/domain/task.go` (character counting, session cap, client-chosen ID check). I also read the tests in `internal/core/planner_test.go` and the new `test/acceptance/today-list/errors_test.go` (`TestAC11_LimitsCountCharacters`). I checked all of this against round-1 API-1 and API-3 and verdict items FX-1 and FX-5, and against settled.md.

I ran these read-only in `api/`, using the pinned `go tool -modfile=tools/go.mod buf`, because there is no global `buf` binary:
- `buf format -d --exit-code`: exit 0
- `buf lint`: exit 0
- `buf breaking --against '../.git#ref=c00cde2,subdir=api'`: exit 0
- `buf breaking --against '../.git#branch=main,subdir=api'`: exit 0

checks.md also reports `make check` with a clean tree, so the generated code matches the proto.

## Findings
No findings.

What I verified:
- **API-1 / FX-1 is resolved.** The core now counts code points with `utf8.RuneCountInString` for the title, notes and client. This matches protovalidate `max_len` and CEL `size()`, and the domain and core docs now say "characters". I traced one request end to end. An AddTask with 1000 copies of "日" passes protovalidate (`max_len: 1000` counts code points), then passes `validTitle`, and it round-trips. With 1001 characters it returns INVALID_ARGUMENT and the snapshot is unchanged (acceptance test `TestAC11_LimitsCountCharacters`). UpdateTask goes through the same path with multibyte notes up to the limit.
- **The core now checks client-supplied values the proto already validates.** It caps `UpdateTask.Session` at 64 characters, matching `edit_session` `max_len: 64`, and it checks that a client-chosen AddTask ID is a UUID, matching `task_id` `string.uuid`. Both return `ErrInvalid`, which maps to INVALID_ARGUMENT in `internal/adapter/connectapi/server.go:181`. Neither check changes the contract.
- **API-3 / FX-5 is resolved.** The AddTask rpc and `Planner.AddTask` comments now describe the `after_task_id` placement. Every mutating RPC lists its error codes, and they match `toConnectError`:
  - INVALID_ARGUMENT for every mutating RPC
  - NOT_FOUND for an unknown or deleted task, including DeleteTask on an already-deleted task
  - ALREADY_EXISTS for a reused `task_id`
  - ALREADY_EXISTS or NOT_FOUND from an undo or redo step that can no longer be applied

  The OpenAPI descriptions were regenerated to match.
- **No wire changes.** The proto diff only touches comments: no field numbers, types or names changed, and `buf breaking` passes against both the base and main.

## Learnings candidates
- none. Round 1 already proposed the "text limits count characters in every layer" and "the core validates client-chosen IDs and sessions" rules, and this round confirms both.
