# Android reminder alarms (exact alarms, notifications, snooze)
Source: mobile roadmap feature 13; ADR 0031, ADR 0037 · Size: medium · Format: lean

## Problem
Reminders set on the Mac sync to the phone (android-sync), but the phone never shows them. Unlike the
Mac, Android can't hand the OS a notification to show at a set time. The app's own code has to run at
that moment to post it, and usually no dayplan process is alive then. So today a reminder only
notifies when the Mac is awake. Separately, since android-editing, coming back to the app can open the
keyboard on its own.

## Goals
- At a reminder's time the phone shows a notification for it, on the minute, with no dayplan process kept
  alive in between (an OS-scheduled wake-up per reminder, ADR 0031).
- A late reminder on a paired phone first waits for one sync attempt (≤ 10 s, ADR 0037), and isn't shown if
  another device already consumed it.
- Snooze from the notification (10 minutes, 1 hour, Until tomorrow), as on the Mac. Tapping the notification
  opens Today at the task.
- Reminder changes from any source (sync, snooze, or the task finishing) keep the next wake-up current, and the
  wake-up survives a reboot and an app update.
- Ask for permissions only when they matter, and say quietly when reminders can't notify or may be late.
- Fix: returning to the app never opens the keyboard by itself.

## Non-goals
- Setting, editing or clearing a reminder on the phone outside the notification's snooze actions (detail
  views, feature 16).
- A Done action on the notification. The actions match the Mac's three snoozes.
- Any battery-optimization prompt, hint or exemption request. The Nord 4's behavior is checked during build
  and revisited only if reminders arrive late there.
- Withdrawing a shown notification the instant the task is finished on another device while the phone's app
  isn't running. It is withdrawn the next time the phone's core runs (AC-9).
- Coordinating delivery between devices: the Mac and the phone may both show a reminder at its time (ADR 0031).
- Changing the core's reminder rules (consumption, hold, `SnoozeAt`) or the public API, unless the design finds
  that an AC needs it.
- Drag/swipe (14), calendar (15), widget (17).

## Behavior

### Wake-up scheduling
- The phone keeps **one** OS wake-up armed at the instant of the earliest active reminder the core knows
  (`WatchNextReminder`), or none when there is none. Arming it never needs the app to stay open.
- The wake-up is re-armed whenever the core runs and that instant changes: in the foreground, during the
  background sync job (android-sync's ~15 min job), and at the end of every wake-up. So a reminder that
  arrives or moves through sync is picked up at the latest by the next background sync.
- It is re-armed after the phone reboots and after the app is updated, without the user opening the app.
- **Exact timing.** On Android 13+ exact wake-ups are allowed at install (no prompt). On Android 12 they use
  the user-revocable "Alarms & reminders" access. When exact wake-ups aren't allowed (Android 12 with the
  access revoked), the app arms an inexact wake-up instead, and Today shows a **quiet note, once**:
  reminders may be a few minutes late. When the access is granted again, the next arm is exact.
- When notifications are not allowed (denied, or turned off for the app or for its reminder channel), the phone
  arms **no** wake-up and consumes **nothing**. Reminders stay pending for the other devices (the Mac still shows
  every reminder, late ones included). Once notifications are allowed again, the next time the app runs it arms
  the wake-up, and reminders that came due meanwhile are delivered as late (subject to the hold).

