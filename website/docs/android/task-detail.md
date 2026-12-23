---
title: Task detail
description: Edit a task's title, status, priority, notes, subtasks, links, repeat and reminder on Android.
---

Tap a task on the [Today screen](overview.md) to open its detail page. The page slides in from the right and holds everything about the task. Every change applies as you make it: there is no save button.

<Phones>
  <Phone name="detail" alt="The detail page of a task, with its status, priority, rendered notes, links and repeat cards" caption="A task with notes and links" />
  <Phone name="subtasks" alt="The detail page of a task in progress with three subtasks, one of them done" caption="A task with subtasks" />
</Phones>

The app bar shows a round **Back** button and the task's day as the title: "Today", "Yesterday", "Tomorrow" or a date such as "Mon 22 Dec". Tap **Back**, or use the system back gesture, to return. The list behind keeps its day and scroll position.

When you open a subtask or a linked task from this page, it opens as another page on top. **Back** returns one page at a time.

## Title

The title sits at the top and you edit it in place. Tap it, type, then press Done or tap elsewhere to rename the task. If you clear the title completely, it goes back to what it was.

## Status and priority

The first card shows the current status as a chip, with the status note if there is one. Tap the chip to unfold the list of statuses; pick one and the list folds again.

<Phone name="status" alt="The status list unfolded on a task, with Review selected and the note PR #482, waiting on Sam" />

There are seven statuses:

| Status | Use it when |
|---|---|
| **To do** | You haven't started. |
| **In progress** | You are working on it. |
| **Feedback** | You are waiting for feedback. |
| **Review** | You are waiting for a review. |
| **Follow-up** | It needs a follow-up. |
| **Blocked** | Something stops you from going on. |
| **Done** | It's finished. |

When you pick **Feedback**, **Review**, **Follow-up** or **Blocked**, a short note field opens first. Write who or what you are waiting on (up to 200 characters), then tap **Set Review** (or the status you picked) or press Done. The note is optional and shows under the task's title in the list. For **Blocked** the field asks "What is it blocked on?".

Under the status, **PRIORITY** is a scale of four dots, each with its label under it: **None**, **Low**, **Medium** and **High**. Tap one to choose it. With a large font or display size, Medium shortens to **Med** so every label stays on one line; TalkBack still reads the full name.

To learn what each status is for, see [Status and priority](../mac/status-and-priority.md). They work the same on the Mac and the phone.

## Notes

The notes card shows your notes rendered as Markdown: headings, bold, italic, code, quotes, lists and checklists. Empty notes read **Add notes**.

- **Tap the notes** to edit the raw text in place. Dayplan saves a moment after you stop typing and shows **Saved**. Press **Back** or tap outside the field to see the rendered notes again.
- **Tap a checklist box** (a line written as `- [ ] item`) to tick or untick it. That saves at once, without opening the editor.
- **Links** in notes open in another app. Only web (http and https) and email links open.
- Images show only their description, and HTML shows as plain text.

For the Markdown you can use, see [Notes](../mac/notes.md).

## Subtasks

Top-level tasks have a **Subtasks** card. A subtask can't have subtasks of its own.

- Tap **Add subtask** at the end of the card, type a title and press Enter. The field stays open for the next one. This row is hidden once the parent is done.
- Tap a subtask's check to move its status forward, just like in the list.
- Tap a subtask's title to open its own detail page.
- Tap the pencil to rename it in place.
- Long-press and drag a subtask to reorder it.
- Swipe a subtask right to complete it, or left to delete it (you can undo).

Completing the parent completes its open subtasks. Finishing the last subtask does not complete the parent. See [Subtasks](../mac/subtasks.md) for the full rules.

## Links

The **Links** card connects this task to others. Links are grouped as **Blocked by**, **Blocks**, **Depends on** and **Needed by**. Each row shows the other task's title and, if it is on another day, that day. Tap a link to open that task.

To add a link, tap **Add link**:

1. Choose **Blocked by** (this task can't start until the other is done) or **Depends on** (a softer dependency).
2. Type in **Search tasks** to find a task on any day.
3. Tap a task to link it. Tapping a task that is already linked the same way unlinks it.
4. Tap **Done** to close the picker.

A task that would create a loop of blocked tasks is grayed out with "would create a loop". To remove a link, tap the unlink glyph on its row. See [Links](../mac/links.md).

## Repeat

Top-level tasks have a **Repeat** card. It shows the cadence, such as "↻ weekdays", or **Doesn't repeat**. Tap it to choose:

- **Daily** and **Weekdays** apply at once.
- **Weekly on…** lets you pick the days of the week.
- **Every N days** (1 to 365), **Every N weeks** (1 to 52) and **Monthly on day…** (1 to 31) have − and + buttons. Tap **Set** to apply.

**Stop repeating** shows on a task that repeats. When you complete a repeating task, the next one appears on its next day. On a completed task the card is read-only. See [Recurring tasks](../mac/recurring-tasks.md).

## Reminder

The **Reminder** card shows the reminder's date and time, or **No reminder**. Tap it to set one:

- Tap a preset: **In 1 hour**, **Later today** (18:00, offered until 17:00), **Tomorrow** (09:00) or **Next week** (Monday 09:00). Each shows its time.
- Or pick a day in the small calendar and a time in the 24-hour field. The time starts at 09:00 (or the current reminder's time), and the − and + buttons move it by 15 minutes. Tap **Set**. A time that has already passed shows "That time is in the past".
- **Remove reminder** clears it.

A completed task's reminder can't be changed. If notifications or exact alarms are off, a short note shows inside this card too. See [Reminders on Android](reminders.md).

## Move to day…

At the bottom, **Move to day…** unfolds a month grid. Use **‹** and **›** to change month and tap a day: the task moves to the end of that day, with its subtasks. Completed tasks can't change day.

## Delete

The red **Delete** button deletes the task (and its subtasks) and returns to the list. A bar at the bottom offers **Undo** for 8 seconds.

If the task is deleted on another device while you have it open, a message says "This task was deleted".
