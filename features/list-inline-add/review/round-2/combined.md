## Reviewer: combined
## Scope checked
- Round-2 range 475e6c2..01a3f53 (one commit, 3 files, +33 −1): the new e2e case in `test/e2e/list-inline-add.spec.ts`, plus comment-only changes in `ui/src/lib/components/AddArea.svelte` and `ui/src/lib/components/NewTaskLine.svelte`.
- Checked that FX-1 is resolved, using AddArea's `.fit` / `@container` rule and the `fit` prop at DayCell.svelte:303.
- The AC table covers the full feature range. I carried it over from round 1 because ACs 1–13 have no code changes this round.
- Read context.md, diff.patch, checks.md and the round-1 verdict and combined report. Ran `git status` and `git log` in the worktree (clean, at 01a3f53).

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 – AC-13 | pass | No change since round 1. Round-1 evidence still holds: the diff touches only a test and two CSS comments. |
| AC-14 | pass | DayCell passes `hint={!adding && !over}` and `fit`, and the `@container (min-height: calc(16px + 1.45em))` gate still decides. The e2e suite now covers the week column, the month card, the "+N more" negative and the new too-short negative (spec edge case, spec.md:127). |

**FX-1 resolved.** The new test "AC-14: a cell too short for the hint shows none, and its click still adds" does what the brief asked:
- It seeds 30 tasks in the THU week column, so the column has no "+N more" toggle and its area is short.
- It asserts the precondition: `0 < a.height < 16 + 1.45 * fontSize`.
- After hovering and settling, it asserts the ghost is not drawn.
- It asserts that a click on the area focuses THU's "New task" textbox.
- It carries a `// AC-14` comment.

checks.md shows the mutation run: with `fit` removed from DayCell, this test fails, so it does reach the container query rather than the `hint` prop.

The brief allowed either a week column or a month card, and the test uses a week column. The precondition is measured rather than assumed, so if a layout change made the area taller, the test would fail loudly instead of passing without testing anything.

The new comments match the code:
- `.row` padding is `8px` top and bottom, which gives the 16px.
- The `1.45` value is named as `--line`.

Together they settle the deferred ARCH-1/UI-1 note about linking the two components.

No new blocking, major or minor findings.

## Learnings candidates
- None new. The round-1 candidate still applies ("when something has two separate reasons to hide, each needs its own negative test; prove it with a mutation run"). This round's mutation check in checks.md is a good example of that.
