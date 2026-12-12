# Plan: More status values for tasks
Branch: task-statuses · Worktree: /Users/nacx/src/git-worktrees/dayplan-task-statuses

Green means `make lint`, `make test` and `make check` pass. `make breaking` must also pass, and `make test-e2e` for UI slices. A fresh worktree first needs `make ui-build`.

Every slice that adds acceptance tests reuses the `harness.*` helpers. Never copy a helper from another feature folder (design, Reuse analysis).

## Slice 0 — Contracts
- ACs: none (compile-only)
- Goal: every contract the test writer and later slices compile against, with no behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`:
    - the `Phase` doc and the three new values, plus the `SetPhase` RPC (after `SetPriority`) and `SetPhaseRequest`/`SetPhaseResponse`, exactly as in design.md "API design" (multi-line option layout);
    - the doc edits to `Task.phase`, `UncompleteTask` and `StopTask`.
  - `make gen`: regenerate Go, OpenAPI and `ui/src/gen`, and commit the output.
  - `internal/domain/task.go`: the constants `PhaseWaitingFeedback`, `PhaseWaitingReview` and `PhaseFollowUp`, plus `Phase.Valid()` (a real one-liner). Also `Task.WithPhase`, which is real because it is pure and small: Done is `Complete(at)`; any other phase clears CompletedAt and CompletedWithParent and sets UpdatedAt.
  - `internal/core/core.go`: the `SetPhase` command struct and the `Planner.SetPhase` doc and method.
  - `internal/core/planner.go`: a `Service.SetPhase` stub returning `errors.New("SetPhase: not implemented")`, with `_` params.
  - `internal/adapter/connectapi/server.go`: a `SetPhase` handler stub returning `connect.NewError(connect.CodeUnimplemented, …)`, with `_` params.
  - `internal/adapter/connectapi/convert.go`: the `phaseFromProto` signature, implemented as the inverse of `phaseToProto`. If it has no caller yet, add `//nolint:unused // contract stub`.
  - `test/acceptance/harness/helpers.go`: `SetPhase(t, c, client, id string, p dayplanv1.Phase) *dayplanv1.SetPhaseResponse`, next to `Start`/`Complete`. It is real, a thin wrapper that fails the test on error.
  - `ui/src/lib/status.ts`: `StatusInfo`, `STATUSES` (real data: six rows with phase, key, name and tag, in picker order), `statusInfo(phase)` and `isWaiting(phase)` (real, pure), with the license header.
  - `ui/src/lib/stores/tasks.svelte.ts`: the `setPhase(id, phase)` signature with a `throw new Error("not implemented")` body, so later UI slices compile.
- Unit tests:
  - `internal/domain/task_test.go`: a table for `Valid` (−1, 0..5, 6) and for `WithPhase` (each target from To do, Doing, waiting and Done: CompletedAt, CompletedWithParent, UpdatedAt, Day and CreatedAt kept).
  - `ui/src/lib/status.test.ts`: the order, the numbers, the names and tags, and `isWaiting`.
- Existing tests a new check could break: none. The store check is unchanged until slice 1.
- Done when: `make gen`, `make lint`, `make test` and `make check` pass, and `make breaking` against main is clean.
- Depends on: —

## Slice E1 — Extract shared acceptance helpers
- ACs: none (refactor)
- Goal: promote the dependencies folder's private `link`, `linkErr` (if the AC tests need it), `wantCode` and `wantBlocked` to `test/acceptance/harness/helpers.go` under exported names (`Link`, `LinkErr`, `WantCode`, `WantBlocked`). Their behaviour is unchanged.
- Files: `test/acceptance/harness/helpers.go`, `test/acceptance/dependencies/helpers_test.go` (drop the private copies), and the dependencies tests that call them (rename the call sites).
- Existing call sites migrated: every caller in `test/acceptance/dependencies/`. Grep the other feature folders for further private copies of the same helpers (e.g. a `wantCode` in `priority/` or `subtasks/`) and migrate them too.
- Done when: `make test-acceptance`, `make lint` and `make check` pass, with no behaviour change.
- Depends on: 0

