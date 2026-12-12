## Reviewer: architecture
## Scope checked
I read the diff f81452d..HEAD (38ea198) in /Users/nacx/src/git-worktrees/dayplan-calendar-views. In the core that covers `internal/core/planner.go` and `undo.go`, the proto doc and ADRs 0007/0008/0013/0017/0020. In the UI it covers view/grace/filter/actions/reveal/windowfit/dragfix, the dnd/order/flip/prefs changes, the TaskStore index, prediction and undo-mirror changes, App, CalendarGrid, DayCell, TaskList and TaskRow. On the test side it covers `test/acceptance/calendar-views`. I checked all of it against the brain's architecture/conventions/abstractions/learnings, design.md, settled.md and implementation-notes.md. Commands: git diff/grep/sed, read-only. I relied on checks.md for lint/test/build/breaking/e2e (all exit 0) and did not re-run them.

Overall, the architecture holds. No dependency rule is broken:
- The UI reaches the core only through TaskStore and client.ts.
- `@wailsio/runtime` is used only for window concerns: App passes `Window` into `WindowFit` behind the `FitWindow` seam, which has a fake in tests.
- The core imports nothing new.
- The subtask cascade is built as one `step` through `apply`, the single write path.
- The undo merge union is done in Go (`overlay`) and mirrored in `UndoMirror` and `fakeCore`, as the prediction-mirror convention requires.
- The extractions (Grace, Filter, rowActions, CommandBar, NewTaskLine) and extensions (dnd day target, planCellDrop/planAppend, relocated, the TaskStore index and coverRange) match the design. The ADR amendments and status lines are in place.
- The code deviations from design.md (DayCell taking `store`, `WindowFit` class with `fit(mode, weeks)`, `Step` keeping the `also` shape, Reveal instead of the virtualise fallback, `addAfter`/`more` props) are all listed in implementation-notes.md and are sound.

## Findings
### ARCH-1 [blocking] Generic acceptance helper `sameDay` copied a second time instead of moved to the harness
- Where: test/acceptance/calendar-views/move_test.go:76 (copy of test/acceptance/drag-reorder/helpers_test.go:93)
- Rule: conventions.md "Shared acceptance helpers" (confirmed): "feature folders keep only feature-specific helpers… Add a new generic helper to the harness, not to a feature folder, at the end of `helpers.go`". Also learnings.md "Re-read the brain at the build/review boundary": a copied helper was a blocking finding in drag-reorder.
- Evidence: `sameDay(a, b *date.Date) bool` is the same code, character for character, in both folders. It compares two dates and has nothing feature-specific in it. `dayTitles`/`wantDay` (a day's own titles from a one-day `SnapshotRange`) are generic too, the per-day counterpart of drag-reorder's today-only `wantOrder`. `moveTo` is a second MoveTask wrapper next to drag-reorder's `moveReq.call`/`move`.
- Fix: move `SameDay` (and `DayTitles`/`WantDay`, if you agree they are generic) to the end of `test/acceptance/harness/helpers.go`, then point both feature folders at them. `moveTo` can stay as a feature helper, or reuse a harness Move helper if drag-reorder's is promoted.

### ARCH-2 [minor] The WebKit stale-dragleave guard is a global side-effect module, but no ADR or architecture doc records it
- Where: ui/src/lib/dragfix.ts:58, ui/src/main.ts:18
- Rule: ADR 0007 (the one drag mechanism); ADR 0020's Decision/Consequences. The conventions keep architectural facts that are hard to discover in docs/ADRs.
- Evidence: `guardStaleDragLeave(window)` runs at import time. It only works if `main.ts` imports it before anything that loads pragmatic-dnd, because it stops `dragleave` events before pragmatic's Safari counter sees them. Nothing enforces that ordering beyond a comment. ADR 0020 and ADR 0007 don't mention it (grep of docs/ finds nothing), so a future reorder of imports in `main.ts`, or a pragmatic upgrade, can silently bring back the bug the e2e tests guard against.
- Fix: add one bullet to ADR 0020 (or a line in ADR 0007's status/consequences) naming the guard, why it exists, the import-first requirement, and the e2e tests that pin it ("a drag after a cancelled one still lands").

### ARCH-3 [minor] `savePrefChoice` repeats `savePref`'s body
- Where: ui/src/lib/prefs.ts:57-63 vs prefs.ts:31-37
- Rule: design.md Reuse ("Prefs | Extend | prefs.ts choice variant"); the abstractions catalogue says prefs.ts is the only localStorage access.
- Evidence: both functions are the same try/setItem/catch with the same comment; only the value type differs (`boolean` vs `string`).
- Fix: share a private `store(key, value: string)` helper, or widen `savePref` to `boolean | string`. Polish only.

## Learnings candidates
- conventions.md "Prediction mirrors" still lists `inDay` ↔ `Task.InRange`. `inDay` was removed in this feature; the mirror is now `TaskStore.dayOrder` over `indexDays` (ui/src/lib/stores/tasks.svelte.ts). Update the mirror list.
- architecture.md (brain) "Moves (ADR 0017)" still says the core "rewrites only the moved task". Since ADR 0020, a move to another day also rewrites the task's descendants. docs/architecture.md was updated, the brain was not.
- abstractions.md needs the new shared UI pieces:
  - `ViewState`/`MODES`/`periodLabel`/`dayName`/`echoes`/`capRows`/`rowStep`/`dayStep` (view.svelte.ts)
  - `Grace`, `Filter`, `rowActions`/`RowActions`, `Reveal`, `WindowFit`/`FitWindow`/`fittedSize`/`placed`, `guardStaleDragLeave`
  - `CommandBar`, `NewTaskLine`, `CalendarGrid`, `DayCell`, `ViewTabs`
  - `dayDropTarget`/`canDrop`/`resolve`, `planCellDrop`/`planAppend`, `relocated`, `loadPrefChoice`/`savePrefChoice`
  - day.ts week/month helpers, `TaskStore.coverRange` and the per-day index
  - In the `TaskList` entry, the grace set should be described as `Grace` (no longer owned by TaskList), and the dnd entry's "#11 a day-cell target" is now built.
- conventions.md could add: "A global DOM workaround that must run before a library's import-time listeners is imported first in main.ts and recorded in the library's ADR" (from ARCH-2).
