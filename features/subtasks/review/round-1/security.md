## Reviewer: security
## Scope checked
I reviewed diff 9f42b7dd..HEAD in /Users/nacx/src/git-worktrees/dayplan-subtasks against the spec's security section and the Security sections of the go, typescript and protobuf stack files. I read the full diffs of:
- `internal/adapter/connectapi/server.go` and `convert.go`
- `internal/core/planner.go` and `core.go`, plus all of `internal/core/tree.go`
- `internal/domain/task.go`
- the sqlite store and migration `0003_subtasks.sql`
- the new proto RPCs and their protovalidate rules

I also grepped the UI diff for unsafe HTML and URL sinks (`@html`, `innerHTML`, `eval`, `href`, `window.open`, `localStorage`) and checked the go.mod, package.json and tools/go.mod files for dependency changes. I ran nothing and touched no external services.

Trust boundary: there is only one. The local Wails UI and any other API caller reach the core through the Connect API. That API still runs the protovalidate interceptor (`server.go:47`), so the new requests are validated before they reach the core.

## Findings
None.

What I checked and found sound:
- **ID validation:** every new parent ID has a format check at both layers. The proto rules (`planner.proto`, about lines 426-432, 663-669, 701-703 and 911-925) require a UUID or an empty value. The core requires a canonical UUID in `AddTask`, `MoveTask`, `NestTask`, `UnnestTask` and `SetCollapsed`.
- **Self-reference and loops:** a task named as its own parent, or a parent that is also a neighbour, is rejected as invalid.
- **Tree depth and cycles:** `checkParent` rejects a parent that is a subtask, and a task that already has subtasks, so trees stay one level deep and cannot loop. `checkTree` runs on every write path, including undo and redo, before anything is persisted. The old unbounded `descendants` scan is gone; lookups now use an index.
- **Missing `collapsed` flag:** `SetCollapsed` rejects a request that omits it, rather than treating it as "expand".
- **SQL:** the store changes use bound parameters only, and the new 0/1 columns have CHECK constraints.
- **Error messages:** they echo task IDs and days only, never titles or notes.
- **UI:** the diff adds no unsafe HTML or URL sinks.
- **Dependencies:** none added.

Ownership checks per task do not apply: it is a single-user local app, as the spec's "no new trust boundary" says.

## Learnings candidates
- none
