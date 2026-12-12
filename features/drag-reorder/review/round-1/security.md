## Reviewer: security
## Scope checked
Diff bfa446f..HEAD. I read the new MoveTask RPC end to end: the proto and its protovalidate rules, the connect handler (`internal/adapter/connectapi/server.go`, `convert.go`), the core command (`internal/core/planner.go`, `core.go`), `domain.MoveTo`, the UI drag wrapper (`ui/src/lib/dnd.ts`), and the dependency additions in `ui/package.json` and `ui/package-lock.json`. I also checked the Security sections of stacks go, typescript and protobuf, the spec, `settled.md`, and how the architecture wires the server (connect handler on the Wails asset server; the e2e server listens on loopback only). The tools I ran were git diff and grep.

## Findings
None.

These are the boundaries I checked:
- **Input validation:** the API caller is the app's own webview, a single local user, so there are no other users' objects to protect (no object-level authorization issue). Every MoveTask input has limits: `client_id` is 1..64 characters, `task_id`, `after_task_id` and `before_task_id` must be UUIDs, `move_session` is at most 64 characters, and `day` has bounded year, month and day ranges. The core checks these again: canonical UUID, session length, and the strict date round-trip in `dayFromProtoStrict`. Neighbours are only looked up in the in-memory map under `mu`, so nothing is injected into SQL or a path. Rank creation fails safely: a `RankBetween` error returns ErrPrecondition and writes nothing.
- **Error messages:** they echo only the caller's own IDs, the day and the ranks, which is local, non-secret data. No internals or secrets are exposed.
- **UI:** the diff adds no `innerHTML` or `{@html}`, and no `dataTransfer` or `getData` reads of outside data. The pragmatic-drag-and-drop element adapter only reacts to drags of the app's own elements, and `isDrag` checks the drag data's shape before use. Nothing new goes into the client bundle or env vars.
- **Supply chain:** `@atlaskit/pragmatic-drag-and-drop` 4.0.0 and `-hitbox` 3.0.0 are pinned to exact versions. They and their dependencies (`bind-event-listener`, `raf-schd`) resolve from registry.npmjs.org with sha512 integrity hashes in the lockfile. The library choice is already recorded in ADR 0007.

## Learnings candidates
- none