## Slice 1 — SetPhase in the core, store and API
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-10, AC-11
- Goal: `SetPhase` works end to end over the API. Waiting phases round-trip through the store and the mapping.
- Files:
  - `internal/core/planner.go`: the real `Service.SetPhase`: `validClient`, then `!cmd.Phase.Valid()` ⇒ `ErrInvalid`, then the existing `setPhase(ctx, client, id, applies: old.Phase != cmd.Phase, to: WithPhase)`.
  - `internal/store/sqlite/store.go:275-277`: raise the bound on the scanned `int` to `domain.PhaseFollowUp`. Keep the wide-int check and the `nolint` reason.
  - `internal/adapter/connectapi/convert.go`: add the three `phaseToProto` entries. Wire `phaseFromProto` and drop its nolint.
  - `internal/adapter/connectapi/server.go`: the real `SetPhase` handler, copied from `SetPriority`, with a response carrying `task`, `revision` and `upserted` (as in `StartTask`).
- Reuse: `setPhase`, `apply`, `tree`, `Phase.Valid`, `WithPhase`, plus the harness helpers from E1 and `harness.SetPhase`, `Stack.Restart`, `Watch`, `Upserted`, `PendingCount`, `SnapshotRange`, `AddSub`, `Nest`, `Undo`/`Redo`, `Start`/`Stop`/`Complete`/`Uncomplete`.
- Unit tests to add:
  - `internal/core/planner_test.go`: SetPhase is valid, a no-op (no step, same revision) or ErrInvalid; the cascade into and out of Done for a parent with a waiting subtask; Undo restores the waiting phase.
  - `internal/store/sqlite/store_test.go`: round-trip each new phase, and reject a stored 6 and a stored −1.
  - Extend `pending_test` with a waiting row.
  - Extend the benchmark seed `domain.Phase(i % 3)` to `% 6` only if it keeps the budgets meaningful (otherwise leave it).
- Acceptance tests to turn green: `test/acceptance/task-statuses/` AC-1 to AC-11 (written by the test writer after slice 0). AC-8 uses the fixed NOW: a waiting task dated yesterday appears in today's snapshot.
- Existing tests a new check could break: none expected. `phaseToProto` gaining entries changes nothing for the old values.
- Done when: `make lint`, `make test`, `make check` and `make breaking` pass.
- Depends on: 0, E1

## Slice 2 — UI store and row actions
- ACs: none on their own (this slice enables AC-12 to AC-19). Unit-tested.
- Goal: an optimistic `TaskStore.setPhase` and `rowActions.setPhase` with the right grace behaviour.
- Files:
  - `ui/src/lib/stores/tasks.svelte.ts`:
    - the Op union `{kind: "setPhase"; id; phase}` and the real `setPhase` (a no-op when the phase is unchanged);
    - a `#expected` case mirroring `domain.Task.WithPhase` (completedAt, completedWithParent; `NONE` when unchanged), after which the existing `cascade` mirror handles subtasks;
    - a `#call` case calling `client.setPhase`;
    - `UndoMirror.#merges` stays unchanged (the new kind never merges).
  - `ui/src/lib/actions.ts`: extract the inner helper `transition(task, send, nextIsDone)` from `setStatus` (the grace cancel, the parent grace cancel, and starting grace when the new phase is Done). `setStatus` and the new `setPhase(t, phase)` both use it. The `cycle`, `toggleDoing` and `toggleDone` behaviour is unchanged, since a waiting task already reads as "open".
- Unit tests to add:
  - `tasks.test.ts`: a `setPhase` handler in the fake server; optimistic apply, rollback with the notice, no-op on the same phase, the cascade mirror (a parent set to Done completes a waiting subtask; leaving Done reopens it to To do), and that undo doesn't merge.
  - `actions.test.ts`: waiting rows for `cycle` → In progress, `toggleDoing` → In progress and `toggleDone` → Done; `setPhase` to Done starts grace while completed tasks are hidden.
- Acceptance tests to turn green: none.
- Done when: `make lint`, `make test` and `make check` pass.
- Depends on: 1

