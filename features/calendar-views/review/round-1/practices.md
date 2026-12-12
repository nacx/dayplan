## Reviewer: practices (PRAC)
## Scope checked
I reviewed the whole diff f81452d..HEAD. In Go I looked closely at core MoveTask carrying subtasks, `descendants`, and the history `push`/`overlay` union. In the UI I read the TaskStore day index, `#carry`/`#render`, the UndoMirror union, order.ts (`planCellDrop`, `planAppend`), dnd.ts, dragfix.ts, view, grace, reveal, filter, windowfit, day.ts, CalendarGrid, DayCell, TaskRow, TaskList and App. I also checked the TypeScript stack checklist items the diff touches. I ran `go vet ./internal/core/` in the worktree and it exited 0. I did not re-run lint, test, build or e2e: per `/Users/nacx/src/dayplan/.factory/features/calendar-views/review/round-1/checks.md`, `make lint`, `make test`, `make build`, `make breaking` and `make test-e2e` all passed at HEAD 38ea198.

Checked and found correct:
- **Go core:** `descendants` runs under `mu` and deleted tasks are removed from `s.tasks`. Taking `&d` of the loop variable is safe because the module uses go 1.27. `overlay` keeps the oldest before-state and the newest after-state, and it does not change the step that was pushed.
- **UI store and undo:** the binary search in `dayOrder` matches the old `inDay` rules: the day's own tasks, tasks completed that day from other days, and carried tasks on today only. The index cache is keyed on the Map's identity, which holds because `#base`/`tasks` are always replaced, never changed in place. The UndoMirror merge and `back` logic match core `history.push`.
- **Date helpers:** `addMonths` clamping, `monthGrid` and `isoWeek` are correct.

## Findings
### PRAC-1 [minor] In week/month the filter's "N matching" count covers only the focused day's rows, cut at the month cap
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte (the `<CommandBar … matches={shownRows.length}>` line); used at /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CommandBar.svelte:58,90,124
- Rule: spec AC-27 (the filter applies to every view; "+N more" counts only matching tasks); checklist "derived state computed" (the count has to be the right number).
- Evidence: `shownRows` is the focused day's rows after the month cap of 4. Two concrete failures:
  - Month view, filter "x", 7 matches on the focused day: the bar says "4 matching “x”" while the cell shows "+3 more".
  - Focused day has no matches but other cells do: the bar says "0 matching", and Enter/↓ do nothing (`matches === 0` returns), even though matching rows are visible in the grid.
- Fix: pass a total for the label, e.g. `cells.reduce((n, c) => n + c.rows.length, 0)`, and keep the focused day's rows only to decide where Enter/↓ go. If the focused-day count is intended, label it that way, e.g. "N matching on <day>".

### PRAC-2 [minor] WindowFit records the fitted view before the fit succeeds, and overlapping fits run unordered
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/windowfit.ts (`fit`: `this.#last = key` before the awaits; `catch {}`)
- Rule: bugs first (error handling, races).
- Evidence:
  - If `GetScreen`/`Size` rejects once at launch (for example the runtime is not ready while the window is still hidden), `#last` already holds that view. Later fits for the same view, such as a month step to a month with the same number of weeks, return early, so the window keeps the wrong size until the view changes.
  - Two quick switches (`w` then `m`) start two fits whose SetSize/SetPosition pairs interleave. The final state is still the later view today, but only because the Wails calls happen to complete in order.
- Fix: set `#last` only after `SetPosition` succeeds, or clear it in `catch`. Run fits one after another by chaining onto the previous fit's promise, or drop a fit that has been overtaken by a newer key.

### PRAC-3 [minor] Dropping a task onto its own second rendering in another cell is ignored
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/dnd.ts (`taskDropTarget` canDrop: `source.data.id !== o.id`)
- Rule: settled [spec] "A drop on a day cell lands at the pointer position…"; bugs first (edge case).
- Evidence: in week view, carried task T (own day Mon, today Wed) is dragged from Wed's cell and dropped on T's echo row in Mon's cell. That row refuses the drop because its id equals the source id. The row is in the `ul`, not inside `.space`, so no outer target catches it, `resolve` returns null and nothing happens. A drop one row above or below would move T. The self-exclusion only makes sense for the rendering in the cell the drag started from.
- Fix: refuse the drop only when it is the same rendering: `source.data.id !== o.id || source.data.from !== o.day()`. Then let `planCellDrop`/`planMove` treat it as a no-op or as a move to that day (`rows` already filters out `source.id`, so the neighbour lookup would need the echo's neighbours instead).

## Learnings candidates
- none
