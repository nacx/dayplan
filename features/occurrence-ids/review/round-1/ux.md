## Reviewer: UX
## Scope checked
Read spec.md and the diff for user-facing surface. The spec makes no API or proto change and the UI is unchanged. I grepped the added non-test code for output, flags and user-facing errors. The only new error text is the internal wrap `load deleted tasks: %w` in the sqlite store. It wraps the underlying error and is not shown to the user. I ran no commands, since there is no CLI, screen or endpoint to exercise.
## Findings
No findings.
## Learnings candidates
- none
