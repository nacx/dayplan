## Reviewer: API
## Scope checked
I reviewed the `api/dayplan/v1/planner.proto` diff (the new WatchDays and WatchDayCounts RPCs and messages, and the wider DropTask), the regenerated OpenAPI, Go, TS and Kotlin output, `internal/adapter/connectapi/{server,convert,validate_test}.go`, `internal/core/{watch,dayview,drop,core}.go`, and the Android caller (`TodayViewModel.kt`, `CoreHolder.kt` stream timeout). I compared them with the project's API/Protobuf conventions (`conventions.md` lines 88-112) and `settled.md`.

I ran these read-only in the worktree's `api/` through `go tool -modfile=…/tools/go.mod buf`:
- `buf format -d --exit-code`: exit 0
- `buf lint`: exit 0
- `buf breaking --against '<repo>/.git#ref=b9c807a4…,subdir=api'`: exit 0

I traced one request end to end: Android `WatchDaysRequest(from = Monday, count = 7)` → protovalidate interceptor (`server.go:47-48`: CEL date range, required `from`, count 1..7) → `dayFromProtoStrict` (impossible date → INVALID_ARGUMENT) → `core.validPeriod` (zero from, n out of range, period past 9999-12-31 → ErrInvalid) → `watchView` (sends the current value first, as the convention requires) → `forward`.

What checks out:
- The codes match the doc comments, and `TestPeriodValidation` covers every rule, including the CEL rules through the real interceptor.
- Count is bounded on both sides.
- The streams have no REST binding and no stream timeout on Android, as the conventions say.
- Nesting `WatchDayResponse` inside `WatchDaysResponse` was a deliberate design choice (design.md:475), so I don't raise it.
- Dropping the `drop_task.point` rule makes the API accept more requests, without breaking the wire format. The plan approved this DropTask widening (settled.md [plan]). The core check and the OpenAPI text were removed in the same change, and nothing references the rule any more.

## Findings
### API-1 [minor] DropTaskRequest.task_id doc still says the task must be shown in the view of day
- Where: /Users/nacx/src/git-worktrees/dayplan-android-calendar/api/dayplan/v1/planner.proto:1358
- Rule: conventions.md API/Protobuf "Docs (required)": every comment states meaning and limits, and any API change keeps the docs it touches accurate.
- Evidence: the field comment reads "Task to place (UUID): a top-level task or a subtask shown in the view of day." The RPC doc (planner.proto:314-338) and `resolveDrop` (`internal/core/drop.go:101-104`, `cellDrop`) now accept an open task that the view of day does not show (one dragged from another day's view). Only a completed task outside the view gets FAILED_PRECONDITION. The field doc now contradicts the RPC doc, and the generated OpenAPI, Go, TS and Kotlin docs carry the stale text.
- Fix: reword it, for example "Task to place (UUID): a top-level task or a subtask; one the view of day doesn't show is an open task dragged from another day's view." Then run `make gen`.

## Learnings candidates
- none
