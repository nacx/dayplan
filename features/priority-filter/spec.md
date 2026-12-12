# Filter tasks by priority
Source: https://github.com/nacx/dayplan/issues/30 · Size: small · Format: lean

## Problem
There is no way to see only the tasks of one priority. The `/` filter matches text only. In a busy
day, week or month, finding "what's high priority" (or "what still has no priority") means
scanning every dot by eye.

## Depends on
**priority-marker (#32)** builds the per-priority counter in the header. It is display-only and
placed next to "N open" (calendar views: after the period label). This feature makes that counter
the filter control. It is built on #32's code once #32 lands. Where this spec changes #32's counter,
it says so explicitly (AC-13 interactivity, AC-12 hiding, the 3 levels).

## Goals
- Clicking a priority's counter (or pressing its digit key) shows only the tasks of that priority,
  in place, in the current view. Doing it again shows all tasks again.
- 'No priority' can be filtered like any level.
- The priority filter works with the existing `/` text filter, in the list, week and month views.

## Non-goals
- A filter syntax in the `/` bar (e.g. `!high`), a dropdown, or any other control.
- Selecting several priorities at once, or "this priority and above". One priority at a time.
- Sorting by priority.
- Any API, core or data change beyond one optional `priority` on AddTask (AC-16, revised at the
  design gate). The filter itself is a UI projection of the loaded tasks, like `/`. It never
  triggers a load: matching tasks on days not loaded yet appear when they load.
- Remembering the filter across app restarts (it lives in memory, like `/`).
- Changing where the counter sits, how it looks or what it counts, beyond the changes listed in
  Depends on. #32 owns those, and this feature follows #32's design.

## Behavior
- **Levels.** The counter has four levels, in order: high, medium, low, **none**. This feature adds
  "none". It counts open tasks without priority and is drawn as the faint empty ring.
- **Select.** Clicking a level's counter, or pressing its key with focus on the rows, makes it the
  active priority filter. The keys are `3` high, `2` medium, `1` low and `0` none. Selecting another
  level replaces the active one. Clicking the active level, or pressing its key again, clears it.
- **What it shows.** While a level is active, every view shows only the rows whose priority equals
  it:
  - the day list, and every week/month cell, including what sits behind a month cell's "+N more";
  - done rows too, when "show completed" is on (they stay dimmed). When it is off, done rows stay
    hidden as today, apart from their grace period.
- **With `/`.** The priority filter and the `/` text filter combine: a row must match both. Either
  one can be set or cleared without touching the other.
- **Scope in time.** The filter stays active across day, week and month navigation and view
  switches, like `/`. It is not persisted.
- **Indication.** The active level's counter is highlighted, and the other levels are dimmed. While
  a level is active, the counter is always shown, even when every count is 0 (this changes #32's
  "hidden when all are 0").
- **Counts.** The counts follow #32's rules (open tasks the view shows, after the `/` filter) and
  ignore the active priority filter. So each counter tells how many tasks switching to it would
  show.
- **Clearing.** Esc on the rows with no row selected clears both the priority filter and the `/`
  filter, which extends today's Esc behaviour.
- **Re-prioritising a shown row.** A row whose priority changes (`p`, Shift+P or a dot click) so
  that it no longer matches stays visible with its new dot for the same grace period as a completed
  task (~600 ms), then hides. Several presses of `p` within the grace keep it visible. Undo restores
  the priority, and the row shows again.
- **Adding while filtered.** A task added while a level is active (`n`, Enter, or a click on the
  empty line) gets that priority ("none" gives none), so it stays visible in the filtered view.
- **Subtasks (day list; revised 2026-12-06 after subtasks shipped).** They follow the `/` filter's
  rule:
  - A subtask whose priority matches shows under its parent. When the parent doesn't match, the
    parent shows as a dimmed context row with only its matching subtasks below it, even if it is
    collapsed.
  - A parent that matches shows with all its subtasks, as with `/`.
  - With both filters on, "matches" means matching both.
  - The counts stay top-level only, as priority-marker defines them.
  - Week and month cells show top-level tasks only, as with `/`.
- **Swipe previews.** The preview of the next or previous day or period shows the same filtered rows
  as the live page.
- **Opening a task from a reminder.** If the priority filter would hide the task, the filter is
  cleared, as `/` already is.
- **Empty result.** When no row matches, the day list shows its existing "No matches." line. Week
  and month cells are simply empty, as with `/`.
- **Selection.** When the filter hides the selected row, selection behaves as it does when `/`
  hides it. Drag and drop and Alt+↑/↓ keep working against the day's full order, as with `/`.
- **Keys.** The digit keys are ignored while a text field has focus, so typing digits in a title or
  in `/` is unaffected. They appear in the views' key-hint footers and in the key table in
  `docs/design.md`.
- **Accessibility.** Each level is a button (this changes #32's "not interactive / never takes
  focus"). It has `aria-pressed` and an accessible name that keeps #32's wording plus the action,
  e.g. `Filter by high priority: 2 open tasks`.

## Acceptance criteria
The e2e clock is fixed at Tuesday 2026-12-01, so Monday's unfinished tasks carry over into Tuesday's
list.

- **AC-1** Click a counter to filter the day list
  Given today's list with high, medium, low and no-priority tasks
  When the user clicks the high counter
  Then only the high-priority rows are shown, the high counter is pressed (`aria-pressed=true`), and
  the other levels are not pressed.
- **AC-2** Digit keys mirror the counters
  Given the same list with focus on the rows
  When the user presses `2`, then `1`, then `0`, then `3`
  Then after each press only the medium, low, no-priority and high rows respectively are shown, and
  that level's counter is the pressed one.
- **AC-3** Toggling off
  Given the high filter is active
  When the user clicks the high counter again, or (in a second run) presses `3` again
  Then every row is shown again and no level is pressed.
- **AC-4** "None" level
  Given a day with open tasks without priority
  When the view is shown
  Then the counter shows a fourth "none" level, after low, with the count of those open tasks; and
  activating it shows only the tasks without priority.
- **AC-5** Works in week and month views
  Given tasks of several priorities across a week, and a month cell with more than its visible
  capacity of tasks
  When the user activates the medium filter in the week view, then switches to the month view
  Then every cell shows only medium rows, the month cell's "+N more" counts only medium rows, and the
  filter is still active after the switch.
- **AC-6** Persists across navigation
  Given the low filter is active in the day list
  When the user steps to the next day with → and back with ←
  Then the low filter is still active and both days show only low rows.
- **AC-7** Combines with `/`
  Given high tasks titled "deploy api" and "lunch", and a medium task titled "deploy ui"
  When the user types `/deploy` and activates the high filter
  Then only "deploy api" is shown; clearing the priority filter shows "deploy api" and "deploy ui";
  and with high active again, clearing the `/` text shows "deploy api" and "lunch".
- **AC-8** Counts ignore the priority filter
  Given a list with 2 high and 3 medium open tasks
  When the high filter is active
  Then the high counter still shows 2 and the medium counter still shows 3.
- **AC-9** Counter stays visible while filtering
  Given the high filter is active on a day with one open high task
  When the user completes that task (and its grace period ends)
  Then the counter is still shown, with high 0 pressed, and the list shows "No matches."; and
  clearing the filter then hides the counter if every count is 0.
- **AC-10** Done tasks with show completed
  Given a day with one done high task and one open high task, and "show completed" on
  When the high filter is active
  Then both rows are shown, the done one dimmed; and with "show completed" off only the open one is
  shown.
- **AC-11** Re-prioritising a filtered row
  Given the high filter is active and a high row is selected
  When the user presses `p` (it becomes none)
  Then the row stays visible with the new dot for the grace period, then hides; pressing `p`
  repeatedly within the grace keeps it visible; and Cmd+Z after it hid restores it as high and shows
  it again.
- **AC-12** Adding while filtered
  Given the medium filter is active
  When the user adds a task with `n` and types a title
  Then the new task has medium priority and stays visible; and with the "none" filter active, a new
  task has no priority. A single Cmd+Z removes the new task (one undo step).
- **AC-13** Esc clears
  Given the low filter and a `/` text filter are both active, and no row is selected
  When the user presses Esc on the rows
  Then both filters are cleared and every row is shown.
- **AC-14** Digits don't fire while typing
  Given a level is active (or none is)
  When the user types "3" or "0" in a task title or in the `/` bar
  Then the digit is inserted as text and the priority filter does not change.
- **AC-15** Accessible buttons
  Given the counter is shown
  When the user tabs to a level and presses Space or Enter
  Then it toggles that level's filter like a click; each level has `aria-pressed` and an accessible
  name like `Filter by high priority: 2 open tasks`.

- **AC-17** Subtasks follow the `/` rule (added 2026-12-06)
  Given today's list with a low parent "Release" that has a high subtask "Tag build" and a low
  subtask "Notes", and a high parent "Budget" that has a low subtask "Receipts"
  When the user activates the high filter
  Then "Release" shows as a dimmed context row with only "Tag build" below it; "Budget" shows with
  "Receipts" below it; and the high counter counts "Budget" only (top-level).
- **AC-18** Reminder reveal clears a hiding priority filter (added 2026-12-06)
  Given the high filter is active and a low task's reminder fires
  When the user opens the task from the reminder
  Then the priority filter is cleared and the task is shown and selected; with a matching task,
  the filter stays.
- **AC-16** AddTask takes an optional priority (API; added at the design gate)
  Given the API
  When a client calls AddTask with `priority` HIGH (or MEDIUM, LOW)
  Then the created task has that priority in the response, in later reads and in the change
  stream; omitting `priority` (or sending PRIORITY_UNSPECIFIED) creates a task with no priority,
  as today; an undefined enum value is INVALID_ARGUMENT and creates nothing; and one Undo removes
  the task in a single step.

## Edge cases & errors
- Echoes (one task shown in two cells) → filtered like any row (AC-5); counts follow #32 (AC-8).
- "+N more" in month cells → AC-5.
- Carried-over tasks on today → filtered like any row (AC-1 runs on today's list, with carry-over).
- No matching rows → AC-9 ("No matches." in the list, empty cells in the grid).
- All counts 0 while active → AC-9. All counts 0 while inactive → hidden as in #32.
- Done tasks, grace period, show completed → AC-9, AC-10.
- Priority change on a shown row, and undo → AC-11. Adding while filtered → AC-12.
- Typing digits → AC-14. Esc → AC-13.
- Selected row hidden by the filter → same behaviour as `/` (no new AC: unchanged behaviour).
- Days not loaded yet → out of scope: matches appear when the days load (Non-goals).
- Subtasks (matching child under a non-matching parent, matching parent with non-matching
  children, collapsed parents) → AC-17. Grids show top-level only, as with `/`.
- Swipe previews → same rows as the live page (covered by AC-1/AC-5's views; checked in e2e).
- Reminder opening a filtered-out task → AC-18.
- Errors: none new. Filtering is local and cannot fail. A priority set on a new task while filtered
  uses the existing priority error handling.

## Open questions
- None. Conductor defaults (Esc clears both filters, new tasks take the active priority, accessible
  name wording) are listed in settled.md and can be changed at the gate.
- Build ordering: the build starts once #32 has landed (or on top of its branch). The plan-gate
  sync step checks this (owner: conductor).
