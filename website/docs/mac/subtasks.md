---
title: Subtasks
description: Break a task into steps with one level of subtasks.
---

A task can have subtasks: the steps that make it up. Subtasks sit indented under their task, and
the task shows how many are done, such as **1/3**.

<Shot name="today" alt="A task, Migrate the user service to gRPC, in progress, with its two open subtasks indented below it and 1/3 done" />

Subtasks go one level deep: a subtask can't have subtasks of its own. A task and its subtasks are
always on the same day.

## Make a subtask

- Select a task and press <Kbd>Tab</Kbd>. It becomes the last subtask of the task above it.
- Press <Kbd>⇧</Kbd><Kbd>Tab</Kbd> on a subtask to make it a task of its own again, right after its
  former parent.
- <Kbd>Tab</Kbd> and <Kbd>⇧</Kbd><Kbd>Tab</Kbd> also work while you type a title, so you can write
  a task and its steps in one go: type the task, press <Kbd>↩</Kbd>, press <Kbd>Tab</Kbd>, type the
  first step, press <Kbd>↩</Kbd>, type the next one.
- Or drag a task onto the right-hand part of another task's row.

If a move isn't possible (the first task in the list has nothing above it, a task that already has
subtasks can't become one), the row gives a little shake. Repeating tasks can't become subtasks.

Nesting works in the list view.

## Fold and unfold

Click the progress (**1/3** and its chevron), or press <Kbd>c</Kbd>, to hide a task's subtasks or
show them again. On a subtask, <Kbd>c</Kbd> folds its parent.

## What happens together

- **Completing** a task completes its open subtasks too. Reopening it reopens them.
- **Reopening** a subtask of a completed task reopens the task.
- **Finishing the last subtask** does not complete the task: you decide when it is done.
- **Moving** a task, to another place or another day, moves its subtasks with it.
- **Deleting** a task deletes its subtasks. <Kbd>⌘</Kbd><Kbd>Z</Kbd> brings them all back.

The week and month views show only top-level tasks.
