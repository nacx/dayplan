## Reviewer: UX
## Scope checked
I read the spec, settled.md, checks.md and the TaskControls, TodayScreen, WeekAgenda, PriorityLabels and strings.xml diffs. I skimmed DragVisuals and DragLayer for reduced-motion handling. I did not build or run the app, because the AVD and Nord4 checks are already recorded in checks.md and AC-6 is still pending there.

The review covered four areas:
- **Priority scale:** the a11y semantics, and the one-line rule with its short form.
- **Switch:** its touch targets and its animation.
- **Today pill:** the pill's rounding, size and line height.
- **Drag:** the reduced-motion handling.

Apart from the finding below, I found nothing against the spec:
- Each priority segment is a selectable `RadioButton` with the full name as its contentDescription, `maxLines = 1`, and a 56 dp target.
- The switch segments are 48 dp `Tab`s with the full a11y names, and the letters are cleared from semantics.
- Animations snap when `ValueAnimator.areAnimatorsEnabled()` is false, for the switch thumb, the card glide and the gap slide.

## Findings
### UX-1 [minor] Switch thumb is 2 dp off-centre and overflows the track in Week
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:762-776 (track and thumb geometry)
- Rule: spec AC-6 (the switch matches the approved W-A look); settled.md design entry "W-A sliding pill".
- Evidence: the two 48 dp segments make the switch 96 dp wide. The track is drawn from x=4 to x=92 (`SWITCH_INSET_X` = 4 dp on each side). The thumb is `SWITCH_SEGMENT - SWITCH_INSET_X - 4.dp` = 40 dp wide, placed at `thumbX + 4 + 2` dp.
  - Day: the thumb spans 6 to 46 dp, so its centre is at 26 dp. The "D" is centred at 24 dp.
  - Week: the thumb spans 54 to 94 dp, so its centre is at 74 dp. The "W" is centred at 72 dp, and the thumb overhangs the track's right edge (92 dp) by 2 dp.
  - The comment says "inside the track, 2 dp in from its edges", which the numbers don't match. The Day and Week thumb positions are mirror-asymmetric.
- Fix: make the thumb 44 dp wide, which is `SWITCH_SEGMENT - 4.dp`, and offset it by `thumbX + 2.dp`. Both letters are then centred in their thumb, and the thumb sits 2 dp inside the track in both states. Alternatively, centre the thumb on the segment with `(SWITCH_SEGMENT - width) / 2`. Confirm in the pending Nord4 AC-6 check.

## Learnings candidates
- none
