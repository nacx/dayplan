## Reviewer: security
## Scope checked
I reviewed the diff a2971237..HEAD in /Users/nacx/src/git-worktrees/dayplan-today-list. That covered the proto validation rules in api/dayplan/v1/planner.proto, the connectapi handlers and error mapping (internal/adapter/connectapi/server.go), the validate interceptor wiring, page-token encoding and decoding (internal/core/page.go), the bounds on the undo history (internal/core/undo.go), the SQLite Insert/Upsert paths (internal/store/sqlite/store.go), the test-only e2e server (test/e2e/server/*.go, playwright.config.ts), the new npm dev dependencies (test/e2e/package.json, package-lock.json, .npmrc), the Makefile targets, and the places the UI writes to the page (TaskRow, TaskList, Notice, prefs.ts). I worked from the source with grep, sed and git diff only and executed nothing.

## Findings
No findings.

What I checked at each trust boundary:
- **API caller to core (input validation):** protovalidate runs through `validate.NewInterceptor()` (server.go:44-47). Every request field has a bound:
  - `client_id` is 1..64 characters.
  - `title` is 1..1000 characters, also enforced by CEL when it is in the update mask.
  - `notes` is at most 100000 characters.
  - `edit_session` is at most 64 characters.
  - `page_token` is at most 2048 characters.
  - `page_size` must be at least 0, and the server caps it at MaxPageSize.
  - Task IDs, `task_id` and `after_task_id` must be UUIDs.
  - `update_mask` may only contain `title` and `notes`, and must not be empty.
- **Memory growth:** undo history is capped at 100 steps per client and 64 clients, with least-recently-used eviction (undo.go:26-29). A caller rotating `client_id` cannot grow memory without limit.
- **Page tokens:** a token is decoded strictly. It must have exactly 6 parts and the right version prefix, its days must parse, and it must match the requested range. The rank and ID inside it are only used for string comparison, never as a lookup or a query.
- **SQL injection:** all new SQL uses `?` placeholders through the shared `taskArgs`. A client-supplied ID that duplicates an existing one (including a soft-deleted row) is rejected as ErrConflict (AlreadyExists), so a caller cannot overwrite or revive another task through AddTask.
- **Authorization:** there is none and none is expected. This is a single-user local app, and the API is reached only through the Wails asset-server bridge (main.go, unchanged in this diff). A caller can act on another client's undo stack by sending its `client_id`, which is the per-client, unauthenticated design of ADR 0005, not a gap.
- **UI injection (XSS):** the UI has no `{@html}`, `innerHTML` or `href` sinks, so titles and notes are rendered as plain text. localStorage holds only the boolean show-completed preference.
- **Test e2e server:** it refuses any address that is not on 127.0.0.1 (main.go:97-105). Its data directory comes from `os.MkdirTemp` and its subdirectories are created with mode 0700. The `/__e2e/*` control endpoints live only in this test binary and never reach the app build.
- **Supply chain:** `@playwright/test` is pinned exactly at 1.65.1. The lockfile has integrity hashes and every package comes from registry.npmjs.org. The Makefile installs with `npm ci`. `npx playwright install webkit` runs the locally pinned Playwright. No new Go modules or Go tools were added.
- **Error messages:** `CodeInternal` passes the wrapped store error text to the caller. That behaviour is unchanged from before this diff, and the only caller is the local UI in the same process, so I did not raise it.

## Learnings candidates
- none
