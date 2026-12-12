## Reviewer: test quality
## Scope checked
I reviewed the round-2 diff (832926d..HEAD) over test/e2e/priority-marker.spec.ts, fixtures.ts, calendar-views.spec.ts, links.spec.ts, reorder-keyboard.spec.ts, PriorityCounter.test.ts and the matching component changes. I compared them with spec.md and settled.md and read the acceptance-test history. I did not run the tests. I relied on the implementer's reported pass (147/147 e2e, lint, unit), and `review/round-2/checks.md` did not exist yet.

## Findings
No findings.

- **AC coverage:** the round-2 diff only refactors helpers and tightens counter assertions. It removes no AC or edge-case test. I did not re-audit AC-1..AC-13 coverage, which was reviewed in round 1.
- **Acceptance-test integrity:** the changes to `priority-marker.spec.ts` strengthen the assertions.
  - `aria-label` attribute checks became `toHaveRole("img")` plus `toHaveAccessibleName`, and `getByRole("img", {name})` with `toHaveCount(1)`. The counter's accessible-name requirement (AC-13) is now checked through the accessibility tree rather than a raw attribute.
  - The header-comment contract was edited to match. The component got `role="img"`, which a bare span needs in order to carry a name. This is justified and is not weakening.
  - Number text, counts, click-does-nothing and no-focus checks are unchanged.
- **Helper consolidation:** `seedComplete`, `seedLink` and `selectRow` moved into `test/e2e/fixtures.ts`, and links, calendar-views and reorder-keyboard now share them. This follows the helper-reuse convention.
  - The new `selectRow` matches the option by exact name and selected state, and walks j then k with a no-progress break. It is deterministic and has no sleeps.
  - The reorder-keyboard `selectRow` change is behaviour-compatible. It still ends by asserting exactly one matching selected row.
- **Unit test:** the `PriorityCounter.test.ts` assertions identify each level through the role and name query and compare it to the `level()` element. They would fail if the role or name regressed, so they are not tautological.
- **Flakiness:** I found no sleeps, wall-clock use or ordering assumptions in the new code.

## Learnings candidates
- none
