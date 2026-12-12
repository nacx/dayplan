## Reviewer: spec compliance
## Scope checked
I read spec.md, settled.md and implementation-notes.md. I traced the diff b449b40..HEAD for the proto, the handler, the core (planner.go, undo.go), the domain, the UI (TaskList, TaskRow, priority.ts, tokens.css) and the acceptance/e2e test files. I did not re-run the tests; I relied on checks.md for that (lint, test, e2e and build all exit 0).

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `internal/core/planner.go:278-302` changes only priority and UpdatedAt through `WithPriority`; the handler is at `server.go:144`; test at `test/acceptance/priority/priority_test.go` |
| AC-2 | met | `Priority.Valid` and `WithPriority` accept all four levels; UNSPECIFIED clears the priority because the field is `optional` + `required` (`planner.proto`) |
| AC-3 | met | the `harness.Restart` self-test, plus an AC-3 acceptance test |
| AC-4 | met | `SetPriority` pushes a `stepPriority` step via `apply(..., true)`; Undo and Redo reuse the step machinery |
| AC-5 | met | `undo.go` `merges`: same kind and task, not sealed, redo empty, so priority runs merge. T1, T2, T1 stays three steps because the task id differs |
| AC-6 | met | `planner.go` returns the unchanged revision and calls neither `apply` nor `push`, so there is no event and no step |
| AC-7 | met | `priorityFromProto` returns `ErrInvalid`. The proto rules cover the uuid, `client_id` and an omitted priority. `get` returns NotFound. The core re-checks the priority |
| AC-8 | met | `apply` publishes a change event, the same path as the other intents |
| AC-9 | met | the complete and reopen paths don't touch priority; acceptance test `TestAC9_CompletedTasksKeepPriority` |
| AC-10 | met | `TaskList.svelte` `case "p"` and `case "P"` (the latter needs `shiftKey`). Both are guarded by `selected<0`, and the existing `isTextField` and meta/ctrl/alt guards (lines 340 and 348) apply. e2e: `priority.spec.ts` |
| AC-11 | met | the ring is `.quiet` (opacity 0) and appears through `.row:hover .quiet` and `.row.selected .quiet`. The click calls `stopPropagation` and then `cyclePriority(+1)`. The button sits under `{#if !editing}` |
| AC-12 | met | `aria-label` and `title` are "Priority: low/medium/high" (`TaskRow.svelte:258-262`), with distinct `--priority-*` tokens for light and dark in `tokens.css` |
| AC-13 | met | optimistic `setPriority` plus the `UndoMirror`; e2e spec. The settled no-reload deviation is accepted |
| AC-14 | met | `TaskStore.setPriority` rolls back and shows `ROLLBACK_NOTICE` (a unit test in `tasks.test.ts`, plus an e2e) |
| AC-15 | met | `<kbd>p</kbd> priority` in the footer (`TaskList.svelte:514`) |

Non-goals: phase is untouched, and there is no sorting, filtering, badge change or 0-3 keys. Nothing new beyond the spec in user-visible behavior. The additions are the proto field comments, the ADR 0013 amendment and the `docs/design.md` line, and none of them add behavior.

Deviations in implementation-notes.md: the UndoMirror seal-restore guard and the AC-13 no-reload are both listed in settled.md. The other deviations are internal (test-helper moves, harness `Restart`, test layout) and don't change user-visible behavior.

## Findings
### SPEC-1 [minor] Priority dot on completed rows is not dimmed
- Where: `/Users/nacx/src/git-worktrees/dayplan-priority-phase/ui/src/lib/components/TaskRow.svelte:357`
- Rule: spec Glyph section: "Completed tasks … show the dot when visible (dimmed, like the rest of the row)".
- Evidence: `.row.done .title` mutes only the title color. No rule dims `.priority` on done rows, so a done task's dot keeps full-strength color. The "dimmed" wording is a visual nicety and no AC tests it.
- Fix: add `.row.done .priority:not(.quiet) { opacity: .5 }` (or similar), or leave as is if the check glyph's dimming is considered the row's dimming. If it is left, I'm unsure whether the spec's phrase was meant literally.

## Learnings candidates
- none
