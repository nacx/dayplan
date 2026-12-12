# Round 2 verdict: DONE
All three round-1 fix items are in place, and I checked them in the code. Each counter level now has `role="img"` and its `aria-label`. `seedComplete`, `seedLink` and `selectRow` are exported once from `test/e2e/fixtures.ts`, and no spec defines its own copy any more. The TaskRow header comment is rewrapped. All checks pass: lint, unit and acceptance tests, all 147 e2e tests, check and build. No reviewer raised a blocking or major finding, and the only open item is minor.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| CONS-1 (round 2) | minor | `CompleteTask` rpc calls are still written inline in calendar-drag.spec.ts:251, reorder.spec.ts:201 and reorder-keyboard.spec.ts:227 | Same issue as the round-1 deferral. The code predates this feature and each copy is one line. Switch them to `seedComplete` the next time those specs are changed. |
| ARCH-1 / CONS-3 (round 1) | minor | `links.ts:54` still uses inline `Phase.DONE` instead of `isDone` | Still deferred. Fix it the next time links.ts is changed. |
| CONS-2 (round 1) | minor | Header snippet signatures differ between TaskList and CalendarGrid | Still deferred. Switch both to a single object argument if a third argument is ever added. |

## Rejected
| ID | Reason |
|----|--------|
| SPEC-1 (round 2) | Same as the round-1 rejection. The group label and the tooltips are harmless accessibility polish, and the reviewer says no action is needed. |

## Re-review scope for next round
None (DONE).

## Learnings candidates
- **conventions.md (UI accessibility):**
  - An element with its own `aria-label` needs a role that allows a name. Use `role="img"` for a glyph or number that is only displayed (examples: TaskRow's carried-over glyph and the PriorityCounter levels).
  - Tests should check the computed accessible name with `toHaveAccessibleName` or `getByRole(..., { name })`, not the raw `aria-label` attribute.
- **conventions.md (E2E):**
  - Name the shared seeding and navigation helpers that live in `test/e2e/fixtures.ts`: `seedTask`, `seedComplete`, `seedLink` and the two-way `selectRow` (j, then k, stopping when the selection stops moving).
  - Specs should not redefine these helpers or call `rpc` inline for the same operation.
  - Before defining a helper, grep the existing specs for its name.
- **abstractions.md (carried over from round 1):**
  - `isDone` and `isDoing` live in `ui/src/lib/phase.ts`.
  - `priorityCounts` and `PriorityCounts` live in `ui/src/lib/priority.ts`.
  - `PriorityCounter.svelte` is display only. priority-filter #30 will make it clickable and add a "none" level.
  - In the row glyph idiom, `.empty` replaces `.quiet`, `span.glyph.slot` keeps the dot's place while the title is edited, and glyph SVGs get `pointer-events: none`.

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/PriorityCounter.svelte
- /Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/fixtures.ts
- /Users/nacx/src/dayplan/.factory/features/priority-marker/review/round-2/
