## Reviewer: API
## Scope checked
I checked the `WatchTask` contract: `api/dayplan/v1/planner.proto` (RPC, `WatchTaskRequest`, `WatchTaskResponse`, and the doc fixes on `DayTask` and `LinkCandidate`), the generated OpenAPI, `internal/adapter/connectapi/server.go` and `convert.go`, `internal/core/taskview.go` and `core.go`, the `validate_test.go` cases, and the Android client's stream timeout in `CoreHolder.kt:108`. I compared it with the existing `WatchDay`, `WatchDays`, `WatchDayCounts` and `GetSnapshot` contracts and with the design's API section and `settled.md`.

I ran these read-only in `/Users/nacx/src/git-worktrees/dayplan-android-details/api` through the pinned `go tool -modfile=../tools/go.mod buf`:
- `buf lint`: OK
- `buf format --diff --exit-code`: OK
- `buf breaking --against '../.git#ref=c163f38bd6e793ae21182a5a8677b3e6279edd5f,subdir=api'`: OK. The change is additive only (a new RPC and new messages).

I traced one request end to end:
1. The protovalidate rule `string.uuid` on `task_id` rejects a bad ID, and `Service.WatchTask` checks it again with `canonicalUUID` (`ErrInvalid`).
2. The handler forwards through `watchView`: it sends the current view first, then only the latest one, so a slow reader is never dropped. A view that only differs in revision is not sent (`sameTaskView`).
3. `taskViewToProto` sends only `revision` and `deleted` for a missing or deleted task. The task keeps its notes; subtasks and related tasks have their notes cleared (`dayTaskToProto`, `related[i].Notes = ""`). `series_id` is set by `taskToProto`.
4. On Android the stream has no timeout: `timeoutOracle` returns null for anything that isn't a unary call.

What the code does matches the doc comments and the design's proto snippet: field numbers, the in-band `deleted` flag from the first message (no NOT_FOUND), the error codes, the ordering ("in task.links order" matches how `relations` sorts links: role, then the other task's ID), and the notes bound wording ("at most 100000 characters", as on `Task.notes`). The view has no cap, by design; `settled.md` records that ("uncapped, bounded by one task's fan-out", ADR 0045), so I don't raise it.

## Findings
### API-1 [minor] Unclear doc comment on `WatchTaskResponse.subtasks`
- Where: `/Users/nacx/src/git-worktrees/dayplan-android-details/api/dayplan/v1/planner.proto` (`WatchTaskResponse.subtasks`, field 5)
- Rule: protobuf Review checklist, every field's doc comment is unambiguous.
- Evidence: the comment reads "as in WatchDay: notes empty, has_notes set (empty on a subtask)." The bracket comes right after `has_notes`, so it reads as "has_notes is empty on a subtask." It actually means the `subtasks` list is empty when the watched task is itself a subtask (`TaskView.Subtasks` in `internal/core/taskview.go` says "empty on a subtask"). The same text is in the generated OpenAPI description.
- Fix: reword it, for example: "Every live subtask, completed ones included, by (rank, id), as in WatchDay (notes empty, has_notes set). Empty when the task is itself a subtask." Then regenerate.

## Learnings candidates
- none
