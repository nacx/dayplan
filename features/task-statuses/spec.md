# More status values for tasks
Source: https://github.com/nacx/dayplan/issues/35 · Size: medium · Format: lean

## Problem
A task's status today is one of To do, In progress or Done. Many tasks are open but on hold because
of something outside the user's control: an answer they're waiting for, a review that's out, or
something they have to chase. These tasks aren't blocked by another task, and "In progress" doesn't
describe them. The user can't record or see that they're waiting.

## Goals
- Add three fixed **waiting statuses**: *Waiting for feedback*, *Waiting for review* and *Needs
  follow-up*. A task has exactly one status: To do, In progress, one of the three waiting
  statuses, or Done.
- Set any status in place from a small **status picker**, opened with one key (Shift+S) or one
  click (tenet 3). There is no dialog.
- Show a waiting status on the row as a distinct check glyph plus a short, quiet tag, the way
  "In progress" shows today (tenet 7). Show it in the day list and in the week and month cells.
- Status changes are optimistic and undoable (tenets 5 and 9). The core owns the rules (tenet 13).

## Non-goals
- User-defined, renamable or reorderable statuses. The set is fixed.
- A free-text reason, or treating a waiting task as **blocked**. Hard external blocks with a reason
  are #28, which stays separate. A waiting status never makes a task show the blocked glyph, and a
  `blocks` link keeps deriving blocked as it does today.
- Matching statuses in the `/` filter. It keeps matching title and notes only.
- Restoring a subtask's earlier status when its parent is reopened. Subtasks go back to To do, as
  they do today.
- Restoring a waiting status when a done task is reopened. It goes back to To do, as it does today.
- Changing order, sorting, carry-over, the Dock badge count or the header counts beyond what
  "not done" already means (see Behavior).

## Behavior
**Statuses.** The six statuses, in picker order, are:

| # | status | tag on the row |
|---|--------|----------------|
| 1 | To do | none |
| 2 | In progress | "In progress" (unchanged) |
| 3 | Waiting for feedback | short label, e.g. "Feedback" (final wording in design) |
| 4 | Waiting for review | short label, e.g. "Review" |
| 5 | Needs follow-up | short label, e.g. "Follow-up" |
| 6 | Done | none (the row is dimmed, as today) |

The three waiting statuses are **open** (not done) everywhere "not done" matters today:
- They carry over from earlier days into today.
- They count towards the Dock badge and the open counts in day headers and calendar cells.
- A waiting prerequisite still blocks the tasks it `blocks`.
- They can be nested under, and moved like, any open task.

**Status picker.**
- **Opening it:** with a task selected and no text field focused, Shift+S opens the picker. A
  right-click (or Ctrl+click) on a task's check, or a click on its waiting-status tag, also opens it
  and selects that task. This works in the day list and in the week and month views. With no task
  selected, Shift+S does nothing.
- **Look:** the picker is a small menu anchored to the task's check. It lists the six statuses in
  the order above, each with its number and glyph, and marks the current one.
- **Choosing:** press 1–6, or move with ↑/↓ and press Enter, or click an item. Choosing applies the
  status at once and closes the picker. Esc, or a press outside the picker, closes it without
  changing anything.
- **Focus:** when the picker closes, the same task stays selected and keyboard focus returns to the
  list.
- **Current status:** choosing the status the task already has closes the picker and changes
  nothing (no undo step, no change event).

**Existing keys and clicks on a waiting task.**
- Space, or a plain click on the check: Waiting → In progress. The cycle is otherwise unchanged:
  To do → In progress → Done → To do. The cycle never goes into a waiting status.
- `s`: Waiting → In progress. On other statuses `s` is unchanged: To do ↔ In progress, and Done →
  In progress.
