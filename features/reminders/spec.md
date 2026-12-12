# Task reminders with macOS notifications
Source: https://github.com/nacx/dayplan/issues/34 · Size: large · Format: full

## Problem
Tasks belong to days, but some tasks must not be forgotten at a particular moment ("call the bank
after 15:00", "check the build tomorrow morning"). Today dayplan has no way to be told about a task
at a time: the user has to keep the window in view. The issue asks for per-task reminders that show
a macOS notification, take the user straight to the task when clicked, and can be snoozed like
Calendar alerts.

## Goals
- Set, change and remove one reminder (a date and time) on any unfinished task, in place, with
  quick choices and a custom date and time, with one key (`r`) or one click.
- At the reminder time, show a macOS notification with the task title. A click opens dayplan on
  the task, selected. The notification offers Snooze choices.
- A reminder is an **absolute date and time on top of the task**. It never changes the task's day
  or its order (tenet 8 stays: tasks are still day-granular).
- Reminders live in the headless core and the API (tenet 13): any consumer can read, set and clear
  them and sees changes live. The desktop shell only delivers notifications.
- Everything is undoable without confirmation (tenet 5); nothing waits (tenet 9).

## Non-goals
- Time-of-day scheduling, time-blocking, or ordering tasks by time. Tasks remain day-granular.
- Several reminders per task, recurring reminders, relative reminders ("1 day before the task's day").
- Reminders that follow the task when it moves to another day.
- Delivery while dayplan is not running is not required (see AC-12 for what happens instead); a
  login item / launch-at-login setting is out of scope.
- Notifications on other platforms, sound or notification-style settings inside dayplan.
- Hiding a task until a later day (the old, never-implemented day-level "snooze"); it is retired.
- Undo of a Snooze chosen from a notification (it happens outside the app; the user can simply
  change or clear the reminder again).

## Behavior

### The reminder
- A task has **at most one** reminder: an instant (date and time to the minute), shown in local time.
  Setting a reminder on a task that already has one replaces it.
- Only **unfinished** tasks (top-level or subtasks) can get a reminder. Setting one on a completed
  task is rejected.
- A reminder must be in the future when it is set (later than the current minute); a past time is
  rejected.
- A reminder is **pending** until it is delivered, cleared, or cancelled. Once delivered it is
  **consumed**: the task no longer has a reminder.
- Moving the task to another day (drag, Alt+↑/↓, any view), reordering it, editing it, or the task
  being carried over to today never changes its reminder.
- Completing a task or deleting it **cancels** its pending reminder (nothing is delivered) and
  withdraws any of its notifications still shown in Notification Center. Undoing the completion or
  deletion (Cmd+Z, or un-completing the task) **restores** the reminder; if its time passed
  meanwhile, it is delivered right away.
- Setting, changing and clearing a reminder are undo steps (Cmd+Z / Cmd+Shift+Z), like any other
  edit, and are seen live by every client (change stream).

### The picker (in place)
- `r` on the selected task, a click on the row's reminder glyph, or the reminder control in the
  expanded row opens a **small popover anchored to the task** (the shared popover; no modal), in
  every view (list, week, month).
- It lists, in this order:
  1. **In 1 hour** (now + 60 minutes, to the minute)
  2. **Later today** (today 18:00), shown only before 17:00
  3. **Tomorrow** (tomorrow 09:00)
  4. **Next week** (the next Monday 09:00; on a Monday, the Monday a week later)
  5. **Custom date & time…**: an in-popover date and time entry; a past date and time cannot be confirmed
  6. **Remove reminder**, shown only when the task has a reminder
- Each quick choice shows the resulting date and time next to its label.
- Keyboard: ↑/↓ move, Enter picks, Backspace removes the reminder, Esc closes without changes.
  The picker closes after a pick and focus returns to the task.
- The first time a reminder is set, macOS asks for notification permission (never at launch). The
  reminder is saved whatever the answer. When notifications are denied or off for dayplan, the
  picker shows a one-line hint with a link that opens System Settings → Notifications. No dialog.

### On the task
- A task with a pending reminder shows a small reminder glyph with its time (and day, when it isn't
  today) in the list, week and month views. The expanded row shows the full date and time. The glyph
  goes away when the reminder is consumed, cleared or cancelled.
- Exact glyph, placement relative to priority/other glyphs, and the popover's look are chosen at
  the design gate from 3 visual options.

### The notification
- At the reminder time, while dayplan is running (window open, hidden, or closed with the app still
  running), macOS shows a notification:
  - title: the task title (an empty title shows "Untitled task"); the notes are never included;
  - a late reminder (delivered after its time, AC-12, AC-8/9 restore, wake from sleep) adds
    "Was due <time>" (with the day when it wasn't today).
- dayplan asks macOS for the persistent **Alerts** style by default, so the notification stays on
  screen until clicked or closed. macOS lets the user change this per app in System Settings, which
  dayplan cannot override; with Banners the notification goes to Notification Center after a few
  seconds and keeps working from there.
- **Clicking** the notification brings dayplan's window to the front, switches to the list view on
  the day where the task is shown (its day, or today when it is an unfinished task carried over),
  selects the task and scrolls it into view.
- The notification offers **Snooze** choices: **10 minutes**, **1 hour**, **Until tomorrow**
  (tomorrow 09:00). Choosing one sets the task's reminder to that time (from the moment it is
  chosen) without opening the window; the row glyph shows the new time.
- Clicking the notification or a Snooze after the task was completed or deleted does nothing
  harmful: the click opens dayplan on today with nothing selected; a Snooze sets no reminder.

### App lifecycle
- Reminders persist across restarts.
- A reminder that came due while dayplan was not running is delivered on the next launch, once,
  marked late. Several are delivered as one notification each.
- A reminder that came due while the Mac was asleep is delivered on wake, marked late.
- Every reminder is delivered **at most once** (no duplicates across restarts, wake, or several
  windows/clients).

### Retiring the old snooze
- The never-used day-level "hide until" field (`snoozed_until` in the API, its domain field and
  store column) is retired: the API marks it deprecated and no longer documents behavior for it,
  without a breaking change to the contract. "Snooze" means only the notification action above.

## Acceptance criteria
- **AC-1** Set a reminder
  Given an unfinished task without a reminder, When a client sets its reminder to a future instant,
  Then the task reads back with that reminder (pending), and a second client watching changes sees it.
- **AC-2** Replace a reminder
  Given a task with a pending reminder, When a client sets another future instant, Then the task has
  only the new reminder.
- **AC-3** Clear a reminder
  Given a task with a pending reminder, When a client clears it, Then the task has no reminder and
  nothing is delivered at the old time.
- **AC-4** Reject a past time
  Given an unfinished task, When a client sets a reminder at or before the current minute, Then the
  request fails as invalid and the task is unchanged.
- **AC-5** Only unfinished tasks
  Given a completed task, When a client sets a reminder on it, Then the request fails (precondition)
  and the task is unchanged. Subtasks accept reminders like top-level tasks.
- **AC-6** Undo and redo reminder edits
  Given a client set, changed, or cleared a reminder, When it undoes, Then the previous reminder state
  is back; When it redoes, Then the edit is applied again.
- **AC-7** Moving keeps the reminder
  Given a task with a pending reminder, When it is moved to another day or reordered, or is carried
  over to a later day, Then its reminder is unchanged.
- **AC-8** Completing cancels, un-completing restores
  Given a task with a pending reminder, When it is completed, Then it has no pending reminder and
  nothing is delivered at the reminder time. When it is un-completed (or the completion undone)
  before the time, Then the reminder is pending again; after the time, Then it is delivered right
  away, marked late.
- **AC-9** Deleting cancels, undo restores
  Same as AC-8 for deleting the task and undoing the delete.
- **AC-10** Delivery at the time
  Given a pending reminder and dayplan running (window open, hidden or closed), When the clock
  reaches the reminder time, Then exactly one notification is delivered with the task title as its
  title and without the notes, and the task no longer has a reminder (consumed).
- **AC-11** Notification withdrawn on complete/delete
  Given a delivered notification still shown, When its task is completed or deleted, Then the
  notification is removed from Notification Center.
- **AC-12** Missed while quit
  Given a pending reminder whose time passes while dayplan is not running, When dayplan launches,
  Then that reminder is delivered once, marked "Was due <time>", and is not delivered again on later
  launches.
- **AC-13** Missed while asleep
  Given a pending reminder whose time passes while the Mac sleeps, When it wakes, Then the reminder is
  delivered once, marked late.
- **AC-14** Click goes to the task
  Given a delivered notification, When the user clicks it, Then the window comes to the front in the
  list view on the day showing the task (today for a carried-over task), with the task selected and
  scrolled into view.
- **AC-15** Snooze
  Given a delivered notification, When the user picks Snooze 10 minutes / 1 hour / Until tomorrow,
  Then the task's reminder is pending at now + 10 min / now + 1 h / tomorrow 09:00, the row shows it,
  and it is delivered again then.
- **AC-16** Stale notification actions
  Given a delivered notification whose task was since completed or deleted, When the user clicks it,
  Then dayplan opens on today with nothing selected; When the user picks a Snooze, Then no reminder
  is set.
- **AC-17** Picker quick choices
  Given a selected unfinished task, When the user presses `r`, Then a popover anchored to the task
  lists In 1 hour, Later today (only before 17:00), Tomorrow, Next week and Custom date & time…, each
  with its resulting date and time, and Remove reminder only when the task has one; with the fixed
  clock, the times are now+1h, today 18:00, tomorrow 09:00 and next Monday 09:00 (a week later on a
  Monday).
- **AC-18** Picker keyboard and mouse
  Given the picker is open, When the user moves with ↑/↓ and presses Enter, Then that reminder is set,
  the picker closes and the task keeps focus; Backspace removes the reminder; Esc closes without
  changes. A click on a choice sets it. A click on the row's reminder glyph, or the reminder control
  in the expanded row, opens the picker. Works in list, week and month views.
- **AC-19** Custom date and time
  Given the picker, When the user chooses Custom date & time… and enters a future date and time,
  Then that reminder is set; a past date and time cannot be confirmed.
- **AC-20** Reminder glyph
  Given a task with a pending reminder, Then its row shows the reminder glyph with the time (and the
  day when not today) in list, week and month views, and the expanded row shows the full date and
  time; When the reminder is consumed, cleared or cancelled, Then the glyph disappears without reload.
- **AC-21** Permission at first use
  Given dayplan has never asked for notification permission, When it launches, Then no permission
  prompt appears; When the user sets the first reminder, Then macOS asks, and the reminder is saved
  whatever the answer.
- **AC-22** Notifications off hint
  Given notifications are denied or off for dayplan, When the picker is open, Then it shows a one-line
  hint with a link that opens System Settings → Notifications; reminders can still be set.
- **AC-23** Persistent alerts by default
  Given a fresh install, Then dayplan's default notification style in System Settings is Alerts.
- **AC-24** Persist across restarts
  Given a pending reminder, When dayplan restarts before its time, Then the reminder is still pending
  and is delivered at its time.
- **AC-25** Old snooze retired
  The API marks the day-level `snoozed_until` field deprecated and existing clients still build and
  run against it (no breaking change); no behavior depends on it.

## Edge cases & errors
- Unknown task id → not found (AC-1/AC-3 negative paths, covered with the existing error conventions).
- Clearing a task without a reminder → succeeds, no change (idempotent, AC-3).
- Time exactly now / in the past → AC-4. Completed task → AC-5.
- "Later today" after 17:00 → hidden (AC-17). Picking "Next week" on a Monday → AC-17.
- A quick choice computed while the picker stays open across a minute boundary uses the time at the
  moment of the pick (AC-17/18).
- Carried-over task → AC-7 (reminder kept) and AC-14 (click shows today).
- Undo restore after the time passed → AC-8/AC-9 (delivered right away, late).
- Several reminders due at once (launch, wake) → one notification each (AC-12/13).
- Task title edited after the notification was delivered → the shown notification keeps the old
  title; a Snooze delivers the current title. (Accepted.)
- Two dayplan windows/clients → delivered once (AC-10, at-most-once).
- System clock or time zone change → the reminder is an instant; it fires at that instant, shown in
  the new local time. (Accepted, not separately tested.)
- Notifications denied → AC-21/22; delivery silently does not appear, the reminder is still consumed
  at its time.
- Empty title → "Untitled task" (AC-10).

## Open questions
None. Deferred to design (not product questions): whether delivery uses OS-scheduled notifications
or an in-app timer (either must satisfy AC-10–13 and at-most-once), how the shell tells the UI to
focus a task, the ad-hoc-signing constraints of macOS notifications, and the storage of the retired
snooze field.

## Users & scenarios
- **Single user at their Mac** (the only persona): "remind me in 1 hour" while triaging today's list;
  "tomorrow morning" on a task for tomorrow; a custom time for an appointment. The alert pops up,
  the user clicks it and lands on the task, or snoozes it for 10 minutes from the alert without
  switching apps.

## Rollout & migration
- New store migration (next number, 0003 unless taken by a sibling branch at the time) adds the
  reminder; existing tasks have none. No data loss; the retired snooze column holds no data in
  practice (never set) and stays readable.
- API: additive fields and RPCs; `snoozed_until` deprecated, not removed; `make breaking` passes.
- Notification permission and the Alerts style only touch the app bundle (Info.plist) and the
  first-use prompt. Works with the project's current (ad-hoc) signing, or design documents what is
  required.
- New ADR for reminders/notifications (number checked across main and sibling branches at writing time).
- Docs: `docs/design.md` key tables gain `r`; `docs/architecture.md` snooze line is replaced.
- Real-app verification before done: install, permission prompt, a real delivered alert, click-through
  to the task, Snooze, and a missed-while-quit delivery.

## Observability & success metrics
- Local only (tenet 12): no telemetry. Failures to schedule or deliver a notification (permission
  denied, OS error) are written to the app's log with the task id (never the title or notes) and never
  surface as a dialog.
- Success: a reminder set in the app produces exactly one alert at its time (or on launch/wake when
  missed), a click lands on the selected task, and every picker action stays within the 16 ms
  feedback budget (tenet 9).

## Security & privacy considerations
- Data stays local. Notifications carry only the task title and the task id (for click-through),
  never notes.
- Task titles appear on screen and possibly the lock screen; macOS's per-app notification preview
  settings govern that, which dayplan respects and does not override.
- Notification actions arrive from the OS: the shell must treat their task id as untrusted input
  (unknown or deleted ids are handled per AC-16).
