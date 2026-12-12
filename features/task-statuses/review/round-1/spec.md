## Reviewer: spec compliance (SPEC)
## Scope checked
I read the spec, settled.md and implementation-notes.md. I traced the proto, adapter, core, domain, store, UI store, actions, TaskList, CalendarGrid, DayCell, TaskRow, StatusMenu and status.ts in the diff ca09ddf..HEAD. I did not run the checks myself. I relied on checks.md (lint, test, breaking, check and e2e all green) and read the test names and code paths.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | adapter/server.go SetPhase → core/planner.go:357 → Task.WithPhase (domain/task.go:150) changes only phase, CompletedAt and UpdatedAt. Acceptance tests are in test/acceptance/task-statuses. |
| AC-2 | met | WithPhase delegates Done to Complete and clears CompletedAt for the other phases (task.go:150-158). |
| AC-3 | met | The `applies` guard `t.Phase != cmd.Phase` returns before `apply` (planner.go:364, 380). No event, no undo step. |
| AC-4 | met | The proto validation uses defined_only and not_in [0]. phaseFromProto and `Valid()` back it up (convert.go:93, planner.go:361). The unknown task id is NOT_FOUND through `s.get`. |
| AC-5 | met | `setPhase` goes through `apply` as a single undo step. The undo tests are in core/planner_test.go and acceptance undo_test.go. |
| AC-6 | met | `apply` publishes the change, so WatchChanges delivers it. Covered by acceptance statuses_test.go. |
| AC-7 | met | StartTask is `!= Doing` → Start. StopTask only applies to Doing (planner.go:324-326). CompleteTask and UncompleteTask are unchanged. |
| AC-8 | met | Only `Done()` closes a task. The pending count, carry-over and blocked state all key off `Done()`, with no per-phase checks (grep over internal/core and domain). |
| AC-9 | met | `blocked` derives only from `blocks` links (links.go:137). |
| AC-10 | met | The tree cascade in core/tree.go keys on `Done()` before and after. Tests are in tree_test.go (`waitingTreeSeed`). The UI mirror reuses the same cascade. |
| AC-11 | met | store.go:276 bound raised to PhaseFollowUp. `TestPhaseRoundTrip` covers it. |
| AC-12 | met | TaskList.svelte `case "S"` requires shiftKey and a selected task. `openStatus` anchors on `.check`. StatusMenu handles 1–6. `onchoose` applies the phase before closing, and Popover restores focus to the row. |
| AC-13 | met | StatusMenu starts on the current item, so ↓↓ lands on index 2 (Waiting for feedback). Esc is handled by Popover. |
| AC-14 | met | TaskRow `oncontextmenu` and the `.tag.waiting` button call `onstatus`. `statusAt` selects the row first. A plain click still calls `ontoggle`. |
| AC-15 | met | `NEXT` maps open → doing. `statusOf` reads a waiting task as open, so Space, `s` and `x` give In progress, In progress and Done. `x` on a done task goes to To do. |
| AC-16 | met | `setPhase` is its own undo step in the store. `UndoMirror.#merges` is untouched. |
| AC-17 | met | `aria-label="Done"` is kept, with `aria-description` and a tooltip carrying the name (TaskRow:220, 527). Each waiting status has its own tag and glyph. Blocked is not involved. The spec amendment is recorded in settled.md. |
| AC-18 | met | CalendarGrid has `statusing`, Shift+S, DayCell `onstatus` and `rowIn`. |
| AC-19 | met | `#expected` mirrors WithPhase optimistically. Rollback is the existing path (`failNext` test in tasks.test.ts). |
| AC-20 | met | `⇧S status` hints in TaskList.svelte:60 and CalendarGrid.svelte:167. |
| AC-21 | met | The window keydown returns on `isTextField(e.target)`, and `case "S"` returns when nothing is selected. The e2e test also covers the title editor. |

Edge cases are all covered. The current status closes without choosing. A picker on a done task works. The picker closes when its row disappears (the `$effect.pre` close effects). Reopening never restores a waiting status. Non-goals are respected: the filter is untouched, there is no blocked glyph for waiting, and subtasks are not restored.

## Findings
### SPEC-1 [minor] Popover now follows its anchor during ancestor transitions
- Where: ui/src/lib/components/Popover.svelte (transitionrun/transitionend/transitioncancel capture, about 40 added lines)
- Rule: Scope creep check. The spec asks for no change to existing popover behaviour. The implementer logged this as a "placement" deviation (implementation-notes, slice 6).
- Evidence: The change applies to every Popover user, including LinkPopover. It was added to fix the picker's position in the week view, where a right-click on an unfocused column's check left the menu about 270 px off. It has a unit test. I found no user-visible behaviour beyond correct placement.
- Fix: No change needed. Mention it in the final report. If strictness is wanted, record it as a settled decision.

### SPEC-2 [minor] Home and End keys in the picker are not in the spec
- Where: ui/src/lib/components/StatusMenu.svelte:80-81
- Rule: The spec's Choosing section lists 1–6, ↑/↓ with Enter, a click, and Esc. Extra keys are scope creep.
- Evidence: Home and End jump to the first and last item. They are undocumented outside the component comment. Nothing else depends on them, and the user-visible risk is negligible.
- Fix: Remove them, or leave them and note the addition. Not worth a fix cycle.

### SPEC-3 [minor] A second press on the same task's tag or check closes the picker instead of reopening it
- Where: ui/src/lib/components/TaskList.svelte statusAt/pressedOn, CalendarGrid.svelte statusAt/pressedOn
- Rule: The spec says a right-click or tag click "opens it". It is silent on a press while the picker is already open on that task. Spec Choosing says "a press outside the picker closes it".
- Evidence: This follows from "a press outside closes" and is consistent. It was verified by e2e mutation according to the notes. I am flagging it only because no AC states it.
- Fix: None.

## Learnings candidates
- none