- `x`: Waiting → Done. On other statuses `x` is unchanged: open → Done, and Done → To do.
- Reopening a done task by any route (`x`, Space, a click, or the parent's reopen cascade) goes to
  To do, unless the user picks another status in the picker.

**Subtasks.** The rules that follow Done keep working for every route, the picker included:
- A parent that becomes Done completes its open subtasks, waiting ones included.
- A parent that stops being Done, by any status change, reopens the subtasks it completed. They go
  to To do.
- A subtask that stops being Done reopens its done parent. The parent goes to To do.

**Row and cell display.**
- A waiting task's check has a distinct glyph treatment. It differs from To do, In progress, Done
  and the blocked glyph, and each waiting status has its own. A waiting task also shows a short tag
  in the same place and style family as "In progress".
- Week and month cells show the waiting glyph, with the same treatment they give In progress today.
- The check keeps its accessible name ("Done", a checkbox). Its accessible description and tooltip
  name the full status, e.g. "Waiting for review".
- The exact look comes from the 3 visual options chosen in design.
- Statuses don't change a task's priority, order, day, title, notes or links.

**Hints.** The key hints in the day list and in week and month list `⇧S` (status).

**Optimistic and undoable.**
- The new status shows within one frame of the key or click, before the server answers. If the
  change fails, it reverts and the existing quiet rollback notice shows.
- Each status change is one undo step. Cmd+Z restores the previous status and Cmd+Shift+Z re-applies
  it. Phase steps don't merge, as today.

**API.**
- The task's status is the existing `Phase`. Three values are added after DONE, and existing values
  are never renumbered (`make breaking` passes).
- An intent RPC sets a task to a given status (ADR 0011). It takes the client id, the task id and
  the target status, and returns the updated task. Its name and shape are decided in design.
- The existing CompleteTask, UncompleteTask, StartTask and StopTask keep their meaning:
  - StartTask on a waiting task → DOING.
  - StopTask changes only DOING (a waiting task is unchanged).
  - CompleteTask on a waiting task → DONE.
  - UncompleteTask → TODO.
- Watchers see every change through `WatchChanges`. Setting the current status is a no-op.
- Errors:
  - An unknown task → NOT_FOUND.
  - UNSPECIFIED, or a value outside the enum → INVALID_ARGUMENT.
  - An empty or invalid client id is rejected as the other intent RPCs reject it.
- Stored tasks keep their status across restarts. Existing data needs no change.

## Acceptance criteria
- **AC-1** Set a waiting status via API
  Given a To do task, When a client sets its status to Waiting for review, Then the response and a
  later GetSnapshot show that status, and its priority, day, order, title, notes and links are
  unchanged.
- **AC-2** Every status can be set via API
  Given a task, When a client sets each of the six statuses in turn, Then each response shows the
  status it set. Setting Done sets the completion time, and leaving Done clears it.
- **AC-3** Setting the current status is a no-op
  Given a task in Waiting for feedback, When a client sets Waiting for feedback, Then the task is
  unchanged, no change event is published, and Undo does not revert an earlier action because of it.
- **AC-4** Invalid requests
  Given a task, When a client sets UNSPECIFIED or a value outside the enum, Then the call fails with
  INVALID_ARGUMENT. When the task id doesn't exist, Then it fails with NOT_FOUND.
- **AC-5** Undo and redo
  Given a To do task set to Needs follow-up, When the client undoes, Then it is To do again. When it
  redoes, Then it is Needs follow-up again.
- **AC-6** Watchers see the change
  Given a client watching changes, When another client sets a task to Waiting for review, Then the
  watcher receives the updated task with that status.
- **AC-7** Existing phase RPCs on a waiting task
  Given a task in Waiting for feedback:
  - When StartTask is called, Then it is In progress.
  - When StopTask is called, Then it is unchanged.
  - When CompleteTask is called, Then it is Done.
  - When UncompleteTask is called on it once done, Then it is To do.
- **AC-8** Waiting tasks are open
  Given a task in Waiting for review dated yesterday (relative to the fixed NOW), When today's
  snapshot is read, Then the task carries over into today. It counts in the pending (Dock badge)
  count, and a task it `blocks` is blocked.
- **AC-9** Waiting is not blocked
  Given a task with no unfinished `blocks` prerequisites, When it is set to any waiting status, Then
  its `blocked` is false.
- **AC-10** Subtask cascade through any status change
  Given a parent with one To do and one Waiting for feedback subtask:
  - When the parent is set to Done via the status RPC, Then both subtasks are Done.
  - When the parent is then set to Waiting for review, Then both subtasks are To do.
- **AC-11** Status survives a restart
  Given a task set to Needs follow-up, When the app's store is reopened, Then the task is still
  Needs follow-up.
- **AC-12** Open the picker with Shift+S and choose by number
  Given a selected task in the day list, When the user presses Shift+S, Then a status picker
  anchored to the task's check lists the six statuses in order with the current one marked. When the
  user presses 4, Then the row shows Waiting for review (glyph and tag) at once. The picker closes,
  and the task stays selected with focus in the list.
- **AC-13** Choose with arrows and Enter, close with Esc
  Given the picker is open on a To do task, When the user presses ↓ twice and Enter, Then the task is
  Waiting for feedback. Given the picker is open again, When the user presses Esc, Then it closes and
  the status is unchanged.
- **AC-14** Open the picker with the mouse
  Given a task in the day list, When the user right-clicks its check, Then the picker opens for that
  task and the task is selected. Given a task in a waiting status, When the user clicks its tag, Then
  the picker opens. When the user clicks an item, Then that status applies. A plain left-click on
  the check still cycles the status.
- **AC-15** Space, `s` and `x` on a waiting task
  Given a task in Needs follow-up:
  - When the user presses Space, Then it is In progress.
  - Given it is back in Needs follow-up, When the user presses `s`, Then it is In progress.
  - Given it is back in Needs follow-up, When the user presses `x`, Then it is Done.
  - When the user presses `x` again, Then it is To do.
- **AC-16** Undo from the UI
  Given a task the user set to Waiting for review through the picker, When the user presses Cmd+Z,
  Then the row shows its previous status. When the user presses Cmd+Shift+Z, Then it shows Waiting
  for review again.
- **AC-17** Distinct accessible descriptions and tooltips <!-- amended at design 2026-12-06: "name" → "description"; the check keeps the accessible name "Done" -->
  Given tasks in each of the six statuses, When their checks are inspected, Then each check's
  accessible description and tooltip name its full status (e.g. "Waiting for feedback"). The three waiting
  rows show different tags, and none of them shows the blocked glyph.
- **AC-18** Week and month views
  Given the week view with a task selected, When the user presses Shift+S and 5, Then the cell shows
  the task as Needs follow-up (glyph). The same works in the month view, and right-clicking a cell
  task's check opens the picker there.
- **AC-19** Optimistic with rollback
  Given the server will reject the change, When the user picks a waiting status, Then the row shows
  it within one frame, then reverts, and the quiet rollback notice shows.
- **AC-20** Hints list the picker key
  Given the day list, the week view or the month view, When the key hints show, Then they include
  `⇧S` (status).
- **AC-21** Shift+S with nothing selected, or while typing
  Given no task is selected, or a text field (the bar, a title editor, notes) has focus, When the
  user presses Shift+S, Then no picker opens. While typing, an "S" is inserted as usual.

## Edge cases & errors
- Choosing the current status in the picker → AC-3 (API no-op). The picker just closes.
- A waiting task that is also a `blocks` prerequisite, carried over, or counted in the badge →
  AC-8.
- Done ↔ waiting directly through the picker, with the completion time and the subtask cascade →
  AC-2 and AC-10.
- Reopening a done task never restores its old waiting status → AC-15 (`x` again → To do).
- A failed change → AC-19. Invalid values or ids → AC-4.
- The picker while the task is deleted or changed by another client while it's open: the picker
  closes if the task disappears. Otherwise the choice applies to the task's current state. The
  design states the exact rule. There is no separate AC, since it follows the existing popover
  behaviour (LinkPopover).
- The picker on a done task works like on any other (e.g. Done → Waiting for review reopens it with
  that status) → AC-2.
- Old clients: there is one app and one bundled UI, so no compatibility shim is needed.

## Open questions
- None. The tag wording and the glyph look are deferred to the design phase's 3 visual options
  (owner: user, at the design gate).
