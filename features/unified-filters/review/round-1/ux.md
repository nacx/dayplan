## Reviewer: UX
## Scope checked
I read spec.md and settled.md, then the mac FilterStrip, StatusCounter and PriorityCounter, the App.svelte header and Esc/digit wiring, and the Android FilterSheet, FilterButton, FilterSummary, TodayScreen and WeekAgenda diffs. I also read the strings, the shortcuts list and the Android and mac user docs. I did not run the app or any command. I compared the new controls with the existing mac PriorityCounter idiom and the Android action sheet's priority chips. The controls match both, and the empty, clear, indication and filter-hiding states match the spec. I found only polish items.
## Findings
### UX-1 [minor] Android summary chips are below the 48dp touch target
- Where: android/app/src/main/java/dev/nacx/dayplan/today/FilterSheet.kt:119
- Rule: Android accessibility. The same file's FilterButton is 48dp, and Header uses `defaultMinSize(minHeight = 48.dp)` for the counts line.
- Evidence: SummaryChip uses `defaultMinSize(minHeight = 32.dp)` and drops a filter on tap. It is the only way to remove a single value without opening the sheet. A 32dp target is easy to miss and fails the 48dp guideline.
- Fix: Keep the 32dp visual but pad the click area to 48dp. For example, wrap the chip in a 48dp-high box that holds the clickable, or use `minimumInteractiveComponentSize()`.
### UX-2 [minor] Android user docs have an orphaned empty heading
- Where: website/docs/android/overview.md:27-29
- Rule: Docs requirement in spec.md ("Docs") and the product's doc structure.
- Evidence: `### Show or hide completed tasks` is followed straight by `### Filters`, so it has no body. The old toggle text was removed and the heading stayed.
- Fix: Delete the empty heading, or fold it into Filters. If it is kept, add an anchor note saying Show completed is now in the filter sheet.
### UX-3 [minor] The mac shortcut help does not mention Esc clearing filters
- Where: ui/src/lib/shortcuts.ts:34-36
- Rule: Spec "Indication and clearing". Esc now clears the `/` text, priority and status filters, and the help lists only `esc` as "back". The Clear button's title does say "Clear filters (Esc)".
- Evidence: The shortcut list has "3210 filter priority" and "esc back". Nothing says Esc clears the filters. This is a discoverability gap only. The behavior itself is covered by AC-12 tests.
- Fix: Relabel to "back / clear filters", or add a line such as `{keys:["esc"], label:"clear filters"}`. Update shortcuts.test.ts to match.
### UX-4 [minor] The Android sheet's section titles have no heading semantics
- Where: android/app/src/main/java/dev/nacx/dayplan/today/FilterSheet.kt:193-201
- Rule: Android accessibility. A TalkBack user cannot jump between groups.
- Evidence: `Section` renders PRIORITY and STATUS as plain `Text`. The chip groups have no group label, so the choices are read as a flat list.
- Fix: Add `Modifier.semantics { heading() }` to the Section text.
## Learnings candidates
- none
