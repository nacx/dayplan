## Reviewer: spec compliance (SPEC)
## Scope checked
I read the spec, settled.md and implementation-notes, then traced the core, the notify adapter, the API conversion, the quick choices in the UI and the Info.plist. I used the diff range ca09ddf..HEAD and checks.md (lint, test, build and breaking all exit 0). I did not re-run the e2e suite. I did not drill into the UI components line by line. For those I relied on the notes' described e2e specs and the unit tests.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 set | met | internal/core/reminders.go:30-62 (SetReminder, then change stream via apply); acceptance reminders_test.go |
| AC-2 replace | met | reminders.go:53-62 (before = old, one reminder per task) |
| AC-3 clear | met | reminders.go:66-90 (idempotent when absent); a cleared reminder is not in `s.reminders`, so fireDue never delivers it |
| AC-4 past rejected | met | reminders.go:49-52 and domain/reminder.go:24 (ErrInvalid; compared to the current minute) |
| AC-5 done rejected, subtasks accepted | met | reminders.go:45-47; acceptance TestAC5_SubtasksAcceptReminders |
| AC-6 undo/redo | met | `reminderChange` is an undo step (core/undo.go); tests in undo_test.go and acceptance undo_test.go |
| AC-7 move keeps reminder | met | The reminder lives beside the task, not in Task. `tree()` copies the whole step, so the maps survive. |
| AC-8/9 cancel and restore | met | `reminderOf` derives the active reminder from live and not-done (reminders.go:218-227). A kick on apply (planner.go:903) makes a restored past reminder fire at once. |
| AC-10 delivery once | met | fireDue consumes in one apply and sends to watchers (reminders.go:136-177); notify.deliver sends title only, with "Untitled task" for a blank title (notify.go:150-164) |
| AC-11 withdraw | met | notify.go `changed` withdraws on done or removed; `Run` reads the due stream with priority |
| AC-12/13 missed while quit or asleep | met | The first watcher's scheduler consumes at once. `Late` is `now-At >= LateAfter`. `reminderCheck` caps the wait, so wake is noticed. Body gives "Was due …" (notify.go:240-251). |
| AC-14 click | met in code, human-pending | The reveal path is in main.go, ViewState.reveal and TaskList. 10 e2e tests cover it. The real-app click is on the human checklist. |
| AC-15 snooze | met in code, human-pending | notify.Respond uses `domain.SnoozeAt` (10 min / 1 h truncated, tomorrow 09:00); e2e covers it; the real Options menu is on the human checklist |
| AC-16 stale | met | Respond drops the SetReminder error (ErrPrecondition or ErrNotFound); the UI reveal falls back to today with nothing selected |
| AC-17 quick choices | met | ui/src/lib/time.ts:46-60 (hour, later only before 17, tomorrow 09:00, next Monday with a week on Mondays) |
| AC-18 keyboard and mouse | met per notes and tests | ReminderPopover tests and reminders-picker.spec.ts. Keys 1–4 are the design-approved extra. |
| AC-19 custom | met per notes | MiniCalendar plus time field, past not confirmable (e2e and unit) |
| AC-20 glyph | met | TaskRow chip, with e2e reminders-row.spec.ts |
| AC-21 permission at first use | met in code, human-pending | Authorize runs only on the first change event with a reminder or the first due one (notify.go:206-220), never at launch |
| AC-22 off hint | met in code, human-pending | The picker hint plus the `notifications:settings` event |
| AC-23 Alerts default | met in config, human-pending | build/darwin/Info.plist sets NSUserNotificationAlertStyle=alert; the Makefile `plist-check` enforces it |
| AC-24 persist | met | Migration 0004 and `LoadReminders` in `New` |
| AC-25 snooze retired | met | The proto field is deprecated, `Task.SnoozedUntil` and the column use are removed, `make breaking` passes, and TestAC25 covers it |

## Findings
### SPEC-1 [minor] Real-app verification items are still unconfirmed
- Where: implementation-notes.md slice 9 "HUMAN CHECKLIST"
- Rule: spec "Rollout & migration" says "Real-app verification before done: install, permission prompt, a real delivered alert, click-through, Snooze, and a missed-while-quit delivery"
- Evidence: the notes record no results for the human checklist. That covers the AC-10, 11, 12, 14, 15, 21, 22 and 23 behaviours that only macOS can exercise. The code paths exist and match the spec.
- Fix: the human runs the checklist before merge and the results get recorded. This is not a code change. I rate it minor because the path is traced and unit/e2e tested, but "done" depends on it.

No scope creep beyond what the design gate approved. The design-approved extras are the 1–4 keys, the mini calendar with ±15 minute steppers, and the hover bell. No non-goals were implemented. The deviations in implementation-notes (the renumber of `remind_at` from 16 to 18, the subtask reveal, and the Add reminder line) are covered by settled.md lines 15 and 17 or are not user-visible. The `remind_at` renumber is unreleased and `make breaking` passes.

## Learnings candidates
- none
