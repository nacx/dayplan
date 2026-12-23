---
title: Gestures and moving tasks
description: Complete, delete, reorder, nest and move tasks to other days with touch gestures on Android.
---

Rows on the [Today screen](overview.md) respond to four gestures: tap, swipe, long-press and drag. Scrolling up and down works as usual.

| Gesture | What it does |
|---|---|
| Tap a row | Opens the [task detail page](task-detail.md). |
| Tap the check | Moves the status forward (To do → In progress → Done; Done reopens). |
| Swipe right | Completes the task, or reopens a done task. |
| Swipe left | Deletes the task. |
| Long-press, then drag | Moves the task: reorder, nest under another task, or move to another day. |
| Long-press and release without moving | Opens the task detail page. |

## Swipe to complete or delete

Swipe a row sideways and a colored layer shows behind it:

- **Swipe right** shows a green **✓ Done** layer. On a done task it shows **↺ Not done**, and the task goes back to To do.
- **Swipe left** shows a red **Delete** layer.

The swipe takes effect once you pass about a third of the row's width. At that point the icon grows and the phone gives a short tick. Let go before that and the row snaps back, with nothing changed.

## Long-press and drag

Press and hold a row for a moment. The phone ticks and the row lifts: a small chip with its title floats just above your finger, so your finger doesn't hide the target, and the row itself dims. A parent lifts with its subtasks, and the chip says "+2 subtasks".

Move your finger and Dayplan opens a gap where the task will land:

- A dashed gap opens between two rows, and the rows below it slide down to make room. It stays clear of your finger.
- An indented gap labelled **→ Subtask of …** means the task will become the last subtask of the row above it.
- In Week view, a highlighted day heading means the end of that day.
- With the month grid open, the day cell under your finger lights up.

The list scrolls by itself when you drag near its top or bottom edge.

### The landing hint

While you drag, the counts line in the header turns into an accent label that says in words what will happen when you let go:

| Label | Meaning |
|---|---|
| → after Buy milk · Call the bank | The task lands after that row. |
| → first · Call the bank | The task becomes the first of its list. |
| → Thu 24 Dec · after Buy milk · Call the bank | The task moves to another day, after that row. |
| → Subtask of Plan the trip · Call the bank | The task becomes a subtask. |
| → End of Thu 24 Dec | The task moves to the end of that day. |
| → Fri 25 Dec | The task moves to that day in the month grid. |
| Release: no change | There's no target here. Letting go changes nothing. |

If the list changed while you were dragging (for example, through sync), the move is not applied and a message says "Couldn't move the task — the list changed". Try again.

## Make a subtask by dragging

To nest a task under another, drag it just below the row you want as its parent, with your finger on the right half of the screen. When an indented gap opens under it, labelled **→ Subtask of …**, let go. The task becomes the last subtask of that row.

To take a subtask out of its parent, drag it to a spot between top-level tasks, or use the TalkBack action **Move out of "…"**. Subtasks only go one level deep, so a subtask can't be a parent.

## Move a task to another day

There are three ways:

1. **In Week view**, drag the task to another day's card. Drop it between rows to place it there, or on the day's heading or its **+ Add to …** row to put it at the end of that day.
2. **With the month grid open** (tap the date in the header), drag the task onto a day cell. It goes to the end of that day.
3. **From the task detail page**, tap **Move to day…** and pick a day.

A parent always moves with its subtasks. Completed tasks stay on their day: you can reorder them, but not move them to another day.

## Undo a delete

Deleting is immediate. A dark bar at the bottom says **Deleted "Call the bank"** (or "…and 2 subtasks") with an **Undo** button for 8 seconds.

The undo offer ends early when you make another edit, delete something else, or leave the app. If the task was changed on another device in the meantime, undo says "Can't undo: changed on another device".

When a save fails, a message "Couldn't save: …" shows for 4 seconds.

## TalkBack

Every gesture has a TalkBack equivalent. Each row is read as one item: its title, status and note, priority, whether it is carried over, blocked or linked, its subtask progress, repeat, notes and reminder. Double-tap opens the details.

The row's actions menu offers, where they apply:

- **Move up** and **Move down**
- **Make subtask of "…"** and **Move out of "…"**
- **Mark done** or **Mark not done**
- **Delete**
- **Move to day…** (opens the detail page with the day picker open)

The check reads the status and offers **Start**, **Complete** or **Reopen**. The subtask chevron is its own control, **Expand subtasks** or **Collapse subtasks**.

With TalkBack on, messages such as the undo bar stay until you dismiss them, and offer a **Dismiss** action.

If you turn off animations in Android's settings, day changes, swipes and pages appear instantly.
