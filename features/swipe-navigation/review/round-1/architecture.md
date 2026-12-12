## Reviewer: architecture
## Scope checked
I read the diff 02535467..HEAD in /Users/nacx/src/git-worktrees/dayplan-swipe-navigation: pager.svelte.ts, swipe.ts, PageTrack.svelte, view.svelte.ts, dnd.ts, reveal.svelte.ts, App.svelte, TaskList.svelte, CalendarGrid.svelte, DayCell.svelte, docs/adr/0021-swipe-paging.md, docs/design.md and the e2e helper moves (fixtures.ts, calendar.ts). I compared them against design.md (rev 3), settled.md, implementation-notes.md, the brain (architecture, conventions, abstractions, learnings) and ADR 0020. Read-only: I used git diff, grep and file reads, and ran no build or test commands. The round-1 checks.md reports that build, lint, test, test-e2e and check all pass.

Dependency direction and placement match the design:
- The dependencies run swipe.ts → pager (type only), dnd and keys. pager.svelte.ts → motion and view (type only). PageTrack → Pager (type only). Nothing reaches into another module's internals.
- `Pager` is App-owned, like `Grace`. `watchDrags` stays in dnd.ts (ADR 0007). `neighbour` and `periodOf` live in view.svelte.ts, and `step` is now `focusDay(neighbour(dir))`, so the peek uses the same rule as a step.
- `PagerView` has one production implementation, but it has a real test seam (pager.test.ts) and the design approved it. `swipeable` takes `Pick<Pager, …>` plus a `drags` seam.
- The UI → core path is unchanged: no new client calls, and the peek reads prefetched `TaskStore` data.
- The deviations (`overflow-x: clip`, `onGenerateDragPreview`, a rAF before the peek shows, Reveal restarting per day, DayCell `limit`) are all in implementation-notes.md and settled.md, and they are sound. ADR 0021 records the two exceptions to ADR 0020 it amends.
- The drag primitives (`pointOf`, `press`, `moveTo`) were moved to fixtures.ts as the conventions require, and no copies are left elsewhere.

## Findings
### ARCH-1 [minor] Peek rows and cells still attach pragmatic-dnd drag sources and drop targets, which ADR 0021's "live-only" list doesn't cover
- Where: ui/src/lib/components/TaskList.svelte (the `rows(list, shown, isLive)` snippet used for the peek), ui/src/lib/components/CalendarGrid.svelte (`peekCell`). The registrations come from ui/src/lib/components/TaskRow.svelte:303-314 (`draggableTask`, `taskDropTarget`) and ui/src/lib/components/DayCell.svelte:260,270 (`dayDropTarget`).
- Rule: design.md "Live-only state (ARCH-3)": a peek renders content only, and everything that belongs to one instance stays with `dir === 0`. ADR 0020 (one mounted view owns drag handling), as amended by ADR 0021, which lists only two bounded exceptions: the week peek's column regions and App's `watchDrags`.
- Evidence: the peek passes `NOOP` callbacks and `null` selection, edit and drop props. Even so, every peek `TaskRow` registers a `draggableTask` and a `taskDropTarget` with the same task `id` as its live twin, and every peek `DayCell` registers `dayDropTarget`s (up to 60 rows per week column, or 42 cards in a month). The pane is `inert` and exists for at most one slide, so I found no concrete misdrop, because inert content isn't hit-tested. But these registrations are drag-mechanism state outside the mounted view that neither the design nor ADR 0021 mentions, and they add mount cost to the peek frame that the swipe-perf budget measures.
- Fix: choose one of these:
  - Give `TaskRow` and `DayCell` a `static`/`inert` prop that skips the drag and drop attachments, and pass it from the peek.
  - Or add these registrations to ADR 0021's list of bounded exceptions, with the reason it is safe (inert, lives for one slide).

## Learnings candidates
- abstractions.md is now stale on several entries:
  - "drag primitives" still says `calendar-drag.spec.ts` (`pointOf`/`press`/`moveTo`) "to be promoted to fixtures.ts", but they are in test/e2e/fixtures.ts now.
  - The `Reveal` entry should say it restarts each time a list shows another day (`start()` from an `$effect.pre` keyed on the day, not only on mount).
  - Add new entries for `Pager`/`PagerView`, `PageTrack` (`data-page="live"`/`"peek"`, `bind:live`), `SwipeGesture`/`swipeable`/`SWIPE`, `watchDrags`, `ViewState.neighbour`/`periodOf`/`PageDir`, DayCell `limit`, and the e2e swipe helpers (`swipe`, `swipeOnce`, `longSwipe`, `shortSwipe`, `swipeIdle`, `seedBusy`, `localDay`).
- Possible new convention: a component rendered as an inert copy (a peek or preview) also suppresses its pragmatic-dnd attachments, not just its callbacks and live-only props.
- conventions.md "Scroll regions" should mention that `PageTrack` wraps the paged region in each view and takes over its flex role, so any new paged view or region keeps that contract. It should also say that popovers must render outside `PageTrack`, because the `transform` breaks `position: fixed` for anything inside it.
