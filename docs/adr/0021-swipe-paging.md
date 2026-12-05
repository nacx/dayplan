<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 21. Swipe paging: one pager, gestures split by timestamp gaps

**Status:** accepted (2026-12-05); amends [0020](0020-calendar-views.md)

**Context.** A two-finger horizontal swipe on the trackpad should turn one page (a day, a week or
a month), as ← / → and the header's ‹ › do, and like Calendar.app the page should follow the
fingers. Browsers only see a swipe as a stream of `wheel` events, momentum included, with no
gesture phases: where one swipe ends and the next begins has to be inferred. Re-arming when the
deltas rise again during momentum (the first prototype) turned one fast swipe into several pages
on a real trackpad, and a wall-clock timer can split a swipe when the main thread is busy
mounting a page. ADR 0020 lets only the mounted view register keys and a drag monitor, while the
neighbouring page has to be on screen during the slide. A swipe must never make the user wait
(tenet 9), nor page during a drag, over a focused text field or over a popover.

**Decision.**
- **One pager.** Every page change goes through one App-owned `Pager` (`pager.svelte.ts`): `go`
  steps the `ViewState` at once (state, header and side effects exactly as a key), then slides
  the paged area to rest over `--motion` with WAAPI on `transform` only, the old page beside it.
  A new page change finishes a running slide at once. While a swipe is live, `follow` moves the
  page 1:1 with the fingers and `settle` springs it back over `--motion-fast` when it stops short.
  Under reduced motion (`--motion` 0) nothing follows or slides: the page changes instantly.
- **Gestures by timestamp gaps.** `SwipeGesture` (`swipe.ts`, pure) splits wheel events into
  gestures by a gap of more than 30 ms between `WheelEvent.timeStamp`s (touching the trackpad
  stops the momentum, so a new swipe always starts after one), locks the axis after 6 px, and
  commits once at 80 px of horizontal travel; the rest of the gesture is swallowed. Timestamps
  record when the input happened, so a busy main thread can't split one swipe in two. The 30 ms
  was tuned on a real trackpad; it is one constant (`SWIPE.pause`). A wall-clock timer is used
  only to settle a swipe that stopped before the threshold.
- **The attachment.** `swipeable` on App's `<main>` listens to `wheel` non-passively. It leaves
  an event alone during a task drag (`watchDrags`, `dnd.ts`), inside `[role="dialog"]`, or on the
  focused text field, and prevents the default of a horizontal gesture only, so vertical
  scrolling is unchanged. A commit blurs a focused text field first, as a ‹ › click does.
- **Peek pages.** `PageTrack` wraps the paged area of each view, clipped on the sides only
  (`overflow-x: clip`, so the wide week card's shadow isn't cut below it). The neighbouring page
  (the peek) exists only while a page moves: rendered by the view's own page snippet with every
  live-only state left out (selection, edits, notes, drop indicator, new-task line, expansion),
  inert, `aria-hidden`, and capped (60 rows in a list or a week column, the month's 4 per card).
  While following the fingers, the peek mounts one frame after the page first moves, so the first
  frame of a swipe stays within budget.
- **The list's reveal starts over per day.** A list renders its first 60 rows in the frame a day
  is shown, and the rest after it is painted, on a page turn as on a mount: a turn onto today's
  carried-over pile costs a screenful, not the whole day.
- **Amends 0020.** Two bounded exceptions to "only the mounted view registers keys and a
  monitor":
  - during a slide, an inert copy of the week's day columns (the week peek) may exist beside the
    mounted view, with its columns' scroll regions; the list and month peeks are plain clipped
    content, with no region;
  - App holds one passive, observe-only drag watcher (`watchDrags`, for the swipe guard). It
    reports a drag's start on `onGenerateDragPreview`, which fires with the native `dragstart`
    (`onDragStart` comes a frame later), and its end on `onDrop`. Drops stay with the mounted
    view's `monitorTasks`.

**Consequences.** ← / →, ‹ › and a swipe share one path, so their side effects can't drift apart.
While a page moves, day cells, regions and row IDs can be in the DOM twice; the peek comes after
the live page, so ID lookups resolve to it, and e2e helpers scope CSS locators to
`[data-page="live"]`. A popover inside a moved page would break, since a `transform` contains
`position: fixed`: popovers render outside `PageTrack`. A mouse's Shift+wheel may never page if
its notches are far apart and short; that is a real-device check, not worked around. The swipe
budgets (`swipe-perf.spec.ts`): a swipe's first frame within 16 ms, and the new page on screen
within 50 ms of the commit, on today's ~500 carried-over rows and on a busy month.
