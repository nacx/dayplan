## Reviewer: API
## Scope checked
I reviewed the diff ca09ddf..HEAD in /Users/nacx/src/git-worktrees/dayplan-recurring-tasks. That covered `api/dayplan/v1/planner.proto`, `api/buf.yaml`, the regenerated OpenAPI file, `internal/adapter/connectapi/{server,convert}.go`, `internal/core/{core,planner,series}.go` and `test/acceptance/recurring-tasks/errors_test.go`. I compared everything against conventions.md → API / Protobuf and the existing PlannerService RPCs.

I ran these commands read-only from `api/`:
- `buf lint`: exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '<git-common-dir>#ref=ca09ddf…,subdir=api'`: exit 0

The breaking check uses the new buf.yaml rules (FIELD_NO_DELETE_UNLESS_NUMBER/NAME_RESERVED). Under plain FILE rules, removing field 9 would be a break. settled.md covers it: the snooze removal and the design-gate approval of the buf.yaml change.

I traced one request end to end: SetRecurrence goes through the validate interceptor (`server.go:47`), then `ruleFromProto`, then `core.SetRecurrence`, then `toConnectError`. Every documented code matches what the handler returns: INVALID_ARGUMENT for a bad rule or UUID (the core checks these again), NOT_FOUND via `get`, ALREADY_EXISTS from ErrConflict on a used series_id, and FAILED_PRECONDITION for a subtask or for a done task outside a series. The acceptance tests in `errors_test.go` cover these codes.

What I found consistent with the project:
- **REST:** the paths `:setRecurrence` and `:stopRecurrence` are lowerCamelCase with `body: "*"`, like the other task custom verbs.
- **Validation:** `client_id` is checked by min_len/max_len. The optional `series_id` uses the same `uuid` + `IGNORE_IF_ZERO_VALUE` pattern as `AddTask.task_id`. Every input in Recurrence has a bounded rule: Weekly.days (1–7, unique, `defined_only` + `not_in: [0]`), every-n-days 1–365, every-n-weeks 1–52, day of month 1–31, and the cadence oneof is required.
- **Numbers:** counts use `int32`, as the conventions require.
- **Field numbers:** no field number is reused, and field 9 is reserved by both number and name.
- **Docs:** every element has a doc comment, and generated code is committed (`make check` is clean).

## Findings
### API-1 [minor] Doc comments contradict SetRecurrence's no-op and task-carrying behaviour
- Where: `api/dayplan/v1/planner.proto:315-316` (SetRecurrence RPC doc), `api/dayplan/v1/planner.proto` Task.series_id doc (field 18), `internal/adapter/connectapi/server.go` SetRecurrence (`Series: seriesToProto(res.Change.Series)`)
- Rule: conventions.md → API/Protobuf "Docs (required)": comments say meaning, defaults and limits. Review checklist: codes and behaviour match the doc comments.
- Evidence:
  - Task.series_id says "every response (except link candidates) … that carries the task also carries its series in series". A no-op SetRecurrence returns the task with its series_id, but `series` is empty (SetRecurrenceResponse.series even says "Empty on a no-op").
  - The RPC doc says "The response carries the series; on a new series, also the task". That reads as if `task` were present only on a new series, but the handler always sets `Task`.
  - The behaviour itself is settled ("SetRecurrence keeps Change.Series (empty on no-op)", slice 4). Only the wording conflicts. No client breaks, because a no-op doesn't change the client's series map.
- Fix: in Task.series_id, add "except link candidates and a no-op SetRecurrence". In the RPC doc, say "The response carries the task and, unless it is a no-op, the series."

### API-2 [minor] Proto doc comments are wrapped wrongly in DeleteTask and MoveTask
- Where: `api/dayplan/v1/planner.proto:182` (136 columns), `api/dayplan/v1/planner.proto:170-171`
- Rule: conventions.md → API/Protobuf "Comment width": wrap at ~100 columns, because `buf format` does not reflow comments.
- Evidence:
  - The DeleteTask doc line "the changes to the linked tasks are delivered through WatchChanges. When the task is the open occurrence of a repeating series, the" is 136 columns. It is the only new line over 100; the other six long lines in the file are CEL expressions that were already there.
  - MoveTask breaks a sentence early at "under a parent. Reordering a subtask among its" and continues on the next line.
- Fix: reflow both paragraphs to ~100 columns, then run `make gen` (the comments reach the generated Go, TS and OpenAPI).

## Learnings candidates
- conventions.md → API/Protobuf "Breaking changes" (line 81) is stale. It still says "Retire a field by `[deprecated = true]` (never removed)" and cites `Task.snoozed_until`. This feature, with user approval, removed field 9 behind `reserved 9; reserved "snoozed_until";` and changed `api/buf.yaml` to use FIELD_NO_DELETE_UNLESS_NUMBER_RESERVED + FIELD_NO_DELETE_UNLESS_NAME_RESERVED (with an `except` for FIELD_NO_DELETE). The rule should now read: deprecate while the field is still in use; to remove a field, reserve its number and name, and `make breaking` enforces that.
- The comment-width rule (conventions.md line 83) depends on reviewers catching it. A one-line check in `make lint` that flags `//` comment lines over 100 columns in `api/**/*.proto` would enforce it mechanically.
