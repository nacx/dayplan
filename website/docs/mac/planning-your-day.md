---
title: Planning your day
description: Add, edit, reorder, complete and delete tasks, and undo any of it.
---

## Add tasks

Type in the bar at the top and press <Kbd>↩</Kbd>. The task goes to the end of the day you are
looking at, and the bar stays ready for the next one. A line under the bar tells you where it will
go, for example **Add Prepare the release notes to today**.

You can also add a task right in the list:

- Click the empty space below the last task (a faint **+ Add a task** shows when you point at it).
- Press <Kbd>n</Kbd>.
- While you edit a title, press <Kbd>↩</Kbd>: Dayplan saves it and opens a new line right below, at
  the same level. This is the quickest way to write down a list of steps.

## Select and edit

Click a row, or move through the list with <Kbd>↓</Kbd> and <Kbd>↑</Kbd> (or <Kbd>j</Kbd> and
<Kbd>k</Kbd>), to select a task. The selected task has a tinted background and an accent bar on its
left.

To rename a task, click its title, or press <Kbd>↩</Kbd> on the selected row. Then:

| Key | Does |
|---|---|
| <Kbd>↩</Kbd> | Saves, and opens a new task line below |
| <Kbd>⇧</Kbd><Kbd>↩</Kbd> | Saves, and opens the task's [notes](notes.md) |
| <Kbd>Esc</Kbd> | Cancels the edit |
| Clicking elsewhere | Saves |

Clearing the whole title and saving deletes the task.

## Complete tasks

Click the check at the start of the row, or press <Kbd>x</Kbd>. The check fills in and the title
turns grey.

The check also steps through the statuses: a click on an open task starts it (**In progress**), the
next click completes it, and another click reopens it. <Kbd>Space</Kbd> does the same from the
keyboard. See [Status and priority](status-and-priority.md).

A completed task stays on screen, dimmed, for a moment, so a mis-click is easy to spot and undo.
Then it hides.

### Show completed tasks

Click **N done** in the header, or press <Kbd>h</Kbd>, to bring completed tasks back, dimmed and in
their place. Press it again to hide them. Dayplan remembers your choice.

<Shot name="completed" alt="Today's list with the completed tasks shown, dimmed and ticked" />

A completed task keeps its day. If you finish yesterday's task today, it shows on both days.

## Reorder

Drag a row up or down to move it. Or select it and press <Kbd>⌥</Kbd><Kbd>↑</Kbd> or
<Kbd>⌥</Kbd><Kbd>↓</Kbd>. A run of presses counts as one step for undo.

A task with subtasks moves with all of them. To move a task to another day, drag it in the
[week or month view](views.md#move-tasks-to-another-day).

## Delete

Select the task and press <Kbd>⌘</Kbd><Kbd>⌫</Kbd>, or click the trash button at the end of the
row. There is no confirmation: the task is gone at once, with its subtasks. Press
<Kbd>⌘</Kbd><Kbd>Z</Kbd> to bring it back.

## Undo and redo

<Kbd>⌘</Kbd><Kbd>Z</Kbd> undoes your last change, and <Kbd>⌘</Kbd><Kbd>⇧</Kbd><Kbd>Z</Kbd>
redoes it. This works for almost everything: adding, deleting, completing, renaming, moving,
statuses, priorities, notes, links, reminders and repeats. Dayplan remembers your last 100 steps.

Two things are not undone: folding or unfolding subtasks, and changes that arrive from your other
devices through [sync](../sync/overview.md).

If a change can't be saved, Dayplan puts it back as it was and says **Couldn't save — change
reverted**.

## Carried-over tasks

You never have to move unfinished work by hand. A task you didn't finish on an earlier day shows up
in today's list, with an arrow after its title, until you complete it. It keeps its original day,
so the week and month views still show it where you planned it.

At midnight, the list moves to the new day by itself.
