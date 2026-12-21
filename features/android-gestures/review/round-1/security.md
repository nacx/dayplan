## Reviewer: security
## Scope checked
I read the diff range 72283e5..04cc4a1 from the round-1 diff.patch and checked it against the source. Files examined: `api/dayplan/v1/planner.proto` (the DropTaskRequest and WatchDayRequest.day validation rules), `internal/adapter/connectapi/server.go` and `convert.go` (dayFromProtoStrict), `internal/core/drop.go`, `dayview.go`, `planner.go`, `core.go`, `internal/domain/task.go`, plus the Android `MainActivity`, the TodayViewModel wiring and the new accessibility actions. I also checked where the planner handler is mounted (`main.go:100`, `mobile/bridge/bridge.go:176`, both behind `validate.NewInterceptor()` at `server.go:47-48`) and grepped the diff for new logging, filesystem, intent/extra and dependency changes. Nothing was executed.

Trust boundaries:
- **DropTask and WatchDay.day:** both arrive over the existing PlannerService, which only local, in-process callers reach (the Mac's Wails webview and the Android bridge). It is not reachable from the network, and its exposure matches MoveTask's.
- **Remote state:** none of it enters through this diff. Sync replication of the resulting moves goes through the existing moveLocked/MoveTask path unchanged.

## Findings
None.

What I verified:
- **Input validation:** the request fields are checked twice.
  - protovalidate on the proto: UUIDs on every ID, client_id 1..64 characters, a required and bounded date, the self, distinct and parent rules, and a required drop point.
  - `validDrop` in the core: canonical UUIDs and the same stateless rules.
  - Impossible dates are refused with INVALID_ARGUMENT by `dayFromProtoStrict`, which round-trips through `domain.NewDay`.
- **No out-of-range indexing in `resolveDrop`/`land`/`underParent` (`internal/core/drop.go`):** every `group[after]` / `group[after+1]` is guarded by `after >= 0` / `after+1 < len(group)`. `underParent` rejects a named row that isn't a subtask of the parent before it computes `index(..)-1`. A client-supplied `day` therefore can't panic the core.
- **Object-level checks:** the task, the rows and the parent must exist, be live and appear in the view of the requested day (otherwise NOT_FOUND or FAILED_PRECONDITION). Nesting rules still go through `moveLocked`'s `checkParent`, so DropTask can't produce a state MoveTask would refuse.
- **No new log lines, secrets, intents or extras, and no new dependencies:** no go.mod or Gradle changes. The `filepath.Join` risk trigger is a test-only fixture read (`../../test/fixtures/drops.json` in `ui`/core tests) and involves no user input.
- **Error messages:** they echo only the caller's own IDs and dates, to a local caller.

## Learnings candidates
- none
