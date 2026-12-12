# Implementation notes: blocker-reason

## Slice 0 — Contracts (commit 9a71f3e)
- [slice 0] The CEL one-line rule uses CEL `\u` escapes, not the design's regex `\x{…}`: the proto
  source is `"!this.matches('[\\r\\n\\v\\f\\u0085\\u2028\\u2029]')"`. The design's
  `\\x{85}` fails to compile at request time (CEL's `\x` takes exactly two hex digits), and every
  request on the RPC came back INVALID_ARGUMENT with a "compilation error". `buf lint` doesn't
  compile CEL, so it didn't catch it. Same semantics (CEL turns the escapes into the literal
  characters, and RE2 matches them in the class).
- [slice 0] The confirmation is `internal/adapter/connectapi/validate_test.go`
  (`TestStatusNoteValidation`). It runs the real handler and interceptor over httptest, for both
  SetPhase(BLOCKED, note) and SetStatusNote. It checks 200 vs 201 code points (ASCII and astral),
  max_len counted before trimming, every line break, an unset note (allowed on SetPhase, required on
  SetStatusNote), and empty (allowed). A valid request is "any code but INVALID_ARGUMENT" (NotFound
  today, or Unimplemented from the SetStatusNote stub). It stays valid after slice 2 with no edits.
- [slice 0] Acceptance test edit: `test/acceptance/task-statuses/errors_test.go` "phase outside the
  enum" used `dayplanv1.Phase(7)`, which is now PHASE_BLOCKED. Changed it to `Phase(8)`: same
  assertion (INVALID_ARGUMENT, snapshot unchanged), forced by the approved `PHASE_BLOCKED = 7`.
- [slice 0] Unit-test bounds moved: `domain/task_test.go` TestPhaseValid (`PhaseBlocked` valid, 7
  invalid), and `core/planner_test.go` TestSetPhaseFails ("above the range" = `PhaseBlocked + 1`).
- [slice 0] There are no other `core.Planner` implementations or fakes in Go (`notify.Reminders` is
  a subset interface). Only `*Service` needed the method.
- The store's read bound is still `PhaseFollowUp` (`store.go:344`), and `store_test.go:125` still
  rejects `PhaseFollowUp+1`. Slice 1 moves both to `PhaseBlocked` (the plan says so).
- `core.SetPhase.Note` is ignored by `Service.SetPhase` for now, and the SetPhase handler doesn't
  map `note` yet (slice 2).
- Stubs to replace: `domain.Task.WithStatusNote` returns `t` unchanged (its doc says so, with a
  "stub" paragraph to drop in slice 1). `Service.SetStatusNote` returns
  `fmt.Errorf("set status note: %w", errors.New("not implemented"))`. The `Server.SetStatusNote`
  handler returns `connect.CodeUnimplemented`.
- The TS gen has `Phase.BLOCKED = 7`, `Task.statusNote`, `Task.reopenPhase`, `SetPhaseRequest.note?`,
  and `SetStatusNoteRequest/Response`. `svelte-check` passed with no UI changes (no exhaustive
  `Record<Phase,…>` broke).
- `make breaking` is clean. `buf lint` passes.

## Slice E1 — Extract the completion path and the TS phase mirrors
- `Service.complete(ctx, client, id, note *string)` in `internal/core/planner.go` is the one completion
  path; `CompleteTask` and `SetPhase(Done)` call it with `nil`. It already applies
  `t.WithStatusNote(*note, now)` after `Complete(now)` when `note != nil`. This is a no-op today
  (stub, and every caller passes nil), and it keeps revive's unused-parameter check quiet. Still
  slice 2's job: the "already done + a different note" branch (it returns the no-op result today),
  `validStatusNote`, and passing `cmd.Note` from SetPhase.
