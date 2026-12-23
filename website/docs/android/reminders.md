---
title: Reminders on Android
description: How reminders notify you on the phone, how to snooze them, and which settings they need.
---

A reminder notifies you about a task at a set minute. You set it from the **Reminder** card on the [task detail page](task-detail.md), and it shows as a bell chip with its time on the task's row. Reminders sync, so one set on your Mac also rings on your phone, and the other way round.

## What a reminder looks like

A reminder is a heads-up notification with sound, one per task:

- **Title:** the task's title (or "Untitled task").
- **Under it:** "Reminder · 09:00".
- **If it's late**, for example because the phone was off: "Was due 09:00", or "Was due Tue 09:00" for an earlier day.

On the lock screen the notification is private: it says only "Reminder" until you unlock. It never shows your notes.

Reminders use their own notification channel, **Reminders** ("A task's reminder, at its time"). You can change its sound or importance in Android's notification settings for Dayplan.

## Tap to open the task

Tap the notification to open Dayplan on today's list. Dayplan closes any open detail page, scrolls to the task and flashes it once. If the task is a subtask whose parent is collapsed, it scrolls to the parent.

## Snooze

Expand the notification to see three actions:

| Action | New reminder time |
|---|---|
| **10 minutes** | 10 minutes from now |
| **1 hour** | One hour from now |
| **Until tomorrow** | Tomorrow at 09:00 |

Snoozing moves the task's reminder, so your other devices see the new time after the next sync.

Completing or deleting the task removes its notification, whether you did it on the phone or on another device.

## Permissions Dayplan needs

### Notifications

On Android 13 and later, Dayplan asks for permission to send notifications the first time it has a reminder to deliver. It asks once.

If you say no, the phone doesn't show reminders. Your other devices still do: the phone leaves each reminder for them instead of marking it as seen.

### Alarms & reminders (exact alarms)

To ring on the exact minute, even when the phone is idle, Dayplan uses an exact alarm.

- **Android 13 and later** grant this when you install the app. You don't need to do anything.
- **Android 12** needs your permission under **Alarms & reminders** in the app's settings.

Without it, Dayplan still sets the reminder, but Android may deliver it a few minutes late.

## The two quiet notes

When a setting stops reminders from working well, a small note appears above the day list and inside the task's reminder card:

| Note | What it means | Button |
|---|---|---|
| **Reminders won't notify here** — "Notifications are off for dayplan. Your Mac still shows them." | Notifications are off for Dayplan. | **Settings** opens Dayplan's notification settings. |
| **Reminders may be a few minutes late** — "Alarms & reminders is off for dayplan, so Android may delay them." | Exact alarms are off. | **Allow** opens the exact alarm setting. |

Only one note shows at a time; the notifications note wins. You can dismiss a note. It comes back only if the problem goes away and then returns.

## Reminders when the app is closed

You don't need Dayplan open for reminders to ring. Dayplan sets one system alarm for the next reminder. When it fires, the app wakes briefly, posts every reminder that is due, tells your other devices through sync that they were shown, and sets the alarm for the next one.

Dayplan sets the alarm again after the phone restarts, after an app update, and whenever reminders change, including changes that arrive through sync.

:::note Battery savers
Exact alarms are allowed to fire while the phone is idle (in Doze). Some phone makers add their own aggressive battery management on top of Android, which can still delay or block apps in the background. If reminders arrive late or not at all, check your phone's battery settings for Dayplan and let it run without restrictions.
:::

## Reminders on several devices

Each device shows reminders on its own. The first device to show a reminder marks it as shown, and that syncs to the others, so you don't get the same reminder again later. When a device was off or asleep at the reminder's time, it first tries to sync (for up to about 10 seconds) before showing the late reminder, so it can skip one you already saw elsewhere.

If both devices are on at the reminder's time, both may show it at the same moment. See [How sync works](../sync/overview.md).

To set reminders on the Mac, see [Reminders](../mac/reminders.md).
