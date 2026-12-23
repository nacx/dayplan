## Reviewer: UX
## Scope checked
I read the round 2 diff and the context pack. I also read the Android summary chip code in `FilterSheet.kt` and the filters section of `website/docs/android/overview.md`. I did not run the app or any commands, because the diff is a small review-fix round with no CLI surface.
## Findings
No findings.

- **Shortcut help label.** The Esc label "back, clear filters" now matches what the Esc handlers do, which is clear the `/`, priority and status filters. The shortcut help test, the shortcuts source and the e2e spec all carry the same text.
- **Summary chip touch target.** `minimumInteractiveComponentSize()` gives the 32 dp chip a 48 dp touch target and keeps its look. This is the standard Material pattern, so I'm not raising it.
- **Section headings.** The new heading semantics on the sheet's sections let TalkBack move between groups. That is an accessibility improvement.
- **Android docs.** The removed heading "Show or hide completed tasks" was empty. Its content already sits under Filters as "Show completed". The line "a task you add while filtering stays visible until you move to another day" still matches the new behaviour. The task is also forgotten on a return from the foreground and on a mode or week change. This is a small wording gap, not a defect.
## Learnings candidates
- none