- `lib/phase.ts` now exports `completed(t, at)`, `reopened(t)` and `withPhase(t, p, at)`, next to
  `isDoing`/`isDone`. `withPhase(DONE)` delegates to `completed`. None of them touch `updatedAt`
  (the earlier inline predictions didn't either). Slice 1 changes `completed` (records
  reopenPhase) and `reopened` (restores reopenPhase || TODO), and slice 2 adds `withStatusNote`.
- Call sites: `#expected` complete → `completed`, uncomplete → `reopened`, start →
  `withPhase(DOING)`, stop → `withPhase(TODO)`, setPhase → `withPhase(op.phase)`. The no-op guards
  (`isDone`, `isDoing`, `t.phase === op.phase`) stay in `#expected`. `subtasks.ts cascade`: completion
  → `{ ...completed(t, now), completedWithParent: true }`, and both reopens → `reopened`.
- [slice E1] `subtasks.ts`: the local `done()` helper was deleted along with `reopen()` and replaced
  by `isDone` from `lib/phase.ts`. The local booleans `completed`/`reopened` were renamed
  `completing`/`reopening` so they don't shadow the imported mirrors. Same behaviour.
- [slice E1] `#expected` "stop" used `{ ...t, phase: TODO }` (it kept completedAt and
  completedWithParent). It now uses `withPhase(t, TODO, now)`, which also clears them. That's the
  same result for a DOING task, because Start clears both, and it matches core's Reopen/WithPhase.

## Slice 1 — Blocked phase, reopen restore and derived blocked (commit 829d686)
- Domain rules are now real:
  - `Complete` records `ReopenPhase = t.Phase` only when the task isn't already done (completing a
    done task keeps the recorded one), and keeps `StatusNote`.
  - `Reopen` sets `Phase = ReopenPhase` (zero = To do), resets it, and keeps the note.
  - `WithPhase(p≠Done)` clears `StatusNote` and resets `ReopenPhase`.
  - `Start` = `WithPhase(PhaseDoing)`: starting a done task is explicit (In progress, note
    cleared, no restore).
  - `WithStatusNote(note, at)` sets the note and `UpdatedAt`, nothing else (it no longer has a
    stub doc).
- `StopTask` uses `WithPhase(PhaseTodo)`, so it clears the note. It's still a no-op unless the
  task is in progress.
- `relations` seeds `Blocked` from `s.tasks[id].Phase == PhaseBlocked` before the no-links early
  return, then ORs the link term. Dependents of a Blocked task aren't affected.
- `convert.go taskToProto`: `StatusNote` is always mapped. `ReopenPhase` is mapped only while
  `t.Done()`, otherwise `PHASE_UNSPECIFIED`. Link candidates carry the status note too
  (only `Notes` is blanked there).
- Store: migration `0006_status_note.sql` (`status_note TEXT NOT NULL DEFAULT ''`, `reopen_phase
  INTEGER NOT NULL DEFAULT 0`). `scanTask` rejects `reopen_phase` outside `[Todo, Blocked]` or equal
  to Done, and the phase bound is `PhaseBlocked`. `equalTask` in `store_test.go` compares both
  new fields.
- New core tests to reuse: `TestTreeReopenRestores` (tree_test.go, cascades both directions plus
  undo/redo), `TestRelationsBlockedPhase` (links_test.go), `TestStopTaskIsExplicit`
  (planner_test.go).
- [slice 1] Acceptance-test expectations changed (user-approved, option A, recorded in settled.md):
  - task-statuses TestAC7: the subtest is now "… UncompleteTask restores Waiting for feedback".
  - task-statuses TestAC10: the waiting subtask restores feedback; the To do subtask stays todo.
  - today-list TestInProgressCycle: doing → done → doing.
  - The assertions are just as strict.
- The UI isn't touched yet: the TS `reopened` still predicts To do, so the client reconciles to the
  server's restored phase. `test/e2e/task-statuses.spec.ts` AC-15 (reopen → To do) is expected to
  fail until slice 3 updates the mirror and the spec.
