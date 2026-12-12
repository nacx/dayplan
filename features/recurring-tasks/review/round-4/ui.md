## Reviewer: UI
## Scope checked
I reviewed the UI diff f0728f6..HEAD under ui/src. That covers RepeatPopover, the TaskRow, TaskList, CalendarGrid and DayCell changes, and the tokens.css diff. I compared them against abstractions.md → UI components and the existing components, and I grepped the new styles for hard-coded colors and sizes. I did not run the app, the tests or the linters. I did not check narrow-width layout in a browser.
## Findings
No findings.
- **Reuse:** RepeatPopover is built on the shared `Popover`. Rows go through `TaskRow` and the hints through `Hints`. I found no duplicated button, modal or layout primitive.
- **Tokens:** the new `--text-2xs` and `--text-xs` tokens are used in RepeatPopover and TaskRow, and colors come from tokens. The remaining literal px sizes and radii in the new CSS match what `ReminderPopover`, `LinkPopover` and `DayCell` already hard-code (22 literal radii across components). Switching to tokens would be polish, not a defect.
- **Visual states:** the popover shows "Not repeating" for a plain task. The Set button is disabled while the draft is invalid.
- **Dependencies:** no new library was added.
## Learnings candidates
- none. The abstractions.md `RepeatPopover` entry matches the code, but it still says `r`, while the settled integration decision moved the key to Shift+R. Update it when the branch merges.
