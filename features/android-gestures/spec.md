# Android gestures (drag to reorder, swipe actions, day navigation)
Source: mobile roadmap feature 14 ("Drag & drop, swipe"); deferrals from android-today (day navigation) and android-editing (reorder) · Size: medium · Format: lean

## Problem
On the phone, the Today screen shows and edits today's tasks, but the order can't be changed, tasks can't be
nested or un-nested, completing or deleting a task takes a trip through the check or the action sheet, and
only today can be seen. The Mac does all of this with drag and drop, keys and trackpad swipes.

## Goals
- Reorder, nest and un-nest tasks by long-press and drag, with the Mac's landing rules.
- Swipe a row right to toggle Done, left to delete (with the existing Undo).
- Move between days from the date header (swipe on it, ‹ ›, Today), and see and edit any day.
- Every gesture has a TalkBack alternative; the new interactions keep Today's speed budgets.

## Non-goals
- Calendar / month view, jumping to an arbitrary date, dragging a task onto another day (feature 15).
- Detail views, rename, notes, links, series, setting reminders (16); widget (17).
- Undo for drags or swipe → Done (only delete has Undo, as in android-editing).
- Showing Move up/down or nesting in the visible action sheet (TalkBack actions only).
- Rank rebalancing when two tasks have tied ranks (a known limit on the Mac too, ADR 0017).

## Behavior

### Day header and navigation
- The header shows the day shown: "Today", "Yesterday", "Tomorrow", otherwise the locale's weekday and date
  (e.g. "Mon 22 Dec"), with ‹ (previous day) and › (next day) controls. A "Today" control appears only when
  another day is shown. Navigation has no limit in either direction.
- A horizontal swipe on the header moves exactly one day per swipe (fingers right → previous day, left →
  next), whatever its length or speed. The list itself never pages; vertical scrolling is unchanged.
- The shown day's tasks are live: changes from this phone or a sync appear without a refresh.
- Today shows its own tasks, unfinished tasks from earlier days (carried over) and tasks completed today, as
  now. Any other day shows the tasks planned for that day plus tasks completed on that day; nothing is
  carried into a day other than today (Mac parity).
- Every other day is fully editable: status, priority, delete, drag, swipes. The New task bar adds to the
  end of the day shown.
- When the app returns to the foreground, and when a reminder notification is tapped, it shows today.
  While today is shown and midnight passes, it follows the new today (unchanged).
- The counts, show-completed toggle and collapse behave per day as they do on Today.

### Drag (reorder, nest, un-nest)
- A long-press on a row lifts it (haptic tick). Releasing without moving opens the action sheet, as now. A
  tap still opens the sheet; a tap on the check still cycles status.
- While lifted, the row follows the finger, other rows make room, and the list scrolls when the finger
  nears its top or bottom edge. A parent moves as one block with its subtasks.
- Landing rules, as on the Mac:
  - Dropping in a gap between top-level rows reorders the task there. A subtask dropped there leaves its
    parent (becomes top-level).
  - Dropping on the right part of a top-level row makes the task that row's last subtask, only when the
    task has no subtasks, doesn't repeat, and the target is not done and is not the task itself. Otherwise
    the right part acts as a gap.
  - Dropping in a gap between a parent's subtasks places the task there as that parent's subtask (same
    conditions as nesting, unless it is already that parent's subtask).
  - On today: an open carried-over task dropped among today's own tasks takes today as its day (no longer
    carried); a task of today dropped into the carried-over block lands first among today's tasks;
    reordering inside the carried-over block keeps each task's own day. A completed task never changes day.
  - With completed tasks hidden, the task lands between its visible neighbours; hidden tasks keep their
    relative order.
- Dropping where it can't land (outside the list, an invalid spot, back where it started) changes nothing.
- The new order shows the frame after the drop, before the core confirms. If the core refuses the move (the
  list changed meanwhile), the list shows the core's order and a quiet notice "Couldn't move the task — the
  list changed"; nothing else is lost.
- If the dragged task is deleted or changed by a sync during the drag, the drag ends with no change when the
  task is gone, otherwise the drop applies to the latest list.

### Row swipes
- Swiping a row right past a threshold toggles Done: an open task becomes Done (the same 2 s grace as
  tapping the check before it hides, and the same subtask cascade); a Done task becomes To do.
