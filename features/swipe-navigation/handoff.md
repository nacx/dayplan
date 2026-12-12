# Handoff: swipe-navigation

## Source: GitHub issue #36 (https://github.com/nacx/dayplan/issues/36), verbatim

### Gesture to scroll horizontally should move to the prev/next page

A gesture to scroll horizontally should move to the prev/next page:

* In the list view: prev/next day
* In the week view: prev/next week
* In the calendar view: prev/next month

## Issue metadata
- Type Feature, labels `area: list` and `area: calendar`.

## What already exists (base 0253546)
- The list view (today list, #1) and the week and month views (calendar-views, #29) already move to the previous/next day, week or month with keys (←/→ in the list; check `CalendarGrid.svelte` and the view-switching code). The swipe must trigger exactly the same navigation as those keys, not a second implementation.
- Paginated reads with eager prefetch (ADR 0011) load neighbouring ranges ahead of time, so the page that the swipe lands on should already be loaded (tenet 9: never wait).
- drag-and-drop (pragmatic-drag-and-drop, #25 and #29) uses the pointer in all views: a two-finger trackpad swipe is a `wheel` event with `deltaX`, not a pointer drag, so it must not interfere with dragging tasks, horizontal scrolling inside text fields or popovers, or macOS's own back/forward swipe in WKWebView.

## For the spec to settle with the user
- Which gesture: two-finger trackpad swipe (wheel deltaX) is the natural one on a Mac; Magic Mouse one-finger swipe sends the same events. Decide the threshold, and that one swipe moves exactly one page (no momentum overshoot across several days).
- Feedback while swiping: does the page follow the fingers and snap (like Calendar.app), or switch once the threshold is crossed with the usual 120–160 ms slide? Reduced motion.
- Whether vertical scrolling still works normally in the list and month views, and what happens on a diagonal swipe.

## Visual design rule (user, 2026-12-05)
If the feature changes how the UI presents things (for example a page that follows the fingers, a slide transition, an edge indicator), the design phase must give the user **3 visual design options in one interactive HTML prototype** (`design-options.html` in the feature folder, published as a private Artifact) and let them choose before the design gate. See `.factory/project.md` → Quality bars.

## Parallel work
- **subtasks** (#8) is in build and **scheduling** (#9) is paused in design. Both touch TaskList/TaskRow; keep this feature's changes to the view-level navigation and its gesture handling.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable: never wait, direct manipulation, fast subtle motion (FLIP/slides 120–160 ms, reduced motion respected), keyboard parity already exists.
- macOS only. Verify by launching the real installed app with a real trackpad before saying done; e2e tests should dispatch wheel events for the key flows.
- Repo conventions: ADRs committed in docs/adr (check the highest number on main and on every sibling branch and worktree); acceptance tests in test/acceptance/swipe-navigation/ only if the API changes (it probably doesn't); e2e in test/e2e; `make check` must pass before finishing.
- The PR description should say `Closes #36`.

## First step
Run the spec phase.