### When a wake-up fires
- The app runs briefly in the background, with no visible window. It consumes every reminder that is due (the
  core's consumption, a synced write) and posts one notification per reminder, then re-arms for the next
  reminder and ends.
- **Late reminders** (a minute or more overdue: the phone was off, or the wake-up was inexact or delayed) on a
  paired phone wait for one sync attempt that starts after they came due, at most 10 s (ADR 0037). The wake-up
  triggers that attempt itself (the sync loop isn't running in the background). If the sync shows the reminder was
  consumed, cleared or moved elsewhere, or its task was finished or deleted, it isn't shown, and a moved reminder
  is due at its new time. On an unpaired phone late reminders are shown at once.
- Reminders due while the app is open are shown the same way, as notifications.

### The notification
- One notification per task, on a "Reminders" channel that makes sound and pops up (heads-up). The user can
  change both in system settings. A newer reminder for the same task replaces its notification.
- **Title:** the task's title, or "Untitled task" when blank. **Text:** empty when on time; when late,
  "Was due 15:04" if it was due today, or "Was due Mon 15:04" if earlier (the phone's locale/24h setting).
  The notification's time is the reminder's time.
- **Actions:** "10 minutes", "1 hour", "Until tomorrow". Each sets the task's reminder to now + 10 min / now +
  1 h (truncated to the minute) / tomorrow at 09:00 local, removes the notification, and re-arms the wake-up. It
  works with the app closed and doesn't open it. If the snooze fails (for example the task was deleted
  meanwhile), the notification is removed and nothing else is shown.
- **Tap:** opens the app on Today and scrolls so the task's row is visible: its own row, or its parent's row
  when it is a subtask of a collapsed parent (the collapse isn't changed). If the task isn't on Today (planned
  for another day, finished and hidden, deleted), Today opens as it is. The notification is removed.
- **Withdraw:** while the phone's core runs (foreground, background sync, a wake-up), a shown reminder
  notification whose task is completed or deleted, here or through sync, is removed.

### Permissions and notes
- **Notifications (Android 13+):** asked **once**, while the app is in the foreground, the first time the core
  knows of an active reminder (for example one synced from the Mac). Never asked from the background, never asked
  again by the app after a denial. Android ≤ 12 asks nothing.
- When notifications aren't allowed and there is an active reminder, Today shows a **quiet note, once**:
  reminders won't notify on this phone, with a way to open the app's notification settings.
- Both notes (no notifications, may be late) are quiet, in place, and dismissible. They never block the list.
  Each is shown once per condition. The look follows the design's chosen option, consistent with Today's "Desk
  list" and android-editing's snackbar/sheet style.

### Keyboard on return (fix)
- When the app leaves the foreground, the Today entry bar ("New task") loses focus. Coming back to the app never
  opens the keyboard by itself, whether or not the keyboard was open when the app left. The keyboard opens only
  when the user taps the field. Inside the app nothing changes: the entry bar keeps focus after adding (editing
  AC), and the status-note field in the sheet keeps its autofocus (android-editing AC-10).

### Observability
- Debug log lines (Android log) for: wake-up armed (instant, exact or inexact), wake-up cancelled (no reminder,
  or notifications off), wake-up fired, notification posted / withdrawn (task ID), snooze applied or failed, and
  re-arm on boot/update. They carry task IDs and instants, **never titles**. The core's hold/release/drop lines
  (ADR 0037) appear as before.

## Acceptance criteria
- **AC-1** Notification at the reminder's time, app not running
  Given notifications and exact wake-ups are allowed, the app is not running, and a task has an active reminder
  at T (synced or already known), When T arrives, Then within a few seconds of T a notification shows with the
  task's title and empty text, and the reminder is consumed (a synced write: the Mac's core sees it consumed).
- **AC-2** One notification per due reminder
  Given two tasks with reminders due at the same minute, When the wake-up fires, Then two notifications show, one
  per task, and a later reminder for one of them replaces that task's notification.
- **AC-3** Next reminder re-armed after a wake-up
  Given reminders at T1 < T2, When the wake-up at T1 fires, Then the T2 reminder is not consumed then, and at T2
  its notification shows with the app still not running.
- **AC-4** Reminder changes re-arm the wake-up
  Given the wake-up is armed for a reminder at T, When (a) that reminder moves to T' or is cleared through sync
  while the app is open, or (b) the background sync job receives a new earlier reminder at T0 while the app is
  closed, Then the notification shows at T' (not at T) / not at all, and at T0 respectively.
- **AC-5** Reboot and update re-arm
  Given an active reminder at T in the future and notifications allowed, When the phone reboots (or the app is
  updated) and the app is not opened, Then the notification still shows at T.
- **AC-6** Late reminder after downtime, unpaired
  Given an unpaired phone with a reminder at T, When the phone is off (or the wake-up can't fire) until after T+1
  min and then the wake-up fires, Then the notification shows at once with text "Was due HH:MM" (or "Was due
  Ddd HH:MM" when T is on an earlier day).
- **AC-7** Late reminder on a paired phone waits for one sync
  Given a paired phone with a late reminder at T, When the wake-up fires, Then a sync attempt starts and:
  (a) if another device consumed or cleared the reminder, or finished or deleted the task, nothing is shown;
  (b) if it moved, it is shown at its new time instead;
  (c) otherwise it is shown, marked late, as soon as the attempt ends, and no later than 10 s after the wake-up
  (worker unreachable).
- **AC-8** Snooze actions
  Given a shown reminder notification, When the user taps "10 minutes" / "1 hour" / "Until tomorrow" with the app
  closed, Then the notification is removed, the app doesn't open, the task's reminder is set to now + 10 min / now
  + 1 h (minute-truncated) / tomorrow 09:00 local (visible on the Mac after sync), and the notification shows again
  at that time.
- **AC-9** Snooze of a deleted task, and withdraw on finish/delete
  Given a shown reminder notification, When (a) its task is deleted elsewhere and then a snooze is tapped, Then the
  notification is removed and nothing else shows; When (b) its task is completed or deleted on the phone, or
  through sync while the app's core runs, Then the notification is removed.
- **AC-10** Tap opens Today at the task
  Given a shown reminder notification, When the user taps it, Then the app opens on Today with the task's row (or,
  for a subtask under a collapsed parent, the parent's row) scrolled into view, the collapse unchanged, and the
  notification removed. If the task isn't on Today, Today opens without scrolling to anything and without an error.
- **AC-11** Notification permission asked once, when a reminder matters
  Given Android 13+ and notifications never asked, When the app is in the foreground and the core has no active
  reminder, Then nothing is asked; When an active reminder appears (e.g. by sync), Then the system notification
  prompt shows once; after a denial it is never shown again by the app, including on later launches. On Android ≤
  12 nothing is asked.
- **AC-12** Notifications off: nothing armed or consumed, one quiet note
  Given notifications are denied (or turned off for the app or the Reminders channel) and a reminder at T, When T
  passes, Then no notification shows, the reminder is not consumed (another device's core still sees it active),
  and Today shows the "reminders won't notify on this phone" note once, with a way to open the notification
  settings. When notifications are allowed again and the app runs, Then the wake-up is armed and the overdue
  reminder is shown as late (AC-6/AC-7 rules).
- **AC-13** Exact wake-ups not allowed: inexact plus one quiet note
  Given exact wake-ups are not allowed (Android 12, "Alarms & reminders" off) and notifications are allowed, When a
  reminder becomes active, Then an inexact wake-up is armed (the notification still shows, possibly a few minutes
  late, marked late if a minute or more), and Today shows the "reminders may be a few minutes late" note once.
  On Android 13+ no prompt or settings step is needed for exact wake-ups.
- **AC-14** No reminder, no wake-up
  Given no active reminders (none set, or all cleared/consumed/finished), Then no wake-up is armed, and the app
  never runs in the background on account of reminders.
- **AC-15** Keyboard stays closed on return
  Given Today with the "New task" field focused (keyboard open, or closed by the user with focus kept), When the app
  goes to the background and comes back (Home then reopen, or app switcher), Then the keyboard is not shown and the
  field isn't focused. Tapping the field opens the keyboard. Adding a task still keeps the field focused, and the
  status-note field in the sheet still autofocuses (android-editing AC-10).
- **AC-16** Logs without titles
  Given any of the events listed under Observability, Then a debug log line is written for it with task IDs and
  instants, and no log line written by this feature contains a task title.

## Edge cases & errors
- Core fails to open during a wake-up (e.g. a corrupt DB): nothing is consumed or shown, the error is logged, and
  the wake-up is left as it was so the next app run retries. → AC-1 (negative path, design picks the test level).
- Several reminders due, some late and some fresh: the fresh ones show at once, the late ones after the hold. → AC-7.
- Reminder for a task on another day, or a subtask: shown like any other; the tap follows AC-10.
- Time-zone change: reminders are instants, so the wake-up time doesn't move. "Until tomorrow" and the "Was due"
  text use the zone at that moment. → AC-8, AC-6.
- The user turns notifications off while one is armed: at the next run (foreground, sync job, or the wake-up itself)
  the wake-up is cancelled and nothing is consumed. → AC-12.
- The user clears the app's data or uninstalls: wake-ups go with it (OS behavior). Out of scope.
- Snooze tapped twice quickly, or two actions on different notifications at once: each applies once; the last snooze
  wins for the same task. → AC-8.
- The app is open when the reminder comes due: still a notification (heads-up). → AC-1 (foreground variant).
- The phone is in Doze: the exact wake-up still fires (allowed while idle). → AC-1. OEM battery management delays:
  out of scope (checked by hand on the Nord 4).

## Open questions
None.
