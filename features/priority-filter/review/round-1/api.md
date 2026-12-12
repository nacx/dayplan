## Reviewer: API
## Scope checked
I reviewed the whole API change in 5d6fa8e..HEAD:
- `/Users/nacx/src/git-worktrees/dayplan-priority-filter/api/dayplan/v1/planner.proto`: `AddTaskRequest.priority = 7`.
- The regenerated Go, TS and OpenAPI output.
- `/Users/nacx/src/git-worktrees/dayplan-priority-filter/internal/adapter/connectapi/server.go` (`Server.AddTask`).
- `/Users/nacx/src/git-worktrees/dayplan-priority-filter/internal/core/planner.go` and `core.go`.
- The UI store's add path in `/Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/stores/tasks.svelte.ts`.
- The AC-16 acceptance tests in `/Users/nacx/src/git-worktrees/dayplan-priority-filter/test/acceptance/priority-filter/add_test.go`.

I checked these against the conventions in conventions.md (API/Protobuf section), settled.md and design.md §5. Commands, run read-only in `api/` with the pinned buf (`go tool -modfile=tools/go.mod buf`):
- `buf format -d --exit-code`: exit 0
- `buf lint`: exit 0
- `buf breaking --against '../.git#ref=5d6fa8e,subdir=api'`: exit 0

I traced one request end to end:
- The UI calls `TaskStore.add(…, priority)`, which puts the priority on the optimistic task and on `AddTaskRequest.priority` (tasks.svelte.ts:752-762).
- The protovalidate interceptor checks it with `enum.defined_only`.
- `priorityFromProto` returns `ErrInvalid`, which becomes INVALID_ARGUMENT, for an unknown value.
- `core.Service.AddTask` checks `cmd.Priority.Valid()` again (core never trusts the adapter), and the priority is stored on the task.
- It is one command, so one undo step removes the task (unit test and acceptance test both cover this).

## Findings
No findings.

- **Additive and safe to evolve:** the new field uses the next unused number (7), and `buf breaking` passes.
- **Matches the settled design:** an omitted field or UNSPECIFIED means no priority. This is the intended default for a new task, so a plain non-`optional` field with `defined_only` is correct. The `optional` + `required` rule for enum request fields guards against a silent reset on a "set" RPC, and a create has nothing to reset.
- **Rules followed:** the doc comment is under 100 columns, contains no ADR reference and states what an omitted value and an undefined value do. The stateless check gives INVALID_ARGUMENT, as the code-split rule says, and the core repeats it.
- **Callers and output:** the UI uses the generated types, and the regenerated OpenAPI output is committed.

## Learnings candidates
- conventions.md, API/Protobuf, "Enum request fields" (line 79), reads as if it applies to every enum request field. It should say it applies to RPCs that set or change state. On a create request, where an omitted field rightly means the zero-value default (e.g. `AddTaskRequest.priority`, priority-filter), a plain field with `enum.defined_only = true` is correct. Without that note, a later reviewer could wrongly flag this field.
