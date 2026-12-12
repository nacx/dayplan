## Reviewer: API
## Scope checked
I reviewed the diff from bfa446f to HEAD in `api/dayplan/v1/planner.proto`: the new `GetPendingCount` and `WatchPendingCount` RPCs and their four messages. I compared them with the exemplar `PlannerService` (the `GetSnapshot` GET binding and `NO_SIDE_EFFECTS`, the empty `WatchChangesRequest` and the unbound `WatchChanges` stream) and with conventions.md → API/Protobuf. I checked the generated OpenAPI. I traced both RPCs from end to end: `connectapi/server.go:202-232` → `core/pending.go` → `core/planner.go` `publish`/`notifyPending` → `main.go` (the Dock badge is a permanent in-process watcher).

Commands I ran read-only in `api/` (via `go tool -modfile=tools/go.mod buf`):
- `buf lint`: exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '../.git#ref=bfa446f…,subdir=api'`: exit 0, additive only

The contract shape follows the project's conventions:
- GET `/v1/pendingCount`; settled.md records the path and the `int32` type.
- Each RPC has its own request and response message. The empty requests follow the `WatchChangesRequest` precedent.
- The streaming RPC has no REST binding.
- Every new element has a doc comment.
- There are no untrusted input fields, so no validation rules are needed.

## Findings
### API-1 [blocking] WatchPendingCount silently stops updating existing watchers when a new watcher registers after midnight but before the day watcher fires
- Where: `internal/core/pending.go:48-56` (registration), `pending.go:113-122` (`watchDay`), `pending.go:84-100` (`notifyPending`)
- Rule: The `WatchPendingCount` contract (`api/dayplan/v1/planner.proto:152-158`) says it sends "each new value whenever it changes, because of any client's change or because the local day rolled over". It also breaks AC-4 (notified at midnight) and review checklist item 4 (handlers enforce what the contract promises).
- Evidence: Each registration recounts for the current day. It overwrites the shared `s.pending` and `s.pendingDay` but sends the new value only to the new channel. Concrete failure:
  1. The Dock badge (`main.go:152`) is watching and last received 5 for day D.
  2. Local midnight passes. The day watcher has not run yet. After a sleep/wake the monotonic timer can lag, and the `DefaultDayCheck` backstop is up to 30 s, so the window is real.
  3. Any API client (or a test) calls `WatchPendingCount`. Registration recounts for D+1 and gets 3. It sets `s.pending=3` and `s.pendingDay=D+1`, and sends 3 only to the new client.
  4. `watchDay` fires. `DayOf(now) == s.pendingDay`, so it calls nothing.
  5. Later, `publish` → `notifyPending` compares against `s.pending=3`. If the count is still 3, nothing is sent.

  The badge stays at yesterday's 5 until some later change moves the count away from 3. No test covers this: `TestWatchPendingCountRecountsOnEveryWatch` uses one watcher at a time, and `TestWatchPendingCountDayRollover` uses one watcher.
- Fix: When registering while others already watch, do the fan-out instead of only overwriting state. For example, register `ch` first, then run the `notifyPending` logic (recount, update `pendingDay`, fan out to every subscriber if the count changed). The new channel must still get its primed value even when the count did not change. Add a core test: watcher A registers, the clock moves past midnight, watcher B registers before the day check, and A must receive the new count.

### API-2 [minor] GetPendingCount documents "Errors: none in normal operation" without naming the code the handler can still return
- Where: `api/dayplan/v1/planner.proto:147`, `internal/adapter/connectapi/server.go:204-207`
- Rule: protobuf.md Design checklist ("document the codes each RPC returns"). conventions.md → Errors (unknown errors become `CodeInternal`).
- Evidence: The handler maps any core error through `toConnectError`. That means INTERNAL today, and possibly CANCELED or DEADLINE_EXCEEDED if the core ever honours ctx. The doc comment does not name INTERNAL. `WatchPendingCount` also does not say that the stream ends with OK (a nil return), not ABORTED, on server shutdown. Clients that copy the `WatchChanges` pattern (resubscribe on end) need to know this.
- Fix: Change the comment to say "Errors: INTERNAL only on an unexpected core failure". On `WatchPendingCount`, state that the stream ends with OK when the server shuts down and that clients should resubscribe if they still want updates.

## Learnings candidates
- Core watch APIs with "latest value, only on change" semantics keep shared last-sent state. Any path that recomputes that state (a new registration, a reconnect) must fan the change out to every existing subscriber, not just the caller. Otherwise the shared state no longer matches what earlier subscribers have seen. Worth adding to conventions.md → Concurrency/Change stream, next to the `WatchChanges` rules.
