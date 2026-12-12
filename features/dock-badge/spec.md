# Dock badge with pending tasks; close keeps the app running
Source: https://github.com/nacx/dayplan/issues/13 · Size: medium · Format: lean

## Problem
Once the window is closed, dayplan quits, so nothing reminds the user how much is left for today.
The Dock icon could show that number, but only if the app keeps running in the background after
its window is closed.

## Goals
- The Dock icon shows the number of **pending tasks**: the top-level, unfinished tasks the Today
  list shows (carried over from earlier days, plus today's), excluding completed tasks.
- The count is part of the headless core and is exposed through the API, with change
  notifications, so any consumer gets the same number at the same moments.
- The badge is always current: it follows every change (including undo/redo) and the local
  midnight rollover. No badge is shown when the count is zero.
- Closing the window (red button, Cmd+W) hides it, and the app keeps running. Clicking the Dock
  icon brings the window back exactly as it was left.
- Only Cmd+Q, or Quit in the app menu, quits the app.

## Non-goals
- Making the meaning of the number configurable.
- Snooze: it was removed from the product (2026-12-02, issue #9 removes the `snoozed_until`
  field), so the count does not consider it.
- Capping or abbreviating large numbers ("99+").
- A Dock menu, a menu bar (status item) icon, launch at login, or notifications.
- Keeping undo history across a real quit (it is in memory, as today).
- Platforms other than macOS.

## Behavior

### Pending count (core and API)
"Today" is the current local day of the machine, according to the core's clock.
A task is **pending** when all of these hold:
1. it is top-level (it has no parent); subtasks never count;
2. it is unfinished: phase Todo or Doing (only Done is excluded);
3. it is planned for today or an earlier day (a task planned for a later day does not count).

The pending count is the number of pending tasks. An API consumer can:
- read the current pending count at any time;
- be notified of the new count whenever it changes, whether by a command, undo, redo, or by the
  local day rolling over at midnight (with no command involved).

The exact RPC/message shape (a field on `WatchChanges`, a dedicated RPC, or both) is a design
decision; it must be additive and non-breaking (`make breaking` passes).

### Dock badge (app shell)
- At launch, the badge shows the pending count as an exact number (e.g. `3`, `142`). When the
  count is 0, there is no badge.
- The badge changes as soon as the count changes, with the window visible or hidden, and with no
  user action at midnight.
- The badge does not depend on the UI: it is driven by the core's count, so it stays right while
  the window is hidden. Briefly, during the ~600 ms grace period after completing a task, the
  list can still show a completed task that the badge no longer counts; this is expected.

### Closing, reopening and quitting
- The window's close button and Cmd+W (File → Close Window) hide the window. The app keeps
  running, its Dock icon and badge stay, and it stays in the Cmd+Tab switcher.
- Clicking the Dock icon while the window is hidden shows the window and makes it active, in
  the state it was left in: same day, selection, show-completed setting and undo history.
  If the user was on today's list and midnight passed meanwhile, the list moves to the new today,
  as it already does when the window is open.
- Cmd+Q and app menu → Quit quit the app completely, with the window visible or hidden. The
  next launch starts normally.

## Acceptance criteria
- **AC-1** Count of pending tasks
  Given tasks planned for today and for earlier days, some top-level and some subtasks, in
  phases Todo, Doing and Done, and a task planned for tomorrow,
  When a consumer reads the pending count through the API,
  Then it equals the number of top-level, not-Done tasks planned for today or earlier
  (subtasks, Done tasks and the tomorrow task are not counted).
  (The subtask part is tested at the domain/core level: no API command creates a subtask yet.)
- **AC-2** Count with nothing pending
  Given no tasks, or only Done tasks, subtasks and future tasks,
  When a consumer reads the pending count,
  Then it is 0.
- **AC-3** Notified on every change
  Given a consumer watching the pending count,
  When a task is added, completed, uncompleted or deleted, and when such a change is undone and
  redone,
  Then the consumer receives the new count after each change, equal to a fresh read.
- **AC-4** Notified at midnight
  Given a consumer watching the pending count, and a task planned for tomorrow,
  When the local day rolls over to tomorrow with no command,
  Then the consumer receives the new count, which now includes that task.
- ~~**AC-5** Snoozed tasks are not counted~~ — withdrawn 2026-12-02: snooze was removed from the
  product (issue #9 removes `snoozed_until`); the count no longer considers it.
- **AC-6** Dock badge shows the count
  Given the app is running,
  When the pending count is N > 0, the Dock icon shows the badge "N" (exact number); when it is 0,
  the Dock icon shows no badge;
  And the badge follows every change to the count, including at midnight.
  (Verified by launching the installed app; the shell's wiring is unit-tested where possible.)
- **AC-7** Close hides the window and keeps the app running
  Given the window is visible,
  When the user clicks the close button or presses Cmd+W,
  Then the window hides, the app keeps running, and the Dock badge keeps updating
  (e.g. after the day rolls over, or a change made by another API consumer).
- **AC-8** Dock click reopens the window as it was
  Given the window was hidden by closing it,
  When the user clicks the Dock icon,
  Then the window shows and becomes active, on the same day, with the same selection,
  show-completed setting and undo history as before it was hidden.
- **AC-9** Only Cmd+Q quits
  Given the app is running with the window visible or hidden,
  When the user presses Cmd+Q or chooses Quit in the app menu,
  Then the app exits completely (no process left, no Dock icon), and the next launch starts
  normally with the correct badge.

## Edge cases & errors
- Count changes while the window is hidden → AC-6, AC-7.
- Midnight passes while hidden; reopened window follows the existing today rollover → AC-4, AC-8.
- The Mac sleeps over midnight → the badge is corrected on wake, no later than the next change
  or a short periodic check → AC-4/AC-6 (the mechanism is for design).
- Undo/redo change the count → AC-3.
- Subtasks, Done and future tasks → AC-1, AC-2.
- Very large counts → exact number, AC-6.
- Close within the first moments after launch (before the window first shows) → the window must
  stay hidden; the startup show fallback must not reopen a window the user closed → AC-7.
- A badge update that fails (e.g. the Dock refuses it) is logged and does not affect the app;
  the next change retries.
- Quit while hidden → AC-9.
- Grace period: the list may briefly show a just-completed task that the badge no longer
  counts → expected, see Behavior.

## Open questions
None.
