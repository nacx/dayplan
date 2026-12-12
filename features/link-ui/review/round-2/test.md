## Reviewer: test quality
## Scope checked
I read the round-2 diff (98ca091..HEAD, which only adds two e2e tests: `link-click.spec.ts` and `notes-glyph.spec.ts`), the spec, the design AC map, `settled.md` and `checks.md`. I did not re-run the tests. I relied on the round-2 checks, where lint, test and check passed and e2e was 239 passed, 1 failed (a flake).
## Findings
No blocking or major findings.

### TEST-1 [minor] Round-2 e2e flake in a pre-existing test, cause unconfirmed
- Where: test/e2e/links.spec.ts:236 ("Cmd+Z undoes a link…", `b.blocked` not visible at :250)
- Rule: Checklist item 5 (flakiness)
- Evidence: The test is not in the diff. It failed once in the full run, then passed 8/8 alone and 120/120 across the link specs. The failure came after typing "order" and pressing Enter, which suggests a race between the type-ahead filter and Enter. I did not confirm that cause.
- Fix: Before pressing Enter, wait for the filtered candidate to be visible or for the option to be active. Do not add a sleep. This can be a follow-up, not part of this feature.

## Learnings candidates
- none

## Notes
- **AC coverage:** The two new tests cover the pending-duty guards that round 1 flagged as untested. Without the guards, a glyph click on a row whose title was cleared would delete the task and then throw or open a popover.
  - The day-list test asserts the row was deleted, the selection moved to "Unpack", and no dialog opened.
  - The week test asserts the same for the notes toggle (the row was deleted and no notes were rendered or editable).
  - The `noErrors` fixture fails either test on any page error.
- **Test strength:** Both tests assert outcomes, not just the absence of errors. They locate the edited row by its position because its title is the input's value, and the comments say so.
- **Acceptance-test integrity:** The diff only adds tests. No existing assertion was removed or loosened, and nothing was skipped.
- **Conventions:** The tests reuse the existing helpers (`listRows`, `cellRows`, `seedLink`, `seedNotes`) and follow the AC-prefixed naming.
