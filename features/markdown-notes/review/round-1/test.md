## Reviewer: TEST
## Scope checked
I read spec.md, design.md, settled.md and the round-1 checks. I compared the e2e spec with its original acceptance commit b042193 (`git diff b042193 HEAD`) and listed the unit tests (`markdown`, `openurl`, `NotesView`, `TaskRow`). I did not re-run the tests: checks.md reports lint, unit and affected e2e green, and the only failure is the `reorder-perf` @perf spec, which also fails on main under load.

AC coverage is complete at the levels the design chose. `markdown-notes.spec.ts` has tests for AC-1 to AC-20, including the edge cases. These are the whitespace-only and empty notes, identical task lines, a toggle after a remote change, a URL the system can't open, and entities and escapes. The unit tests cover the `linkTarget` table, the `NOTES_TAGS` walk over hostile fixtures, the `toggleTask` table (CRLF and `[x]:` reference definitions included), and the AC-20 collapsed-row test in `TaskRow.test.ts`.

Acceptance-test integrity holds. The e2e spec changed once after it was written, in `ed0c583`, in two places (the AC-8 and AC-18 tests). In each, `toHaveText(["Read"])` became `toHaveCount(1)` plus `toHaveAccessibleName("Read")`. The row's text now includes the rendered notes, so the old assertion would no longer match. The check is the same and is not weakened. No test is skipped, `.only`ed or `fixme`d.

## Findings
### TEST-1 [minor] AC-17 is e2e-tested in the list and the week cell only, not the month cell
- Where: /Users/nacx/src/git-worktrees/dayplan-markdown-notes/test/e2e/markdown-notes.spec.ts:802-842
- Rule: spec AC-17 ("in the list and in a calendar cell"). AC-15 covers both week and month through its parameterised test at line 647.
- Evidence: there are two AC-17 tests, one for the list and one for the week cell. The month cell has a different width and overflow context, and no test covers it. The spec's wording is met by the week cell, so this is not blocking.
- Fix: parameterise the AC-17 cell test over week and month, as AC-15 does. This is optional.

### TEST-2 [minor] The jsdom timing guard is loose compared with the AC-20 budgets
- Where: /Users/nacx/src/git-worktrees/dayplan-markdown-notes/ui/src/lib/markdown.test.ts:329-340
- Rule: design AC-20 row, "unit timing guard with a generous bound".
- Evidence: the unit test asserts under 50 ms for 10k characters, while the AC budget is 16 ms. The comment explains the choice, and WebKit enforces the real budgets in `markdown-notes-perf.spec.ts`, which passes. The unit guard only catches pathological slowness. It is a wall-clock check, so a small flake risk remains, but the margin is about 10x.
- Fix: none needed. Optionally add a 100k-character case with a similarly generous bound.

## Learnings candidates
- none