- Benchmarks vs main (b37e0e8):
  - `BenchmarkCompleteWithDependents`: ~85 µs either way, +0.7% B/op.
  - `BenchmarkSnapshot/links=0`: ~2.2 ms, unchanged within noise, +3.7% B/op.
  - `BenchmarkSnapshot/links=5000`: ~2.3 → ~2.5 ms (+7–10%), +3.8% B/op. The cause is the larger
    Task struct plus one map lookup per task, still far under the 16 ms budget.

## Slice 2 — Note intents (commit 6ee739c)
- `validStatusNote(note) (string, error)` lives next to `validTitle` in `core/planner.go`: the rune
  count as sent (> `domain.MaxStatusNoteLen` → ErrInvalid), then `strings.ContainsAny` on
  `"\r\n\v\f\u0085  "` (ErrInvalid), then `strings.TrimSpace`.
- `Service.SetPhase` validates the note after the client and phase, and passes the trimmed `*string`
  on. Done → `complete(…, note)`. Other phases → `setPhase` with `applies = phase differs ||
  (note != nil && note != t.StatusNote)`, and `to` = `WithPhase` only when the phase differs, then
  `WithStatusNote`. So SetPhase(current phase, no note) is still a no-op that keeps the note, and
  SetPhase(current phase, note) edits only the note (one step).
- `complete` on a task that is already done: a no-op when `note == nil` or equal; otherwise
  `WithStatusNote` alone, one `change` step, with no `generate` (the series already moved on).
- `Service.SetStatusNote` follows the SetPriority shape with the default step kind (`stepOther`, so
  it never coalesces).
- Adapter: `setPhaseFromProto` and `statusNoteFromProto` in `convert.go` (beside `updateFromProto`).
  Presence comes from `req.Note != nil`. An omitted SetStatusNote note is rejected again in
  `statusNoteFromProto` (ErrInvalid), like SetPriority's omitted priority. Per conventions (ADR
  0010), there are no adapter unit tests; acceptance covers the mapping.
- New core tests: `TestValidStatusNote`, `TestSetPhaseWithNote`, `TestSetPhaseDoneWithNote`,
  `TestSetPhaseNoteFails`, `TestSetStatusNote`, `TestSetStatusNoteFails` (planner_test.go), and
  `TestSetPhaseDoneWithNoteGenerates` (series_test.go; the occurrence doesn't copy the note).
- The TS client gets the intents in slice 3. `TaskStore` doesn't call SetStatusNote yet.

## Slice 3 — UI model: Blocked status, predictions and row basics
- `lib/status.ts`: exports `StatusKey` (now with `"blocked"`); `STATUSES` has Blocked (tag
  "Blocked") before Done, so the picker's keys are 1–7 with no other change (`STATUSES.length`).
- `lib/phase.ts`: `isBlockedStatus(p)` (re-exported by the store next to `isDone`/`isDoing`;
  TaskRow imports it from the store like the others) and `withStatusNote(t, note)`. `completed`
  records `reopenPhase` (keeps it on an already done task) and keeps the note; `reopened` restores
  `reopenPhase || TODO` and sets `reopenPhase` back to UNSPECIFIED (as the core sends it for an
  open task); `withPhase(≠DONE)` clears the note and resets `reopenPhase`.
- Store: `setPhase(id, phase, note?)` and `setStatusNote(id, note)` **trim the note in the store
  method** (the op carries it trimmed, so `#expected` and the no-op checks compare like the core).
  `#expected` setPhase mirrors core: no-op when the phase is the same and the note is unset or
  equal; `withPhase` only when the phase differs, then `withStatusNote` when a note is sent.
  `MAX_STATUS_NOTE_LEN = 200` is exported for slice 4/5 inputs.
- `actions.ts`: `setPhase(t, phase, note?)` — on the current phase with a note it calls
  `store.setPhase` directly (a note edit: no `transition`, so no grace restart on a done task);
  `saveStatusNote(t, note)` → `store.setStatusNote`. Slice 4 wires `onchoose(phase, note)` /
  `onnote` to these.
- TaskRow: the waiting tag button became `class="tag" class:waiting class:blocked={blockedStatus}`
  (one button for both); `.tag:is(.waiting, .blocked):hover` underlines. The Blocked check CSS is
  `[data-status="blocked"]` rules after the waiting ones (dashed `--link-blocked`, accent hover);
  StatusMenu has the inert copy. StatusGlyph's Blocked svg has `class="blocked"` (fine stroke like
  the waiting glyphs) — unit/e2e tests find it by `svg.blocked`.
