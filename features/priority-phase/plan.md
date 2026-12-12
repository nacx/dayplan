# Plan: Priority
Branch: priority-phase · Worktree: /Users/nacx/src/git-worktrees/dayplan-priority-phase

Green means: `make lint`, `make test`, `make check` (clean tree after gen + license + format), and
`make test-e2e` for UI slices. A fresh worktree needs `make ui-build` once before `make lint` or `go build`.
Commit one commit per slice: `feat(priority): <slice name>` (or `refactor(...)` for E1/E2), with the
Co-Authored-By trailer. Never `git commit -a`; check `git status` before each commit.

## Slice 0 — Contracts
- ACs: none (compile-only)
- Goal: every contract the test writer and later slices compile against, with no behavior.
- Files:
  - `api/dayplan/v1/planner.proto`:
    - the `SetPriority` RPC after StopTask, and `SetPriorityRequest`/`SetPriorityResponse` after
      StopTaskResponse, exactly as in design.md "API design" (`optional` + `required` +
      `defined_only` on `priority`);
    - the amended `UpdateTaskRequest.edit_session` comment.
  - `make gen`: regenerate Go, OpenAPI and `ui/src/gen`, and commit the output.
  - `internal/domain/task.go`: `Priority.Valid`, `Task.WithPriority` (real one-liners, pure, so they count as contracts).
  - `internal/core/core.go`: the `SetPriority` command struct and the `Planner.SetPriority` doc + method.
  - `internal/core/planner.go`: a `Service.SetPriority` stub returning
    `errors.New("SetPriority: not implemented")` (the adapter maps unknown errors to Internal).
  - `internal/adapter/connectapi/server.go`: a `SetPriority` handler stub returning
    `connect.NewError(connect.CodeUnimplemented, …)`.
  - `internal/adapter/connectapi/convert.go`: the `priorityFromProto` signature, implemented as the
    inverse map (trivial; it lets the stub compile).
  - `ui/src/lib/priority.ts`: `nextPriority`, `priorityLabel` signatures, with `throw new Error("not implemented")` bodies.
  - `test/acceptance/harness/harness.go`: the `Stack`, `NewStack`, `Client`, `Restart` signatures.
    `NewStack` is real and `NewClientWith` delegates to it (no behavior change). `Restart` is a stub
    that calls `t.Fatal("not implemented")`.
- Unit tests: `internal/domain/task_test.go`, covering `Valid` (−1, 0..3, 4) and `WithPriority`
  (only Priority and UpdatedAt change).
- Done when: `make gen`, `make lint`, `make test` and `make check` pass. `make breaking` against main
  is clean (additive).
- Depends on: —

## Slice E1 — Extract shared acceptance helpers
- ACs: none (refactor)
- Goal: move the near-copies of `add`, `complete`, `uncomplete`, `undo`, `redo` and `watch` (with
  `next`/`at`) plus `upserted` from `test/acceptance/today-list/helpers_test.go` and
  `test/acceptance/dock-badge/helpers_test.go` into exported harness functions that take a client
  (and a client id where today-list passes one).
  - Migrate both folders. Feature-specific helpers stay where they are (snapshot paging,
    `countWatcher`, `dayOffset` if signatures differ).
  - No test assertions change.
  - Note in the commit body that drag-reorder's `test/acceptance/drag-reorder/helpers_test.go` is
    migrated by whichever branch merges second.
- Files: `test/acceptance/harness/helpers.go` (new), both `helpers_test.go` files, the call sites in
  `test/acceptance/today-list/*_test.go` and `dock-badge/*_test.go`.
- Done when: `make test-acceptance` is green with the same test count as before; `make lint` and `make check` pass.
- Depends on: 0

## Slice E2 — Harness restart on the same database
- ACs: (enables AC-3)
- Goal: implement `Stack.Restart`. Close the HTTP server, the core's store and the subscriptions;
  then reopen `sqlite.Open` on the same path, run `core.New` with the same clock and options, and
  stand up a new handler and server. Return the new client and replace `Stack.Client()`.
- Files: `test/acceptance/harness/harness.go`, and a small self-test in
  `test/acceptance/harness/harness_test.go` (add a task, restart, and the task is still there).
- Done when: `make test-acceptance`, `make lint` and `make check` pass.
- Depends on: 0

