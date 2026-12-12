## Reviewer: test quality
## Scope checked
I read spec.md, design.md and the round-2 checks. I diffed 36e4f8d..HEAD for the e2e, unit and acceptance tests, and listed the tests in `test/e2e/notes-glyph.spec.ts`. I did not re-run the suites. I relied on checks.md (make test and make lint exit 0; e2e shows only the settled reorder-perf flake).
## Findings
No findings.

- **AC coverage:** AC-1 to AC-7 each have an e2e test in `test/e2e/notes-glyph.spec.ts` (lines 73, 90, 114, 136, 161, 181, 217). The design also asks for unit coverage of AC-4 and AC-5, and `TaskRow.test.ts` has it ("Show notes" button, `aria-expanded`, a click calls `onexpand` and not `onselect` or `onedit`).
- **Edge cases:**
  - Rows without notes have no glyph, covered in the unit test.
  - A click during a title edit, when the row is collapsed or expanded, is covered in e2e (`notes-glyph.spec.ts:241` and `:270`, the latter added in round 2) and in unit tests.
  - The title edit is checked by reload, so the tests would fail if the commit regressed.
  - The compact unselected row and the click-after-drag case are unchanged behaviour and have no new tests, which is fine.
- **Acceptance-test integrity:** Since 36e4f8d the only changes to `notes-glyph.spec.ts` are:
  - moving the `notesSaved` helper to `fixtures.ts` (reused by `notes.spec.ts`, which removes duplication), and
  - adding the new expanded-row test.

  No assertions were removed or loosened, no tests are skipped, and `test/acceptance` is untouched.
- **Strength:** The assertions check real state: focus on the notes editor, `aria-expanded`, `toHaveCount(0)` on the editor and the title input, and values after a reload. The unit tests assert exact `oncommit` arguments. These mirror the implementation's contract but are specific.
- **Flakiness:** `notesSaved` waits on request and response counts through `expect.poll`. There are no sleeps or wall-clock dependencies.
- **Conventions:** Test names, helper reuse and file placement match the design.
## Learnings candidates
- none
