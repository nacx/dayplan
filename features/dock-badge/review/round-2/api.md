## Reviewer: API
## Scope checked
I reviewed the diff from 91b0077 to HEAD (c931e07): the `planner.proto` doc-comment changes, the regenerated Go, TS and OpenAPI output, and `internal/core/pending.go`, `core.go`, `planner.go` and `pending_test.go`. I checked both round-1 API findings against `/Users/nacx/src/dayplan/.factory/features/dock-badge/review/round-1/api.md`. I traced one request from the handler to the core: `internal/adapter/connectapi/server.go` (GetPendingCount and WatchPendingCount) → `internal/core/pending.go` (WatchPendingCount and notifyPending).

I ran these read-only in `api/` via `go tool -modfile=../tools/go.mod buf`:
- `buf lint`: exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '../.git#ref=91b0077,subdir=api'`: exit 0
- `buf breaking --against '../.git#branch=main,subdir=api'`: exit 0

## Findings
None. Both round-1 findings are resolved:
- **API-1 (blocking) is fixed.** A registration that arrives while other watchers exist now goes through `notifyPending` while `mu` is held (`internal/core/pending.go:54-59`). That call recounts for the clock's current day, updates `pendingDay` and sends a changed count to every existing subscriber with latest-value semantics. Only then is the new channel added and primed with `s.pending`, so it gets exactly one value and the existing watchers get the rollover. The first watcher still does its own recount, as before. The new test `TestWatchPendingCountNewWatchUpdatesExistingWatchers` covers the failure scenario from round 1, plus the case where a registration with an unchanged count sends nothing extra.
- **API-2 (minor) is fixed.** GetPendingCount now documents "INTERNAL on an unexpected core failure", which matches `toConnectError`'s default mapping. WatchPendingCount now documents that the stream ends with OK on shutdown and that clients should resubscribe, which matches the handler returning nil when ctx is done or the channel closes. The generated Go, TS and OpenAPI output was regenerated and agrees with the proto; nothing was hand-edited.

The `WithDayCheck` guard against non-positive values and the dockbadge comment change are internal and don't touch the API surface.

## Learnings candidates
- The round-1 candidate still stands, because the fix proves the rule. Core watch APIs with "latest value, only on change" semantics keep shared last-sent state. Any path that recomputes that state, such as a new registration or a reconnect, must send the change to every existing subscriber, not just the caller. This belongs in conventions.md under Concurrency/Change stream, next to the `WatchChanges` rules.
