## Reviewer: practices (PRAC)
## Scope checked
I reviewed the diff 9f42b7d..50315dc in /Users/nacx/src/git-worktrees/dayplan-subtasks. Most of the time went on the bug-prone parts:
- Core: `internal/core/tree.go`, plus `planner.go` (`AddTask`/`MoveTask`/`moveTarget`/`NestTask`/`UnnestTask`/`SetCollapsed`, `apply`, `keepView`, `newRank`), `undo.go` and `domain/task.go`.
- SQLite migration and store, and the connectapi handlers.
- Proto validation rules.
- UI: `ui/src/lib/stores/tasks.svelte.ts` (`#expected`, `#record`, `UndoMirror` merge/confirm, `restore`), `subtasks.ts`, `tree.ts`, `order.ts` (`planMove`/`underParent`/`keyboardDrop`/`dragDrop`), `dnd.ts`, `flip.ts`, `motion.ts`, `actions.ts`, and `TaskList`/`CommandBar`/`NewTaskLine`.

I walked these scenarios by hand and found them consistent:
- cascade complete/reopen, including the case where a subtask's reopen reopens its parent
- delete cascade and undo-of-delete
- day carry
- nest/unnest/move, including reordering under a done parent
- `checkTree` on undo after another client's changes
- `keepView` on undo/redo
- index upkeep in `put`/`remove`

Commands: `go vet ./internal/...` is clean at 50315dc. I did not re-run `make lint`; checks.md records it green at the same HEAD (exit 0). No new lint or vet violations in the changed files.

## Findings
### PRAC-1 [minor] Dragging can't reorder subtasks under a done parent, but the core and Alt+arrows allow it
- Where: `ui/src/lib/components/TaskList.svelte` (`nestable`, used as `accepts` and in `dragDrop`); `ui/src/lib/dnd.ts` (`taskDropTarget` `canDrop`: `o.depth === 0 || o.accepts(source.data.id)`); `ui/src/lib/order.ts` `dragDrop` (`if (!nestable(parent)) return null` for depth-1 rows).
- Rule: settled.md [build] "The done-parent check applies only when a move changes the task's parent … Reordering a subtask among its siblings under a done parent is allowed" (`MoveTask` doc in `internal/core/core.go`; `moveTarget` in `planner.go`).
- Evidence: take parent P done (cascade) with done subtasks c1 and c2, and completed tasks shown. Alt+↑ on c2 works: `keyboardDrop`/`siblingDrop` never checks `nestable`, and the core accepts the move. Dragging c2 onto c1's top edge does nothing: `canDrop` calls `accepts(c2)` → `nestable(c2)(P)` → `!isDone(P)` is false, so c1's row refuses the drop and no indicator shows. So the same reorder works by key but not by drag. `nestable` handles "becomes a child of" and "stays a child of" the same way.
- Fix: in `nestable`, treat a source that is already a child of `parent` as allowed, e.g. `store.tasks.get(source)?.parentId === parent || (!isDone(p) && store.childrenOf(source).length === 0)`. Add a `dragDrop`/order test for reordering under a done parent.

### PRAC-2 [minor] The filter match predicate exists twice
- Where: `ui/src/lib/tree.ts` `matches(t, query)`; `ui/src/lib/filter.svelte.ts:42` `Filter.matches`.
- Rule: stack checklist, simplification (no duplicated logic).
- Evidence: both lower-case title/notes and run `includes(query)` on the already lower-cased query. `TaskList` and the store use `tree.matches`, while `CalendarGrid.svelte:88` still uses `filter.matches`. If one changes (say, to match link titles), the list and the calendar cells will disagree about what matches.
- Fix: make `Filter.matches = (t) => matches(t, this.#query)` call `tree.matches` (or the other way round), so there is one predicate.

## Learnings candidates
- none
