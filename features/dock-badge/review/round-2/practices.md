## Reviewer: PRAC (correctness & best practices)
## Scope checked
I reviewed the round-2 diff 91b0077..HEAD in /Users/nacx/src/git-worktrees/dayplan-dock-badge: internal/core/pending.go, core.go, planner.go, pending_test.go, internal/adapter/dockbadge/dockbadge.go, .golangci.yml, the proto doc comments and the acceptance README. I also read the stream handler in internal/adapter/connectapi/server.go and test/e2e/server/main.go to check what the proto now says. I ran `go vet ./internal/...` (clean) and `go test -race -count=3 ./internal/core -run 'Pending|WithDayCheck'` (pass). I did not re-run lint; round-2 checks.md reports `make lint` at 0 issues.

Nothing blocks. The WatchPendingCount change is correct:
- A later registration calls notifyPending before adding the new channel, so existing watchers get the changed count once. The new channel is then primed with the updated s.pending, so it doesn't get the value twice.
- Everything happens under mu, so the drain-then-send can't block.
- pendingDay is updated even when the count stays the same.

The WithDayCheck guard removes the zero/negative spin, and the new tests cover both changes.

## Findings
### PRAC-1 [minor] The proto now says "ends with OK when the server shuts down", but nothing does that
- Where: api/dayplan/v1/planner.proto:157-158
- Rule: API docs must match behavior (correctness of a documented contract).
- Evidence: The connectapi handler (internal/adapter/connectapi/server.go:215-231) returns only on request-ctx cancellation or when the core closes the channel, and the core closes it only on that same ctx. The one standalone HTTP server, test/e2e/server/main.go:88-91, calls `srv.Shutdown(shutdownCtx)`. `http.Server.Shutdown` does not cancel the contexts of active handlers. So an open WatchPendingCount stream keeps Shutdown waiting until the 5s deadline, then the process exits and the client sees a dropped connection, not a clean OK end. In the Wails app the API is in-process and lives as long as the app, so the sentence is only aspirational there. I haven't confirmed how the Wails asset server ends streams on quit; checking that path would settle it.
- Fix: Either word it as "ends when the client cancels or the connection closes (e.g. on server shutdown); a client that still wants updates resubscribes". Or make it true: give the server a BaseContext that is cancelled before Shutdown (or use RegisterOnShutdown to cancel a context the handler also selects on).

## Learnings candidates
- go: `http.Server.Shutdown` does not cancel the contexts of in-flight (streaming) handlers. A long-lived stream needs a BaseContext or an explicit shutdown signal to end cleanly, and docs shouldn't promise a clean end without one.
