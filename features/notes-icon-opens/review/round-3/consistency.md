## Reviewer: consistency & duplication
## Scope checked
I reviewed the round-3 diff 56790b0..HEAD: TaskRow.svelte, TaskRow.test.ts and test/e2e/fixtures.ts. I compared the new code with the rest of TaskRow.svelte (`end`, `keydown`, the disclosure button) and grepped for blank-title (`trim()`) handling and for e2e `answers`/`notesSaved` helpers. I also checked settled.md.
## Findings
No findings.
- The blank-title guard is the only place in TaskRow.svelte that checks `draft.trim()`. The blank-title-deletes-the-task rule lives in the parent, so there is no second copy to extract.
- The new test follows the neighbouring `glyphRow` tests in TaskRow.test.ts.
- The fixtures.ts change is a comment only.
- test/e2e/complete.spec.ts:27 has a local `answers()` that duplicates the one in fixtures.ts. It was not added by this diff, so it is not raised here.
## Learnings candidates
- none
