## Reviewer: security
## Scope checked
I reviewed the diff b449b40..HEAD in /Users/nacx/src/git-worktrees/dayplan-priority-phase. That covers the new SetPriority RPC (proto, connect handler, priorityFromProto), core SetPriority and Valid, the undo coalescing and seal changes in internal/core/undo.go, the UI dot and keys, and the test harness Stack/Restart. I also checked settled.md and the architecture wiring (architecture.md:32). Commands used: git diff and grep. Nothing was executed.

Trust boundary: the API is served in-process on the Wails asset server through `apphttp.Route`. The only caller is the app's own webview, plus loopback test servers. client_id identifies an undo history, not an authenticated user, and that is unchanged by this feature.

What I checked:
- **Input validation is enforced twice.** The proto requires the priority field and accepts only defined enum values. client_id is limited to 1–64 characters and task_id must be a UUID. These rules run through the global `validate.NewInterceptor()` (internal/adapter/connectapi/server.go:46). The core checks again on its own: `validClient` and `Priority.Valid()` (internal/core/planner.go:203-209), and the adapter maps unknown enum values to ErrInvalid (internal/adapter/connectapi/convert.go:74-83). Negative and out-of-range values are tested (internal/core/planner_test.go:367-374).
- **Object access.** Deleted or unknown tasks return NOT_FOUND through `s.get` under the mutex, so there is no TOCTOU between the read and the write. A single-user local app has no per-user ownership to enforce.
- **Undo history.** Coalescing is per client, and history is still capped (historyLimit, plus the clientLimit LRU of 64 clients), so the new seal flag adds no unbounded growth. Another client's changes cannot merge into this client's step, because merging uses only this client's own history.
- **UI.** I found no new HTML sinks (`{@html}`, innerHTML, eval). The priority value is shown as an enum label or colour token.
- **Harness.** The database path is under `t.TempDir()`, and the code is test-only.
- **Dependencies and secrets.** The diff adds no dependencies, and handles no secrets, shell, SQL text or file paths from users.

## Findings
None.

## Learnings candidates
- none
