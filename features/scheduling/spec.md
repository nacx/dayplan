# Schedule, postpone and recurring tasks
Source: https://github.com/nacx/dayplan/issues/9 · Size: large · Format: full

## Problem
A task's day is fixed when it is created. The user cannot move it to another day, push it back
when it slips, or make it repeat. The scaffold also carries a `snoozed_until` field that nothing
uses, and the product has dropped snooze because postpone covers the same need.

## Goals
- Set a task's day in place, from a small date popover anchored to the task, or with one key.
- Postpone a task to a later day and count how many times it was postponed.
- Make a task repeat on a cadence. Each occurrence is its own task, and the series and its rule
  live in the core.
- Remove snooze from the API, the core, the store and the docs.
- Every action has a single-key shortcut, is optimistic, and can be undone without a confirmation.

## Non-goals
- Times of day, reminders, notifications. Time stays day-granular (tenet 8).
- Drag to another day. That belongs to the drag-and-drop work; this feature only adds the
  move semantics drag will reuse.
- Week and month views.
- Generating occurrences ahead of time, showing future occurrences beyond the next one, or
  editing individual future occurrences.
- Recurrence on subtasks. Only top-level tasks can repeat or be scheduled. Subtasks always
  carry their parent's day.
- Database backups (not considered for now).
- Rendering the carried-over glyph (separate work).

## Behavior

### Terms
- **Visible day** of an unfinished task: its `day`, or today when the task is carried over
  (its `day` is before today).
- **Series**: a recurrence rule plus the occurrences it generated. The **open occurrence** is
  the series' latest occurrence. A series has at most one open occurrence at a time.

### Date popover
- `d` on a focused top-level task, or a click on its date affordance, opens a small popover
  anchored to the row. Esc or a click outside closes it without changes. Choosing an option
  applies it, closes the popover and returns focus to the row.
- It offers: **Tomorrow** (visible day + 1), **Next week** (Monday of the following week),
  a **date picker** (a month grid navigable with the arrow keys, Enter to choose), the
  **cadence** section and, for a recurring task, **Stop repeating**.
- Each option has a single key inside the popover, shown next to it.
- `r` opens the same popover with focus in the cadence section.
- On a subtask, `d`, `p` and `r` do nothing.

### Schedule and postpone
- Choosing a day sets the task's `day`. Its subtasks move with it in the same change.
- If the new day is later than the task's visible day, the move is a **postpone**:
  `postpone_count` goes up by 1. Any other move (earlier, or the same day) only sets the day.
  Moving a carried-over task to today therefore makes it a plain today task without bumping.
- `p` postpones the focused task to its visible day + 1, without opening anything.
- A moved task goes to the end of the destination day's list.
- Completed tasks cannot be scheduled or postponed: the API rejects it (`FailedPrecondition`)
  and the UI keys do nothing on them.
- The task's pending status follows its new day (a task moved off today leaves the dock count;
  one moved to today or earlier joins it).
- Intent RPCs (ADR 0011): `ScheduleTask` (any day; the core decides whether it is a postpone),
  `PostponeTask` (visible day + 1). The API rejects an invalid date (`InvalidArgument`) and an
  unknown task (`NotFound`).

