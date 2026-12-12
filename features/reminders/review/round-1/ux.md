## Reviewer: UX
## Scope checked
I read the spec and settled.md. I read ReminderPopover.svelte in full and the TaskRow.svelte diff. I grepped TaskList and CalendarGrid for the `r` key and docs/design.md for the key table. I did not run the app, so nothing here was checked at runtime.

The picker's differences from the spec (2×2 chips, an always-visible calendar and time field, the bell on hover, the right-edge chip) all come from settled.md items 11 and 15, so I did not re-raise them. The `r` key is documented in the key tables, and TaskList and CalendarGrid list it in their hint arrays. Remove, the hint link and Esc work as the spec describes.

## Findings
### UX-1 [minor] Digit shortcuts 1-4 change meaning after 17:00
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/ui/src/lib/components/ReminderPopover.svelte:145-147 and :216
- Rule: `docs/tenets.md` (keyboard-first, predictable muscle memory); AC-17 ("Later today" shown only before 17:00).
- Evidence: `pick(choices[Number(e.key)-1])` and the key cap `{i + 1}` both use the index in the filtered list. Before 17:00, `3` means Tomorrow. From 17:00, `3` means Next week, and `4` does nothing because there is no fourth choice. The same key does a different thing depending on the time of day.
- Fix: Give each choice a fixed key (In 1 hour = 1, Later today = 2, Tomorrow = 3, Next week = 4). Leave 2 unused after 17:00. Alternatively, accept the current behaviour and record it in settled.md.

### UX-2 [minor] The Set button is disabled with no explanation
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/ui/src/lib/components/ReminderPopover.svelte:240
- Rule: Web UI review checklist (validation messages sit inline); AC-19 ("a past date and time cannot be confirmed").
- Evidence: With no day picked, or a past day and time, Set is just dimmed to 0.4 opacity. The popover shows no text saying why, such as "pick a day" or "that time has passed". This is confirmed by reading the code. I have not seen it rendered.
- Fix: Show a short muted line next to Set, such as "Pick a day" or "Time has passed". Alternatively, give the disabled button a `title`.

### UX-3 [minor] An empty title gives an empty accessible name
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/ui/src/lib/components/ReminderPopover.svelte:185
- Rule: AC-10 uses "Untitled task" for empty titles. The same fallback is a reasonable baseline for the popover's accessible name.
- Evidence: The popover label is `Reminder for {task.title}`. For a task with an empty title, a screen reader hears "Reminder for ". I did not check how the rest of the UI names untitled tasks.
- Fix: Use `task.title || "Untitled task"`, or whatever fallback the UI already uses.

## Learnings candidates
- none