- Swiping a row left past the threshold deletes it, with the existing 8 s "Deleted … Undo" snackbar; Undo
  restores it (and its subtasks) in place.
- While swiping, the row slides with the finger and reveals the action (icon and colour) behind it; crossing
  the threshold gives a haptic tick; releasing before it snaps back with no change.
- Swipes are axis-locked at the start: a mostly vertical gesture scrolls. A swipe starting in the system's
  back-gesture edge stays the system back gesture. No swipe starts while a row is lifted for a drag.

### TalkBack
- Each row offers custom actions, shown only when they apply: Move up, Move down (among its visible
  siblings, same landing rules as the Mac's Alt+↑/↓), Make subtask of the task above, Move out of parent,
  Mark done / Mark not done, Delete (with the Undo snackbar).
- The header's ‹ › and Today controls are labelled "Previous day", "Next day", "Today"; a day change is
  announced politely with the day's name.

### Motion and speed
- With Android's "Remove animations" on, rows and days change instantly (no slide or make-room motion).
- A changed day shows its tasks within 100 ms; a drop or swipe shows its result the next frame; dragging
  through ~500 rows stays within the scroll budget. Measured in-app on the benchmark build (as android-today
  AC-22 and android-editing AC-22).

## Acceptance criteria
- **AC-1** Header names the day
  Given today is shown, When the screen opens, Then the header reads "Today" with Previous day and Next day
  controls and no Today control.
- **AC-2** Next/previous day by control
  Given today is shown, When Next day is tapped, Then the header reads "Tomorrow" and the list shows only
  tomorrow's planned tasks; When Previous day is tapped twice, Then it reads "Yesterday" and shows
  yesterday's planned tasks plus tasks completed yesterday, and a Today control is shown.
- **AC-3** Today control returns
  Given a day 3 days ahead is shown, When Today is tapped, Then today's list (with carried-over tasks) shows
  and the Today control disappears.
- **AC-4** Header swipe pages one day
  Given today is shown, When a long fast left swipe is made on the header, Then exactly the next day shows;
  When a right swipe follows, Then today shows again.
- **AC-5** List swipes don't page
  Given today is shown, When a horizontal swipe is made on an empty part of the list, Then the day shown does
  not change; and a vertical swipe on the list scrolls it.
- **AC-6** Nothing carries into other days
  Given an unfinished task planned yesterday, When tomorrow is shown, Then it is not listed; When today is
  shown, Then it is listed as carried over; When yesterday is shown, Then it is listed (its own day).
- **AC-7** Other days are live
  Given tomorrow is shown, When a task for tomorrow is added by another client and synced, Then it appears
  without any user action.
- **AC-8** Other days are editable
  Given tomorrow is shown, When a title is entered in the New task bar, Then the task is added at the end of
  tomorrow; and changing a tomorrow task's status from the check or sheet is saved.
- **AC-9** Foreground returns to today
  Given yesterday is shown, When the app goes to the background and returns, Then today shows; and given
  tomorrow is shown, When a reminder notification is tapped, Then today shows (scrolled to the task as in
  android-alarms).
- **AC-10** Long-press without moving opens the sheet
  Given a row, When it is long-pressed and released without moving, Then the action sheet opens and the
  order is unchanged.
- **AC-11** Drag reorders
  Given today's tasks A, B, C, When C is long-pressed and dropped between A and B, Then the list reads A, C,
  B at once, and after a restart of the app it still reads A, C, B.
- **AC-12** Drag makes a subtask
  Given top-level tasks A and B with no subtasks, When B is dropped on the right part of A, Then B shows as
  A's last subtask.
- **AC-13** Nest is refused where the Mac refuses it
  Given a task with subtasks, a repeating task, and a Done top-level task, When each is dragged over another
  row's right part (or a Done row's right part is used as target), Then no nesting happens; the drop acts as
  a gap reorder (or no change).
- **AC-14** Drag un-nests
  Given A with subtask A1, When A1 is dropped in a top-level gap after A, Then A1 is top-level right after A.
- **AC-15** Subtask reorder
  Given A with subtasks A1, A2, A3, When A3 is dropped between A1 and A2, Then A's subtasks read A1, A3, A2.
