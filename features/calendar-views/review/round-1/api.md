## Reviewer: API
## Scope checked
I reviewed the API surface of f81452d..HEAD. The only proto change is a comment on the MoveTask RPC in /Users/nacx/src/git-worktrees/dayplan-calendar-views/api/dayplan/v1/planner.proto (lines 127-140), plus the matching regenerated files: api/gen/dayplan/v1/dayplanv1connect/planner.connect.go, api/gen/openapi/dayplan.v1.openapi.yaml and ui/src/gen/dayplan/v1/planner_pb.ts. Messages, fields, field numbers, validation rules and REST bindings are unchanged. I followed one request from start to finish: the connectapi MoveTask handler (internal/adapter/connectapi/server.go:168), then core MoveTask, which now carries subtasks with the moved task (internal/core/planner.go:430-442 and descendants() at :794), then the undo merge (internal/core/undo.go push/overlay), then the UI store (ui/src/lib/stores/tasks.svelte.ts:453, :697, :762-838).

Commands run read-only from api/ via `go tool -modfile=../tools/go.mod buf`:
- `buf format -d --exit-code`: exit 0
- `buf lint`: exit 0
- `buf breaking --against '../.git#ref=f81452d…,subdir=api'`: exit 0

checks.md also reports `make lint` and `make breaking` at exit 0. The generated files carry the same comment change as the proto, so they look regenerated, not hand-edited.

## Findings
### API-1 [minor] The MoveTask doc doesn't say the moved subtasks reach clients only through WatchChanges
- Where: api/dayplan/v1/planner.proto:131-132
- Rule: protobuf stack, Design checklist: "Every message, field, RPC and enum value has a doc comment (it becomes the API reference)". Also the project's own pattern: DeleteTask (planner.proto:148-149) and the completion RPCs (:74, :84) each say outright which side effects arrive through WatchChanges.
- Evidence: The new sentence says "A move to another day moves the task's subtasks with it, in the same undo step." But MoveTaskResponse (planner.proto:593-598) still holds only the parent `Task task = 1`, and the handler returns only `res.Task` (server.go:186). The UI store depends on this behaviour: it keeps its predicted day for the subtasks "until the change event brings them" (tasks.svelte.ts:696-698). The service-level convention (planner.proto:35-37) covers this in general terms ("a command's response carries only its own tasks"), so the behaviour is consistent. However, this RPC is the only one with a new side effect, and its doc doesn't name the delivery path the way the other RPCs' docs do. A future client (CLI, phone) could read the response and assume the subtasks stay where they were.
- Fix: Add one clause to the MoveTask comment, e.g. "...moves the task's subtasks with it, in the same undo step; the moved subtasks are delivered through WatchChanges, not in the response." Then regenerate (connect.go, openapi, planner_pb.ts).

## Learnings candidates
- none
