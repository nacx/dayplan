## Reviewer: spec compliance
## Scope checked
I read the spec, settled.md and implementation-notes.md. I read the diff for `internal/domain/task.go`, `internal/core/planner.go`, `ui/src/lib/actions.ts`, `ui/src/lib/phase.ts` and `ui/src/lib/components/TaskRow.svelte`. I also checked that acceptance tests (`test/acceptance/blocker-reason/*`) and e2e tests (`test/e2e/blocker-reason.spec.ts`) exist for the ACs, and read checks.md. I did not re-run the checks. checks.md shows `make check`, `lint`, `test`, `build` and `breaking` at exit 0, and `test-e2e` at 351 passed and 2 failed. Both failures are @perf drag-budget flakes that passed when re-run alone.

| AC | verdict | evidence |
|---|---|---|
| 1 | met | StatusMenu stages Blocked, and Enter calls `onchoose(BLOCKED, draft)`. This goes through `actions.setPhase` to `Service.SetPhase` (`planner.go:~425`), which applies the phase and note as one step. The store persists both (migration 0006). |
| 2 | met | Esc on the note line calls `close()`, which calls `onchoose(BLOCKED)` with no note. |
| 3 | met | Only Blocked stages. Any other pick applies and closes at once (slice 4). |
| 4 | met | Tab goes to the note line, and Enter calls `onnote` and then `Service.SetStatusNote`. The status is unchanged. |
| 5 | met | The `.stline` input in `TaskRow.svelte:954-970` saves on Enter or blur and reverts on Esc. |
| 6 | met | `validStatusNote` trims the note (`planner.go:~1190`). An empty or whitespace-only note clears it, and the store trims in the UI. |
| 7 | met | The rune count is checked before trimming (201 fails). `ContainsAny` rejects `\r \n \v \f U+0085 U+2028 U+2029`. The proto CEL rule and the UI `maxlength` are also in place. |
| 8 | met | `WithPhase(≠Done)` clears the note, and Space and `s` go through `Start`/`WithPhase`. The status and note change in one `change` step, so one undo restores both. |
| 9 | met | `Complete` keeps `StatusNote` (`task.go:~126`). |
| 10 | met | `Complete` records `ReopenPhase`, and `Reopen` restores it and keeps the note (`task.go:~142`). The TS mirrors do the same in `phase.ts` `completed` and `reopened`. |
| 11 | met | A zero `ReopenPhase` reopens to To do, and the note is kept. |
| 12 | met | `WithPhase` and `Start` are explicit, so they clear the note and do not restore. |
| 13 | met | The cascades use `Reopen` (`TestTreeReopenRestores`) and the TS `subtasks.ts` uses the `reopened` mirror. |
| 14 | met | Space and `s` on a Blocked task read as "open", so they call `Start` and clear the note. `x` completes and keeps the note. |
| 15 | met | `relations` seeds blocked from `PhaseBlocked` and ORs in the link term (`TestRelationsBlockedPhase`). |
| 16 | met | `STATUSES` has 7 entries with Done on key 7, and Blocked has its own glyph. |
| 17 | met | The tag has a `title` with the note and `aria-description`, and the note button has a `title`. |
| 18 | met | No lock code was added. |
| 19 | met | The hosts TaskList and CalendarGrid wire `onchoose` and `onnote`. The e2e test is parameterised over week and month. |
| 20 | met | Each intent is one `change` step, and `SetStatusNote` never coalesces. Acceptance has `undo_test.go`. |
| 21 | met | Both intents go through `apply`, so they reach the change stream. `taskToProto` maps `StatusNote` and `blocked`. |
| 22 | met | `SetStatusNote` returns NOT_FOUND from `get`. The proto CEL rule and `statusNoteFromProto` return INVALID_ARGUMENT for an omitted note. A same-value call is a no-op with no undo step (`planner.go:~470`). |
| 23 | met | The filter code is untouched. grep found no `statusNote` in any filter or match path. There is an e2e test at `blocker-reason.spec.ts:664`. |
| 24 | met | The store predicts optimistically through `#expected` and rolls back. There is an e2e test at `blocker-reason.spec.ts:296`. |

Edge cases are met. Exactly 200 code points and astral characters are covered by `TestStatusNoteValidation`. Picking the current status is a no-op, but Blocked still stages. Carry-over is display-only. Undoing a delete restores the note, because the field is part of the `Task` value. Deleting or completing a Blocked task blocks no other task. Subtasks keep their own status and note.

Non-goals: none were implemented. There is no `b` key, no link-popover "Reason" kind, no filter match on notes, no standup report and no recurrence copy (`TestSetPhaseDoneWithNoteGenerates` confirms the occurrence doesn't copy the note).

Deviations in implementation-notes.md: every one that changes behavior is covered in settled.md. That covers the CEL `\u` escapes, the `Phase(8)` test edit, the updated reopen→To do tests and the AC-11 amendment.

## Findings
### SPEC-1 [minor] Clicking the row note opens the picker on the note line (not in the spec)
- Where: `ui/src/lib/components/TaskRow.svelte:~752-766`, and the `note?: boolean` prop on StatusMenu.
- Rule: spec "Setting and editing the note" lists the picker (Shift+S, right-click or Ctrl+click on the check, click on the status tag) and the expanded row. A click on the note itself is not listed.
- Evidence: the note is a button that calls `onstatus(checkEl, true)`. This is user-visible behavior the spec didn't ask for. settled.md doesn't record it. Slice 5 notes call it a "minor deviation" in wiring, which suggests the design included it. I can't confirm without design.md.
- Fix: if the approved design included it, add one line to the spec or settled.md. If it didn't, remove it, or confirm it with the user. I'm marking it minor because the spec's Setting and editing the note section (spec.md:46-55) already lists the picker, the tag click and in-place editing as the ways to set the note, and the click only reuses the picker.

## Learnings candidates
- none
