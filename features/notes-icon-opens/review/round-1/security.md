## Reviewer: security
## Scope checked
I read the diff 0253546..HEAD: TaskRow.svelte, its unit tests, the e2e specs and the acceptance README. I also read the security considerations in design.md and checked settled.md. I ran `git diff` and searched ui/src for `{@html` (none found). The change has no API, protobuf, Go or dependency changes.

## Findings
No findings.

Why there is nothing to report:
- In /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte, a decorative `<span role="img">` becomes a `<button>`. The button calls the existing `onexpand()` or `end("notes")`. It does not cross a trust boundary.
- It takes no new input. Its `aria-label` and `title` are fixed strings, the SVG path is static, and there is no `{@html}`. Svelte escapes task notes as before.
- There is no new network surface, persistence, secret handling or dependency (the lockfiles and go.mod files are unchanged).
- The tests are local UI tests and only touch the app under test.

## Learnings candidates
- none