## Slice 3 — Waiting glyphs, tags and descriptions on rows
- ACs: AC-15, AC-17
- Goal: option A's look in the day list and in week and month cells. In this slice, waiting statuses are seeded through the API in e2e.
- Files:
  - `ui/src/lib/components/TaskRow.svelte`:
    - status from `statusInfo(task.phase)`, which sets `data-status`;
    - `aria-checked` is `mixed` for doing and waiting;
    - `aria-label="Done"` is kept, and `aria-description={name}` is added;
    - the tooltip texts from design.md "Visual design";
    - the three 11 px glyph SVGs inside the check and the dashed `--text-muted` border CSS;
    - the waiting tag as `button.tag` (`--text-muted`, title "{name} · click to change") shown when `full`. Its click calls an optional `onstatus` prop; in this slice no parent passes it yet, so the click does nothing beyond `stopPropagation`.
  - `DayCell.svelte`: nothing beyond what TaskRow renders. Verify that compact rows show the glyph and show the tag only when selected.
  - `test/e2e/fixtures.ts`: `seedTask` (or a small `setPhase` rpc helper) to seed phases.
- Unit tests: a TaskRow component test (vitest) for the name and description per status, and the tag per waiting status.
- E2E: `test/e2e/task-statuses.spec.ts`:
  - AC-17: six seeded tasks; check `aria-description` and `title` for each, check the tags, and check that no waiting row shows the blocked glyph.
  - AC-15: Space, `s` and `x` on a seeded Needs follow-up task, then `x` again goes to To do.
- Acceptance tests to turn green: none (UI only).
- Done when: `make lint`, `make test`, `make check` and `make test-e2e` pass.
- Depends on: 2

## Slice 4 — StatusMenu component and Popover roles
- ACs: none on their own (component, unit-tested; it enables AC-12 to AC-14)
- Goal: the picker component, before any host mounts it.
- Files:
  - `ui/src/lib/components/Popover.svelte`: the optional props `role` (default `"dialog"`) and `restore` (focus target on unmount, default `anchor`). Existing users are unchanged.
  - `ui/src/lib/components/StatusMenu.svelte` (new, with the license header):
    - `<Popover role="menu" label="Status of {title}">` around a wrapper `div` with no role, holding six `div role="menuitemradio" aria-checked tabindex="-1"` items;
    - each item shows the number, a non-interactive status check glyph, the name, and ✓ on the current status;
    - roving focus starts on the current status;
    - keys `1`–`6`, `↑`/`↓` (clamped), `Home`/`End`, `Enter` and `Tab` (swallowed), each with `preventDefault` + `stopPropagation`;
    - mouse: `mousedown` calls `preventDefault`, `mousemove` sets the highlight, and a click chooses;
    - choosing the current status calls `onclose` only.
  - The glyph SVGs are shared with TaskRow. If the markup is repeated, put it in a tiny `StatusGlyph.svelte` used by both, rather than copying it.
- Unit tests: `StatusMenu.test.ts` (vitest + testing-library, following the existing `NotesView.test.ts` pattern):
  - the roles and the label; the number keys, the arrows, Enter and Esc;
  - that handled keys are `defaultPrevented` and don't propagate;
  - that focus returns to `restore`;
  - that choosing the current status only closes.
  - `Popover.test` (if one exists, extend it): `restore` and `role`.
- Done when: `make lint`, `make test` and `make check` pass.
- Depends on: 3

## Slice 5 — Picker in the day list
- ACs: AC-12, AC-13, AC-14, AC-16, AC-19, AC-20, AC-21
- Goal: Shift+S, a right-click or Ctrl+click on the check, and a click on a waiting tag open the picker in the day list. Choosing applies the status optimistically.
- Files:
  - `ui/src/lib/components/TaskList.svelte`:
    - `statusing = {id, anchor, restore}` state and `case "S"`;
    - it does nothing with no selected row, and nothing in a text field (the existing `isTextField` guard);
    - the anchor is `#task-{id} .check` and `restore` is the row `li`;
    - the close effects copy `linking` (selection change, task gone, day change);
    - the mount sits after `PageTrack`;
    - choosing calls `actions.setPhase`;
    - `onstatus` is passed to TaskRow, and it selects the task first;
    - a hint `{keys: ["⇧", "S"], label: "status"}` goes in `HINTS`.
  - `ui/src/lib/components/TaskRow.svelte`:
    - `oncontextmenu` on the check calls `preventDefault()` and then `onstatus(checkEl)`;
    - the check's `onclick` returns early on `e.ctrlKey`;
    - a tag click calls `onstatus(checkEl)` (anchored at the check);
    - a click on the same task's tag while the menu is open closes it: ignore the click whose pointerdown closed the menu.
  - `docs/design.md`: the keys table (:117-155) gains ⇧S and the right-click, and the statuses are described.
  - `test/e2e/fixtures.ts`: `statusMenu(page)` (`getByRole("menu", {name: /^Status of/})`) and `statusItem(page, name)` (`getByRole("menuitemradio", {name})`).
