# Android calendar (week agenda, month grid, move to another day)
Source: mobile roadmap feature 15 ("Calendar"); deferrals from android-gestures (jump to any date, drag onto another day); two fixes found on the Nord 4 · Size: medium · Format: lean

## Problem
On the phone, the Today screen shows one day at a time and moves one day per tap of ‹ ›. There is no way to
jump to a date weeks away, to see how busy the coming days are, or to move a task to another day. The Mac
does all of this with its week and month views and drag between days. The user mainly wants to drag tasks
between the days of a week.

Two defects in android-gestures are fixed here too. The "Today" pill partly covers the date in the header.
The "Subtask of …" hint is hidden under the lifted row while dragging.

## Goals
- A **week agenda**: the 7 days of a week in one scrolling list, fully editable, where a task can be dragged
  into another day at a chosen position.
- A **month grid**, unfolded in place from the date in the header, to see how busy each day is and jump to
  any date. Tasks can also be dropped on its days.
- A **"Move to day…"** action in the row's sheet. It is also the TalkBack path for moving to another day.
- Days change only with taps. The header's day swipe is removed.
- The header date is always fully readable, and the nesting hint is always visible while it applies.
- Same speed budgets and TalkBack support as Today.

## Non-goals
- A month view that lists task titles in its cells (cells show counts only). There is no year view.
- Undo or a notice for moves to another day. As in android-gestures, only delete has Undo.
- Dragging past the edges of the shown week or month to reach the next one. Drags target what is on screen.
- Showing recurring occurrences that don't exist yet. Only real tasks render, as on the Mac.
- The search/filter, times of day, and multi-day tasks.
- Detail views, rename, notes, links, series, and setting reminders (16), and the widget (17).
- Rank rebalancing on tied ranks (a known limit, ADR 0017).

## Behavior

### Views and switching
- Two views: **Day** (the current Today list) and **Week** (the agenda). The **month grid** is not a third
  list. It is a panel that unfolds in place under the header, from either view.
- Switching between Day and Week takes one tap and needs no new screen or modal. The control's look and
  place are a visual choice, settled in design from the prototype's options.
- Day and Week share the **shown day**. Week shows the Monday–Sunday week that contains it. Switching keeps
  the shown day, so Day → Week → Day comes back to the same day.
- The last view (Day or Week) is remembered across launches. When the app returns to the foreground, or a
  reminder notification is tapped, it keeps that view, shows today (today's week in Week), and folds the
  month grid. A notification tap still scrolls to its task, as in android-alarms.
- In Day, ‹ › step one day. In Week, they step one week. The Today control shows whenever today is not in
  view: in Day when another day is shown, in Week when another week is shown. It goes back to today.
  Navigation is unbounded.
- The header names what is shown. In Day this is "Today", "Yesterday", "Tomorrow", or the locale's weekday
  and date (unchanged). In Week it is the week's range (e.g. "21 – 27 Dec", with the month and year as
  needed).
- **The header no longer pages days by swipe.** A horizontal swipe on the header does nothing. This
  replaces android-gestures' header swipe (its AC-4).
- With completed tasks shown or hidden, the same rule applies in both views. The counts row describes the
  shown day in Day and the shown week in Week (open / done for the period).

### Week agenda
- The agenda lists the 7 days Monday to Sunday, top to bottom. Each day has a section heading with its
  weekday and date, its unfinished-task count (open + in progress), and a Today marker on today. The heading is followed by that day's
  rows. A day with no tasks still shows its heading and an empty drop area.
- **What a day lists** is exactly what Day would list for that date: its own tasks in their order, plus
  tasks completed that day. Unfinished tasks from earlier days show under their own day **and** under today
  with the carried glyph (Mac parity). Dragging either copy moves the same task.
- When Week opens, or steps to another week, it scrolls so that the shown day's section is at the top.
  For the current week that is today.
- Rows are the same rows as in Day, with every action:
  - check, sheet, priority, and delete;
  - swipe Done / Delete, with the existing Undo for delete;
  - drag to reorder, nest and un-nest within a day, with android-gestures' landing rules.
- Each day section has a way to add a task to the end of that day. The exact affordance is settled in
  design, in place and with no modal.
