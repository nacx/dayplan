## Reviewer: security
## Scope checked
I reviewed the diff bfa446f..HEAD in /Users/nacx/src/git-worktrees/dayplan-dock-badge, file by file. That covered the proto and generated code, internal/adapter/connectapi/server.go, internal/adapter/dockbadge/, internal/core/pending.go, planner.go, core.go, internal/domain/task.go and main.go. I checked it against the security considerations in design.md, settled.md, and the Security sections of stacks/go.md and stacks/protobuf.md. I used git diff and grep only: I searched for network listeners and for changes to go.mod and go.sum. Nothing was executed.

Trust boundaries and what I found at each:
- **The two new RPCs (GetPendingCount, WatchPendingCount).** Neither takes any input, so there is nothing to validate or inject and no object-level access to check. They return only an int32 count, which reveals nothing GetSnapshot doesn't already. They run on the existing in-process Wails transport. The only `ListenAndServe` in the repo is the e2e test server at test/e2e/server/main.go:82, which this diff doesn't touch.
- **Stream resources.** Each watcher gets one channel with a buffer of 1, filled with latest-value semantics. The channel is removed and closed when the request context is cancelled. There is one shared day-watcher goroutine, started by the first watcher and stopped by the last. A caller can't make memory grow without bound beyond the number of streams it has open, which was already true of WatchChanges. The stream handler returns on context cancel or a send error.
- **Shell (main.go).** The Wails dock service is created directly and not registered with the app, so the frontend gets no new bindings. Closing the window now hides it instead of quitting. That is ADR 0016, and it doesn't widen any boundary. The badge label is just a number formatted with strconv.Itoa.
- **Secrets and logging.** The only new log line is a Warn with the count and the badge error. No sensitive data is logged.
- **Supply chain.** go.mod and go.sum are unchanged. The `wails/v3/pkg/services/dock` and `pkg/events` packages come from the Wails module that is already pinned.

## Findings
No findings.

## Learnings candidates
- none
