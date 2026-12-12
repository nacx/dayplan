## Reviewer: consistency & duplication (CONS)
## Scope checked
I read the full Go diff (domain, core, connectapi, sqlite store and migration) and the TS diff (phase.ts, subtasks.ts, actions.ts, tasks.svelte.ts, status.ts, StatusMenu, StatusGlyph, TaskList, DayCell, CalendarGrid). I also read the acceptance helpers. I searched for existing code that does the same thing: harness helpers, TS transition mirrors, and the Go and TS note validators. I read `conventions.md` only partially (its first 120 lines), so I did not check every convention in it. Read-only; I ran no test or lint commands.

## Findings
### CONS-1 [minor] Phase constants and a phase-list helper are now copied into a second acceptance package
- Where: /Users/nacx/src/git-worktrees/dayplan-blocker-reason/test/acceptance/blocker-reason/helpers_test.go:29-38, next to /Users/nacx/src/git-worktrees/dayplan-blocker-reason/test/acceptance/task-statuses/helpers_test.go:20-30
- Rule: duplication check, where two near-copies are borderline for extraction.
- Evidence: Both packages declare the same `todo/doing/feedback/review/followUp/done` short names. The new package adds `blocked` and the `statuses` and `open` lists. The old `wantPhase` in task-statuses duplicates `harness.WantPhase` (harness/helpers.go:653), but that duplicate was already there and the diff doesn't touch it. The new package correctly uses `harness.WantPhase`.
- Fix: Not needed now. If a third package needs the names, move them into `harness` next to `WantPhase`. Optionally switch task-statuses over to `harness.WantPhase` and delete its local copy.

No blocking or major findings. The design's reuse analysis holds up against the code:
- The one completion rule is shared in `core.complete` (planner.go), called by both `CompleteTask` and `SetPhase(Done)`.
- The TS transition mirrors are extracted into `ui/src/lib/phase.ts` and reused by `tasks.svelte.ts` and `subtasks.ts`. The old local `reopen` and `done` helpers in subtasks.ts are removed.
- Go `setPhaseFromProto` and `statusNoteFromProto` live in `convert.go` like the other `*FromProto` functions.
- `MAX_STATUS_NOTE_LEN` follows the `MAX_TITLE_LEN` and `MAX_NOTES_LEN` pattern.
- The migration follows the numbered-migration pattern.
- The CSS copy in StatusMenu is a documented pattern that already existed ("change both together").

## Learnings candidates
- none
