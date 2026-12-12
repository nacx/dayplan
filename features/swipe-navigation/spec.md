# Swipe horizontally to move to the previous or next page
Source: https://github.com/nacx/dayplan/issues/36 · Size: small · Format: lean

## Problem
On a Mac the natural way to page through time is a two-finger horizontal swipe on the trackpad (or a one-finger swipe on a Magic Mouse). dayplan only pages with ←/→ and the ‹ › header buttons, so the gesture the hand reaches for does nothing.

## Goals
- A horizontal swipe moves to the previous/next page of the current view: **list → day, week → week, month → month**.
- It behaves exactly like ← / → and the ‹ › header buttons (same destination, same side effects), so there is one notion of "previous/next page".
- It feels direct and immediate (tenets 4, 9, 11): feedback within one frame, no waiting, motion that respects reduced motion.
- It never gets in the way of vertical scrolling, dragging tasks, typing, or popovers.

## Non-goals
- Pinch, rotate, or any gesture other than a horizontal swipe; touch screens.
- Swiping to switch view (list/week/month) or to go back to today.
- Skimming several pages in one gesture (one swipe = one page).
- Changing day focus *inside* a grid (Shift+←/→ stays keyboard-only).
- A setting to turn the gesture off or reverse it (direction follows the system setting).
- Changes to the API, core or storage.

## Behavior
- **Gesture.** A horizontal scroll gesture on the window: a trackpad two-finger swipe or a Magic Mouse swipe. Both arrive as horizontal scroll (wheel) input; they are treated alike.
- **Direction.** Content follows the fingers, honouring the system scroll direction: with macOS natural scrolling (the default), moving the fingers to the left brings in the **next** page; to the right, the **previous** page. With natural scrolling off, the opposite finger direction (same scroll-delta sign) applies.
- **Threshold.** A short horizontal movement below a threshold (value set in design) does not change page; only a deliberate swipe does.
- **One page per gesture.** A gesture commits at most one page change, however long or fast it is, including the trackpad's momentum tail. Each new swipe is a new gesture and moves one more page, **even when it starts while the previous swipe's momentum is still arriving**: the user swipes several times in a row without lifting the pointer away or waiting for momentum to end. A swipe in the opposite direction during momentum is also a new gesture.
- **Same as the keys.** A committed swipe has exactly the effect of pressing → (next) or ← (previous) with nothing focused in a text field: the same destination (in the month view the focused day moves to the same day of the next/previous month, clamped to its last day), the same header label and the same side effects (e.g. a collapsed month week, a reset selection). Whatever happens to an in-progress title or notes edit when the user clicks the ‹ › header buttons happens on a swipe too.
- **Axis lock.** Each gesture is locked to its dominant axis at its start. A mostly vertical gesture scrolls vertically exactly as today (list, month and week-column scrolling are unchanged) and never changes page, even if it drifts sideways. A mostly horizontal gesture changes page and does not scroll the content vertically.
- **Where it works.** Anywhere over the list, week or month view (including over task rows, day columns and the header), except as listed below.
- **Where it doesn't.** A horizontal swipe does not change page:
  - while a task is being dragged;
  - when the pointer is over a focused text field (title edit, notes, new-task line, command bar): the field keeps its own horizontal text scrolling;
  - when the pointer is over an open popover (date, link): the popover receives it.
- **Feedback.** Visual feedback starts within one frame of the gesture (tenet 9). How the page responds while the fingers move (follows the fingers and snaps, slides after the threshold, an edge hint…) is chosen from 3 visual design options in the design phase. A swipe released before the threshold leaves the page where it was, with any visual feedback settling back. Under `prefers-reduced-motion: reduce`, nothing slides or follows: the page switches instantly once the threshold is crossed.
- **Keys and buttons too.** ← / → and the ‹ › header buttons play the same page transition as a committed swipe (so changing page looks the same however it is done), and switch instantly under reduced motion.
- **Never wait.** The destination page shows its tasks as soon as the page changes, exactly like the keys (it was prefetched); no loading state.

## Acceptance criteria
- **AC-1** Swipe to next day in the list view
  Given the list view showing Tuesday 2026-12-01 with tasks on Wednesday 2026-12-02,
  When the user makes one horizontal swipe in the "next" direction over the list,
  Then the list shows Wednesday 2026-12-02 with its tasks, exactly as after pressing →.
- **AC-2** Swipe to previous day in the list view
  Given the list view showing Tuesday 2026-12-01,
  When the user makes one horizontal swipe in the "previous" direction,
  Then the list shows Monday 2026-11-30, exactly as after pressing ←.