### Recurrence
- **Cadences:** daily; weekdays (Mon–Fri); weekly on one or more chosen weekdays; every N days
  (N 1–365); every N weeks (N 1–52, on the anchor's weekday); monthly on a day of the month
  (1–31; in a shorter month it falls on that month's last day).
- **Anchor:** the day of the task when the cadence is first set. Every-N rules count from it.
- **Setting a cadence** on a task makes it the series' open occurrence. Its day does not change,
  even if that day is not a cadence day.
- **Changing the cadence** applies to the series right away: the open occurrence keeps its day,
  and the next occurrence follows the new rule. The anchor becomes the open occurrence's day.
- **Generating:** when the open occurrence is completed or deleted, the core creates the next
  occurrence on the first cadence day strictly after both today and the occurrence's day.
  Nothing is generated when a day arrives. An unfinished occurrence carries over like any task,
  so occurrences never pile up.
- **Template:** the next occurrence copies the title, notes and priority of the occurrence it
  replaces, plus its subtasks (reopened, same titles, notes, priorities and order). Its phase is
  "todo" and its `postpone_count` is 0. It goes to the end of its day's list.
- Completing or deleting an occurrence that is no longer the open one generates nothing.
  Uncompleting an occurrence does not remove the one generated after it.
- **Each occurrence is its own task:** completing, postponing, reordering or editing it touches
  no other occurrence. Postponing the open occurrence moves only it; generation later uses its
  new day.
- **Stopping** (from the popover) ends the series: no more occurrences are generated, and all of
  its tasks become plain tasks (no glyph). Existing tasks are kept.
- **Display:** every task of an active series shows a quiet repeat glyph followed by a short
  cadence label, always visible next to the title: `↻ daily`, `↻ weekdays`, `↻ Mon Thu`,
  `↻ every 3d`, `↻ every 2w`, `↻ monthly 15`. The popover shows the current cadence.
- Intent RPCs: `SetRecurrence` (set or change the rule) and `StopRecurrence`. The API rejects an
  invalid rule (no weekday chosen, N out of range, day of month out of range) with
  `InvalidArgument`, and a cadence on a subtask with `FailedPrecondition`.
- The task returned by the API (snapshot, change events) carries its recurrence rule, so any
  client can render the glyph and the label.

### Undo
Every action above is one undo step. Undo restores everything it touched: the day, the
`postpone_count`, the subtasks' days, the rule, and any generated occurrence (which disappears
on undo and reappears with the same id on redo).

### Snooze removal
- `Task.snoozed_until` is removed from the API, with its field number and name reserved.
- The core no longer has the field, and a new migration drops the column. Existing data
  otherwise survives the migration unchanged.
- The docs no longer mention snooze.

## Acceptance criteria

### Schedule and postpone (API)
- **AC-1** Schedule to a later day postpones
  Given an unfinished top-level task on today with `postpone_count` 0
  When the client schedules it to today + 3
  Then the task's day is today + 3 and its `postpone_count` is 1.
- **AC-2** Schedule to an earlier day does not count
  Given an unfinished task on today + 5 with `postpone_count` 1
  When the client schedules it to today + 1
  Then its day is today + 1 and its `postpone_count` is still 1.
- **AC-3** Carried-over task: the visible day is today
  Given an unfinished task on today − 2 with `postpone_count` 0
  When the client schedules it to today
  Then its day is today and its `postpone_count` is 0;
  and when it is then scheduled to today + 1, its `postpone_count` is 1.
- **AC-4** Postpone moves to the visible day + 1
  Given an unfinished task on today + 2, and another carried over from today − 3
  When the client postpones each
  Then the first is on today + 3 and the second on today + 1, and each `postpone_count` went up by 1.
- **AC-5** Subtasks move with their parent
  Given a task with two subtasks
  When the client schedules the task to another day
  Then both subtasks have the new day.
- **AC-6** A moved task goes last in its new day
  Given a day D with tasks A and B in that order, and a task C on another day
  When C is scheduled to D
  Then the order of D is A, B, C.
- **AC-7** Rejected moves
  When the client schedules or postpones a completed task, a subtask, or an unknown id, or
  schedules to an invalid date
  Then the call fails with `FailedPrecondition`, `FailedPrecondition`, `NotFound` and
  `InvalidArgument` respectively, and nothing changes.
- **AC-8** Pending count follows the move
  Given a pending count of N that includes a task on today
  When that task is postponed
  Then the pending count is N − 1; and when it is scheduled back to today, it is N again.
- **AC-9** Undo and redo a move
  Given a task with subtasks that was postponed
  When the client undoes
  Then the task and its subtasks are back on their previous day with the previous
  `postpone_count`; and redo applies the move again.

### Recurrence (API)
- **AC-10** Set a cadence
  Given an unfinished top-level task on day D
  When the client sets the cadence "weekly on Mon and Thu"
  Then the task carries that rule, its day is still D, and a change event reports it.
- **AC-11** Completing the open occurrence generates the next one
  Given a daily series whose open occurrence is on today
  When it is completed
  Then a new unfinished task exists on today + 1, carrying the same rule.
- **AC-12** The next occurrence skips ahead past today
  Given a series whose open occurrence is carried over from an earlier day
  When it is completed today
  Then the next occurrence is on the first cadence day after today, and no occurrence exists
  for the cadence days that passed.
- **AC-13** Early completion goes past the occurrence's own day
  Given a "weekly on Mon" series whose open occurrence is on next Monday
  When it is completed today
  Then the next occurrence is on the Monday a week after it.
- **AC-14** Cadence day calculation
  For each cadence (daily; weekdays; weekly on chosen days; every N days; every N weeks;
  monthly on day 15; monthly on day 31 across February, a 30-day month and a 31-day month), given
  a known anchor and completion day, the next occurrence lands on the expected day.
- **AC-15** The next occurrence copies the template
  Given an open occurrence whose title, notes and priority were edited, with two subtasks (one
  completed), postponed twice
  When it is completed
  Then the next occurrence has the edited title, notes and priority, the two subtasks in the same
  order and both unfinished, phase todo, and `postpone_count` 0; earlier occurrences are unchanged.
- **AC-16** Deleting the open occurrence skips it
  Given a daily series whose open occurrence is on today
  When it is deleted
  Then it is gone and the next occurrence exists on today + 1.
- **AC-17** Occurrences are independent
  Given a series with a completed past occurrence and an open one
  When the open one is postponed, edited or reordered
  Then the past occurrence is unchanged; and when the open one is then completed, the next
  occurrence is computed from its postponed day.
- **AC-18** Only the open occurrence generates
  Given a series where occurrence A was completed (generating B)
  When A is uncompleted and completed again, or deleted
  Then no further occurrence is generated, and B still exists.
- **AC-19** Change the cadence
  Given a daily series whose open occurrence is on today
  When the cadence is changed to "every 3 days" and the occurrence is then completed
  Then the open occurrence's day did not change, and the next occurrence is on today + 3.
- **AC-20** Stop a series
  Given a series with a completed occurrence and an open one
  When the client stops it
  Then neither task carries a rule, both still exist, and completing the open one generates nothing.
- **AC-21** Invalid rules are rejected
  When the client sets weekly with no weekday, every 0 or 366 days, every 53 weeks, monthly day
  0 or 32, or any cadence on a subtask or an unknown task
  Then the call fails (`InvalidArgument`, `FailedPrecondition` for the subtask, `NotFound`) and
  nothing changes.
- **AC-22** Undo recurrence actions
  For each of: completing an open occurrence, deleting it, setting a cadence, changing it, and
  stopping a series — undo restores the previous state exactly (the generated occurrence is gone,
  the rule is as before) and redo restores the action, with the generated occurrence's id unchanged.
- **AC-23** Generation survives a restart
  Given a series with an open occurrence, after the app restarts on the same database
  When the occurrence is completed
  Then the next occurrence is generated by the same rule.

### Snooze removal
- **AC-24** Snooze is gone from the API
  The `Task` message has no `snoozed_until` field; field number 9 and the name are reserved, and
  `make breaking` passes against main.
- **AC-25** Migration keeps existing data
  Given a database created at the previous schema with tasks (including one with a snooze day
  and a `postpone_count`)
  When the app starts
  Then every task is still there with its other fields intact, and the snooze column no longer exists.

### UI (e2e)
- **AC-26** Date popover by key and click
  Given a focused top-level task
  When the user presses `d` (or clicks the row's date affordance)
  Then a popover anchored to the row shows Tomorrow, Next week, a date picker and the cadence
  section, each with its key; Esc closes it without changes and focus returns to the row.
- **AC-27** Schedule from the popover
  When the user picks Tomorrow, Next week, or a date from the picker by keyboard
  Then the task leaves the current day's list immediately, appears on the chosen day, and the
  popover closes.
- **AC-28** `p` postpones in place
  Given a focused task on today
  When the user presses `p`
  Then the task leaves today immediately and is on tomorrow; and Cmd+Z brings it back to its
  position on today.
- **AC-29** Set a cadence with `r` and see it
  Given a focused task
  When the user presses `r` and chooses a cadence
  Then the row shows the repeat glyph and the short cadence label without a reload.
- **AC-30** Completing a recurring task shows the next one
  Given a daily recurring task on today
  When the user completes it with `x`
  Then the next occurrence appears on tomorrow's list with the glyph and label; Cmd+Z removes it
  and reopens the completed one.
- **AC-31** Stop repeating
  Given a recurring task
  When the user chooses Stop repeating in the popover
  Then the glyph and label disappear immediately.
- **AC-32** No subtask scheduling
  Given a focused subtask
  When the user presses `d`, `p` or `r`
  Then nothing opens and nothing changes.

## Edge cases & errors
- Carried-over task (visible day = today): AC-3, AC-4.
- Moving to the same day: no bump (Behavior; covered by the rule in AC-2/AC-3).
- Completed task, subtask, unknown task, invalid date: AC-7, AC-21, AC-32.
- Pending count and midnight: AC-8. Generation is never triggered by a day arriving.
- Monthly day 29–31 in short months: AC-14.
- Cadence set on a non-cadence day: AC-10 (day unchanged).
- Completing an occurrence ahead of its day: AC-13.
- Uncomplete/re-complete of a non-open occurrence: AC-18.
- Deleting an occurrence: AC-16; undo: AC-22.
- Persistence across restart: AC-23.
- Snapshot range: a generated occurrence beyond the client's loaded range appears when the
  client navigates there (existing range extension; no new AC).
- Optimistic failure: a rejected command rolls back the optimistic change (existing ADR 0014
  behaviour, applied to the new ops; covered by the overlay's unit tests).

## Open questions
None.

## Users & scenarios
- A single user on macOS planning their day: pushes an unfinished task to tomorrow with `p`;
  moves a task to next week from the popover; makes "weekly review" repeat every Friday and
  ticks it off each week; stops a habit that no longer applies.

## Rollout & migration
- One new SQLite migration drops `snoozed_until_day` and adds what the recurrence rule needs.
  `0001_init.sql` is not edited. Migrations run at startup, as today.
- Proto: `snoozed_until` removed with `reserved 9; reserved "snoozed_until";`. All other changes
  are additive (new RPCs, new fields), so `buf breaking` stays clean.
- No feature flag: a single-user local app.
- Docs updated: `docs/architecture.md` (domain model, schedule/postpone/recurrence rules, no
  snooze), `docs/tenets.md` if it mentions snooze.

## Observability & success metrics
- No telemetry (data never leaves the machine). Benchmarks keep a command (including one that
  generates an occurrence) within the existing command budget (`make bench`).
- The UI reflects every action within one frame (optimistic), per tenet 9.

## Security & privacy considerations
- Local only; no new trust boundary. Inputs are validated at the API (protovalidate plus core
  checks): dates, N ranges, weekday sets, day of month.
