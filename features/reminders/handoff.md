# Handoff: reminders

## Source: GitHub issue #34 (https://github.com/nacx/dayplan/issues/34), verbatim

### Reminders: allow configuring notifications for tasks

I would like to be able to configure reminders and notifications for tasks.
I would like to be able to set, for a task, a time when I'll get a notification reminding me of the task.

* I should get some default options like "remind me in 1 hour", "remind me tomorrow", "next week", etc., and then an option to pick a custom date and time.
* Reminders should show a notification in the operating system. notification should include the task title (not the notes), and when clicked, it should go to the app list and select the concrete task.
* The notification should stay open until clicked or explicitly closed.
* Reminder time can be edited after creating, to change it.
* If the OS supports it, the notifications should offer to notify again after a certain time, similar to what happens with Calendar notifications.

## Issue metadata
- Type Feature, label `area: widget` (probably better `area: app-shell`; mention it to the user, don't relabel without asking).

## Important: this introduces clock time
- The app is **day-granular by design** (tenet 8, and the user said "day granularity only" on 2026-12-01). A reminder needs a time of day. The spec must make explicit that this is a reminder time **on top of** the task's day, not a change to how tasks are scheduled or ordered, and confirm with the user. Decide whether the reminder is tied to the task's day (e.g. "today at 15:00") or is an independent date+time, and what happens to a pending reminder when the task is postponed, moved to another day, completed, or deleted (and undo).

## What already exists (base 0253546)
- **dock-badge (#22)** made the app keep running after the window closes (only Cmd+Q quits) and added a day watcher for midnight. Reminders only fire while the app runs: the spec must say what happens to reminders that were due while the app was quit (fire on next launch? mark missed?).
- Wails v3 is imported only by `main.go` (ADR 0001/0003); notifications are a shell concern. Check what Wails v3.1 offers for macOS notifications (`UNUserNotificationCenter`: actions, persistent alerts, click handling) versus needing a small native helper. Persistent "stay until clicked" banners are the **Alert** style, which the user chooses in System Settings per app; the app can't force it, so the spec must say that honestly. Notification permission must be requested at first use, not at launch. Ad-hoc signing may limit notifications; check.
- **Snooze-like "notify again later"** from the notification maps to notification actions; note the product dropped task snooze (#9), so this is only re-notifying, not hiding the task.
- Clicking a notification opens the app, shows the list for the task's day and selects the task; check how calendar-views (#29) and the list navigate to a day.
- **scheduling** (#9, in design) adds a date popover with quick choices on the shared `Popover` component (#27). The reminder picker ("in 1 hour", "tomorrow", "next week", custom date and time) must reuse that component and feel the same. Coordinate with scheduling's design.
- The reminder time and its state belong in the headless core (tenet 13), persisted (new migration), exposed through intent RPCs (`SetReminder`, `ClearReminder`), so future consumers can see reminders. The scheduler that fires them lives in the core (with the `Clock` seam for tests); the shell only delivers the notification.

## Visual design rule (user, 2026-12-05)
This feature is visual (reminder picker, a reminder glyph on rows, the expanded row). Before the design gate, produce **3 visual design options in one interactive HTML prototype** (`design-options.html` in the feature folder, published as a private Artifact) and let the user choose. See `.factory/project.md` → Quality bars.

## Parallel work (avoid conflicts)
- TaskRow is touched by subtasks (#8), markdown-notes (#17), notes-icon-opens (#31), priority-marker (#32) and scheduling (#9). Coordinate glyph order with priority-marker and scheduling. Re-check the highest ADR and migration numbers on main and every sibling branch/worktree right before writing one (scheduling also adds a migration).

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable: in place (small anchored popover), minimum clicks with keyboard parity, everything undoable without confirmation, optimistic UI, local only.
- macOS only. **Verify by launching the real installed app** and receiving a real notification (permission prompt, click-through, re-notify) before saying done; tests can't cover the OS side.
- Repo conventions: ADRs committed in docs/adr (likely one for notifications and the scheduler); acceptance tests in test/acceptance/reminders/ with a README listing ACs and `// AC-n:` comments; e2e in test/e2e; `make check` must pass before finishing.
- The PR description should say `Closes #34`.

## Next step
Review DONE (2 rounds, HEAD ce7f259). Learn phase. Human real-app checklist (implementation-notes.md, slice 9) still pending before merge.