- E2E (`task-statuses.spec.ts`):
  - AC-12 (Shift+S, then 4; the row repaints, the menu closes, the same row is selected and focus is in the list);
  - AC-13 (↓↓ then Enter; Esc leaves the task unchanged);
  - AC-14 (right-click the check; click a tag; click an item; a plain click still cycles);
  - AC-16 (Cmd+Z and Cmd+Shift+Z after a picker choice);
  - AC-19 (`setDelay` + `failNextWrites`: optimistic, then reverted, with the notice);
  - AC-20 (day list hints);
  - AC-21 (no row selected; typing "S" in the bar inserts "S" and opens no menu).
- Human step: in the real app, Ctrl+click on the check opens the picker and does not cycle, and a right-click shows no WebKit context menu. Agents can't drive the mouse in Wails (learnings), so the implementer builds `bin/dayplan.app` and the review gate asks the user.
- Done when: `make lint`, `make test`, `make check` and `make test-e2e` pass.
- Depends on: 4

## Slice 6 — Picker in week and month
- ACs: AC-18, AC-20
- Goal: the same picker in the calendar views.
- Files:
  - `ui/src/lib/components/CalendarGrid.svelte`:
    - `statusing` state, `case "S"` in its window keydown (after its text-field and modifier guards), the close effects (selection change, paging) and the mount outside `PageTrack`;
    - the anchor resolves to `#task-{id}-{focusedDayKey} .check` and falls back to `#task-{id} .check`;
    - the hint `["⇧","S"] status` goes in `hints`.
  - `ui/src/lib/components/DayCell.svelte`: pass `onstatus` through to TaskRow, for both live and peek rows. The inert peek passes none.
- E2E (`task-statuses.spec.ts`, using the `calendar.ts` helpers): AC-18 (week view: Shift+S then 5 shows the glyph; month view: a right-click on a cell task's check opens the menu) and AC-20 (week and month hints).
- Human step: open the installed build (`bin/dayplan.app`, a scratch DB per learnings) and check the look of option A in light and dark, plus the slice 5 mouse checks, ready for the review gate.
- Done when: `make lint`, `make test`, `make check`, `make test-e2e` and `make build` pass.
- Depends on: 5

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 1 ✓ (4a06297) |
| AC-2 | 1 ✓ (4a06297) |
| AC-3 | 1 ✓ (4a06297) |
| AC-4 | 1 ✓ (4a06297) |
| AC-5 | 1 ✓ (4a06297) |
| AC-6 | 1 ✓ (4a06297) |
| AC-7 | 1 ✓ (4a06297) |
| AC-8 | 1 ✓ (4a06297) |
| AC-9 | 1 ✓ (4a06297) |
| AC-10 | 1 ✓ (4a06297) |
| AC-11 | 1 ✓ (4a06297) |
| AC-12 | 5 ✓ (c3fa13b) |
| AC-13 | 5 ✓ (c3fa13b) |
| AC-14 | 5 ✓ (c3fa13b; real-app Ctrl+click: human step) |
| AC-15 | 3 ✓ (3ec6fd7) |
| AC-16 | 5 ✓ (c3fa13b) |
| AC-17 | 3 ✓ (3ec6fd7) |
| AC-18 | 6 ✓ (dac8f18) |
| AC-19 | 5 ✓ (c3fa13b) |
| AC-20 | 5 ✓ (c3fa13b, day list), 6 ✓ (dac8f18, week and month) |
| AC-21 | 5 ✓ (c3fa13b) |
