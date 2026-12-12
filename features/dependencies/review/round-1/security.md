## Reviewer: security
## Scope checked
I reviewed the diff b449b40..HEAD against the stack Security sections for go, typescript and protobuf. The trust boundary is the local Connect API, which the in-process Wails asset server serves and the Svelte UI calls. I read every file in the following areas:
- API layer: the new proto validation rules (LinkTasks, UnlinkTasks, SearchLinkCandidates) and the connectapi handlers and error mapping.
- Core logic: link commands, candidate search, cycle checks and traversal (`/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/core/links.go`, `/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/core/planner.go`, `/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/domain/link.go`).
- Storage: the SQLite store and migration 0002.
- UI: the new components.

I ran only read-only commands: git diff, grep and sed. I didn't run any code.

## Findings
No findings.

What I checked:
- **Validation:** `task_id`, `prerequisite_task_id` and `other_task_id` must be UUIDs, and CEL rules reject self-pairs. `client_id` is bounded and `query` is limited by `max_len = 1000`. The core checks the same limits again: `maxQueryLen` is 1000, the link kind is checked, and `candidateLimit` caps `page_size` at 20 and rejects negative values. Linking or unlinking a task that doesn't exist or is deleted fails through `getBoth`.
- **Object-level authz:** none is needed. This is a single-user local app with no principals, and the diff doesn't change how the server is exposed.
- **Injection:** every SQL statement in `/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/store/sqlite/store.go` is parameterized. The search matches substrings in memory (`strings.Contains`), so no SQL LIKE pattern is built from user input. The migration's trigger and unique index also enforce the no-self-link and one-link-per-pair rules in the database.
- **Resource use:** `domain.Reaches` keeps a visited set, so a traversal ends after at most the size of the graph. Cycle checks run on at most 20 candidates per search, under the existing mutex. Responses are bounded by the page-size cap.
- **UI / XSS:** the new components don't use `{@html}`, `innerHTML` or `href`. Task titles are rendered through Svelte's default escaping.
- **Error messages:** the new `ErrPrecondition` message maps to FailedPrecondition and reveals only "link would create a cycle". Store errors include task IDs, which are not secret.
- **Secrets:** none are involved.
- **Supply chain:** the diff doesn't change `go.mod`, `go.sum` or `package.json`.

## Learnings candidates
- none