- **AC-3** Swipe to next/previous week in the week view
  Given the week view showing the week of 2026-11-30,
  When the user swipes once in the "next" direction, then once in the "previous" direction,
  Then the view shows the week of 2026-12-07, then the week of 2026-11-30 again, exactly as with → and ←.
- **AC-4** Swipe to next/previous month in the month view
  Given the month view showing December 2026 with a focused day,
  When the user swipes once in the "next" direction, then twice in the "previous" direction,
  Then the view shows January 2027, then December 2026, then November 2026, with the focused day matching what → / ← produce (including clamping to the month's last day).
- **AC-5** Direction follows the scroll delta
  Given any view,
  When a horizontal gesture scrolls content towards the next page (positive horizontal delta, i.e. fingers left with natural scrolling),
  Then the next page is shown; and a negative horizontal delta shows the previous page.
- **AC-6** One page per gesture
  Given any view,
  When the user makes one long, fast horizontal swipe whose distance (including momentum) is many times the threshold,
  Then the view moves exactly one page.
- **AC-7** Consecutive swipes each move a page
  Given the user just swiped to the next page and that swipe's momentum is still arriving,
  When the user swipes "next" again (twice more, in quick succession, without moving the pointer away),
  Then the view moves one page per swipe (three pages in total); and a swipe "previous" during the momentum moves back one page.
- **AC-8** Small horizontal movement does nothing
  Given any view,
  When a horizontal gesture stays below the threshold,
  Then the page does not change, and any visual feedback returns to rest.
- **AC-9** Vertical scrolling is unchanged
  Given the list view (or the month view) with more tasks than fit,
  When the user scrolls vertically with a gesture that also drifts a little sideways (mostly vertical),
  Then the content scrolls vertically as before and the page does not change.
- **AC-10** A mostly horizontal swipe doesn't scroll vertically
  Given the list view with more tasks than fit, scrolled to the top,
  When the user makes a mostly horizontal swipe with a little vertical drift,
  Then the page changes and the list does not scroll vertically because of the drift.
- **AC-11** Ignored during a drag
  Given a task is being dragged in any view,
  When a horizontal swipe happens,
  Then the page does not change and the drag continues.
- **AC-12** Ignored over a focused text field
  Given the user is editing a task title (or notes, the new-task line or the command bar) and the pointer is over that field,
  When the user swipes horizontally,
  Then the page does not change and the field keeps its text and focus.
- **AC-13** Ignored over an open popover
  Given a date or link popover is open and the pointer is over it,
  When the user swipes horizontally,
  Then the page does not change and the popover stays open.
- **AC-14** Same side effects as the keys
  Given the month view with an expanded week (or a selected task in any view),
  When the user swipes to the next page,
  Then the resulting state (expanded week, selection, focused day, header label) is the same as after pressing → in the same starting state.
- **AC-15** Reduced motion
  Given `prefers-reduced-motion: reduce`,
  When the user swipes past the threshold,
  Then the page changes with no slide or follow motion.
- **AC-16** No waiting
  Given the destination page's tasks are already loaded (prefetched),
  When a swipe changes page,
  Then the destination's tasks are visible immediately with no loading state.

- **AC-17** Keys and buttons use the same transition
  Given any view without reduced motion,
  When the user presses → (or clicks ›),
  Then the page changes with the same transition as a committed swipe in that direction; and under `prefers-reduced-motion: reduce` it changes instantly.

## Edge cases & errors
- Magic Mouse one-finger swipe and Shift+scroll on a mouse wheel produce horizontal scroll input: treated as a swipe (AC-1..AC-8).
- Diagonal gestures: decided by the axis at gesture start (AC-9, AC-10).
- Swipe while a previous page's transition is still animating or its momentum is still arriving: the new swipe counts (AC-7); the running transition finishes at once and the new one starts (tenet 9: the user never waits for motion). Only the momentum tail of a gesture that already moved a page is ignored (AC-6).
- Swipe while editing with the pointer elsewhere (not over the field): navigates, with the same effect on the edit as clicking the ‹ › header buttons (AC-14 / Behavior).
- macOS WKWebView back/forward swipe navigation: not enabled in the app today; it must stay off, so a swipe never navigates the webview itself.
- Error states: none; navigation is local and the destination is prefetched (AC-16). If data isn't loaded yet, the same behaviour as the keys applies.

## Rollout
- No setting, no flag: ships on. Help/hint text that lists ←/→ for paging (if any) may mention the swipe only if design proposes it; not required.
- e2e tests in `test/e2e` dispatch horizontal wheel events (Playwright `mouse.wheel(dx, dy)`) for AC-1..AC-13; the real-app trackpad check is a human step before done. No acceptance tests: the API doesn't change.

## Open questions
- None. The threshold value, the gesture-end detection and the visual feedback are design decisions (the latter via 3 options in an interactive prototype).
