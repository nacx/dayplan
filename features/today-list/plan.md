# Plan: Today list: add, edit, complete and delete tasks in place, with undo and show-completed
Branch: today-list · Worktree: /Users/nacx/src/git-worktrees/dayplan-today-list

Green for every slice means `make lint && make test && make check` pass with a clean tree.
From slice 5 on it also means `make test-e2e`. Acceptance tests for ACs not built yet must compile,
and they may fail until their slice is done (see the tracker below).
Line counts exclude generated code (`api/dayplan/v1/*.go`, `api/openapi`, `ui/src/gen`).

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every contract from design.md exists and compiles, with no new behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`:
    - the 6 new RPCs and their messages, exactly as in design.md "API design": `task_id`, CEL rules, `field_mask.in`, `revision` on mutation responses, paging fields;
    - `client_id` bounded to 64 characters;
    - the `GetSnapshot` doc comment updated;
    - **doc comments on every existing service, RPC, message, field, enum and enum value**.
  - `api/buf.yaml`: add `COMMENTS` to `lint.use`.
  - `make gen`, and commit the regenerated Go, TS and OpenAPI code.
  - `internal/domain/task.go`: `MaxNotesLen`.
  - `internal/core/core.go`:
    - the new `Planner` methods;
    - `SnapshotQuery` and `DefaultPageSize`/`MaxPageSize`;
    - `Snapshot.NextPageToken`, `Result`, `Mutation.Insert`;
    - the `UpdateTask`, `CompleteTask`, `UncompleteTask` and `DeleteTask` commands, and `AddTask.ID`;
    - `ErrNotFound`, `ErrConflict`, and `ErrUnimplemented` (temporary; removed by slice 4).
  - `internal/core/planner.go`: the new methods return `ErrUnimplemented`. `Snapshot(ctx, SnapshotQuery)` keeps today's behaviour: everything on one page, with an empty token. `AddTask` returns `Result`.
  - `internal/adapter/connectapi/server.go`: the new handlers return `CodeUnimplemented`. `toConnectError` maps NotFound, AlreadyExists and Unimplemented.
  - Update the callers of the changed signatures: the core tests, `bench_test.go`, and `test/acceptance`.
  - `test/acceptance/today-list/README.md`: lists **every** AC of this feature (AC-1..AC-24): ID, short name, the Given/When/Then text from spec.md, and where it is tested (`test/acceptance/today-list` for AC-1..AC-12, `test/e2e/<spec>.spec.ts` for AC-13..AC-24). Apache header as an HTML comment, like `docs/adr`.
  - `ui/src/lib/stores/tasks.svelte.ts`: compiles against the regenerated TS. The behaviour stays the same.
  - Docs:
    - `docs/adr/0013-undo-steps.md`, `0014-optimistic-overlay-client-ids.md` and `0015-completion-keeps-day.md`. Re-check the highest ADR number first.
    - Update the status lines of ADR 0005 and 0011.
    - `docs/architecture.md`: replace the "completing moves day" text at :72-73, and "Undo (to come)".
- Done when: green. `buf breaking` (`make breaking`) is clean against main.

## Slice E1 — Extract Service.apply, validTitle and the TaskStore change helper
- ACs: none (refactor)
- Goal: one persist → memory → publish path in the core, ready for steps. Done before the new commands use it.
- Files:
  - `internal/core/planner.go`:
    - Add `apply(ctx, client, Mutation) (ChangeEvent, error)` under `mu`. It does store.Apply, then the in-memory upsert and remove, then `publish`. It handles `Insert` like `Upsert` in memory.
    - Add `validTitle`.
    - Migrate `AddTask` (`planner.go:86-114`) to both.
  - `ui/src/lib/stores/tasks.svelte.ts`: add a private `#applyChange(upserted, removed)`. Migrate `#consume` (:67-77) and `add` (:85) to it.
- Existing call sites migrated: `Service.AddTask`, `TaskStore.#consume`, `TaskStore.add`.
- Done when: the existing tests stay green, with no behaviour change (including `TestAddTaskStoreFailureLeavesStateUnchanged`).
- Depends on: 0

