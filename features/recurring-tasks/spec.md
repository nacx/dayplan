# Recurring tasks
Source: https://github.com/nacx/dayplan/issues/9 (narrowed to recurrence and snooze removal) · Size: large · Format: full

## Problem
A task cannot repeat. Habits and routines ("weekly review", "pay rent") have to be typed again
every time. The scaffold also carries a `snoozed_until` field that nothing uses. The product
dropped snooze, and moving a task to another day is now done by dragging it there (#29).

## Goals
- Make a top-level task repeat on a cadence, set in place from a small popover anchored to the
  task (`Shift+R`, or a click on the row's repeat glyph).
- Each occurrence is its own task. The series and its rule live in the core.
- The user can see on the row that a task repeats, and its cadence.
- Remove snooze from the API, the core, the store and the docs.
- Every action is optimistic and can be undone without a confirmation.

## Non-goals
- Scheduling or postponing to another day from a popover or a key (drag between days covers it),
  and the `d` key. `p`/Shift+P stay priority.
- Changing drag (MoveTask): it does not bump `postpone_count`. `postpone_count` stays as is.
- Times of day, reminders, notifications. Time stays day-granular (tenet 8).
- Generating occurrences ahead of time, showing future occurrences beyond the next one, or
  editing individual future occurrences.
- Recurrence on subtasks. Only top-level tasks can repeat.
- Copying subtasks' links to the next occurrence.
- Database backups.

## Behavior

### Terms
- **Series**: a recurrence rule plus the occurrences it generated. The **open occurrence** is
  the series' latest occurrence. A series has at most one open occurrence at a time.

### Repeat popover
- `Shift+R` on a focused top-level task, or a click on its repeat glyph, opens a small popover
  anchored to the row. Esc or a click outside closes it without changes, and focus returns to
  the row.
- The repeat glyph button: on a task that doesn't repeat, it shows with the row's quiet controls
  (on hover or when the row is selected). On a recurring task, the always-visible `↻ <label>`
  is itself the button.
- The popover lists the six cadence kinds as a radio group, each with its key: **Daily** `1`,
  **Weekdays** `2`, **Weekly on…** `3`, **Every N days** `4`, **Every N weeks** `5`,
  **Monthly on day…** `6`. Daily and Weekdays apply at once and close the popover. `3`–`6` open
  a one-line inline editor (weekday toggles, or a number) with a **Set ↵** button; Enter applies
  and closes.
- For a recurring task the popover shows the current cadence selected and its values filled
  in, and offers **Stop repeating** (`s`).
- On a subtask, `Shift+R` does nothing and there is no glyph button. On a completed task that is not
  in an active series, `Shift+R` does nothing.

### Recurrence
- **Cadences:** daily; weekdays (Mon–Fri); weekly on one or more chosen weekdays; every N days
  (N 1–365); every N weeks (N 1–52, on the anchor's weekday); monthly on a day of the month
  (1–31; in a shorter month it falls on that month's last day).
- **Anchor:** the day of the task when the cadence is first set. Every-N rules count from it.
- **Setting a cadence** on a task makes it the series' open occurrence. Its day does not change,
  even if that day is not a cadence day.
- **Changing the cadence** (from any task of the series) applies to the series right away: the
  open occurrence keeps its day, and the next occurrence follows the new rule. The anchor becomes
  the open occurrence's day.
- **Generating:** when the open occurrence is completed or deleted, the core creates the next
  occurrence on the first cadence day strictly after both today and the occurrence's day.
  Nothing is generated when a day arrives. An unfinished occurrence carries over like any task,
  so occurrences never pile up.
- **Template:** the next occurrence copies the title, notes and priority of the occurrence it
  replaces, its outgoing links (same kind and target), and its subtasks (reopened, same titles,
  notes, priorities and order). Its phase is "todo" and its `postpone_count` is 0. It goes to the
  end of its day's list. Links pointing at the old occurrence stay on it.
- Completing or deleting an occurrence that is no longer the open one generates nothing.
  Uncompleting an occurrence does not remove the one generated after it.
- **Each occurrence is its own task:** completing, dragging to another day, reordering or editing
  it touches no other occurrence. Dragging the open occurrence to another day moves only it;
  generation later uses its new day.
- **Stopping** ends the series: no more occurrences are generated, and all of its tasks become
  plain tasks (no glyph). Existing tasks are kept.
- **Nesting:** a task of an active series cannot become a subtask.
- **Display:** every task of an active series shows a quiet repeat glyph followed by a short
  cadence label after the title (like the In progress tag): `↻ daily`, `↻ weekdays`,
  `↻ Mon Thu`, `↻ every 3d`, `↻ every 2w`, `↻ monthly 15`. Compact rows in the week and month
  views show the glyph only; full rows show the glyph and the label.
- Intent RPCs (ADR 0011): `SetRecurrence` (set or change the rule) and `StopRecurrence`. The API
  rejects an invalid rule (no weekday chosen, N out of range, day of month out of range) with
  `InvalidArgument`; a cadence on a subtask, or on a completed task outside an active series, with
  `FailedPrecondition`; an unknown task with `NotFound`.
- The task returned by the API (snapshot, responses, change events) carries the id of its series,
  and the series (its rule) travels beside the tasks in the same message, so any client can render
  the glyph and the label. A task repeats while its series is listed; stopping a series reports it
  as removed, without re-sending its tasks. Changing or stopping a rule sends the series once,
  whatever the series' age. The generated occurrence is returned by the
  core (response and change event); the UI does not predict it.

### Undo
Every action above is one undo step. Undo restores everything it touched: the rule, and any
generated occurrence (which disappears on undo and reappears with the same id on redo).

### Snooze removal
- `Task.snoozed_until` is removed from the API, with its field number and name reserved.
- The core no longer has the field, and a new migration drops the column. Existing data
  otherwise survives the migration unchanged.
- The docs no longer mention snooze.

## Acceptance criteria

### Recurrence (API)
- **AC-1** Set a cadence
  Given an unfinished top-level task on day D
  When the client sets the cadence "weekly on Mon and Thu"
  Then the task carries a series id, the response and a change event carry that series with the
  rule, and the task's day is still D.
- **AC-2** Completing the open occurrence generates the next one
  Given a daily series whose open occurrence is on today
  When it is completed
  Then a new unfinished task exists on today + 1 in the same series, and the response and a
  change event include it and the series; they include no other task of the series beyond the
  completed one (and its subtasks).
- **AC-3** The next occurrence skips ahead past today
  Given a series whose open occurrence is carried over from an earlier day
  When it is completed today
  Then the next occurrence is on the first cadence day after today, and no occurrence exists
  for the cadence days that passed.
- **AC-4** Early completion goes past the occurrence's own day
  Given a "weekly on Mon" series whose open occurrence is on next Monday
  When it is completed today
  Then the next occurrence is on the Monday a week after it.
- **AC-5** Cadence day calculation
  For each cadence (daily; weekdays; weekly on chosen days; every N days; every N weeks;
  monthly on day 15; monthly on day 31 across February, a 30-day month and a 31-day month), given
  a known anchor and completion day, the next occurrence lands on the expected day.
- **AC-6** The next occurrence copies the template
  Given an open occurrence whose title, notes and priority were edited, with two subtasks (one
  completed)
  When it is completed
  Then the next occurrence has the edited title, notes and priority, the two subtasks in the same
  order and both unfinished, phase todo, and `postpone_count` 0; earlier occurrences are unchanged.
- **AC-7** The next occurrence copies outgoing links
  Given an open occurrence O that is blocked by task X and depends on task Y, and a task Z that is
  blocked by O
  When O is completed
  Then the next occurrence is blocked by X and depends on Y, and Z is still blocked by O only.
- **AC-8** Deleting the open occurrence skips it
  Given a daily series whose open occurrence is on today
  When it is deleted
  Then it is gone and the next occurrence exists on today + 1.
- **AC-9** Occurrences are independent
  Given a series with a completed past occurrence and an open one
  When the open one is moved to a later day, edited or reordered
  Then the past occurrence is unchanged; and when the open one is then completed, the next
  occurrence is computed from its new day.
- **AC-10** Only the open occurrence generates
  Given a series where occurrence A was completed (generating B)
  When A is uncompleted and completed again, or deleted
  Then no further occurrence is generated, and B still exists.
- **AC-11** Change the cadence
  Given a daily series whose open occurrence is on today
  When the cadence is changed to "every 3 days" and the occurrence is then completed
  Then the open occurrence's day did not change, and the next occurrence is on today + 3.
- **AC-12** Stop a series
  Given a series with a completed occurrence and an open one
  When the client stops it
  Then the response and a change event report the series as removed without re-sending its other
  tasks, a new snapshot lists neither task as repeating, both still exist, and completing the
  open one generates nothing.
- **AC-13** Invalid requests are rejected
  When the client sets weekly with no weekday, every 0 or 366 days, every 53 weeks, monthly day
  0 or 32; or any cadence on a subtask, on a completed task outside a series, or on an unknown
  task; or makes an open occurrence a subtask
  Then the call fails (`InvalidArgument` for the rules, `FailedPrecondition` for the subtask, the
  completed task and the nesting, `NotFound` for the unknown task) and nothing changes.
- **AC-14** Undo recurrence actions
  For each of: completing an open occurrence, deleting it, setting a cadence, changing it, and
  stopping a series — undo restores the previous state exactly (the generated occurrence is gone,
  the rule is as before) and redo restores the action, with the generated occurrence's id unchanged.
- **AC-15** Generation survives a restart
  Given a series with an open occurrence, after the app restarts on the same database
  When the occurrence is completed
  Then the next occurrence is generated by the same rule.

### Snooze removal
- **AC-16** Snooze is gone from the API
  The `Task` message has no `snoozed_until` field; field number 9 and the name are reserved, and
  `make breaking` passes against main.
- **AC-17** Migration keeps existing data
  Given a database created at the previous schema with tasks (including one with a snooze day
  and a `postpone_count`)
  When the app starts
  Then every task is still there with its other fields intact, and the snooze column no longer exists.

### UI (e2e)
- **AC-18** Set a cadence with `Shift+R` and see it
  Given a focused top-level task
  When the user presses `Shift+R` and then `1`
  Then the popover closes and the row shows `↻ daily` after the title without a reload.
- **AC-19** Cadence with values from the inline editor
  Given the popover open on a task
  When the user presses `4`, types 3 and presses Enter
  Then the popover closes and the row shows `↻ every 3d`.
- **AC-20** Open by the glyph, close with Esc
  Given a recurring task, and a non-recurring top-level task that is hovered or selected
  When the user clicks the `↻` label, or the repeat glyph button
  Then the repeat popover opens anchored to that row, the recurring task's current cadence is
  selected; Esc closes it with no change and focus returns to the row.
- **AC-21** Completing a recurring task shows the next one
  Given a daily recurring task on today
  When the user completes it with `x`
  Then the next occurrence appears on tomorrow's list with the glyph and label; Cmd+Z removes it
  and reopens the completed one.
- **AC-22** Stop repeating
  Given a recurring task with the popover open
  When the user presses `s`
  Then the glyph and label disappear immediately.
- **AC-23** No recurrence on subtasks
  Given a focused subtask
  When the user presses `Shift+R`
  Then nothing opens and nothing changes, and the subtask row has no repeat glyph button.
- **AC-24** Compact rows show the glyph only
  Given a recurring task on a day shown as a compact column in the week view
  Then its row shows `↻` without the cadence label; when the row is selected, the label shows.

## Edge cases & errors
- Cadence set on a non-cadence day: AC-1 (day unchanged).
- Carried-over open occurrence: AC-3. Completing ahead of its day: AC-4.
- Monthly day 29–31 in short months: AC-5.
- Uncomplete/re-complete or delete of a non-open occurrence: AC-10.
- Deleting the open occurrence: AC-8; undo: AC-14.
- Dragging an occurrence to another day: AC-9. Drag itself is unchanged.
- Subtask, completed task outside a series, unknown task, invalid rule, nesting: AC-13, AC-23.
- Copied links can't create a cycle: the new occurrence has no incoming links (AC-7).
- A link target that is later deleted: existing link behaviour (no new AC).
- Persistence across restart: AC-15. Generation is never triggered by a day arriving.
- Snapshot range: a generated occurrence beyond the client's loaded range appears when the
  client navigates there (existing range extension; no new AC).
- Optimistic failure: a rejected command rolls back the optimistic change (existing ADR 0014
  behaviour, applied to the new ops; covered by the overlay's unit tests).

## Open questions
None.

## Users & scenarios
- A single user on macOS planning their day: makes "weekly review" repeat every Friday with `Shift+R`
  and ticks it off each week; makes "standup notes" repeat on weekdays; drags this week's
  occurrence to Monday when Friday is full; stops a habit that no longer applies.

## Rollout & migration
- One new SQLite migration drops `snoozed_until_day` and adds what the recurrence rule needs.
  Earlier migrations are not edited. Migrations run at startup, as today.
- Proto: `snoozed_until` removed with `reserved 9; reserved "snoozed_until";`. All other changes
  are additive (new RPCs, new fields), so `buf breaking` stays clean.
- No feature flag: a single-user local app.
- Builds on subtasks (#8): build starts once it is merged.
- Docs updated: `docs/architecture.md` (domain model, recurrence rules, no snooze), and any doc
  that mentions snooze.

## Observability & success metrics
- No telemetry (data never leaves the machine). Benchmarks keep a command (including one that
  generates an occurrence) within the existing command budget (`make bench`).
- The UI reflects every action within one frame (optimistic), per tenet 9; the generated
  occurrence appears when the core returns it.

## Security & privacy considerations
- Local only; no new trust boundary. Inputs are validated at the API (protovalidate plus core
  checks): N ranges, weekday sets, day of month.