## Slice 1 — SetPriority in the core and API
- ACs: AC-1, AC-2, AC-3, AC-6, AC-7, AC-8, AC-9, AC-4 (single-step undo/redo)
- Goal: a real `Service.SetPriority` and handler.
  - `Service.SetPriority`: `validClient`; `!Priority.Valid()` → `ErrInvalid`; lock; `get`
    (`ErrNotFound`); if unchanged, return the no-op `Result{old, s.revision}`; `WithPriority(now)`;
    `change(...)` with `st.kind = stepPriority`; `apply(..., true)`.
  - In this slice, `stepKind` is added with `stepOther`/`stepUpdate`/`stepPriority`, `step.kind` is
    carried by `inverse`, and `UpdateTask` sets `stepUpdate`. `push` keeps the **existing**
    session-only merge (so priority steps don't merge yet). This keeps the slice small and the undo
    change isolated in slice 2.
  - Handler: `priorityFromProto` (an error maps to `ErrInvalid`) → `planner.SetPriority` →
    `toConnectError` / `SetPriorityResponse{task, revision}`.
- Reuse: `Service.apply`, `get`, `validClient`, the no-op pattern of `CompleteTask`, the `StartTask`
  handler shape, and `toConnectError`.
- Unit tests (`internal/core/planner_test.go`):
  - `TestSetPriority`: the result, the stored task, only Priority and UpdatedAt changed, the event
    origin and revision, and a no-op with `assertNoEvent`.
  - `TestTaskCommandsInvalid`: new rows for an unknown id, a deleted id, an invalid client and
    priority 7.
  - `TestTaskCommandsStoreFailureLeavesStateUnchanged`: a new row.
  - `TestUndoRedoEachIntent`: a `"priority"` row.
- Existing tests this may break: none expected (the store and the existing intents are untouched).
  `TestHistoryPushCoalescesSessions` must still pass with `kind`.
- Acceptance tests to turn green: AC-1, AC-2, AC-3, AC-4, AC-6, AC-7, AC-8, AC-9 in `test/acceptance/priority/`.
- Done when: `make lint`, `make test` and `make check` pass.
- Depends on: 0, E1, E2

## Slice 2 — Merged priority runs and sealing (core + ADR)
- ACs: AC-5
- Goal:
  - Add `history.merges(top, s)` (the per-kind switch from design.md), `history.sealed` and `seal()`.
  - `push` uses `merges` and clears `sealed`.
  - `Service.Undo`/`Redo` call `h.seal()` after a successful step (not on an empty-stack no-op,
    not on failure).
  - Amend `docs/adr/0013-undo-steps.md` (the Decision text in design.md "Proposed ADRs") and
    summarise the rule in one line in `docs/architecture.md`.
- Unit tests:
  - `internal/core/undo_test.go`, in a table:
    - a priority run merges;
    - a different task splits;
    - another kind in between splits;
    - an update and a priority step on the same task never merge;
    - sealed doesn't merge, and push clears the seal;
    - an update session still merges as before, but not after a seal.
  - `internal/core/planner_test.go`:
    - `TestUndoPriorityRunIsOneStep`;
    - `TestUndoPriorityRunSplitByOtherTask` (T1, T2, T1 → one undo reverts only the last T1);
    - `TestRedoSealsRun` (set, Undo, Redo, set → two steps);
    - `TestNotesSessionSealedAfterRedo`.
- Existing tests this may break: any test that relied on a notes edit merging after a redo. None is
  known (`undo_test.go:87-95` covers undo only), but the implementer must check `make test` and
  list any it changes.
- Acceptance tests to turn green: AC-5.
- Done when: `make lint`, `make test` and `make check` pass.
- Depends on: 1

## Slice 3 — UI store: optimistic setPriority and the undo mirror
- ACs: AC-14 (unit), the store part of AC-13
- Goal:
  - `ui/src/lib/priority.ts`: real `nextPriority` (`(p + dir + 4) % 4`) and `priorityLabel`.
  - `tasks.svelte.ts`:
    - the Op `setPriority`, the public `setPriority(id, priority)`, the `#call` case and the
      `#predict` case (same priority → view unchanged);
    - `UndoMirror`:
      - `Step.kind: Op["kind"]`, required, set from `op.kind` in `#intent`;
      - `record()` merges per the TS twin of `merges` (an "update" with the same non-empty
        session, or "setPriority");
      - `sealed` is set by `undo()`/`redo()`; `record()` clears it but saves it, and `back()`
        restores it.
  - `fakeCore` in `tasks.test.ts` gets the same rule (it mirrors the core), and `summary()` includes priority.
- Unit tests:
  - `priority.test.ts`: forward and backward cycles, and the labels.
  - `tasks.test.ts`:
    - optimistic set, then rollback with `ROLLBACK_NOTICE` (AC-14);
    - three sets → one predicted undo back to none;
    - T1, T2, T1 → undo reverts only the last T1;
    - set, undo, redo, set → two steps;
    - a failed or no-op set after a seal keeps the mirror sealed (the next set doesn't merge);
    - the existing notes-session tests are still green.
- Done when: `make lint`, `make test-unit` and `make check` pass.
- Depends on: 1, 2

## Slice 4 — Priority dot and keys
- ACs: AC-10, AC-11, AC-12, AC-13, AC-15
- Goal:
  - `tokens.css`: `--priority-low/med/high` for light and dark (values in design.md).
  - `TaskRow.svelte`:
    - the `onpriority` prop;
    - the dot `<button>` right after the title, with `aria-label`/`title` "Priority: <label>",
      `data-priority`, `tabindex=-1` and `stopPropagation`;
    - a filled circle per level, and a `.quiet` ring for none;
    - hidden while editing, like the tag.
  - `TaskList.svelte`:
    - `cyclePriority(id, dir)`;
    - `case "p"` and `case "P"` (with `e.shiftKey`), both guarded by `selected < 0`;
    - `onpriority` wiring;
    - the footer `<kbd>p</kbd> priority` after `s start`;
    - the key-list doc comment.
  - Update the TaskRow doc comment. In `docs/design.md`, add one line describing the priority dot.
- E2E tests: `test/e2e/priority.spec.ts`, with one `// AC-n:` per test:
  - AC-10: p ×4, Shift+P ×2, no selection, and inside a text field;
  - AC-11: the ring is visible on hover/selected and hidden otherwise, a click sets low then med,
    and the title is not in edit mode;
  - AC-12: the names and three distinct computed colors;
  - AC-13: p ×3, Meta+z → no dot, Meta+Shift+z → high;
  - AC-15: the footer hint;
  - AC-14: optional via `failNextWrites`.
- Done when: `make lint`, `make test`, `make test-e2e` and `make check` pass. Then `make build` and
  launch the worktree's own `bin/dayplan.app` with a scratch DB (`open -n -a … --env DAYPLAN_DB=…`):
  check the dot in light and dark, `p`/Shift+P, a click on the ring, and Cmd+Z. Take screenshots if
  possible.
- **Human-only:** the visual judgement of the dot colors in light and dark on the installed app (the
  user runs it before done).
- Depends on: 3

## Acceptance tests (test writer, after slice 0)
`test/acceptance/priority/`:
- a `README.md` listing AC-1..AC-15, each with where it is tested (acceptance or e2e);
- one test per acceptance AC (AC-1..AC-9), each with a `// AC-n:` comment;
- the shared harness helpers (after E1) and `harness.NewStack(...).Restart` for AC-3.

The AC-7 table needs these rows:
- an unknown id;
- a deleted id;
- a malformed id;
- an empty `client_id`;
- priority `Priority(7)`;
- priority omitted (a request built without setting the optional field).

Each row checks that a snapshot afterwards is unchanged.

AC-6 checks "no event" with a marker change, not a timeout, and that Undo after a no-op undoes the
previous action. AC-8 uses a second client watching.

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 1 ✓ |
| AC-2 | 1 ✓ |
| AC-3 | 1 (needs E2) ✓ |
| AC-4 | 1 ✓ |
| AC-5 | 2 ✓ |
| AC-6 | 1 ✓ |
| AC-7 | 1 ✓ |
| AC-8 | 1 ✓ |
| AC-9 | 1 ✓ |
| AC-10 | 4 (e2e) ✓ |
| AC-11 | 4 (e2e) ✓ |
| AC-12 | 4 (e2e) ✓ |
| AC-13 | 3 (store unit), 4 (e2e) ✓ |
| AC-14 | 3 (unit) ✓ |
| AC-15 | 4 (e2e) ✓ |