- **Drag across days.** A lifted row can be dropped:
  - between two rows of another day's section, where it lands at that position on that day;
  - on a day's heading or empty area, where it lands at the end of that day.

  A drop in a top-level gap of another day makes the task top-level there, so a subtask leaves its parent.
  A drop between another parent's subtasks nests it there, with the same nesting conditions as in Day.
- A moved task's subtasks move with it. A carried-over task that lands on a day takes that day as its own.
  A completed task can be reordered within its day but not dropped on another day: no drop line shows
  there, and releasing there changes nothing. Postpone counting follows the core's existing rule for
  moves (scheduling).
- While dragging near the top or bottom edge, the agenda scrolls, so any day of the week can be reached.
- The move shows the frame after the drop, before the core confirms. If the core refuses it, the agenda
  shows the core's state and the existing quiet notice "Couldn't move the task — the list changed".

### Month grid
- Tapping the date in the header unfolds a month grid in place under the header and pushes the list down.
  Tapping the date again folds it.
- The grid shows the Monday–Sunday weeks that cover the month (4–6 rows). The weekday initials sit on top,
  and the month and year are named. Days of the neighbouring months fill the first and last weeks, shown
  quieter but usable.
- Each cell shows:
  - the day number;
  - a Today marker on today;
  - a selected-day mark on the shown day;
  - a small mark of the day's unfinished tasks (open + in progress) when there are any (amended at design:
    in progress counts too; the visual form is the chosen option's). The count covers the same tasks that
    day's list shows, so today's includes carried-over tasks.
- While the grid is open, ‹ › step one month. A horizontal swipe on the grid pages one month in either
  direction, whatever its length or speed. The Today control returns the grid to today's month. Paging the
  grid does not change the shown day.
- Tapping a day folds the grid and shows that day: in Day, that day's list; in Week, that day's week,
  scrolled to its section.
- **Drop on a day.** While the grid is open, a row from the list below can be long-pressed and dropped on a
  day cell. The task moves to the end of that day, with its subtasks, under the landing rules above. The
  target cell is marked while hovered. A completed task can't be dropped on a cell. Dropping on the shown
  day's own cell changes nothing. A refused move gets the same notice as above.
- Counts update live as tasks change, from this phone or a sync.

### Move to day…
- The row's action sheet offers **"Move to day…"** for any task that isn't completed. It shows a month
  grid (the same cells and paging, in place in the sheet) on the task's current day. Picking another day
  moves the task to the end of that day, with its subtasks. A subtask leaves its parent. Picking the task's
  own day, or dismissing the sheet, changes nothing.
- The moved task leaves the shown day's list at once (optimistic), as for any change that removes it from
  view.

### Header and drag hint fixes
- **Header date.** In every header state (Day or Week; Today control shown or not; month grid open or
  not; sync glyph shown), the date or range label is fully readable and covered by nothing. The Today
  control, ‹ ›, the view switch and the sync glyph must fit without overlapping it. This must hold at a
  360 dp wide screen with font scale 1.5 and with the longest label the locale produces. Design decides
  how: a shorter form, wrapping, or a second line. The label is never truncated mid-word.
- **Nesting hint.** While a drag is over a nest zone, the "Subtask of …" hint is visible and not covered by
  the lifted row or by the finger's position (where it lands on the screen) for as long as the zone is
  active. It disappears when the zone is left. This applies in Day and in Week.

### TalkBack
- "Move to day…" is in the visible sheet and is also offered as a custom action on each row where it
  applies.
- The view switch's options are labelled "Day view" and "Week view", with the selected one stated. In
  Week, ‹ › are labelled "Previous week" and "Next week". While the grid is open they are "Previous month"
  and "Next month".
- The date label is announced as a button that shows or hides the month ("Show month" / "Hide month").
- Week day headings are headings (TalkBack heading navigation moves between days). Each reads its weekday,
  date, "today" when it applies, and the open count.
- Month cells read as "Wednesday 23 December, 2 unfinished tasks", plus "today" or "selected" when they apply.
- A change of period (week or month) is announced politely with its name.

### Motion and speed
- With "Remove animations" on, the grid folds and unfolds instantly, and weeks, months and days change
  with no slide.
- Each of these shows within 100 ms, with ~1,000 tasks where ~500 carry into today:
  - switching Day ↔ Week;
  - stepping a week;
  - opening the grid;
  - paging a month;
  - picking a day.

  This is measured end to end on the benchmark build, as android-gestures AC-29.