- [slice 3] `actions.test.ts` "cycle moves open → in progress → done → open" now expects
  DOING, DONE, **DOING** (Space from done restores the status it was completed from). Not in the
  plan's list of tests to update, but it is the same approved reopen rule (unit test, not
  acceptance).
- [slice 3] `subtasks.test.ts`'s hand-written `completeNow`/`reopenNow`/`startNow` now call the
  phase.ts mirrors (they were copies of the old rules), plus a restore test (AC-13 mirror).
- fakeCore (`tasks.test.ts`) has its own hand-written `complete`/`reopen`/`explicit` (an
  independent oracle, not the mirrors), `setStatusNote`, the SetPhase note, and `blocked` that
  includes the Blocked phase. The links parity test compares `store.blocked(id) ||
  isBlockedStatus(phase)` with the core's `blocked`.
- e2e: `fixtures.ts` gained `PHASE_BLOCKED` and `setStatusNote(page, id, note)`; `glyphs().blocked`
  is `/^Blocked by/`. `blocker-reason.spec.ts` has a local `coreStatus(page, id)` (GetSnapshot →
  `PHASE_…:note`) because the row doesn't show the note until slice 5, plus `seedBlocked`,
  `blockedTag` (exact "Blocked") and `isLinkBlocked` (probe-element color compare). Slice 5 can
  replace `coreStatus` checks with row assertions where it helps; move helpers to fixtures if a
  second spec needs them.
- Picking Blocked in the picker still applies it at once (`onchoose(BLOCKED)`) until slice 4 stages
  it; the slice 3 e2e avoids depending on what `6` does (AC-16 only lists and inspects the items).
