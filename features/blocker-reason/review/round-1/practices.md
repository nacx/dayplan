## Reviewer: PRAC (correctness & best practices)
## Scope checked
I read the whole diff `2a69f65...HEAD` (worktree `/Users/nacx/src/git-worktrees/dayplan-blocker-reason`) against settled.md, checks.md and the go and typescript stack review checklists. That covered:
- **Domain:** `internal/domain/task.go`.
- **Core:** `internal/core/planner.go` (`complete`, `SetPhase`, `SetStatusNote`, `validStatusNote`), `links.go`, and the cascades in `tree.go` and `series.go` (`generate` / `Occurrence`).
- **Adapter, store, API:** `internal/adapter/connectapi/convert.go` and `server.go`, `internal/store/sqlite/store.go`, migration 0006, and `api/dayplan/v1/planner.proto`.
- **UI:** `ui/src/lib/phase.ts`, `actions.ts`, `subtasks.ts`, `stores/tasks.svelte.ts`, and the components `StatusMenu`, `TaskRow`, `TaskList`, `CalendarGrid` and `DayCell`. I also checked Popover's Esc path and `keys.ts`.

Commands run in the worktree (read-only, tree still clean): `go vet ./...` (clean) and `make lint` (clean: depguard, buf, svelte-check, prettier, e2e tsc/prettier).

These paths behave correctly:
- Explicit status changes go through `WithPhase` and clear the note; the reopen cascades go through `Reopen` and restore.
- `ReopenPhase` is recorded only when the task wasn't done. The store rejects a reopen_phase of Done or out of range, and the proto sends UNSPECIFIED while the task is open.
- Changing the note on a task that is already done doesn't generate a second occurrence.
- `Occurrence` doesn't copy the note.
- Esc on the picker's note line doesn't apply Blocked twice: Popover listens in the bubble phase and the line stops propagation.
- In the row's status line, the blur that follows Enter or Esc is guarded by `noteEditing`.
- The view's row keys skip text fields (`isTextField`).
- The TS mirrors match the domain transitions.

## Findings
### PRAC-1 [minor] Pasted U+2028/U+0085/\v/\f in a note input surfaces only as a server error
- Where: `/Users/nacx/src/git-worktrees/dayplan-blocker-reason/ui/src/lib/stores/tasks.svelte.ts` (`setPhase` / `setStatusNote` only trim); the inputs are in `ui/src/lib/components/StatusMenu.svelte` (note line) and `ui/src/lib/components/TaskRow.svelte` (status line).
- Rule: go/typescript checklist, edge cases at the boundary. Spec AC-7 makes these characters INVALID_ARGUMENT.
- Evidence: `<input>` strips `\r\n` from a paste but keeps U+2028, U+2029, U+0085, `\v` and `\f`. Failure scenario: someone pastes "Legal<U+2028>sign-off" from a document and presses Enter. The optimistic row briefly shows the note, then the core rejects the request, the prediction rolls back and an error toast appears. Nothing is corrupted, but the user loses what they typed for a character they can't see.
- Fix: before the intent, replace those characters in the input with a space (or strip them), e.g. `note.replace(/[\r\n\v\f\u0085  ]+/g, " ").trim()` in the store's two intents. Then the client can never send a value the core rejects.

### PRAC-2 [minor] Invisible raw U+2028/U+2029 in test source
- Where: `/Users/nacx/src/git-worktrees/dayplan-blocker-reason/internal/adapter/connectapi/validate_test.go:69-70` and `/Users/nacx/src/git-worktrees/dayplan-blocker-reason/test/acceptance/blocker-reason/note_test.go:158-159`
- Rule: readability; the neighbouring lines use escapes (`note_test.go:157` `"\u0085"`, `internal/core/planner_test.go:786` `"a b"`).
- Evidence: the bytes are literal `e2 80 a8` / `e2 80 a9`, so editors and diffs show `"a b"` and the cases look like plain spaces. If an editor or formatter normalises them, the cases silently turn into passing "valid" inputs.
- Fix: write them as `"a b"` / `"a b"` (`"Legal sign-off"`), the same way as the other lines.

## Learnings candidates
- none
