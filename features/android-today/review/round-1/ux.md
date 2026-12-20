## Reviewer: UX
## Scope checked
I read `TodayScreen.kt`, `SeedReceiver.kt`, the debug manifest, the README seed section, the `strings.xml` diff, the spec and `checks.md`. I did not run the CLI or the AVD, because the seed has no `--help` and I reviewed read-only. I took the AVD results from `checks.md`: the device tests passed 29/29 and perf passed 5/5. I found no blocking or major UX problems. The three items below are minor.

## Findings
### UX-1 [minor] The done toggle is small and has no accessible label
- Where: `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:160-168`, `android/app/src/main/res/values/strings.xml:23`
- Rule: spec Accessibility ("the done toggle is announced as a toggle with its state"); Material touch-target guidance of at least 48 dp. The chevron in the same file already uses `defaultMinSize(48.dp)`.
- Evidence: the toggle is a 14 sp `Text` with `padding(vertical = 8.dp)`. That is about 37 dp tall and as wide as the text ("2 done"), which is under 48 dp, and it is a primary control. The `show_completed` string ("Show completed tasks") is defined but never used in `src/main`. The counts row sets `mergeDescendants` and the toggle is merged into it. TalkBack therefore most likely reads "4 open · 1 in progress · 2 done, switch, on", with no hint that the control reveals completed tasks. I did not confirm this on the AVD; `TodayA11yTest` would show the real node text.
- Fix: give the toggle `defaultMinSize(minHeight = 48.dp)`. Use the unused `show_completed` string as the toggle's `onClickLabel` or `contentDescription`, or delete it. Put the "Show completed tasks" label on the toggle's own semantics node.

### UX-2 [minor] The seed command gives no feedback on the adb side
- Where: `android/app/src/debug/java/dev/nacx/dayplan/debug/SeedReceiver.kt:35-52`, `android/README.md` (new "A sample day" section)
- Rule: CLI checklist ("clear final summary", "explains what is already done on re-run"). Spec AC-21 only requires logcat lines.
- Evidence: `adb shell am broadcast ...` prints only "Broadcast completed: result=0" whether the seed was added, skipped or failed. The outcome ("seed added N tasks", "seed skipped") is only in logcat tag `dayplan`. The README says so, but a developer who runs the command twice sees identical output.
- Fix: the receiver already uses `goAsync()`, so call `pending.setResultData("seed added N tasks" / "seed skipped: database not empty" / "seed failed: …")` before `finish()`. Then `am broadcast` prints `data="..."`. This is cheap, and the log lines can stay.

### UX-3 [minor] The counts string ends in a dangling separator
- Where: `android/app/src/main/res/values/strings.xml:21` (`counts_open` = "%1$d open · %2$d in progress ·")
- Rule: copy consistency and localizability.
- Evidence: the string ends with "·" so that the done toggle can follow it as a separate `Text`. A translator or a TalkBack user gets a fragment that makes sense only next to its sibling. In the merged counts node it reads "…in progress ·, 2 done". The date heading also has no `heading()` semantics, so TalkBack heading navigation skips it.
- Fix: move the separator into its own non-announced `Text`, or give it `clearAndSetSemantics {}`. Add `Modifier.semantics { heading() }` to the date `Text` at line 142.

## Learnings candidates
- A Compose control that is a styled `Text` (the done count here) needs a "touch target of at least 48 dp and an explicit label" rule in the Android conventions. The chevron got it right and the toggle did not, so the rule lives only in the author's head.