## Slice E2 — Extract the importable acceptance harness
- ACs: none (refactor)
- Goal: per-feature acceptance packages can share one harness (a `_test.go` file can't be imported).
- Files:
  - create `test/acceptance/harness/harness.go` (package `harness`): `NewClient(t testing.TB) dayplanv1connect.PlannerServiceClient`, `Now` (2026-12-01 09:00 local), `Today` (proto Date) and the fixed clock, moved from `test/acceptance/harness_test.go` unchanged in behaviour;
  - delete `test/acceptance/harness_test.go`; the existing scaffold tests in `test/acceptance/planner_test.go` switch to `harness.NewClient`/`harness.Now` and stay where they are (they predate per-feature folders);
  - `Makefile` `test-acceptance` already runs `./test/acceptance/...`, which picks up the subfolders: check it.
- Existing call sites migrated: `TestAddAndSnapshot`, `TestValidation`, `TestWatchChanges`.
- Done when: the existing acceptance tests stay green, with no behaviour change.
- Depends on: 0

## Slice 1 — Complete, uncomplete and delete
- ACs: AC-4, AC-5, AC-6, AC-11 (the parts for these RPCs)
- Files:
  - `internal/domain/task.go`: `Complete`, `Reopen`, and `InRange` extended with "completed within range".
  - `internal/domain/task_test.go`.
  - `internal/core/planner.go`:
    - `get(id)` returning `ErrNotFound`;
    - `CompleteTask`, `UncompleteTask` and `DeleteTask` through `apply`. Complete and uncomplete are idempotent no-ops when there is nothing to change: no publish, and the revision stays the same.
    - Every command validates `Client` (1..64 bytes).
  - `internal/adapter/connectapi/server.go` and `convert.go`: the three handlers.
- Reuse: `apply`, `publish`, `taskToProto`, `toConnectError`.
- Unit tests to add:
  - domain table tests for `Complete`, `Reopen` and `InRange`, covering a carried-over task completed today and one completed yesterday;
  - core tests for each command, the not-found case, the idempotent cases, and a store failure that leaves the state unchanged.
- Acceptance tests to turn green: AC-4, AC-5, AC-6.
- Done when: green.
- Depends on: E1, E2

## Slice 2 — UpdateTask and AddTask with a client-chosen ID
- ACs: AC-1, AC-2, AC-3, AC-11
- Files:
  - `internal/core/planner.go`: `UpdateTask` with `*string` title and notes. The title goes through `validTitle`; notes are checked against `MaxNotesLen`. Leave `Session` in place but don't use it yet (it is used in slice 3).
  - `AddTask` builds the mutation with `Insert` when an `ID` is given. It checks live duplicates in memory first.
  - `internal/store/sqlite/store.go`: a plain `INSERT` for `Mutation.Insert`. A uniqueness violation becomes a wrapped `core.ErrConflict`, including against soft-deleted rows, and the transaction is rolled back.
  - `internal/store/sqlite/store_test.go`: Insert conflicts with a live row and with a deleted row. A full-field round trip of delete followed by upsert (`equalTask`).
  - `convert.go`: turn the mask into `*string`, and reject sub-paths such as `title.x`.
  - `server.go`: the `UpdateTask` handler. `AddTask` passes `task_id` and `revision`.
- Unit tests to add: core `UpdateTask` table tests (title only, notes only, both, blank title, notes over the limit, not found, store failure); core `AddTask` with an ID (accepted, live duplicate gives a conflict).
- Acceptance tests to turn green: AC-1, AC-2, AC-3, AC-11. The mask cases (empty mask, unknown path, over-long title or notes, missing or long `client_id`, an ID that was used before) all go in `test/acceptance`, never in adapter unit tests (ADR 0010).
- Done when: green.
- Depends on: E1, E2

## Slice 3 — Undo and redo in the core
- ACs: AC-7, AC-8, AC-9, AC-10
- Files:
  - `internal/core/undo.go`:
    - `step` (before and after maps, `session`, `taskID`), `history`, `push` (coalesces on the same session and task, clears redo, caps at 100), `inverse`, `mutation`;
    - an LRU of at most 64 client histories.
  - `internal/core/planner.go`:
    - `apply` takes a `step` and a `record` flag. Every command builds its step.
    - `Undo` and `Redo`. With an empty history they return `ChangeEvent{Revision: current}` and don't publish.
    - If the store fails, the step stays where it was.
  - `server.go` and `convert.go`: the `Undo` and `Redo` handlers, reusing `tasksToProto`.
  - Remove `ErrUnimplemented` and its mapping.
- Reuse: `apply`, `ChangeEvent`, the store's undelete-by-upsert.
- Unit tests to add:
  - `undo_test.go`: push, coalescing, cap, redo cleared by a new step, LRU eviction;
  - core tests: undo and redo for each intent (for add, the task becomes absent; for delete, it is restored with the same day, rank and data), store failure during undo, empty history publishes nothing, per-client isolation.
- Acceptance tests to turn green: AC-7, AC-8, AC-9, AC-10.
- Done when: green.
- Depends on: 1, 2

## Slice 4 — Paginated snapshot
- ACs: AC-12
- Files:
  - `internal/core/page.go`: encode and decode the token (`v1|day|rank|id|from|to`, base64url), clamp the page size, and seek with a keyset after filter and sort.
  - `planner.go`: `Snapshot` pages.
  - `convert.go` and `server.go`: the page fields.
  - `bench_test.go`: page through the snapshot in `BenchmarkSnapshotRPC`. Add `BenchmarkCompleteTaskRPC` and `BenchmarkUndoRPC`.
  - `ui/src/lib/stores/tasks.svelte.ts` `start()`:
    - set `ready` after page 1;
    - fetch the remaining pages in order;
    - buffer watch events while paging, then replay those newer than page 1's revision.
- Unit tests to add: core page tests (exactly once across pages, with tasks sharing a day and rank; clamping; bad token; a token from another range); a vitest test for `start()` paging with `createRouterTransport`.
- Acceptance tests to turn green: AC-12.
- Done when: green, and the bench budgets hold (`make bench`: well under 16 ms per page).
- Depends on: 0

## Slice 5 — E2E infrastructure
- ACs: none (infrastructure; turns on `make test-e2e`)
- Files:
  - `test/e2e/server/main.go`:
    - sqlite on a temp dir, `core.New` with a mutable `testClock`, and a `faultStore` wrapping `sqlite.Store` (fails the next k `Apply` calls);
    - `connectapi.NewHandler` behind an atomically swapped handler, plus a delay middleware;
    - `http.FileServerFS(ui/dist)`;
    - the `/__e2e/reset`, `/clock`, `/delay` and `/fail` endpoints;
    - binds only to `127.0.0.1`.
  - `test/e2e/package.json` and lockfile (`@playwright/test`, pinned), `playwright.config.ts` (WebKit; `webServer` runs `go run ./test/e2e/server`), `fixtures.ts` (`reset`, `setNow(page, iso)` drives `page.clock` and `/__e2e/clock` together).
  - `smoke.spec.ts`: the list loads and the existing add works.
  - `Makefile` `test-e2e`: `ui-build`, `npm ci` in `test/e2e`, `npx playwright install webkit`, `npx playwright test`.
  - `.github/workflows/ci.yml`: a `make test-e2e` step after `make test`.
  - Update `test/e2e/README.md`. Add license headers to the new files.
- Done when: green, including `make test-e2e` with the smoke spec, locally and in the CI config.
- Depends on: 0

## Slice 6 — Optimistic TaskStore with rollback and notice
- ACs: AC-13, AC-22, AC-23
- Files:
  - `ui/src/lib/stores/tasks.svelte.ts`:
    - a `#base` map plus an ordered `#pending` op list and a serial send queue;
    - the `tasks` view is recomputed from them;
    - the mutation methods `add` (with a `crypto.randomUUID()` ID, returning the ID), `update`, `complete`, `uncomplete` and `remove`;
    - reconcile on the response;
    - rollback with a `notice`;
    - `forDay(day)` aligned with `InRange` (including completed today), filtering completed tasks unless `showCompleted` is set.
  - `ui/src/lib/components/Notice.svelte`: `role="status"`, dismisses itself after about 4 s.
  - `App.svelte`: show the notice.
  - `tokens.css`: `--notice`.
  - `TaskList.svelte`: the new-task line uses the optimistic `add` and stays focused, and a blank entry does nothing.
- Reuse: `#applyChange`, `createPlannerClient` (with a router transport in tests), `clientId`.
- Unit tests to add, as vitest store tests with a fake transport:
  - the view updates synchronously;
  - ops are sent in order (complete then delete);
  - when an op fails, later ops are reapplied and a notice is set;
  - another client's event during an in-flight edit does not clobber it.
- E2E specs: `add.spec.ts` (AC-13), `never-wait.spec.ts` (AC-22, with a 1 s `/__e2e/delay` and no spinner), `failure.spec.ts` (AC-23, using `/__e2e/fail`).
- Done when: green, including e2e.
- Depends on: 2, 5

## Slice 7 — TaskRow, selection, keyboard and in-place title editing
- ACs: AC-14, AC-15, AC-19, AC-21
- Files:
  - `ui/src/lib/components/TaskRow.svelte`: view, edit and the check glyph (the check click is wired in slice 8).
  - `TaskList.svelte`:
    - listbox semantics, selection by ID, ↑/↓ and j/k;
    - ↓ past the last row and `n` go to the new-task line;
    - Enter edits, Enter commits and opens a new-task line below, Esc cancels;
    - committing an empty title deletes; Cmd+Backspace deletes.
  - `tokens.css`: `--surface-selected`, `--focus`.
- Reuse: the `TaskStore` mutations from slice 6.
- Unit tests to add: none. Key behaviour is covered by e2e, and store behaviour is already tested.
- E2E specs: `edit.spec.ts` (AC-14, AC-15; AC-15's Cmd+Z waits for slice 9 and is marked `test.fixme` until then), `delete.spec.ts` (AC-19), `keyboard.spec.ts` (AC-21).
- Done when: green.
- Depends on: 6

## Slice 7b — Add right below an edited row
- ACs: AC-25 (acceptance, written by the test writer after this slice), AC-14 (insert-below part)
- Goal: a task typed on the new-task line opened below an edited row is placed right there (user decision after slice 7).
- Files:
  - `planner.proto`: `AddTaskRequest.after_task_id = 5` (optional UUID, doc comment, see design.md); `make gen`.
  - `internal/core/core.go`: `AddTask.After domain.ID`.
  - `internal/core/planner.go`: when `After` is set: unknown → `ErrNotFound`; rank = `RankBetween(after.Rank, next rank in (day, parent))` when after's day equals the new task's day; when after's day is earlier (carried over), rank = `RankBetween("", first rank of the day)`.
  - `connectapi/server.go`: pass `after_task_id`.
  - `ui/src/lib/stores/tasks.svelte.ts`: `add(title, day?, after?)` predicts the same position optimistically; `TaskList.svelte` passes the edited row's id from the line below.
  - `test/e2e/edit.spec.ts`: AC-14 asserts the typed task stays right below the edited row, also after a reload.
- Unit tests to add: core `AddTask` with `After` (same day middle/end, carried-over row, unknown id, store failure); vitest for the predicted position.
- Done when: green incl. e2e.
- Depends on: 7

## Slice 8 — Completion grace period, show completed and notes
- ACs: AC-16, AC-17, AC-18
- Files:
  - `TaskList.svelte`: a grace set keyed by task ID with a `--grace` (600 ms) timer; `x` and the check click call complete or uncomplete; Space and the disclosure toggle the notes.
  - `TaskRow.svelte`:
    - an expanded notes textarea, saved debounced as the user types, with one `edit_session` UUID per focus session;
    - a notes glyph;
    - a dimmed done state (`--dim`).
  - `ui/src/lib/prefs.ts`: wraps localStorage in try/catch.
  - `TaskStore.showCompleted`: persisted.
  - `App.svelte`: the quiet header control and the `h` key.
  - `tokens.css`: `--dim` and `--grace`.
- Unit tests to add: vitest `prefs.test.ts` (storage that throws, the fallback value).
- E2E specs: `notes.spec.ts` (AC-16), `complete.spec.ts` (AC-17), `show-completed.spec.ts` (AC-18: a task carried over and completed today, kept after reload).
- Done when: green.
- Depends on: 7, 3 (session coalescing)

## Slice 9 — Undo and redo in the UI
- ACs: AC-20 (and the Cmd+Z part of AC-15)
- Files:
  - `tasks.svelte.ts`:
    - an undo mirror of before and after states for this client's steps;
    - `undo()` and `redo()` as optimistic ops reconciled with the `UndoResponse`/`RedoResponse`;
    - drop the mirror step when the response revision did not change;
    - a notes session counts as one mirror step.
  - `App.svelte`: Cmd+Z and Cmd+Shift+Z, only when focus is not in a text field.
  - Remove `test.fixme` from AC-15.
- Unit tests to add: vitest mirror tests (prediction matches the server, an unchanged revision drops the step, redo is cleared by a new op).
- E2E specs: `undo.spec.ts` (AC-20).
- Done when: green.
- Depends on: 3, 8

## Slice 10 — Day rollover
- ACs: AC-24
- Files:
  - `ui/src/lib/day.ts`: `isSameDay` and `msUntilNextDay`.
  - `ui/src/lib/today.svelte.ts`: the reactive `Today` (a timer to the next midnight plus a 30 s check).
  - `App.svelte`: a reactive heading and `TaskList day`. Selection and edit state stay keyed by ID, so they survive the rollover.
  - `TaskStore`: extend or re-anchor the snapshot range when the day changes.
- Unit tests to add: `day.test.ts` (`msUntilNextDay` across DST and month ends, `isSameDay`).
- E2E specs: `rollover.spec.ts` (AC-24, using `setNow` at 23:59, then past midnight).
- Done when: green.
- Depends on: 6

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 2 ✓ 999d128 |
| AC-2 | 2 ✓ 999d128 |
| AC-3 | 2 ✓ 999d128 |
| AC-4 | 1 ✓ 04bd229 |
| AC-5 | 1 ✓ 04bd229 |
| AC-6 | 1 ✓ 04bd229 |
| AC-7 | 3 ✓ a11ec3c |
| AC-8 | 3 ✓ a11ec3c |
| AC-9 | 3 ✓ a11ec3c |
| AC-10 | 3 ✓ a11ec3c |
| AC-11 | 2 ✓ 999d128 |
| AC-12 | 4 ✓ 02c31f8 |
| AC-13 | 6–7 ✓ 8d09968 |
| AC-14 | 7 ✓ 8d09968 |
| AC-15 | 7 ✓ 8d09968, Cmd+Z part 9 ✓ 5508590 |
| AC-16 | 8 ✓ 440514c |
| AC-17 | 8 ✓ 440514c |
| AC-18 | 8 ✓ 440514c |
| AC-19 | 7 ✓ 8d09968 |
| AC-20 | 9 ✓ 5508590 |
| AC-21 | 7 ✓ 8d09968 (x, Space, h, Cmd+Z, Cmd+Shift+Z added in 9 ✓ 5508590) |
| AC-22 | 6–8 ✓ 440514c |
| AC-23 | 6 ✓ 1e653d3 |
| AC-24 | 10 ✓ c00cde2 |
| AC-25 | 7b ✓ e98750e (test 17269b4) |

Acceptance tests for this feature live in `test/acceptance/today-list/` (package `todaylist_test`, using
`test/acceptance/harness`), one test per AC, each with a one-line `// AC-n: <short description>`
comment above the function. The folder's README lists every AC (see slice 0).

Note: AC-1 already passes with today's code except for checking `revision` in the response.
The acceptance test writer writes AC-1..AC-12 after slice E2. The e2e specs (AC-13..AC-24) are
written in their slices, because the e2e harness only exists from slice 5.
