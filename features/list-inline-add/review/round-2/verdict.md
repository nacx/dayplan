# Round 2 verdict: DONE
FX-1 is fixed, and none of the three reviewers (my combined review, UX, UI) found anything new at any severity.

- **FX-1 (from TEST-1):** the new e2e test "AC-14: a cell too short for the hint shows none, and its click still adds" covers the "too short for the hint" edge case.
  - It checks that the area really is too short: its measured height is above 0 and below 16px plus one line in the cell's font.
  - Hovering the area leaves the hint not drawn.
  - Clicking the area opens that day's new-task line.
  - checks.md has a mutation run: with `fit` removed from DayCell, the test fails. So it tests the container query itself, not the `hint` prop.
- **Deferred ARCH-1/UI-1 (raw `16px`/`1.45` values):** partly addressed. AddArea and NewTaskLine now each have a comment naming the other, and the `16px` and `1.45` values are tied to the row's padding and `--line`. UX and UI both checked these values against `tokens.css:30` and the row's 8px top and bottom padding.

All 14 ACs pass on the full feature range. The checks are green: lint, unit tests, check, and the targeted e2e run, with the feature spec at 22/22. The only full-suite failures are the `@perf` specs at 475e6c2, the round-1 commit, and main does worse on them under the same load.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-2 | minor | Outdent back to the end-of-day line (`indentLine`) has no test for the case where the task is hidden | Carried over from round 1. This was settled at design and doesn't block shipping. |
| CONS-1 | minor | The brain's `focusOnMount` debt row is out of date; TaskRow:426 and StatusMenu:103 still have their own caret-at-end code | Carried over from round 1. To update in the brain at close. |

## Rejected
| ID | Reason |
|---|---|
| — | — |

## Learnings candidates
- When something can be hidden for two separate reasons (a prop that switches it off, and a measured fit), each reason needs its own negative test. Check this with a mutation run that removes one reason and confirms its test fails. This round's checks.md does exactly that.
- A test that relies on a layout condition (here, "the area is shorter than the hint") should measure and assert that condition first. Then a later layout change makes the test fail clearly instead of passing without testing anything.
