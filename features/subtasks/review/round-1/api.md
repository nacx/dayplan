## Reviewer: API
## Scope checked
I reviewed the `api/dayplan/v1/planner.proto` diff (the NestTask, UnnestTask and SetCollapsed RPCs; `parent_task_id` on AddTask and MoveTask, where MoveTask's has explicit presence; `Task.collapsed` and `Task.completed_with_parent`; `upserted` on the multi-task responses; `DeleteTaskResponse.removed_ids`). I compared it with the existing exemplars (MoveTask, LinkTasks, SetPriority) and the conventions in `conventions.md`, which cover the code split, two-layer validation, canonical UUIDs and `optional` plus `required`. I traced requests end to end from `connectapi/server.go` (the `validate.NewInterceptor()` is wired in `NewHandler`, which is the only entry point in main, the acceptance harness and the e2e server) to `core/planner.go` (AddTask, MoveTask/moveTarget, NestTask, UnnestTask, SetCollapsed, newRank) and `core/tree.go` (checkParent), and checked the UI client in `ui/src/lib/stores/tasks.svelte.ts` and `TaskList.svelte`.

Commands, run read-only in `/Users/nacx/src/git-worktrees/dayplan-subtasks/api` through `go tool -modfile=tools/go.mod buf`:
- `buf lint` exit 0
- `buf format --diff --exit-code` exit 0
- `buf breaking --against '../.git#ref=9f42b7dd…,subdir=api'` exit 0. Reading the diff by hand agrees: it only adds fields and RPCs, with no renumbering or removals.

The generated Go, TS and OpenAPI files are regenerated in the diff, and `make check` is clean according to `checks.md`.

Verified as OK:
- Every new request field has protovalidate rules, and the core repeats them, including the canonical UUID check.
- The code split follows the convention: an unknown, deleted, done or nested parent gives FAILED_PRECONDITION, NOT_FOUND only covers the task the request is about, and self or equal IDs give INVALID_ARGUMENT.
- `MoveTaskRequest.parent_task_id` has presence and is mapped by `optionalID`.
- `SetCollapsedRequest.collapsed` uses the `optional` plus `required` pattern.
- REST bindings match the existing `/v1/tasks/{task_id}:verb` shape with `body: "*"`.
- Doc comments are present on every new element.

## Findings
### API-1 [minor] AddTask and MoveTask can put a subtask under a collapsed parent without expanding it; only NestTask expands
- Where: `internal/core/planner.go:151-217` (AddTask), `internal/core/planner.go:379-480` (MoveTask); `api/dayplan/v1/planner.proto:385-388` (Task.collapsed doc)
- Rule: spec "Nesting into a collapsed parent expands it" (settled [spec] line 4; spec edge case at line 250); tenet of a headless core with clean seams
- Evidence: the core expands a collapsed parent only in NestTask (`planner.go:548`). AddTask with `parent_task_id` and MoveTask with a new `parent_task_id` leave `collapsed=true`, so the new or moved subtask is hidden from every view. The UI works around this by sending a separate `SetCollapsed(false)` before the add or move (`TaskList.svelte:328`, `:533`, `expandFor`). That makes two requests that are not atomic, and another API client gets the hidden-subtask behaviour. The proto is self-consistent ("changed only by SetCollapsed and by NestTask"), so this is not a contract bug. The gap is between the spec rule and the API surface.
- Fix: either have the core expand the target parent in AddTask and MoveTask too (adding `repeated Task upserted = 3` to AddTaskResponse is wire-safe), or state on AddTask and MoveTask that they do not change the parent's `collapsed` and that clients expand explicitly.

### API-2 [minor] The MoveTaskRequest.day doc no longer matches the behaviour when the task ends up under a parent
- Where: `api/dayplan/v1/planner.proto:678` ("Target day; unset means the task's current day")
- Rule: protobuf checklist: every field doc describes the contract
- Evidence: `moveTarget` (`planner.go:482-504`) returns the parent's day whenever the target parent is non-empty, whether it is given or kept. An unset `day` means the parent's day, which differs from the task's current day when a task is moved under a parent on another day. A `day` that differs from a kept parent's day (for example, moving a subtask to another day without `parent_task_id`) is FAILED_PRECONDITION. The RPC comment touches on this ("A target parent fixes the day"), but the field doc still describes the old semantics.
- Fix: amend the field doc, for example: "Target day; unset means the parent's day when the task ends up under a parent, else the task's current day. Under a parent, a different day is FAILED_PRECONDITION."

### API-3 [minor] AddTask with a parent checks the parent before the task_id conflict, so a retried add can get FAILED_PRECONDITION instead of ALREADY_EXISTS
- Where: `internal/core/planner.go:179-194`
- Rule: AddTask doc: "ALREADY_EXISTS for a task_id ever used"; client-chosen IDs make ALREADY_EXISTS the deduplication signal on retry
- Evidence: `checkParent(cmd.ID, cmd.Parent)` and the day-versus-parent check run before the `s.tasks[id]` conflict check. Scenario: a client adds subtask X under P and the request succeeds but the response is lost. Another client then completes P, which cascades and completes X. The first client retries with the same `task_id` and gets FAILED_PRECONDITION ("parent is done") instead of ALREADY_EXISTS. The same happens if the existing ID has subtasks of its own ("has subtasks"). The impact is small, because WatchChanges still delivers X.
- Fix: run the in-memory `task_id` conflict check before `checkParent`, or say in the doc that structural preconditions take precedence.

## Learnings candidates
- conventions.md, API section: "A command that places a task under a parent (create, move, nest) has the same side effects on the parent (for example, expanding a collapsed parent). Do not put view side effects on only one of the RPCs that can re-parent." This depends on API-1 being accepted as a rule rather than settled as UI-only.