- [slice 3] Two more earlier-feature e2e specs asserted "reopen → To do" and were not in the plan's
  list: `complete.spec.ts` (AC-17: start, complete, click again = reopen, now In progress) and
  `show-completed.spec.ts` (AC-18: `x` reopens a task completed from In progress). Updated to the
  approved restore rule (spec AC-10, settled "[build] Slice 1 … updated to the approved restore
  rule"), equally strict: the reopened row's check is asserted `mixed` / described "In progress",
  and row identity moved from `toHaveText` to `expectTitles` because the row now shows the
  "In progress" tag. No acceptance test (test/acceptance) changed in this slice.

## Slice 4 — Status picker note line (list, week, month)
- `StatusMenu` state: `staged` (Blocked was chosen) and `draft` (the note line's text, bound to
  the input). `draft` starts as `task.statusNote` (set in onMount). Staging from another status
  clears it, and staging an already Blocked task keeps its note. Tab from the list and back keeps
  the draft.
- `close()` is what Popover gets as `onclose`. It hands over `onchoose(BLOCKED)` with no note when
  staged, otherwise `onclose()`. That covers Esc on the items and the outside press: Popover's
  pointerdown capture runs before the press selects another row, so the hosts needed no extra path.
  The note line's own Esc calls `close()` too.
- `commit()` (Enter on the line) is `onchoose(BLOCKED, draft)` when staged, otherwise
  `onnote(draft)`. The note is passed untrimmed (the store trims it). Choosing any other item
  while staged drops the staging: a different status applies it, and the current status just
  closes.
- The staged item keeps the highlight through `.item.staged`. The line is a `<label class="line">`
  with "Note" + `<input aria-label="Status note" maxlength={MAX_STATUS_NOTE_LEN}>` after a
  `.sep`, and a `.foot` of key caps (aria-hidden). Placeholder: "What is it blocked on?" when
  staged or the task is Blocked, otherwise "Note for <status name>".
- Slice 5's "click on the note opens the picker with the note line focused" needs a new
  StatusMenu entry (e.g. a `note?: boolean` prop that focuses the line in onMount instead of the
  item). It isn't there yet.
- Hosts: `onchoose={(phase, note) => actions.setPhase(statusTask, phase, note)}` and
  `onnote={(note) => actions.saveStatusNote(statusTask, note)}`. Both then set `statusing = null`
  (TaskList, CalendarGrid).
- e2e: `noteLine(page)` helper in blocker-reason.spec.ts. Week and month AC-19 is one
  parameterised test over `[{w, Week view}, {m, Month view}] as const` (`tab()` takes the literal
  union).
- [slice 4] StatusMenu.test.ts: the number-key table now expects key 6 to stage (no onchoose, the
  line focused), and the "keeps Tab" test expects the focus on the note line. Both are planned
  updates (design "Existing tests that change on purpose").

## Slice 5 — Row note, tooltip and expanded status line
- [slice 5] TaskRow's `onstatus` gained an optional second argument: `onstatus(anchor, note?: boolean)`;
  the note button calls `onstatus(checkEl, true)`. The design listed only `onnote` as a new row prop;
  a flag on the existing callback reuses the hosts' `statusAt` (selection, `pressedOn` toggle guard,
  closing the other popovers) instead of a second open path — minor, no contract change.
- StatusMenu gained `note?: boolean` (default false): onMount focuses the note line (caret at the
  end, the current status's note) instead of the current item; Enter there is `onnote` (not
  staged). Hosts keep `note` in `statusing` (`{ …, note?: boolean }`), set by
  `statusAt(…, note = false)`; Shift+S (`openStatus`) never sets it.
- DayCell's `onstatus` is `(id, anchor, note?)`; DayCell wires `onnote` straight to
  `actions.saveStatusNote` (it has `actions`), TaskList through `isLive ? … : NOOP`.
