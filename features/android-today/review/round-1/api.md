## Reviewer: API
## Scope checked
I reviewed the `api/dayplan/v1/planner.proto` changes: the new `WatchDay` RPC, `WatchDayRequest`, `WatchDayResponse`, `DayTask`, `DayCounts`, and the edited `Task.series_id` comment. I also read the generated Go, Kotlin, TS and OpenAPI output, the handler in `internal/adapter/connectapi/server.go` and `convert.go`, the core in `internal/core/dayview.go`, how the Kotlin client uses `revision` in `TodayViewModel.kt`, and the bridge's `Open(zone)` change. Everything was compared against conventions.md (every stream sends an opening message, streams have no REST binding, side records like `series` listed per carrying message, the error-code split) and the existing `WatchPendingCount` RPC.

Commands I ran read-only in the worktree, under `api/`, all exit 0:
- `buf format -d --exit-code`
- `buf lint`
- `buf breaking --against '../.git#ref=79ee9b3c…,subdir=api'`

`checks.md` also records `make breaking` against origin/mobile at exit 0. The change only adds things, so no break needs a settled decision.

I traced one request end to end. `Server.WatchDay` gets the core's channel. The core sends the current view first, so the client knows the watch is live. After that it sends the latest view only when something other than `revision` changed, and it drops an unread view rather than falling behind, so it never aborts. The handler converts each view, blanks `notes` and sets `has_notes`, and ends cleanly on cancel or when the channel closes. The request has no fields, so there is nothing to validate; the protovalidate interceptor still applies through `NewHandler`. Like every other `PlannerService` RPC it is served on the same local mounts (`main.go`, bridge, harness), so its authorization exposure is unchanged.

Other contract points that hold up:
- `series` is listed only for top-level tasks, which is correct: the core refuses an active series on a subtask (`internal/core/series.go:398-444`).
- `counts` includes the tasks the cap leaves out, and `omitted` behaves as documented (whole top-level entries, cut from the end).
- `google.type.Date` for `day` matches the rest of the API.
- An empty request message leaves room for the optional `day` field already planned for navigation.
- Field numbers, naming and doc comments are clean.

The size bound is settled and I did not re-raise it.

## Findings
### API-1 [minor] The `WatchDayResponse.revision` comment implies more than the stream guarantees
- Where: `api/dayplan/v1/planner.proto` (WatchDayResponse.revision, about line 1204); `internal/core/dayview.go:106` (`sameDayView` ignores Revision)
- Rule: protobuf review checklist, "Every message, field… has a doc comment" (the contract must be accurate); conventions.md line 97 (stream semantics are documented)
- Evidence: The comment says to "compare with a mutation response's revision to know whether the view reflects it". But a commit that doesn't change the view sends no new view, so a view's `revision` can stay below a mutation's revision even when the view already reflects that mutation. For example: a view arrives at rev 5, commits 6 and 7 land on other days, then a no-op `SetCollapsed` answers rev 7. No new view arrives until something visible changes. The Kotlin client handles this safely: it keeps an override that matches the stored value until the next view (`TodayViewModel.kt:154-164`), so nothing goes wrong on screen. A future client that waits for `view.revision >= R` before settling could still wait indefinitely.
- Fix: Reword the comment to say that `revision >= R` means the view includes mutation R. Then add that a lower revision doesn't mean it doesn't: views are sent only when their content changes, so a mutation that doesn't alter the view may never produce a view at or above R.

### API-2 [minor] The `Task.notes` comment doesn't mention that day views leave notes empty
- Where: `api/dayplan/v1/planner.proto:518-519` (`Task.notes`)
- Rule: protobuf checklist, field docs (they become the API reference and OpenAPI); this diff updated `Task.series_id` for day views but not `notes`
- Evidence: `Task.notes` says "empty when there are none". Inside `DayTask.task` it is always empty (`convert.go` `dayTaskToProto` sets `task.Notes = ""`), and only `DayTask` documents that. A reader of the `Task` reference or the OpenAPI schema alone would take an empty `notes` in a day view to mean the task has no notes.
- Fix: Add to the `Task.notes` comment: "always empty in a day view (DayTask.task); see DayTask.has_notes."

## Learnings candidates
- conventions.md line 9 still says stream handlers raise `Aborted` inline (`server.go:326,528`) as if every stream did. `WatchDay` and `WatchPendingCount` are latest-value streams that never abort. The brain could state the two stream kinds: replay streams that end with ABORTED when the client falls behind, and latest-value streams that never abort. It could also note that a latest-value stream which skips content-identical views doesn't advance `revision` with every commit.