- **AC-16** Parent drags as a block
  Given A with subtasks A1, A2 and a task B after it, When A is dropped after B, Then the list reads B, A,
  A1, A2.
- **AC-17** Carried-over landing rule
  Given carried-over task X (from yesterday) and today's tasks A, B, When X is dropped between A and B, Then
  X is no longer carried over and today reads A, X, B; and When today's task A is dropped into the
  carried-over block, Then A is first among today's own tasks and keeps today.
- **AC-18** Completed tasks keep their day
  Given a task completed today that was planned yesterday is shown with completed visible, When it is
  dragged among today's own tasks, Then it keeps its day (no reschedule).
- **AC-19** Hidden completed tasks keep their order
  Given today's tasks A, D (Done, hidden), B in that order, When B is dropped above A, Then with completed
  shown the order reads B, A, D.
- **AC-20** Invalid drop changes nothing
  Given a lifted row, When it is released outside the list or on its starting place, Then no change is
  saved and the order is as before.
- **AC-21** Refused move shows the core's order
  Given a drag whose neighbours changed by a sync before the drop, When the core refuses the move, Then the
  list shows the core's order and the notice "Couldn't move the task — the list changed".
- **AC-22** Swipe right toggles Done
  Given an open task, When its row is swiped right past the threshold, Then it shows Done, stays visible 2 s,
  then hides (completed hidden); Given a Done task (completed shown), When swiped right, Then it is To do.
- **AC-23** Swipe right on a parent cascades
  Given A with open subtasks, When A is swiped right, Then A and its subtasks are Done (same as tapping A's
  check).
- **AC-24** Swipe left deletes with Undo
  Given a task, When its row is swiped left past the threshold, Then it disappears and the snackbar offers
  Undo for 8 s; When Undo is tapped, Then it (and its subtasks) is back in place.
- **AC-25** Short swipe snaps back
  Given a row, When it is swiped either way less than the threshold and released, Then nothing changes.
- **AC-26** Vertical gestures scroll
  Given a long list, When a mostly vertical gesture starts on a row, Then the list scrolls and the row
  doesn't swipe.
- **AC-27** TalkBack row actions
  Given TalkBack semantics, When a top-level row's custom actions are read, Then Move up (unless first),
  Move down (unless last), Make subtask of the task above (when nesting is allowed), Mark done, Delete are
  offered; a subtask row offers Move out of parent; and each action does the same as its gesture or sheet
  equivalent (Move up/down by one visible sibling with the landing rules).
- **AC-28** TalkBack header
  Given TalkBack semantics, When the header is read, Then the controls are named "Previous day", "Next day"
  (and "Today" away from today), and a day change is announced politely with the day's name.
- **AC-29** Remove animations
  Given Android animations are off, When a day changes, a row is dropped or a swipe commits, Then the result
  shows without slide or make-room motion.
- **AC-30** Speed
  Measured in-app on the benchmark build (AVD dayplan-spike, 10k tasks / ~500 rows today): Next/Previous day
  shows the new day's first rows ≤ 100 ms after the tap; a drop and a committed swipe show their result in
  the next frame (≤ 16.7 ms, one 60 Hz frame, from release to composed; amended at build); a drag through ~500 rows with autoscroll ≤ 3% janky
  frames. The same drag ≤ 1% on the Nord 4 is a human check at review.

## Edge cases & errors
- Midnight while today is shown → follows the new today (unchanged; AC-1 rows). While another day is shown →
  stays on that date (its label may change, e.g. "Tomorrow" → "Today"). Covered by AC-1/AC-2 labels.
- Drag while a sync changes the list: task gone → drag ends, no change; neighbours changed → AC-21.
- Drag to a spot where nesting isn't allowed → gap or no change (AC-13).
- Drop on its own position, outside the list → no change (AC-20).
- Swipe-delete then another edit → the Undo offer ends, as for a sheet delete (android-editing).
- Swipe starting at the screen edge → system back gesture (not testable in instrumented tests; human check).
- Drag across days (to the header or another day) → out of scope (feature 15).
- Tied ranks between the drop neighbours → the core refuses; AC-21's notice (no rebalance).

## Open questions
None.
