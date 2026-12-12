## Reviewer: test quality
## Scope checked
I read the spec, design and settled decisions. I read the diff 0253546..HEAD for TaskRow.svelte, TaskRow.test.ts, test/e2e/notes-glyph.spec.ts, the three edited e2e specs and the acceptance README. I checked git log on the test files. I did not run any tests myself. I relied on the round-1 checks.md: make test passed with 281 UI tests, and e2e had 132 of 133 pass. The one failure is priority.spec.ts "Cmd+Z undoes a run of p presses", which is settled as a flake and passed when re-run alone.

## Findings
No blocking or major findings.

- AC coverage:
  - AC-1 to AC-7 each have an e2e test in test/e2e/notes-glyph.spec.ts, which is the level the design chose.
  - AC-1, AC-4 and AC-5 also have unit tests.
  - The title-edit edge case is covered in e2e and in a unit test.
  - The week wide column and the selected compact month row are both covered in AC-6.
- Test strength:
  - The assertions check real state: the focused notes textarea, aria-expanded, the persisted notes after reload, and no title textbox.
  - AC-4 counts the write RPCs and expects zero, then re-reads title, status, priority and day after a reload.
  - The unit tests assert onexpand is called once and onselect and onedit are not. The edit-mode test asserts oncommit("Noted", "notes").
  - No mocks of the unit under test.
- Acceptance-test integrity: notes-glyph.spec.ts was added in 36e4f8d and has not been touched since. The README and locator renames came in the earlier contracts commit. Nothing was weakened or skipped. The exact:true additions in notes.spec.ts are the ones the design asked for.
- Conventions: tests have "// AC-n:" comments, helpers are reused from ./calendar and ./fixtures, and the unit tests use a props factory like the neighbouring tests. File placement matches the design.
- Flakiness: no sleeps and no wall-clock use. The notesSaved helper polls on request and response counts. I saw no ordering or shared-state assumptions.

### TEST-1 [minor] The onmousedown preventDefault while editing is not asserted at unit level
- Where: ui/src/lib/components/TaskRow.svelte:~399, ui/src/lib/components/TaskRow.test.ts
- Rule: design risk note on clicking the glyph during a title edit.
- Evidence: only the e2e edge-case test would catch removal of the handler, and it does cover it. The risk is only slower feedback.
- Fix: optionally add a unit test that fireEvent.mouseDown returns false (default prevented) when editing. No action required.

The unselected compact row (no glyph) has no explicit test. It is a spec non-goal and unchanged behaviour, so no action.

## Learnings candidates
- A Playwright name filter matches substrings, so a new accessible name that contains an existing one breaks old locators. The design caught this here; it could be a general testing convention.
