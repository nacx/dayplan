# Implementation notes: priority-phase

## Slice 0 — Contracts (104680c)
- [slice 0] Added `internal/adapter/connectapi/convert_test.go` (package `connectapi`, internal test; the existing `bench_test.go` is external `connectapi_test`) with `TestPriorityFromProto` — the stub handler doesn't call `priorityFromProto` yet, so the test exercises it now; slice 1 may keep or fold it.
- `priorityFromProto` ranges over `priorityToProto` (no second map); unknown → `fmt.Errorf("%w: unknown priority %d", core.ErrInvalid, p)`.
- Stubs use `_` for unused params (revive `unused-parameter` fails lint otherwise): `Service.SetPriority(_ context.Context, _ SetPriority)`, `Server.SetPriority(_ context.Context, _ *connect.Request[...])`. Slice 1 renames them back to `ctx`/`cmd`/`req`.
- `harness.Stack` fields: `path`, `clock`, `opts`, `client`. `NewStack` registers `t.Cleanup` for the store close and `srv.Close`; E2's `Restart` must close those itself (the cleanups are idempotent: `srv.Close` and `store.Close` twice) and keep handles to the store/server — add fields for them.
- `ui/src/lib/priority.ts` imports `Priority` (value import, from `../gen/dayplan/v1/planner_pb`); svelte-check doesn't flag unused params, so the stubs keep `p`/`dir`.
- `make breaking` (origin/main) and `BREAKING_BASE=main` are both clean.

