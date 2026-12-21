## Reviewer: UX
## Scope checked
I read the spec, settled.md, and the strings, EntryBar, NoticeBar and failure-reason code in the worktree. I compared the Today screen and its sheet with the existing sync screen's copy and patterns. I did not run the app or any commands, because this is an Android UI diff and I have no AVD here.
## Findings
### UX-1 [minor] "Couldn't save" reasons are hardcoded English, not string resources
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt:418-425
- Rule: Copy consistency. Every other user-visible string in this feature, and in the sync screen, lives in `res/values/strings.xml`.
- Evidence: `reason()` returns literals such as "the task was deleted elsewhere" and "the planner couldn't be reached". They are inserted into the `couldnt_save` format string at TodayScreen.kt:~224, so the notice is half localizable and half not.
- Fix: Map each `Code` to a string resource. Have `Notice.Failed` carry the resource id, or resolve it in the composable.
### UX-2 [minor] The one-line snackbar can cut off the failure reason
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:~247 (`Text(text, maxLines = 1, overflow = Ellipsis)`)
- Rule: The spec says a failed edit "says" a short reason (AC-19). The truncation allowance (one line) is stated only for the delete title.
- Evidence: "Couldn't save: the task was deleted elsewhere" is about 45 characters, and the snackbar has 12 dp padding on each side. On a narrow phone or with a large font scale, the part after the colon, which is the reason, is the part that gets ellipsized. I did not measure this on a device.
- Fix: Allow 2 lines for `Notice.Failed` and `Notice.CantUndo`. Keep 1 line only for the delete notice, whose title is what gets truncated. Check on a 360 dp device at a large font scale.
### UX-3 [minor] A contentDescription on the editable entry field may hide the typed text from TalkBack
- Where: android/app/src/main/java/dev/nacx/dayplan/today/EntryBar.kt:~92 (`.semantics { contentDescription = label }`)
- Rule: AC-21 says the entry bar is labelled "New task".
- Evidence: In Compose, a `contentDescription` on an editable text node can take precedence over the field's text when TalkBack announces it. The user may then hear "New task" instead of what they typed. This needs a check with TalkBack on the AVD.
- Fix: Confirm in the AC-21 device test or by hand that TalkBack reads the typed text. If it doesn't, label the field through a `Text` in the `decorationBox` placeholder, or put the label in `stateDescription`/`semantics { text }` handling instead of `contentDescription`.
## Learnings candidates
- none
