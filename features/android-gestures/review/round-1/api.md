## Reviewer: API
## Scope checked
I checked the `api/dayplan/v1/planner.proto` diff (the new `DropTask` RPC and its request/response, `WatchDayRequest.day`, and the doc changes on `WatchDayResponse` and `DayTask`), the regenerated OpenAPI and Go/TS/Kotlin output, and the handlers in `internal/adapter/connectapi/server.go`. I traced one DropTask request end to end through `server.go`, `internal/core/drop.go` (`validDrop`, `resolveDrop`, `land`, `underParent`), `planner.go` (`moveTarget`) and `tree.go` (`checkParent`). I also traced WatchDay through `dayview.go` and `domain.Task.ShownOn`, and looked at the Kotlin caller (`TodayViewModel.drop`) and the acceptance error tests.

I ran these myself, read-only, in the worktree. All exited 0:
- `buf lint`
- `buf format --diff --exit-code`
- `buf breaking --against '<main repo .git>#ref=72283e5,subdir=api'`

The breaking check confirms the change is additive.

How the change compares with the project's exemplars (MoveTask, NestTask):
- **REST path and body:** `post: "/v1/tasks/{task_id}:drop"` with `body: "*"` follows the `:move` / `:nest` pattern.
- **Request/response messages:** each RPC has its own; `DropTaskResponse` mirrors `MoveTaskResponse` field for field.
- **Validation:** the client_id bounds, the UUID rules with `IGNORE_IF_ZERO_VALUE`, and the date-validity CEL are copied from MoveTaskRequest. The message-level CEL rules match the core's stateless checks one to one, and the protovalidate interceptor runs for both RPCs.
- **Error codes:** they match what the doc comments promise:
  - malformed input → `ErrInvalid` → INVALID_ARGUMENT
  - unknown or deleted task → `get` → NOT_FOUND
  - row or parent outside the view, or not in the drop's list → `resolveDrop` / `underParent` → FAILED_PRECONDITION
  - parent is done, or the task has subtasks → `checkParent` → FAILED_PRECONDITION
  - parent is a subtask → `inOrder` (top-level rows only) → FAILED_PRECONDITION

  The acceptance tests `TestAC21_*` and `TestAC2` (Feb 30, month 13, year 0 → INVALID_ARGUMENT) cover these.
- **WatchDay compatibility:** a request with `day` unset (today's Mac client) behaves exactly as before, so old clients are unaffected.

## Findings
### API-1 [minor] DropTask doc says "a completed task never changes day", but a drop under a parent can change it
- Where: `api/dayplan/v1/planner.proto` (DropTask comment: "a completed task never changes day"); `internal/core/drop.go:216-248` (`underParent`); `internal/core/planner.go:662-684` (`moveTarget`)
- Rule: protobuf stack, Design checklist: every RPC's doc comment is its API reference and must match behaviour.
- Evidence: A carried-over task planned for an earlier day but completed today still shows in today's view (`ShownOn`). Dropping it with `parent_task_id` set to one of today's open tasks goes through `underParent`, which returns `Parent: &p.ID`. `moveTarget` then gives it `p.Day`. `checkParent` only checks that the parent isn't done; it doesn't check the task. So the completed task's day changes, against the unqualified sentence in the comment. The behaviour is a faithful port of `order.ts` `underParent`, and the port was approved (`settled.md`, design line 15), so only the wording is off.
- Fix: Limit the sentence to top-level drops, e.g. "at the top level, a completed task never changes day; under a parent it takes the parent's day". Regenerate the OpenAPI.

## Learnings candidates
- none
