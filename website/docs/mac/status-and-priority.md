---
title: Status and priority
description: The seven statuses, status notes, and the four priority levels.
---

## Statuses

Every task has one of seven statuses. The check at the start of the row shows which one.

| Status | The check | Tag after the title |
|---|---|---|
| **To do** | An empty square | — |
| **In progress** | An orange outline with a small orange square inside | **In progress** |
| **Waiting for feedback** | A dashed square with a speech bubble | **Feedback** |
| **Waiting for review** | A dashed square with an eye | **Review** |
| **Needs follow-up** | A dashed square with a return arrow | **Follow-up** |
| **Blocked** | A dashed rose square with a "no entry" sign | **Blocked** |
| **Done** | A filled orange square with a tick | — |

The header counts tasks as **open** (to do, waiting or blocked), **in progress** and **done**.

### Change the status

- **Start or complete:** click the check, or press <Kbd>Space</Kbd>, to move a task forward: an
  open task starts, a started task completes, and a completed task reopens.
- **Start or stop:** press <Kbd>s</Kbd>.
- **Complete or reopen:** press <Kbd>x</Kbd>.
- **Any status:** press <Kbd>⇧</Kbd><Kbd>S</Kbd>, right-click the check, or click a status tag. The
  status picker opens next to the task.

<Shot name="status" alt="The status picker open on a task, listing the seven statuses with their number keys and a note line" />

In the picker, press <Kbd>1</Kbd> to <Kbd>7</Kbd> to choose a status at once, or move with the
arrows and press <Kbd>↩</Kbd>. <Kbd>Esc</Kbd> closes it.

When you reopen a completed task, it goes back to the status it had before, note included.

### Status notes

A status often needs a word of context: *who* you are waiting on, *what* blocks you. Each task can
carry a one-line note for that (up to 200 characters).

- In the status picker, press <Kbd>Tab</Kbd> to reach the **Note** line, type, and press
  <Kbd>↩</Kbd>.
- When you choose **Blocked**, the picker asks **What is it blocked on?** straight away. Press
  <Kbd>↩</Kbd> to save the reason, or <Kbd>Esc</Kbd> to leave it blank.
- When a task is expanded, its status line shows the note, and you can edit it there.

The note shows in grey after the tag, for example **Review · PR #482, waiting on Sam**. Click it to
open the picker. Changing the status clears the note; one <Kbd>⌘</Kbd><Kbd>Z</Kbd> brings both
back.

:::note Blocked versus "blocked by"
The **Blocked** status is something you set by hand, with a reason. A [link](links.md) of the kind
**Blocked by** is different: it ties a task to another one, and Dayplan shows the task as blocked
until that other task is done.
:::

## Priority

A task can have no priority, or a low, medium or high one. The dot after the check shows it:

| Priority | Dot |
|---|---|
| High | Red |
| Medium | Amber |
| Low | Grey |
| None | No dot (a faint ring when you point at the row) |

Press <Kbd>p</Kbd> to raise the priority one step (none, low, medium, high, then none again), and
<Kbd>⇧</Kbd><Kbd>P</Kbd> to lower it. Or click the dot.

The dots in the filter strip (open it with the filter icon in the header) count the open tasks at each level. Click one, or press <Kbd>3</Kbd>,
<Kbd>2</Kbd>, <Kbd>1</Kbd> or <Kbd>0</Kbd>, to [see only those tasks](filtering.md#filter-by-priority-and-status).
