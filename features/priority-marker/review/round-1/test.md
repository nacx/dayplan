## Reviewer: test quality
## Scope checked
I read the spec, design, settled.md and checks.md, and the full diff d0e8f45..HEAD for tests. I read the e2e AC-8 to AC-13 tests, the `PriorityCounter`, `priorityCounts` and `TaskRow` unit tests, and the README. I ran `git diff 41a5af3 HEAD` on the acceptance spec and `git diff d0e8f45 HEAD` on `priority.spec.ts`. I did not re-run tests: checks.md shows lint, unit, 147 e2e (including the @perf tests) and build all passing at HEAD. The race-detector run is not applicable to this UI-only change.
## Findings
No findings.
- **AC coverage:** AC-1 to AC-13 each have an e2e test (`test/e2e/priority-marker.spec.ts:261-748`). The unit tests the design asked for also exist. The README table maps every AC to its test.
- **Edge cases:** the edge cases (echo, "+N more", the `/` filter, undo, done tasks with show-completed on, zero counts, an empty day) are all exercised.
- **Test strength:** the assertions would fail if the behavior broke.
  - AC-11 slows the core with `setDelay` and checks the counter before the response arrives.
  - AC-11 also asserts that no reload happened.
  - AC-13 compares the counter's computed colours to the dot fills in light and dark.
  - AC-13 also checks that a click on the counter sends no writes, and that 40 Tab presses never land in it.
  - The `priorityCounts` table covers done, in progress, none and mixed inputs.
  - No mocks of the unit under test are used.
- **Acceptance-test integrity:** after commit 41a5af3, the acceptance spec changed only in `selectRow` and in the AC-5 `blur()` line. Both were test-bug fixes recorded in settled.md, and no assertions were removed or loosened. `selectRow` is stricter than before: it walks up and down and still ends with `toContainText`.
- **`priority.spec.ts` changes:** the old hover and opacity-0 assertions and the `quiet` class check were dropped. They are superseded by AC-5, and the file carries a comment saying so (the design lists this under Risks). The replacements (`empty` class, accessible names) are not weaker.
- **Flakiness:** I saw no sleeps, wall-clock dependence, ordering assumptions or randomness. The 1500 ms delay against an 800 ms expect timeout is deterministic by design.
- **Conventions:** the unit tests use table-driven `it.each` and the existing `row()` helper. The e2e file follows the naming and `// AC-n:` comment convention.
## Learnings candidates
- none
