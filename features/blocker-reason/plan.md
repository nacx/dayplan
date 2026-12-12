# Plan: Blocked status and status notes
Branch: blocker-reason · Worktree: /Users/nacx/src/git-worktrees/dayplan-blocker-reason · Base: origin/main b37e0e8

Green = `make check`, `make lint`, `make test` (unit + acceptance) and `make build`, plus `make test-e2e`
from the first UI slice on (project.md → Toolchain). A fresh worktree runs `make ui-build` once before
`make lint`/`go build`. Run `make lint` last, right before committing. Long targets go to a scratch log;
wait for the background job (learnings: build discipline).

Numbers (checked at design, b37e0e8): migration **0006**, Task fields **20/21**, `PHASE_BLOCKED = 7`
(domain `PhaseBlocked = 6`), ADR **0025**. Re-check main and in-flight siblings before slice 0 and the
docs slice; on a collision the later merger renumbers upwards.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type, field, RPC and stub the tests compile against, with no behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`:
    - Proto additions, copied from design §API design: `PHASE_BLOCKED = 7`, `Task.status_note = 20` and
      `Task.reopen_phase = 21`, `SetPhaseRequest.note` (`optional`, `max_len`, one-line CEL), and the
      `SetStatusNote` RPC with its request/response (`note` is `optional` + `required`).
    - Every rewritten doc comment listed in design §API design: SetPhase, SetPhaseResponse.revision,
      UncompleteTask, StartTask, StopTask, PHASE_UNSPECIFIED, the Phase header, Task.blocked, the
      conventions block.
    - Then `make gen`, with the generated Go/TS/OpenAPI committed.
  - `internal/domain/task.go`: `PhaseBlocked`, `Valid()` bound, `MaxStatusNoteLen`, the `StatusNote` and
    `ReopenPhase` fields (no transition changes yet), and a `WithStatusNote` stub that returns `t`
    unchanged.
  - `internal/core/core.go`: `SetPhase.Note *string`, the `SetStatusNote` command, and
    `Planner.SetStatusNote` with its doc.
  - `internal/core/planner.go`: `Service.SetStatusNote` stub returning a wrapped `errors.New("not implemented")`.
  - `internal/adapter/connectapi/server.go`: a `SetStatusNote` handler stub returning `connect.CodeUnimplemented`.
  - `convert.go`: the `phaseToProto` entry `PhaseBlocked ↔ PHASE_BLOCKED`, so the enum maps both ways.
  - Every other `core.Planner` implementation or fake in tests gets the new method (grep `SetPhase(ctx` fakes).
  - The slice also confirms the CEL `matches` escaping and the `optional` + `max_len` semantics against
    the pinned protovalidate: a table test in `connectapi`'s validation tests, or an acceptance smoke test
    once handlers exist (slice 2).
- Done when: green (`make breaking` quoted clean), and `buf lint` passes.

## Slice E1 — Extract the completion path and the TS phase mirrors
- ACs: none (no behaviour change)
- Goal: one place per transition in each language before the rules change.
- Files:
  - `internal/core/planner.go`:
    - `Service.complete(ctx, client, id, note *string)`, extracted from `CompleteTask`'s body.
    - `CompleteTask` calls it with `nil`, and `SetPhase(Done)` calls it with `nil` (the note comes in
      slice 2).
  - `ui/src/lib/phase.ts`: `completed(t, at)`, `reopened(t)` and `withPhase(t, p, at)`. They mirror
    today's behaviour: reopen goes to TODO; for complete, start, stop and setPhase they mirror the current
    `#expected`.
  - Existing call sites migrated:
    - `tasks.svelte.ts` `#expected`, the cases `complete`, `uncomplete`, `start`, `stop` and `setPhase`.
    - `lib/subtasks.ts` `cascade`: the completion branch and the local `reopen()`, which is deleted.
- Unit tests: `phase.test.ts` (table tests of the mirrors, current behaviour).
- Done when: green; existing core, store and subtask tests unchanged and passing.
- Depends on: 0

## Slice 1 — Blocked phase, reopen restore and derived blocked (core → store → API)
- ACs: AC-10 (API), AC-11, AC-13, AC-15
- Goal: Blocked is a real phase end to end, completing records the phase it leaves, and reopening
  restores it. There is no note input yet.
- Files:
  - `internal/domain/task.go`:
    - `Complete` records `ReopenPhase` and keeps `StatusNote`.
    - `Reopen` restores `ReopenPhase` and resets it.
    - `WithPhase(p≠Done)` clears the note and resets `ReopenPhase`.
    - `Start` becomes `WithPhase(PhaseDoing)`.
    - `WithStatusNote` is real now.
    - Table tests cover every transition, plus an `Occurrence` test showing it doesn't copy the note
      or the reopen phase.
  - `internal/core/planner.go`: `StopTask` uses `WithPhase(PhaseTodo)`.
  - `internal/core/links.go`: `relations` adds the phase term before the early return.
  - `internal/store/sqlite/migrations/0006_status_note.sql`, plus `store.go` (`taskColumns`, INSERT and
    upsert, `taskArgs`, `scanTask`, the read bound `PhaseBlocked`, `reopen_phase != Done`).
  - `store_test.go`: round trip, `PhaseBlocked+1` rejected, and `openAtVersion(…, 5)` defaults.
  - `convert.go` `taskToProto`: `status_note`, and `reopen_phase` only while done (UNSPECIFIED otherwise).
- Core unit tests:
  - The tree cascade restores (parent → subtask, and subtask → parent at `tree.go:191`).
  - Undo/redo of complete and uncomplete carries both fields.
  - `relations` reports Blocked with no links.
- Acceptance tests to turn green: AC-10's UncompleteTask from Doing (and from Blocked, without a note),
  AC-11, AC-13, AC-15.
- Done when: green; `make bench` compared with main for `BenchmarkSnapshot` and
  `BenchmarkCompleteWithDependents`, with the numbers reported.
- Depends on: E1

## Slice 2 — Note intents (SetPhase note, SetStatusNote)
- ACs: AC-4 (API), AC-6, AC-7, AC-8, AC-9, AC-12, AC-20, AC-21, AC-22
- Goal: the note can be set atomically with a status, or edited alone, with validation, trimming, a
  no-op rule and undo.
- Files:
  - `internal/core/planner.go`:
    - `validStatusNote`, which checks the length in runes as sent and the full set of line breaks, then trims.
    - `SetPhase` with a note: the `setPhase` applies/to as the design describes, and Done goes through
      `complete(…, note)`, which applies the note to a task that is already done.
    - `Service.SetStatusNote` (`stepOther`, a no-op when equal).
  - `internal/adapter/connectapi`:
    - `convert.go`: the SetPhase note `*string` (presence), and the SetStatusNote mapping.
    - `server.go`: the real handler.
  - Core unit tests (table): every validation case (200 vs 201 code points, astral characters,
    trimming, each line-break character, empty clears), and the no-op revision.
    - The status-with-note and note-only cases each record one undo step.
    - SetPhase(Done, note) still generates a series occurrence ("one completion rule").
- Acceptance tests to turn green: AC-4's API part (SetStatusNote on every phase, including Done), AC-6,
  AC-7, AC-8, AC-9, AC-12, AC-20, AC-21, AC-22 (including an omitted note). Slice 0's CEL check is also
  confirmed here end to end.
- Done when: green.
- Depends on: 1

## Slice 3 — UI model: Blocked status, predictions and row basics
- ACs: AC-10 (UI), AC-14, AC-16 (items and glyph), AC-18, AC-24
- Goal: the UI knows Blocked and predicts every lifetime rule. The picker lists 7 statuses (no note line
  yet), and the row shows the Blocked check and tag.
- Files:
  - `lib/status.ts`: the Blocked row, the `StatusKey` widening, the header comment.
  - `lib/phase.ts`: `isBlockedStatus`, `withStatusNote`; `completed` records `reopenPhase` and keeps the
    note; `reopened` restores; `withPhase` clears.
  - `status.test.ts` and `phase.test.ts` updated.
  - `StatusGlyph.svelte`: the Blocked circle-slash branch.
  - `TaskRow.svelte` and `StatusMenu.svelte`, whose check CSS changes together:
    - The Blocked check: dashed `--link-blocked`, `aria-checked="mixed"`, the tip.
    - The `.tag.blocked` button, which opens the picker.
  - `stores/tasks.svelte.ts`:
    - The ops `setPhase{note?}` and `setStatusNote`, with their `#call` and `#expected` cases.
    - `MAX_STATUS_NOTE_LEN`.
    - The fakeCore (`uncompleteTask` restore, `setPhase` note, `setStatusNote`, and `blocked` including
      the phase).
    - The parity test compares `blocked(id) || phase===BLOCKED`.
  - `actions.ts`: `statusOf` treats Blocked as "open"; `setPhase(t, phase, note?)`; `saveStatusNote`.
  - `StatusMenu.svelte`: 7 items (keys follow `STATUSES.length`).
- Existing tests updated in this slice:
  - `StatusMenu.test.ts`: names, key 7 = Done, End.
  - `tasks.test.ts`: "S1's waiting status is not restored" becomes restored; the `reopen` helpers.
  - `subtasks.test.ts`.
  - `test/e2e/task-statuses.spec.ts`: six → seven statuses, and #35's AC-15 now restores Needs follow-up.
  - Link-glyph locators to `/^Blocked by/`: `fixtures.ts` `glyphs()`, `priority-marker.spec.ts:255`,
    `task-statuses.spec.ts:113`.
  - `fixtures.ts` `PhaseName` gains `PHASE_BLOCKED`, and a `setStatusNote` seed helper is added.
- e2e: `test/e2e/blocker-reason.spec.ts` (new):
  - AC-10: `x`, `x` restores Blocked; Space from done restores.
  - AC-14: Space and `s` → In progress, `x` → Done.
  - AC-16: the picker lists 7, with the Blocked glyph.
  - AC-18: edit, move and complete a Blocked task.
  - AC-24: rollback with `failNextWrites`.
- Done when: green including `make test-e2e`.
- Depends on: 2

## Slice 4 — Status picker note line (list, week, month)
- ACs: AC-1, AC-2, AC-3, AC-4 (UI), AC-19 (picker)
- Goal: picking Blocked stages it and focuses the note. Enter sends one SetPhase(Blocked, note). Esc or
  an outside press applies Blocked with no note. Tab reaches the note of the current status, and Enter
  there sends SetStatusNote.
- Files:
  - `StatusMenu.svelte`:
    - The note input outside `.items`, with its own keydown: Enter, Esc, Tab, and every other key
      stopped.
    - The Tab handling in `.items`; the staged Blocked state; the placeholders.
    - The props `onchoose(phase, note?)` and `onnote(note)`.
    - Closing while Blocked is staged commits it, through `onclose`, or the hosts' outside-press path.
  - The hosts `TaskList.svelte` and `CalendarGrid.svelte`: wire `onchoose` with the note and `onnote`
    through `actions` (one call site per view).
- Unit tests (`StatusMenu.test.ts`): the staged Blocked flow; Esc commits Blocked with no note; Tab to the
  note; keys stop at the input; picking the current status closes, except Blocked.
- e2e (`blocker-reason.spec.ts`):
  - AC-1, with a reload for persistence; AC-2; AC-3; AC-4 through Tab on To do, In progress, waiting,
    Blocked and Done.
  - AC-19: one picker trigger per view call site: day list, week, month.
- Done when: green including `make test-e2e`.
- Depends on: 3

## Slice 5 — Row note, tooltip and expanded status line
- ACs: AC-5, AC-6 (UI), AC-8 (UI), AC-9 (UI), AC-17, AC-19 (rows), AC-23
- Goal: the note shows inline after the tag (alone for To do and Done), truncates, and is dimmed when the
  task is done. The full note is shown on hover and focus, and through `aria-description`. The expanded
  row has an editable status line at the top.
- Files:
  - `TaskRow.svelte`:
    - The `.note` button: "· " after a tag, `--text-xs` muted, `max-width: 34ch`, an ellipsis, and a
      click that opens the picker with the note focused.
    - The `title`/`aria-description` on the tag and the note.
    - The done-row dim.
    - The `.stline` with the input: the title draft/ended pattern, Enter or blur → `onnote`, Esc
      reverts, no auto-focus.
    - The `onnote` prop.
  - `TaskList.svelte` and `DayCell.svelte` (via `CalendarGrid`): pass `onnote`, plus the note-click entry
    to the picker with the note focused.
- Unit tests (`TaskRow.test.ts`): the note rendering per status, the tip and description, the compact
  rule, the stline commit and revert.
- e2e (`blocker-reason.spec.ts`):
  - AC-5, AC-6 (clear in place).
  - AC-8: Space clears the note.
  - AC-9: the done row shows the note.
  - AC-17: hover and focus, with a long note.
  - AC-19: compact rows show the note only when selected, in week and month.
  - AC-23: the `/` filter doesn't match the note.
- Done when: green including `make test-e2e`. The real-app check: install the bundle with a distinct
  bundle id and check the picker, Blocked, the note, reopen, and light and dark. Hand it to the user if the
  installed Dayplan stays frontmost (learning).
- Depends on: 4

## Slice 6 — Docs and ADR
- ACs: none (docs); closes the rollout
- Goal: the rules are written down where the project keeps them.
- First, sync with main, or record the expected doc conflicts and the intended combined text in the
  implementation notes.
- Files:
  - `docs/adr/0025-status-notes-and-reopen-restore.md`, after re-checking the number on main and siblings.
  - The "amended by 0025" status lines in 0018, 0019 and 0022.
  - `docs/architecture.md`: the completion rule sentence, the reopen restore, derived blocked.
  - `docs/design.md`: the status bullet (seven, 1–7, the Blocked tag, notes), the Notes section (the
    status line), the `Shift+S` row.
  - `test/acceptance/blocker-reason/README.md`: complete, with every AC and where it is tested.
  - The header comments in the touched components: TaskList, CalendarGrid, StatusMenu, TaskRow,
    StatusGlyph.
- Done when: green (`make check` clean tree).
- Depends on: 5

## Expected-failing tracker
| AC | Acceptance green in slice | e2e green in slice |
|---|---|---|
| AC-1 | 2 (SetPhase with note, then a restart read) ✓ | 4 |
| AC-2 | — (UI only) | 4 |
| AC-3 | — (UI only) | 4 |
| AC-4 | 2 ✓ | 4 |
| AC-5 | — (UI only) | 5 |
| AC-6 | 2 ✓ | 5 |
| AC-7 | 2 ✓ | — (API; UI cap in the 5 unit tests) |
| AC-8 | 2 ✓ | 5 |
| AC-9 | 2 ✓ | 5 |
| AC-10 | 1 (no note ✓) / 2 (with note) ✓ | 3 |
| AC-11 | 1 ✓ | — |
| AC-12 | 2 ✓ | 4 |
| AC-13 | 1 (restore recorded ✓) / 2 (with note) ✓ | — |
| AC-14 | 2 (StartTask/StopTask clear) ✓ | 3 |
| AC-15 | 1 (4/5 ✓) / 2 (setup note) ✓ | — |
| AC-16 | — (UI only) | 3 |
| AC-17 | — (UI only) | 5 |
| AC-18 | — (UI only) | 3 |
| AC-19 | — (UI only) | 4 (picker) + 5 (rows) |
| AC-20 | 2 ✓ | 3 (UndoMirror unit) |
| AC-21 | 2 ✓ | — |
| AC-22 | 2 ✓ | — |
| AC-23 | — (UI only) | 5 |
| AC-24 | — (UI only) | 3 |

Riskiest slice: **1**. It changes the meaning of `Reopen` and `Start`, which every reopen and cascade path
uses (the StopTask trap), and it adds a migration. It goes first, behind E1's extraction, so later
slices build on a proven core.
