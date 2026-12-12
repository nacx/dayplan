## Reviewer: architecture
## Scope checked
I reviewed the diff ca09ddf..HEAD in /Users/nacx/src/git-worktrees/dayplan-recurring-tasks against design.md, settled.md, implementation-notes.md, the brain files (architecture, conventions, abstractions, learnings) and the series decisions. Files examined: core (`series.go`, `planner.go`, `undo.go`, `core.go`, `links.go`), domain (`recurrence.go`, `task.go`), the sqlite store, the connectapi adapter (`server.go`, `convert.go`), and the UI (`tasks.svelte.ts`, `recurrence.ts`, `TaskList`, `CalendarGrid`, `DayCell`, `TaskRow`, `RepeatPopover`, `tree.ts`). I used git diff, grep and read only. I didn't re-run `make lint`; checks.md records it green, so depguard passes.

Everything else holds:
- **Dependency rules:** domain imports only `time`; core declares `LoadSeries` and the `Mutation` fields itself; proto and `dayofweek` stay in connectapi.
- **Write path and undo:** generation lives in the commands (`generate`), not in `apply`, as ADR 0022 and the design say. Every write, undo and redo goes through `apply`, which now runs `checkSeries` after `checkTree`/`checkCycles`. `keepOpen` mirrors `keepView`.
- **Placement:** series follow the links pattern (side table, index, step maps). The `Day.DaysUntil` extraction was done.
- **Documented deviations:** the `Result.Series` deviation is recorded in settled.md and design.md. The grid's echo anchor is recorded in implementation-notes and is sound.

## Findings
### ARCH-1 [major] The UI nesting mirror `mayNest` ignores the new core rule that a repeating task can't be a subtask
- Where: `ui/src/lib/tree.ts:95` (`mayNest`), used by `TaskList.svelte:487` (`indent` via `nestTarget`) and the drag make-child check (`TaskList.svelte:354-361`, `dnd.ts:150`). The store's nest prediction is at `ui/src/lib/stores/tasks.svelte.ts:992`.
- Rule: conventions.md → TypeScript → "Prediction mirrors": changing a Go rule changes its mirror and their cross-checked tests in the same change. abstractions.md lists `mayNest` as "the UI mirror of `checkParent`… shared by Tab and drag". implementation-notes, Slice 5 → "What the UI slices need": "the UI should not offer nesting a recurring task (indent/drag-under on a row whose series is in the map)".
- Evidence: the core now rejects nesting a task of an active series. `checkSeries` (`internal/core/series.go:306-338`) runs in `apply`, so `NestTask` and `MoveTask` with a parent fail with ErrPrecondition. `mayNest` still checks only the parent and whether the task has children.
  - Concrete failure: select a top-level repeating task under another top-level task in the list and press Tab. `nestTarget` returns the parent, and `store.nest` predicts the task indented. The core answers FAILED_PRECONDITION, so the row jumps back and the rollback notice shows.
  - Dragging the row onto another row's child edge has the same flicker. The UI offers a drop target that the core always refuses.
  - The design's compliance table says "no new Go↔TS rule mirror", but the nesting gate already has a mirror, and the change skipped it.
  - This could be argued as blocking under the confirmed mirror convention. I rated it major because the design gate approved the table and `checkParent` itself didn't change.
- Fix: give `mayNest` a "source repeats" input. For example, `TaskList` passes `!!store.seriesOf(source)`, or `nestTarget` gets a predicate as it does for `hasChildren`. Return false for a repeating source, so Tab nudges and drag offers no make-child target. Add `tree.test.ts` cases and one e2e case (Tab on a repeating task nudges, nothing is sent). Update the abstractions entry for `mayNest` to name `checkSeries` too.

### ARCH-2 [minor] The "may this task repeat" rule is written out in three UI places
- Where: `ui/src/lib/components/TaskList.svelte:458`, `ui/src/lib/components/CalendarGrid.svelte:259` (`!task || task.parentId || (isDone(task) && !store.seriesOf(task))`), `ui/src/lib/components/TaskRow.svelte:222` (`repeatable`), and the prediction guard in `tasks.svelte.ts` `#expected` `setRecurrence`.
- Rule: abstractions.md / conventions → "Prediction mirrors" (one TS twin per core rule, as `mayNest` is shared by Tab and drag). The design's reuse analysis for the grid says "same wiring".
- Evidence: the three copies mirror the core's SetRecurrence gate (subtask → precondition; a done task outside an active series → precondition). The copies match today, but each has to change by hand if the rule changes.
- Fix: add one store-level predicate, e.g. `TaskStore.mayRepeat(t)` (it needs the series map, so it belongs on the store, or as a pure helper that takes the series). Use it in both views' `openRepeat`, in `#expected`, and to derive `TaskRow`'s `repeatable` input. While there, a `TaskStore.ruleOf(t)` could replace the three copies of `ruleFromProto(store.seriesOf(task)?.recurrence)` (`TaskList.svelte:809`, `DayCell.svelte:247`, `RepeatPopover.svelte:82`).

## Learnings candidates
- Designs that add a core rule rejecting a structural change (nest, move, set) list every existing TS mirror of that gate (`mayNest`, `canDrop`, `cascade`) in the reuse analysis and the "Prediction mirrors stay in sync" compliance row, even when the Go rule lands in a new function rather than in the mirrored one (`checkSeries` vs `checkParent`). Here the compliance row said "no new mirror", and the nesting mirror drifted.
