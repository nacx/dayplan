## Reviewer: UI
## Scope checked
I read the UI diff for 9f42b7d..HEAD: TaskRow, NewTaskLine, tokens.css, motion.ts and the TaskList changes. I compared them with the abstractions.md UI components catalogue and settled.md. I did not run the app or the tests. I took the lint, test and build results from checks.md, which shows them passing.
## Findings
### UI-1 [minor] The subtask hairline `.guide` is duplicated in two components
- Where: ui/src/lib/components/TaskRow.svelte (`.guide` rule, around line 757) and ui/src/lib/components/NewTaskLine.svelte (`.guide` rule, around line 125)
- Rule: Design system and component reuse (UI checklist items 1 and 2). abstractions.md says `TaskRow` is the single task renderer.
- Evidence: Both files declare the same rule, `left: calc(var(--space-3) + 8px)`, with the same position, width and `--separator` background. The `8px` offset is a literal that duplicates half of the check width. It does not use a token like `--indent`. If the check size changes, the two copies can drift apart.
- Fix: Add a token such as `--guide-x` in tokens.css and use it in both places. Alternatively, put the guide on the list container. The minimum is to add a comment that names the sibling copy.
## Learnings candidates
- abstractions.md → UI components does not list the new subtask pieces: `--indent` and `--nudge` in the tokens row, `shake` in `motion.ts`, and the `depth`, `context`, `progress`, `accepts` and `nudging` props of `TaskRow`. Add them so later features reuse them.
- No new component duplicates an existing one. The shake, count button and chevron reuse existing tokens and Popover-free patterns. Reduced motion is handled in `shake`, which falls back to a still `--focus` ring.
