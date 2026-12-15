## Reviewer: UI
## Scope checked
Round-2 diff (comment-only changes in AddArea.svelte and NewTaskLine.svelte, plus one new e2e test). I verified the AddArea hover and container-query CSS and that --line is 1.45 in ui/src/styles/tokens.css:30. I did not run the e2e test.
## Findings
No findings. The comments document the hard-coded 16px and 1.45 values, which can't read var() in container conditions, and the new e2e test uses the same constants. No component duplication, design-system, layout or visual-state issues in this range.
## Learnings candidates
- none
