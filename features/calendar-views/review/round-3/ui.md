## Reviewer: UI
## Scope checked
I read the b7ca2f4..HEAD diff for the UI tree: App.svelte, CalendarGrid, DayCell, ScrollRegion, TaskList, CommandBar, dnd.ts and tokens.css. I also read DayCell's styles and grepped for other scroll handling. I did not run any commands (no lint, typecheck, or tests) and did not launch the app. The flex and sticky layout judgments below come from reading the CSS.
## Findings
No findings. Checked against the four review areas:
- **Component reuse:** ScrollRegion is a new primitive. It replaces ad-hoc scrolling and does not duplicate an existing component. It is used for the list, the month and each week day, with one `fill` variant.
- **Design system:** the new code uses only `--space-*` and `--bg` tokens. The CommandBar z-index and stacking comment in tokens.css stay consistent after `sticky` became `relative`.
- **Layout:**
  - Flex shrinking: the `main` column (`height: 100vh`, `box-sizing: border-box`) with `.region` (`min-height: 0`, `overflow: auto`) shrinks correctly, and the specificity of `.region`, `.grid.week` and `main > *` resolves as intended.
  - Month: the sticky weekday row sits inside the scroll container with zero top padding.
  - Week: each day's region fills a stretched flex cell, so the cells need no extra height constraint.
- **Visual states:** the empty-state message in TaskList moved inside the region and still renders.
- **Conventions:** the `data-region` hook and the `REGION` constant keep App's scroll reset out of the DOM structure. `scrollOnDrag` reads the region box once per drag, only schedules frames near an edge, and cleans up on detach. `edgeSpeed` is unit-tested.
## Learnings candidates
- none