- A cross-day drop shows its result the next frame (≤ 16.7 ms), timed in-app (EditTiming).
- Dragging through a week of ~500 rows stays within the scroll budget: ≤ 3 % janky frames on the AVD, and
  ≤ 1 % on the Nord 4 as a human check.

## Acceptance criteria
- **AC-1** Week shows the shown day's week
  Given Day shows today (Tuesday 22 Dec), When Week is chosen, Then the agenda lists Mon 21 to Sun 27 Dec in
  order, each with a heading. Today's heading is marked, and the header reads the week's range.
- **AC-2** Week lists each day like Day does
  Given tasks on several days of the current week, an unfinished task from Monday, and a task completed on
  Wednesday (completed shown), When Week shows, Then each section lists exactly the rows Day shows for that
  date, in the same order. Monday's unfinished task shows under Monday and, with the carried glyph, under
  today. The completed task shows under Wednesday.
- **AC-3** Switching keeps the shown day
  Given Day shows 15 Jan, When Week is chosen and then Day, Then Week shows 11–17 Jan scrolled to 15 Jan,
  and Day shows 15 Jan again.
- **AC-4** Week paging and Today
  Given Week shows the current week, When Next is tapped, Then the next week shows and a Today control
  appears. When Today is tapped, Then the current week shows and the control disappears.
- **AC-5** View remembered; foreground shows today
  Given Week was chosen and a later week is shown, When the app is restarted, Then it opens in Week on the
  current week. Given Week on a later week with the grid open, When the app goes to the background and
  returns, Then it shows the current week in Week with the grid folded.
- **AC-6** Drag across days in the week
  Given Week with Mon: A, B and Wed: C, D, When A is dropped between C and D, Then Wednesday reads C, A, D
  and Monday reads B, at once and after a restart.
- **AC-7** Drop on an empty day or heading lands at the end
  Given Week with Thursday empty and Friday: E, When a task is dropped on Thursday's empty area, Then it is
  Thursday's only task. When another is dropped on Friday's heading, Then Friday reads E then that task.
- **AC-8** Cross-day drops carry subtasks and un-nest subtasks
  Given A with subtasks A1, A2 on Monday, When A is dropped on Wednesday, Then A, A1 and A2 are all on
  Wednesday. Given B with subtask B1 on Monday, When B1 is dropped in a top-level gap of Tuesday, Then B1
  is a top-level task on Tuesday and B has no subtasks.
- **AC-9** Carried-over and completed tasks across days
  Given an unfinished task X from Monday shown under Monday and under today, When either copy is dropped on
  Friday, Then X shows only under Friday (no longer carried). Given a completed task, When it is dragged
  over another day, Then no drop line shows, and releasing there leaves it on its day.
- **AC-10** Week rows are fully editable
  Given Week, When a task's check is tapped, a row is swiped right, a row is swiped left and Undo is tapped,
  a row is reordered and nested within its day, and a task is added to Thursday's section, Then each change
  is saved and shows in Day for that date.
- **AC-11** Week is live
  Given Week shows the current week, When another client adds a task for Thursday and it syncs, Then it
  appears under Thursday without any user action, and Thursday's count updates.
- **AC-12** Refused cross-day move
  Given a drag in progress across days, When the core refuses the move (the list changed meanwhile), Then
  the agenda shows the core's state and the notice "Couldn't move the task — the list changed".
- **AC-13** Date tap unfolds the month grid
  Given Day on today, When the date is tapped, Then a month grid for December 2026 unfolds under the header.
  It starts on Monday with neighbouring-month days shown quieter, marks today and the shown day, and the
  list stays below it. When the date is tapped again, Then the grid folds.
- **AC-14** Month cells show unfinished counts (amended at design: open + in progress)
  Given today with 2 open tasks of its own and 1 carried over, a day next week with 2 open tasks, 1 in
  progress and 1 completed, and an empty day, When the grid shows, Then today's cell marks 3, next week's day
  marks 3, and
  the empty day shows no count. When a task is added to the empty day from another client, Then its cell
  shows 1 without user action.
- **AC-15** Month paging
  Given the grid open on December 2026, When › is tapped, Then January 2027 shows. When a right swipe is
  made on the grid, Then December 2026 shows again (one month per swipe). When › is tapped twice and then
  Today, Then December 2026 shows. The shown day doesn't change while paging.
