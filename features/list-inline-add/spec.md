# Add a task in place by clicking below the last task in the list view
Source: free-text idea ("in the list view, I want a similar behavior as in the Week or calendar views: when clicking in the list view below the last task, I want to be able to add a new task in-place") · Size: small · Format: lean

## Problem
In the week and month views, clicking the empty space of a day opens an in-place "Add a task" line
at the end of that day. The list view has the same in-place line, but it only opens after Enter in a
title edit or Tab on the bar. Clicking the empty area below the last task does nothing, so adding at
the end of the list means going back up to the bar at the top. The two views behave differently for
the same gesture.

## Goals
- A click in the empty space below the last task of the list view opens the in-place new-task line
  at the end of the shown day, as in the week/month views.
- The line behaves like the existing in-place line: type, Enter adds, the line stays for the next
  task, Esc or leaving it empty closes it.

## Non-goals
- No change to the bar at the top, to `n`, to Enter/Tab behavior, or to the line's own keys.
- ~~No change to the week/month views.~~ Amended at design (user): the hover hint (AC-13) also goes on
  the week and month cells' empty area (AC-14); their click behavior is unchanged.
- No new fields on the line (title only), no API or data change.
- Dropping a dragged task on the empty space below the list (the week cell's filler is also a drop
  target) is out of scope.

## Behavior
- **Target.** The click target is all the empty space of the list from just below the last visible
  row down to the bottom of the list area, whatever the number of rows (with few rows it is most of
  the window; with a long list it is the space after scrolling to the end, at least about one row tall).
  Clicking rows, the bar, the header or popovers is unchanged.
- **Opening.** The click opens the in-place new-task line after the last visible block of the list
  (after the last top-level task and all its shown subtasks), with the text field focused and the
  placeholder "Add a task". The selection is cleared, as in the week view. Any open title edit is
  committed first (as a blur commits it today).
- **Where the data goes.** A task submitted from this line is a new top-level task on the **shown day**
  (today or any other day the list shows), placed at the end of that day's order, after every task
  already there, including completed and carried-over ones. Several tasks typed in a row keep the order
  they were typed in and all go after the previously added one. When the priority filter is active,
  the new task takes the filter's priority so it stays visible (as in the week view). Tasks persist like
  any other add (they are there after a reload).
- **Last row is completed.** When the last visible row is a completed task (completed tasks shown, or
  one still fading out after completion), the line still opens after it, at the very end.
- **Last row is a subtask.** The line opens after that subtask's whole block and creates a top-level
  task, not a subtask.
- **Empty day.** When the day has no visible tasks, a click anywhere in the empty list area, including
  the empty-state message ("Nothing here yet…" / "Nothing planned for …"), opens the line as the first
  row of the list. The empty-state message is hidden while the line is open and comes back if the line
  closes with nothing added.
- **Text filter.** While the `/` text filter is active, a click below the rows (or on "No matches.")
  does nothing.
- **Closing / chaining.** Enter with a non-blank title adds the task; the line stays open, empty and
  focused, below the new task. Enter with a blank title adds nothing. Esc closes the line (when empty)
  and returns focus to the list. A blur with an empty draft closes it; a blur with text typed keeps it.
  ↑ from the line moves to the last row, as in the existing line.
- **Hover hint** (chosen at design, option B of the prototype). While the pointer is over the
  clickable empty area, a faint "+ Add a task" row shows exactly where the line will open (directly
  below the last row), with the plus in the accent color; it disappears when the pointer leaves. A
  click turns it into the real line in the same place. It never shows while the line is open, while
  the click would do nothing (the `/` text filter), or where the empty area is too short to hold it.
  It is a pointer hint only: not focusable and not announced. On an empty day it shows under the
  empty-state message.
- **Same hint in the week and month views.** The empty area of each week column and month card shows
  the same hover hint, in the same rules (not while that day's line is open, not where it doesn't fit).
  What a click there does is unchanged.
- **Repeated click.** A click below the rows while the line is already open there keeps the line open
  and focuses it, keeping any text typed; it never opens a second line.

