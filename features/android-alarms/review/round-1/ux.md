## Reviewer: UX
## Scope checked
I read spec.md, settled.md and the diff for the user-visible Android surfaces: SystemNotifications, ReminderNoteCard, MainActivity (permission prompt, note actions, reveal), TodayScreen (reveal flash, focus clearing), TodayViewModel notes, Times.kt, strings.xml and the manifest. I did not build the app or run it on a device, so I have no real-output quotes. The baseline was the existing Today and android-editing patterns (snackbar and sheet, strings in resources) and the Mac's notify.Body.

The flows match the spec and the chosen option B:
- The permission is asked once, in the foreground, and only when a reminder exists.
- The notes are quiet, in place and dismissible, and each has a fix action.
- The tap reveals the task row and clears the reveal hint in a `finally`.
- The row flash respects the system animation scale.
- The notification has a private/public split, the Reminders channel, and three snooze actions that need no app open.

## Findings
### UX-1 [minor] "Was due" text is hardcoded in Kotlin, not a string resource
- Where: android/app/src/main/java/dev/nacx/dayplan/ui/Times.kt (`lateText`)
- Rule: the Web UI checklist item "Copy is consistent with existing terminology", and the Android pattern that all user-facing copy lives in `strings.xml` (every other new string in this diff does).
- Evidence: `"Was due $time"` and `"Was due ${weekday} $time"` are literals. The weekday comes from the locale but the phrase cannot be translated. settled.md only narrows the 24 h rule, not the wording.
- Fix: use a format string (`reminder_was_due` and `reminder_was_due_day`) passed in by `SystemNotifications`, or keep the function pure and accept the format strings as parameters.

### UX-2 [minor] The reveal gives TalkBack users no cue
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt (the reveal `LaunchedEffect` and `flashing`)
- Rule: the Web UI checklist item "Accessibility: focus management, ARIA only where needed".
- Evidence: after a notification tap the list scrolls and the row flashes, but nothing is announced and accessibility focus does not move. The adds path has a live-region announcement ("Added %s"); the reveal has none. With reduced motion the tint also never shows, so there is no visual cue either.
- Fix: announce the revealed row, for example by setting the row's description as a polite live region for the flash, or by requesting accessibility focus on the row. If that is left out, record it as accepted.

### UX-3 [minor] Two KDoc blocks stacked above `take()` in MainActivity
- Where: android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt (around the `ReminderAccess` insertion)
- Rule: code clarity.
- Evidence: the original `/** Takes a dayplan://pair or dayplan://setup link … */` now sits above the new `ReminderAccess` KDoc and no longer documents `take()`. The new block (`ReminderAccess`, `accessChanged`, `openNoteSettings`) was inserted between that comment and the function it described.
- Fix: move the "Takes a … link" comment back above `take()`.

## Learnings candidates
- none