## Slice E1 — Shared acceptance helpers
- New `test/acceptance/harness/helpers.go`: `DayOffset(n)`, `Add(t, c, client, title, day)`, `Start`, `Complete`, `Uncomplete`, `Remove(t, c, client, id)` (each returns the RPC response; `Add` returns the task), `Undo`/`Redo(t, c, client)`, `Watch(t, c) *Watcher` with `Next(t)` / `At(t, rev)`, and `Upserted(ev, id)`. They take `testing.TB`, like the rest of the harness.
- [slice E1] Also moved `start`, `remove` and `dayOffset` (identical in every folder, not in the plan's list) — the conventions put every non-feature-specific helper in the harness; leaving them would keep three copies.
- Priority call sites pass `nil` as the day (`harness.Add(t, c, clientB, "Task", nil)`); dock-badge passes its `client` const explicitly.
- Kept per folder: today-list `isToday`, `updateReq`/`setTitle`/`setNotes`, `stop`, snapshot paging; dock-badge `client`, `pendingCount`, `countWatcher`; priority `none/low/medium/high`, `setNotes`, `setPriorityReq`/`setPriority`, `snapshot`/`today`/`priorityOf`.
- Acceptance results identical before/after (93 test results; failures only in `test/acceptance/priority`, expected until slices 1–2/E2).

## Slice E2 — Harness restart on the same database (fd0682b)
- `Stack` gained `store *sqlite.Store` and `srv *httptest.Server`; `NewStack` and `Restart` share `open(t)` (sqlite.Open → core.New with the same clock/opts → handler → TLS/HTTP2 test server → client) and `close()`. `NewStack` registers one `t.Cleanup(s.close)` that closes whatever is current, so a restarted stack is cleaned up too (no per-instance cleanups any more).
- `close()` calls `srv.CloseClientConnections()` before `srv.Close()`: open Watch streams would otherwise keep `Close` blocked; dropping the connections cancels the request contexts, which ends the core's subscriptions (the core has no Close; subscriptions and the day watcher are context-bound).
- The old client is dead after `Restart`; tests must use the returned client (or `Client()`). Watchers opened on the old client end with an error.
- Self-test `test/acceptance/harness/harness_test.go` (`TestStackRestartKeepsTheDatabase`, package `harness_test`): add, open a Watch, restart, the task is in GetSnapshot through the new client.
- AC-3 now fails only at the SetPriority stub (Unimplemented), not at Restart.

## Slice 1 — SetPriority in the core and API (8ac1a0c)
- `undo.go`: `stepKind` (`stepOther`/`stepUpdate`/`stepPriority`) and `step.kind`, carried by `inverse()`. `UpdateTask` sets `st.kind = stepUpdate`; `SetPriority` sets `stepPriority`. `push` is unchanged (session-only merge), so `kind` is not read by `push` yet — slice 2 adds `merges`/`sealed`/`seal`.
- `Service.SetPriority` is written inline (not via `setPhase`), as designed; invalid priority error is `"%w: unknown priority %d"`. The stub's `_` params are renamed back (`ctx`/`cmd`, `ctx`/`req`); the unused `errors` import in planner.go was removed.
- Handler: `priorityFromProto` error → `toConnectError` (InvalidArgument) before calling the core. `convert_test.go`'s `TestPriorityFromProto` kept as is.
- [slice 1] The "deleted id" case is its own test, `TestSetPriorityDeletedTask`, not a row in `TestTaskCommandsInvalid` — that table asserts revision 0 and two tasks afterwards, which a prior delete can't satisfy (in the core a deleted task is simply absent from `s.tasks`). Also added rows for an over-long client and priority −1.
- `TestStepMutationAndInverse` now checks `inverse()` carries session, kind and taskID.
- Acceptance: everything in `test/acceptance/priority` passes except `TestAC5_ConsecutiveChangesUndoTogether` (expected until slice 2).

## Slice 2 — Merged priority runs and sealing (f0f431a)
- `undo.go`: `history.sealed`, `history.merges(top, s)` (the per-kind switch from the design: `stepUpdate` needs the same non-empty session, `stepPriority` always, default never) and `seal()`. `push` computes `merges` first, then clears `sealed` on every push (merge or append).
- `Service.Undo`/`Redo` call `h.seal()` only after a successful apply (not on the empty-stack no-op, not on store failure). Doc comments say so.
- [slice 2] Existing test changed: `TestHistoryPushCoalescesSessions`'s `edit` helper now sets `st.kind = stepUpdate` — without a kind the steps are `stepOther`, which never merges under `merges`. Expectations unchanged.
- New unit tests: `TestHistoryPushMerges` (table, `undo_test.go`), `TestUndoPriorityRunIsOneStep`, `TestUndoPriorityRunSplitByOtherTask`, `TestRedoSealsRun`, `TestNotesSessionSealedAfterRedo` (`planner_test.go`). `TestSetPriority` still passes: its later Low→None after an undo now merges into one step (revision unchanged).
- ADR 0013 amended in place (status line notes the 2026-12-02 amendment; the coalescing bullet replaced by the kind/task/redo/sealed rule + seal bullet). `docs/architecture.md` Undo bullet gained one sentence.
- For slice 3 (UI mirror): the core's rule is exactly `!sealed && redo empty && same kind && same taskID && (update: same non-empty session | priority: true)`; sealed is cleared only when a step is actually pushed (failed or no-op commands push nothing, so the seal survives them).
- All of `test/acceptance/priority` passes, including AC-5.

## Slice 3 — UI store: optimistic setPriority and the undo mirror (7aacf72)
- `priority.ts`: `nextPriority` is `(p + dir + 4) % 4`; `priorityLabel` reads a `Record<Priority, string>` ("none"/"low"/"medium"/"high"), falling back to "none" for an unknown value.
- `TaskStore.setPriority(id, priority)` → Op `{ kind: "setPriority", id, priority }`; `#predict` returns the view unchanged (same object) when the task already has that priority. Slice 4 calls `store.setPriority(id, nextPriority(t.priority, dir))`.
- `UndoMirror`: `Step.kind: Op["kind"]` (set from `op.kind` in `#intent`); `#merges(top, s)` is the TS twin of `history.merges`; `#sealed` is set by a non-empty `undo()`/`redo()` (an empty one returns undefined and doesn't seal, as the core's no-op doesn't).
- [slice 3] `record()` restores the saved seal on unchanged/failed only if nothing touched the mirror since (a `#version` counter bumped by record/undo/redo). Without the guard, a record answered after a later undo would unseal a mirror the core holds sealed. Undo/redo that the core answers unchanged/failed keep the mirror sealed (not restored) — prediction only, the core's answer wins.
- `fakeCore` in `tasks.test.ts` now twins the core rule: `FakeStep.kind` ("other"/"update"/"priority"), `merges`, `sealed` (cleared on every recorded step, set by a successful undo/redo), and a `setPriority` handler with the no-op rule. `failNext` now also fails `setPriority` (still not add/update/complete/delete: the existing failed-undo test sets it while an add is in flight). `summary()` includes `Priority[t.priority]`.
- New tests: `TaskStore.setPriority` (optimistic + rollback with ROLLBACK_NOTICE; same-priority predicts no change) and four in "TaskStore undo and redo" (run is one step; T1,T2,T1; set/undo/redo/set two steps; stays sealed after a no-op and a failed set). The sealed test was mutation-checked (it fails without the seal restore). Existing notes-session tests unchanged and green.
- Test gotcha: a no-op answer is detectable because the confirmed response's task is a freshly deserialized object, so `store.tasks.get(id)` changes identity once answered (the fake core sends no change events, so confirmed ops stay pending and render from their response).

## Slice 4 — Priority dot and keys (fc24da0)
- `TaskRow`: the dot is a `<button class="glyph priority" class:quiet={none}>` rendered under `{#if !editing}` right after the title (before the "In progress" tag). Level colors are selected in CSS by `data-priority` ("low"/"medium"/"high", i.e. `priorityLabel`), filling `var(--priority-low/med/high)`; the none ring is `.priority.quiet circle { stroke: var(--text-faint) }` (the `.quiet` rule sets `color: --text-muted`, so the ring's stroke is set explicitly to stay faint). `.priority` carries the same 3px padding/-3px margin as `.quiet`, so the slot never changes size between none and a level.
- `TaskList`: `cyclePriority(id, dir)` next to `toggleDoing`; `case "p"` and `case "P"` (needs `e.shiftKey`), both `selected < 0` guarded; the dot's click calls `cyclePriority(task.id, 1)`.
- E2E `test/e2e/priority.spec.ts`: AC-10, 11, 12, 13, 14 (via `setDelay` + `failNextWrites`) and 15. The README's AC-14 row now also names the e2e test. Helpers local to the spec: `dot(page, title)` (button named `/^Priority: /` in the row) and `calls(page)` (counts SetPriority requests).
- [slice 4] AC-13 e2e doesn't reload between Cmd+Z and Cmd+Shift+Z: `clientId` is a per-page-load UUID and undo history is per client, so a reload loses the redo stack. It reloads only at the end to check the core.
- Gotcha: running `npx playwright test` directly uses the last `ui/dist`; run `make test-e2e` (it rebuilds the UI) after UI changes.
- Shell check: `make build` → `bin/Dayplan.app` (capital D; `open -a …/dayplan.app` works on the case-insensitive FS). Launched with a scratch DB/log: "ui ready", no errors; quit by path. Screenshot showed the footer hint in light theme only; keys, clicks, Cmd+Z and dark theme could not be driven (no Accessibility permission).

## Review round 1 fixes
- FX-1: `test/acceptance/harness/helpers.go` now exports `Snapshot` (`Tasks`, `Revision`; `Find`/`IDs`/`Titles`/`Equal`/`SameTasks`), `TodayList`, `SnapshotRange(t, c, from, to, pageSize)` and `SetNotes` (returns `*dayplanv1.UpdateTaskResponse`; callers wanting the task use `.GetTask()`). The Snapshot block is copied verbatim from the drag-reorder branch's harness so that merge stays trivial. today-list and priority migrated by mechanical rename only (no assertion changed); both local copies deleted. priority keeps only the priority constants, `setPriorityReq`/`setPriority` and `priorityOf` (on `harness.TodayList`); today-list keeps `isToday`, `updateReq`, `setTitle`. Acceptance results identical before and after (all green).
- FX-2/FX-3 (`TaskRow.svelte`): `.quiet, .priority` share one box-model rule (PRAC-3 folded in) and one `:hover` background rule (`--surface-hover`); `.quiet:hover` keeps only its color change. `.row.done .priority:not(.quiet) circle { opacity: 0.5 }` dims a set dot on completed rows (circle only, so the hover background stays full strength; no layout change).
- FX-4: `Server.SetPriority` returns `core.ErrInvalid` → InvalidArgument when `req.Msg.Priority == nil`, before `priorityFromProto`.
- FX-5: `internal/adapter/connectapi/convert_test.go` deleted (ADR 0010); AC-7 covers the mapping.
- FX-6: `TestAC5_ConsecutiveChangesUndoTogether/a no-op inside the run does not split it` (LOW, LOW, HIGH, one Undo → none).
- FX-7: `undo.go` `taskID` comment and design.md "Data model" ("No store change") fixed.
