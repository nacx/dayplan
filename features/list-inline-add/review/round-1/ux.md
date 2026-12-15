## Reviewer: UX
## Scope checked
I read the spec, settled.md and the diff, and read AddArea.svelte in full. I also read the TaskList, DayCell and NewTaskLine changes and the acceptance README. The baseline was the week and month cell click-to-add behaviour. I did not run the app (read-only, and pointer checks are a human step per the learnings). I checked the following against the spec and the baseline:
- **Hover hint:** the hint is hidden from assistive tech with `aria-hidden`, shows only under `@media (hover: hover)`, and is hidden while the line is open or the `/` filter is on.
- **Keyboard path:** `n` and the bar are unchanged, so keyboard users lose nothing.
- **Closing behaviour:** Esc, blur and empty-state handling follow the existing line.
- **Copy:** "Add a task" matches the existing placeholder.
- **Week and month fit rule:** the hint is hidden where the area is too short, as AC-14 requires.
- **Click target:** the new area is the same element for the list, the week column and the month card, so the three views stay consistent.
## Findings
No findings.
## Learnings candidates
- none
