## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md, implementation-notes.md and the round-2 checks. I traced the delivery, undo and cancel paths in `internal/core/reminders.go`, including the round-1 `fireDue` rewrite. I also checked `notify.go` (title, "Untitled task", "Was due"), the proto `snoozed_until` deprecation, and `ui/src/lib/time.ts` (quick choices, 17:00 cutoff). I did not run any commands or tests. The AC verdicts for the UI, notification-click and OS-permission paths rest on the implementation notes and the checks file, which report lint, test, build and breaking green and e2e at 250 passed with one @perf timing failure that passed alone.

| AC | verdict | evidence |
|---|---|---|
| 1 Set | met | `internal/core/reminders.go` SetReminder; acceptance `reminders_test.go`; `taskToProto` sets `RemindAt` |
| 2 Replace | met | the stored reminder is replaced; one reminder per task in the `s.reminders` map |
| 3 Clear | met | `ClearReminder` is idempotent; `reminderOf` is zero once cleared, so nothing is delivered |
| 4 Past time | met | `domain.ReminderAt` returns ErrInvalid; the order is validate, then no-op (notes, slice 2) |
| 5 Only unfinished | met | done tasks return ErrPrecondition; `TestAC5_SubtasksAcceptReminders` covers subtasks |
| 6 Undo/redo | met | `reminderChange` steps of kind `stepOther`; `remindersBefore` and `remindersAfter` maps |
| 7 Move keeps | met | the reminders map is keyed by task id and untouched by move or carry-over; acceptance covers it |
| 8 Complete cancels, un-complete restores | met | `reminderOf` is zero when the task is done; a past instant is due at once, marked late (`LateAfter`), `reminders.go:188` |
| 9 Delete cancels, undo restores | met | `reminderOf` requires the task to be live; undo restores it (`TestReminderRestoredDue`) |
| 10 Delivery | met | `fireDue` consumes the reminder and sends a `DueReminder`; `notify.go` sends the title only, with "Untitled task" for a blank one |
| 11 Withdraw | met | `notify.Run` withdraws when the task completes or is deleted; `TestRunSendsBeforeWithdrawing` |
| 12 Missed while quit | met | `fireDue` fires reminders whose time has passed at the first scheduler run; `Body` adds "Was due" (`notify.go:257`); consuming them makes it once |
| 13 Missed asleep | met | the scheduler re-checks within `reminderCheck`; late is marked via `LateAfter`. Real-sleep behaviour is not separately verifiable here |
| 14 Click | met | `view.reveal` and TaskList `pendingReveal`; e2e `reminders-reveal.spec.ts`; the subtask case matches the `[review]` settled decision |
| 15 Snooze | met | `snoozes` map and `domain.SnoozeAt`; e2e `reminders-notify.spec.ts` |
| 16 Stale actions | met | a Snooze on a done or deleted task sets no reminder; a click opens on today with nothing selected; e2e covers both |
| 17 Quick choices | met | `time.ts:35-53` (Later today only before 17:00); `ReminderPopover` |
| 18 Keyboard/mouse | met | per slice 7 notes and `reminders-picker.spec.ts` |
| 19 Custom | met | a past date and time cannot be confirmed (slice 7 notes) |
| 20 Glyph | met | chip, bell and expanded `.remline`; `reminders-row.spec.ts` |
| 21 Permission at first use | met (human-pending) | Authorize runs on the first non-zero reminder, not at launch; the real-app prompt is on the human checklist |
| 22 Off hint | met (human-pending) | `notifications:status` and the "Open Notifications settings" link; the real-app check is on the human checklist |
| 23 Alerts default | met (human-pending) | `NSUserNotificationAlertStyle=alert` is enforced by `make plist-check`; a fresh-install check is on the human checklist |
| 24 Persist | met | store migration 0004; `LoadReminders` |
| 25 Snooze retired | met | `planner.proto:409` is `[deprecated = true]`; the domain field and store column use are removed; `make breaking` is green |

Edge cases (unknown id, idempotent clear, minute-boundary pick, several due at once) are met. The minute-boundary pick re-reads `new Date()` at pick time.

Non-goals: none implemented.

Deviations in implementation-notes: the slice-6 "Add reminder" line was settled by the user (`settled.md` item 15). The reveal-a-subtask behaviour is covered by `settled.md` item 17.

## Findings
No blocking or major findings.

### SPEC-1 [minor] Round-1 delivery semantics with several watchers are narrower than "delivered once to every client"
- Where: `internal/core/reminders.go:195-206`
- Rule: spec "Every reminder is delivered at most once"; AC-10.
- Evidence: a watcher whose buffer is full is dropped, and a reminder consumed meanwhile goes only to the remaining watchers. When the last watcher is dropped, nothing is consumed. At-most-once holds, and a sole watcher (the shell) never misses a reminder. This only matters if a second slow client watches reminders. ADR 0024 and the proto comment document it.
- Fix: none needed. Mentioned only because it is user-visible only for multiple watching clients.

## Learnings candidates
- none