## Acceptance criteria
- **AC-1** Click below the last task opens the line at the end
  Given the list shows a day with tasks A, B, C and no filter, When the user clicks the empty space below C,
  Then a focused, empty "New task" line appears after C (below every row), and no task is selected.
- **AC-2** The whole empty area is the target
  Given the list shows a day with only one task and a tall window, When the user clicks near the bottom
  of the list area, far below the task, Then the in-place line opens after that task.
- **AC-3** Enter adds at the end of the shown day and chains
  Given the line was opened by a click below tasks A, B, C, When the user types "D", Enter, "E", Enter,
  Then the list shows A, B, C, D, E in that order, the line is still open, empty and focused below E,
  and after a reload D and E are still on that day after C.
- **AC-4** Works on a day other than today
  Given the list shows a future day with task X, When the user clicks below X and adds "Y",
  Then "Y" is on that future day, after X, and not on today.
- **AC-5** Blank Enter adds nothing; Esc and empty blur close
  Given the line was opened by a click below the rows, When the user presses Enter with no text,
  Then no task is added and the line stays; When the user then presses Esc, Then the line closes.
  Given the line was opened again and is empty, When the user clicks a task row, Then the line closes.
- **AC-6** After the last block when the last row is a subtask
  Given the last top-level task P has a subtask S as the last visible row, When the user clicks below S
  and adds "N", Then "N" is a top-level task shown after S (not a subtask of P).
- **AC-7** After a completed last task
  Given completed tasks are shown and the last row is a completed task Z, When the user clicks below Z
  and adds "N", Then "N" is shown after Z, unfinished.
- **AC-8** Empty day opens the line
  Given the list shows a day with no tasks and its empty-state message, When the user clicks the empty
  list area (on or below the message), Then the line opens as the only row, focused, and the message is
  hidden; When the user presses Esc without typing, Then the line closes and the message is shown again.
- **AC-9** Text filter blocks the click
  Given the `/` text filter is active, When the user clicks below the matching rows (or on "No matches."),
  Then no new-task line opens and the filter stays as it was.
- **AC-10** Priority filter: the task takes the filter's level
  Given the priority filter is active at a level, When the user clicks below the rows and adds "N",
  Then "N" has that priority and stays visible in the filtered list.
- **AC-11** Repeated click keeps one line and its draft
  Given the line was opened by a click and the user typed "dra", When the user clicks below the rows again,
  Then exactly one new-task line is open in the list, focused, still containing "dra".
- **AC-12** Existing add paths unchanged
  Given the list view, When the user adds through the bar, presses `n`, or presses Enter on the last row's
  title edit, Then each behaves as before (the bar adds at the end; `n` and Enter on the last row focus the bar).

- **AC-13** Hover hint in the list
  Given the list shows a day with tasks and no filter, When the pointer moves over the empty space below
  the last task, Then a "+ Add a task" hint shows directly below the last row, and it is gone when the
  pointer leaves; When the user clicks there, Then the new-task line opens where the hint was (same
  left edge and top). Given the `/` text filter is active, or the line is open, Then no hint shows on hover.
- **AC-14** Hover hint in the week and month views
  Given the week view, When the pointer moves over a day column's empty area, Then the same
  "+ Add a task" hint shows below that day's last row, and a click opens that day's line in its place;
  the same holds for a month card whose empty area is tall enough; while that day's line is open, no
  hint shows in its cell.

## Edge cases & errors
- Title edit open when clicking below → committed first (Behavior → Opening); covered by the existing
  blur-commit behavior, exercised in AC-1's path, not a separate AC.
- Completed task fading out as the last row → same rule as AC-7.
- Carried-over tasks at the top of today → don't affect "the end"; the new task goes after the day's last task (AC-3).
- Long title → the line's existing max length applies; unchanged.
- Add failure (store error) → handled as any add today; unchanged.
- Drag-and-drop onto the empty area → out of scope (Non-goals); the hint is a hover hint, not a drop indicator.
- A month card or busy week column whose empty area is shorter than the hint → no hint (AC-14); the click still works as before.

## Open questions
None.
