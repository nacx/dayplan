---
title: Reminders
description: Get a macOS notification for a task at the minute you choose, and snooze it.
---

A reminder makes your Mac show a notification for a task at a set time. Each task can have one.

## Set a reminder

Select the task and press <Kbd>r</Kbd>, or click the bell that appears at the end of the row.

<Shot name="reminder" alt="The reminder picker: four quick choices, a month calendar, a time field with minus and plus 15 minutes, and Set" />

Pick a quick choice with its number key or a click:

| Key | Choice | When |
|---|---|---|
| <Kbd>1</Kbd> | **In 1 hour** | An hour from now |
| <Kbd>2</Kbd> | **Later today** | Today at 18:00 (offered until 17:00) |
| <Kbd>3</Kbd> | **Tomorrow** | Tomorrow at 09:00 |
| <Kbd>4</Kbd> | **Next week** | Next Monday at 09:00 |

Or choose your own: pick a day in the calendar, type a time (24-hour), nudge it with **−15m** and
**+15m**, and click **Set** or press <Kbd>↩</Kbd>. The time has to be in the future.

To remove a reminder, open the picker and choose **Remove reminder**, or press <Kbd>⌫</Kbd>.

:::note
If notifications are off for Dayplan, the picker says so and offers to open **Notifications
settings**. The reminder is saved anyway, and shows on your other devices.
:::

## See reminders

A task with a reminder has a chip at the right of its row:

- **16:30** for today,
- **Tue 09:00** for the next six days,
- **Jan 4, 09:00** for later.

The chip turns orange in the hour before the reminder. Expand the task to see the full date, with
**Change** and **Remove**.

Moving a task to another day keeps its reminder. Completing or deleting a task hides its reminder,
and reopening it (or undoing) brings it back.

## When the reminder fires

At the set time, macOS shows a notification with the task's title. It never shows the notes.

- **Click** it to bring Dayplan to the front, on the task's day, with the task selected.
- **Snooze** it from the notification's **Options**: **10 minutes**, **1 hour** or **Until
  tomorrow** (09:00).

Completing or deleting the task removes its notification.

Reminders fire as long as Dayplan is running, even with its window closed. If your Mac was asleep
or Dayplan wasn't running at the time, the notification shows as soon as it can, with **Was due
09:00** under the title.

With [sync](../sync/overview.md) on, each device shows reminders on its own, and the first one to
show a reminder tells the others, so a late reminder isn't repeated on every device. Two devices
that are both awake at the time may both show it.

## The Dock badge

The number on Dayplan's Dock icon is how many top-level tasks are still open for today, including
those carried over from earlier days. It disappears at zero. macOS only shows it when Dayplan is
allowed to send notifications.
