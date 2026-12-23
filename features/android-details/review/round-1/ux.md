## Reviewer: UX
## Scope checked
I read the spec's Behavior, TalkBack and Motion sections and settled.md. I read TaskDetail.kt in full, the strings diff, and the LinksCard picker. I compared the title and notes fields with EntryBar's existing field semantics. I did not run the app or the tests, because this is an Android Compose UI and the worktree has no CLI or `--help` path to exercise.
## Findings
### UX-1 [minor] Link picker has no empty-results state
- Where: android/app/src/main/java/dev/nacx/dayplan/today/LinksCard.kt:232
- Rule: Web UI/screen checklist ("every flow has loading, empty, error and success states"); spec Links section (search across days).
- Evidence: `for (c in candidates) CandidateRow(...)` renders nothing when a non-empty query matches no task. No "No matching tasks" string exists in the strings.xml diff. The user can't tell "no match" from "still searching". I didn't confirm what the picker shows on an empty day with an empty query.
- Fix: Add a quiet "No matching tasks" line when the search has settled with zero candidates. For an empty query, show "No tasks on this day".

### UX-2 [minor] "Saved" label shows on entering notes edit mode before anything is typed
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TaskDetail.kt:468-509
- Rule: Spec Notes (autosave feedback should reflect an actual save).
- Evidence: `saved` starts `true`, and `text == ui.notes` holds on entry, so "Saved" is drawn at once. The `LaunchedEffect(text)` then sets `saved = false` for 400 ms and back to `true`. So the label shows, blinks off, and shows again, with no edit made. It should stay hidden until the first change. The blink is deduced from the code, not observed on a device.
- Fix: Track a `dirty` flag set in `onValueChange`, and show "Saved" only when `dirty && saved`. Skip the initial `LaunchedEffect` run.

## Learnings candidates
- none
