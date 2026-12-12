## Reviewer: correctness & best-practices (PRAC)
## Scope checked
I reviewed the diff 02535467..HEAD in /Users/nacx/src/git-worktrees/dayplan-swipe-navigation. I read every line of swipe.ts, pager.svelte.ts and PageTrack.svelte, plus the UI diff in App, CalendarGrid, TaskList, DayCell, dnd, reveal and view. I also checked which DOM lookups could match peek duplicates, read the brain conventions, settled.md and checks.md, and ran `make lint` in the worktree. It exited 0: svelte-check, prettier and the e2e tsc/prettier are clean, with no new violations.

## Findings
### PRAC-1 [major] A short swipe can leave the page stuck off-centre, with the peek showing, if the next gesture starts before the idle timer runs
- Where: /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/swipe.ts:143-146, 87-91, 115-117
- Rule: spec says a swipe below the threshold springs back and one gesture moves at most one page. The design says a page stays put unless it commits. The `idle()` doc comment (swipe.ts:111-113) covers a late timer splitting a swipe, but not a late timer arriving after a new gesture has already started.
- Evidence: the attachment arms the idle timer only on "track". The timer settles only when `gesture.idle()` returns "cancel", which needs `phase === "tracking"`. `wheel()` resets the phase to "undecided" based on the event timestamp, independently of whether the timer has fired. Failure scenario:
  1. Gesture A tracks to 40 px, so `pager.offset = -40` and the peek is mounted. Its last event has timestamp t0.
  2. `setTimeout(idle, 30)` is scheduled when A's event is *processed*, which is at or after t0 (wheel events are dispatched frame-aligned, and the peek's month mount makes the main thread busy). So the timer is due at t0 + 30 + the dispatch latency.
  3. The fingers rest briefly and then move vertically. Event B has timestamp t0 + 35 and is dispatched before the timer. `wheel()` sees a gap > 30 ms and resets to "undecided", then "pending", then "vertical" ("scroll").
  4. The timer fires and `gesture.idle()` returns "none" because the phase is "vertical", so `pager.settle()` is never called.

  The live page stays translated 40 px with the inert neighbour page showing. This lasts until the next swipe or page change. The same thing happens if B stays "pending" (it never reaches the axis lock) when the timer fires. The window is narrow (gap between 30 ms and 30 ms plus the dispatch latency), but the result is a broken layout with nothing to show why. To confirm: in swipe.test.ts, call `wheel` up to 40 px, then a vertical `wheel` at t0 + 35, then the idle callback, and assert that `settle` was called.
- Fix: settle on idle whatever the phase. Either make the timer callback call `o.pager.settle()` unconditionally (it is already a no-op at rest or while a slide runs), or have `wheel()` return a cancel/settle signal when it resets a gesture that was "tracking" below the threshold. Then add the unit case above.

### PRAC-2 [minor] Month peek renders duplicate `task-<id>` DOM ids during a slide
- Where: /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/components/CalendarGrid.svelte:651-687
- Rule: unique element ids. TaskList.svelte:329 uses `document.getElementById(`task-${id}`)` as the popover anchor.
- Evidence: neighbouring month grids share their leading and trailing days. While a page turns, the same task renders in both the live grid and the inert peek. If DayCell/TaskRow render `id="task-<id>"`, the ids are duplicated for the length of the slide (at most `--motion`, 160 ms). There is no current breakage: the popover lookup is TaskList-only, and the list peek never shares a task with the live day. It is fragile if a document-level id lookup is ever added to the grid. To confirm: check whether DayCell's rows carry the `task-` id.
- Fix: scope any future lookups to the `live` pane (as `flip` now does), or omit the id on peek rows.

### PRAC-3 [minor] Small duplication in the peek plumbing
- Where: /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/components/CalendarGrid.svelte:638-644 and 626-630; `NOOP` defined in both CalendarGrid.svelte:111 and TaskList.svelte:113
- Rule: simplification
- Evidence: the `cell` snippet repeats the `dir === 0 ? dayCell : peekCell` branch that `monthGrid` also has inline. `NOOP` is declared twice.
- Fix: optional. Have `monthGrid` call `cell`, and leave the rest as is.

## Learnings candidates
- A gesture state machine whose reset is driven by event timestamps but whose cleanup is driven by a wall-clock timer needs the cleanup to be idempotent and independent of the phase (settle on idle whatever the phase). Otherwise a timer that lands after the next gesture's first event skips the cleanup. This could be a typescript/svelte review checklist item for timer-plus-state-machine input handling.