- Row markup: the note is `<button class="note" class:tagged aria-label="Note: <note>"
  title="<Status>: <note> · click to change">` after the tag; the "· " is `.note.tagged::before`
  (faint), so the accessible name has no dot. The tag's `title` is the note tip only when there is
  a note (still "<Status> · click to change" without one, as slice 3's e2e expects) and its
  `aria-description` is the note. The In progress tag stays a span: with a note it gets
  `title="In progress: <note>"` (no "click to change": it isn't a button) and the description.
  `a11y_role_supports_aria_props_implicit` is the svelte-ignore code for aria-description on a
  plain `<button>`.
- `.stline` (above `.notes`): a glyph (an outline square for To do, the accent square for In
  progress, otherwise StatusGlyph), the status name (rose for Blocked) and
  `<input aria-label="Status note">` with placeholder "What is it blocked on?" (Blocked) or "Add a
  note". `value={noteEditing ? noteDraft : task.statusNote}`; focus starts the draft, Enter/blur
  save through `onnote` only when the trimmed draft differs, Esc reverts; Enter and Esc give the
  row the focus. Its click stops propagation (no re-select). Locators: the picker's line and the
  status line share the name "Status note" — scope by menu or row.
- e2e (blocker-reason.spec.ts): `noteOf(row)` (`/^Note: /`), `statusLine(row)`, and
  `coreStatus(page, id, on = today)` for tasks on other days. Locators for waiting tags by name
  need `exact: true` now (the note button's name may contain the tag word).

## Slice 6 — Docs and ADR (commit 915b71b)
- ADR number re-checked: 0025 is free on origin/main (2a69f65), every local and remote branch and
  the worktrees, and no other feature's design/plan claims it. Written as
  `docs/adr/0025-status-notes-and-reopen-restore.md`; 0018, 0019 and 0022 got an "amended by 0025"
  status line plus a one-line italic back-reference at the affected bullet (as 0013/0024 do).
- Docs touched: `docs/architecture.md` (task columns, the one completion path and reopen restore,
  a new "Status and note" rule, Blocked never generates, derived blocked includes the phase),
  `docs/design.md` (status bullet: seven statuses, 1–7, Blocked check/tag, staging; a new "Status
  note" bullet; the expanded row's status line at the top of the Notes section; the `Shift+S`
  row), the acceptance README (every AC with the current spec text, AC-7/11/22 amendments noted,
  e2e test names instead of slice numbers). Header comments: TaskList (Space/`x` restore) and
  CalendarGrid (the picker's note line); StatusMenu, TaskRow and StatusGlyph were already current.
- [slice 6] README: AC-12 has no e2e test (the plan's map said "e2e: picker on a done task");
  it is covered by acceptance plus the store unit test, and the README says so.
- **origin/main moved** since b37e0e8, to 2a69f65 (#48 dock badge permission, #46 priority filter,
  #49 status counts). Not merged, per the slice instructions. `git merge-tree` of 915b71b with
  origin/main:
  - Docs merge cleanly: `docs/architecture.md` (main adds the App.svelte view-state paragraph
    near line 46; ours edits the domain model/rules, lines ~100–135) and `docs/design.md` (main
    edits the Layout bullet, the Views paragraph, the global keys table and the Esc row; ours the
    Status bullets, Notes and the `Shift+S` row). Intended combined text = both sides as they are.
    main's ADR edits (0016, 0020, 0024) don't overlap ours (0018, 0019, 0022, 0025).
  - Code conflicts: `api/gen/dayplan/v1/planner.pb.go` and `ui/src/gen/dayplan/v1/planner_pb.ts`
    (generated: take either side and `make gen`; the proto auto-merges — main adds
    `AddTaskRequest.priority = 7`, ours `Task.status_note = 20`, `reopen_phase = 21`, the SetPhase
    note and SetStatusNote), and `ui/src/lib/phase.ts` / `phase.test.ts` (main appends
    `StatusCounts`/`statusCounts` after `isDone`; ours adds `isBlockedStatus`, `completed`,
    `reopened`, `withPhase`, `withStatusNote` in the same place: keep both). Combined
    `statusCounts` doc should read "in progress apart from the other open ones (to do, the waiting
    statuses and Blocked)": Blocked counts as open there, which matches the spec (Blocked is open).
  - Re-run after the merge: `make check`, `make lint`, `make test`, and the e2e specs
    `blocker-reason`, `priority-filter`, `show-completed`, `calendar-views` (main's header counts
    and the priority filter share TaskList/CalendarGrid with the picker note wiring).

## Merge origin/main (2a69f65: #48, #46, #49) — merge commit 0adf7fb
- Conflicts as predicted: the two generated files (took main's, then `make gen` from the
  auto-merged proto), `ui/src/lib/phase.ts` and `phase.test.ts` (both sides kept). Docs, ADRs,
  TaskList, CalendarGrid, the store and fixtures auto-merged.
- `statusCounts` classifies by isDone / isDoing / else open, so Blocked is open with no code
  change; doc comment updated ("to do, the waiting statuses and Blocked") and a unit test added
  (Blocked with or without a note counts open). Go side: the dock badge's pending count uses
  domain.Task.Pending (`!Done()`), so Blocked counts as pending; no change needed.
- #46 priority filter: `priority.ts` counts skip only done tasks (Blocked counted); global keys
  3/2/1/0 are ignored in text fields (the picker's note line) and the picker's 1–7 keys were
  already scoped before the merge (key 7 isn't a priority key). docs/design.md needed nothing.
- No follow-up commit was needed after the merge.