- **AC-16** Picking a day
  Given Day with the grid open, When 5 Feb 2027 is picked (after paging), Then the grid folds and Day shows
  5 Feb 2027. Given Week with the grid open, When a day is picked, Then the grid folds and Week shows that
  day's week, scrolled to its section.
- **AC-17** Drop on a month cell
  Given Day on today with the grid open and today's tasks A, B, When A is long-pressed and dropped on the
  cell of the 30th (which has task Z), Then A leaves today's list at once, and the 30th reads Z, A. The 30th
  cell's count goes up and today's goes down. Dropping a task on today's own cell changes nothing, and a
  completed task can't be dropped on a cell.
- **AC-18** Move to day… from the sheet
  Given an open task T with subtask T1 on today, When "Move to day…" is chosen in T's sheet and the 24th is
  picked, Then T and T1 are on the 24th at its end, and T leaves today's list. Given a subtask, When it is
  moved this way, Then it is top-level on the picked day. Given a completed task, Then its sheet has no
  "Move to day…". Picking the task's own day, or dismissing, changes nothing.
- **AC-19** No header swipe
  Given Day on today, When a long fast horizontal swipe is made on the header in either direction, Then the
  day shown doesn't change (android-gestures AC-4 is retired).
- **AC-20** Header date is never covered
  Given a 360 dp wide screen at font scale 1.5, When the header shows each of: Day on today, Day on a
  weekday away from today (Today control shown, e.g. "Wednesday 30 December"), Week on another week (Today
  control shown), and the grid open, with the sync glyph shown, Then the date/range label's bounds overlap
  no other header control and its full text is displayed (not ellipsized).
- **AC-21** Nesting hint stays visible during the drag
  Given top-level tasks A and B, When B is lifted and held over A's right part (in Day, and again in Week),
  Then the "Subtask of A" hint is displayed. Its bounds don't intersect the lifted row's bounds or the
  finger's position, for every frame while the zone is active. When the finger moves back to a gap, Then
  the hint is gone.
- **AC-22** TalkBack
  Given TalkBack, Then:
  - the view switch reads "Day view" / "Week view" with its selection state;
  - the date reads as a button "Show month" / "Hide month";
  - in Week, ‹ › read "Previous week" / "Next week", and with the grid open "Previous month" / "Next month";
  - week day headings are headings that read the weekday, date, "today" and the open count;
  - a month cell reads e.g. "Wednesday 23 December, 2 unfinished tasks";
  - each open row offers the custom action "Move to day…";
  - a week or month change is announced.
- **AC-23** Reduced motion
  Given "Remove animations" on, When the grid unfolds or folds, a week or month is stepped, or Day ↔ Week is
  switched, Then the change shows with no animation.
- **AC-24** Speed
  Given ~1,000 tasks of which ~500 carry into today, on the benchmark build, Then each of these shows its
  result within 100 ms end to end: switching Day ↔ Week, stepping a week, opening the grid, paging a month,
  and picking a day. A cross-day drop composes its result within 16.7 ms, timed in-app (EditTiming).
  Dragging through the current week's ~500 rows stays ≤ 3 % janky frames on the AVD. The Nord 4's ≤ 1 % is
  a human check.

## Edge cases & errors
- Months of 4, 5 or 6 weeks, and February in a leap year, are covered by AC-13/15 through the grid rule
  (Monday-start whole weeks).
- A week that spans two months or years, such as 28 Dec – 3 Jan, gets a header range naming both, and its
  sections show the right dates (AC-3/4 with a cross-year week in the tests).
- The dragged task is deleted or changed by a sync mid-drag: same as android-gestures (the drag ends with
  no change if the task is gone, otherwise it applies to the latest state).
- A drop into a past day is allowed (Mac parity). The task becomes that day's, and if it is unfinished it
  then also carries into today.
- A repeating task moved to another day follows the core's existing move rule for series. Nothing new is
  added here.
- The core refuses a move: AC-12 (same notice for month-cell drops and "Move to day…").
- The Today control and the open grid together: the Today control returns the grid to today's month
  (AC-15) and does not fold it.
- Midnight passes while Week shows the current week: today's marker and the carried-over set follow the new
  today (as Day already does).

## Open questions
- None. The Day/Week switch control and the per-day add affordance in Week are visual choices for the
  design prototype (user).
