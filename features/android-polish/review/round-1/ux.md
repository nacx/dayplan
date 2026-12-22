## Reviewer: UX
## Scope checked
I read spec.md, settled.md and the header, ViewSwitch, TodayButton and landing-label diff in TodayScreen.kt. I also read Landing.kt, the strings.xml diff, and the card glide and reduced-motion handling in DragLayer.kt. I did not run the app, so these findings come from reading the code only.

## Findings
### UX-1 [minor] The pinned landing label is a polite live region that rewrites on every target change
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt (the landing Text, `liveRegion = LiveRegionMode.Polite`), android/app/src/main/java/dev/nacx/dayplan/today/Landing.kt:70-86
- Rule: AC-15, "during a drag, the existing TalkBack move actions are unchanged". Spec Non-goals, "no new vibration" and no change to how a drag behaves.
- Evidence: The label text changes at each gap, nest, day or cell change while dragging. As a live region it will make TalkBack queue an announcement each time. I could not confirm how this behaves under TalkBack, because TalkBack users drag through the move actions and not by touch. If it does misbehave, the symptom would be a flood of speech during a drag.
- Fix: Confirm with TalkBack on the AVD. If it is noisy, drop the live region and keep the label as plain text, or announce only the final "Release: no change" state.

### UX-2 [minor] The landing label puts the moved task's title last, where the ellipsis cuts it
- Where: android/app/src/main/res/values/strings.xml (`landing_gap`, `landing_gap_day`, `landing_child`), Landing.kt:78-85
- Rule: Spec, "Drag landing" (the words label names the target).
- Evidence: The label is one line at 14sp with `TextOverflow.Ellipsis`. The cross-day form "→ Thu 24 Dec · after <long title> · <moved title>" is the longest one. At font scale 1.5 on 360 dp it can lose the moved title, or part of the "after X" title that names the landing spot. The spec does not require this label to be whole, and the user picked the label, so this is polish only.
- Fix: Optional. Drop the moved title from the label at large font scales, or let the label wrap to two lines inside the counts row's 48 dp minimum height.

## Learnings candidates
- none
