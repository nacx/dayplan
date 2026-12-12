## Reviewer: correctness & best-practices
## Scope checked
I reviewed the full diff 5d6fa8e..HEAD in /Users/nacx/src/git-worktrees/dayplan-priority-filter. That covers the proto field, the connectapi adapter, core AddTask and its tests, the acceptance tests, App.svelte, TaskList, CalendarGrid, PriorityCounter, priority-filter.svelte.ts, actions.ts, grace.svelte.ts, tree.ts, priority.ts and the store's add/rows. I checked them against the design, settled.md and the go and typescript stack review checklists. I traced these flows by hand:
- re-prioritise grace (start, cancel, clear on a level change)
- overlapping completion and priority graces, in the list's `hide`/`hidePrio` and the grid's `hide`/`hidePrio`
- context parent vs matching parent vs subtask in `cyclePriority` and `tree.rows`
- revealTask's ordering (`/` clear first, then the priority check)
- counts taken before the priority predicate
- a `level` of `Priority.UNSPECIFIED` (0): every check uses `!== null` or `??`, none is falsy, so no bug
- digit keys and `isTextField`

I ran `go vet` on internal/core, internal/adapter/connectapi and test/acceptance/priority-filter: exit 0, no findings. I did not re-run lint, tests or svelte-check; checks.md records `make lint`, `make check` and `make test` passing at a82f709.

## Findings
### PRAC-1 [minor] `hide` now rebuilds the rows on every completion-grace end, even with nothing selected
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/TaskList.svelte:341-345 (and `moveOff` at :361-364)
- Rule: Simplification (reviewer brief, item 5); perf of the hot completion path
- Evidence: Before the change, `hide` returned early when `view.selectedId` was empty, before it called `store.rows`. Moving that guard into `moveOff` means `hide` and `hidePrio` always run `store.rows(...)` (a full tree build for the day) and then throw the result away when nothing is selected. The behaviour is correct; the work is wasted.
- Fix: In `hide` and `hidePrio`, check `if (!view.selectedId) return;` before building `keep` and the rows. Or have `moveOff` take a thunk `() => Row[]` and check the selection first.

### PRAC-2 [minor] revealTask doc comment line is far past the wrapping width
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/TaskList.svelte:501
- Rule: The file's comment style: the other lines wrap at about 100 columns, and prettier does not reflow comments
- Evidence: The edited line is about 160 characters: "view, clearing a `/` filter or a priority filter that hides it and showing the subtasks of a collapsed parent. A task that is done, or still missing once the". It was already long before this change; the edit made it longer.
- Fix: Re-wrap the JSDoc block to the file's width.

There are no blocking or major findings. Things I checked that hold up:
- **Core:** `cmd.Priority.Valid()` is validated in `Service.AddTask` next to the other stateless checks, and the adapter's `priorityFromProto` error goes through `toConnectError`.
- **Validation layers:** with protovalidate `defined_only` plus the core check, the two layers match the design.
- **Grace:** `Grace.clear` cancels its timers before emptying `leaving`, so no `onhide` fires late.
- **`cyclePriority`:** the "shown" rule correctly keeps context parents out of the grace.
- **Overlapping graces:** the list's `hidePrio` never passes `prioGrace.leaving` as the `forDay`/`rows` keep. Each grid predicate (`isDone`, `leaves`) judges only its own cause.
- **Counts:** they come from `all.filter(filter.matches)` (list) and `textRows` (grid), before the priority predicate (AC-8).
- **Add paths:** all four pass `prio.level ?? Priority.UNSPECIFIED`.
- **Go tests:** table-driven with `t.Run`, and `t.Helper()` where needed.

## Learnings candidates
- none
