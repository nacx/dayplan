# Round 1 verdict: FIX
All checks pass (lint, unit + acceptance, 147 e2e, check, build). I confirmed the spec reviewer's AC trace, apart from one AC-13 gap that holds up: the counter levels put `aria-label` on role-less spans, so the per-level accessible names aren't reliably exposed. The new e2e spec also copies helpers that the brain's confirmed E2E convention says belong in `fixtures.ts`. Both fixes are small and well-scoped. No design or spec problem.

## Fix brief

### FX-1 (from PRAC-1, UX-1) Counter levels must expose their accessible name
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/PriorityCounter.svelte:41` (`<span class="level" data-priority=… aria-label=… title=…>`). Tests: `ui/src/lib/components/PriorityCounter.test.ts:42-45`, plus `test/e2e/priority-marker.spec.ts` `expectCounts` (~line 205) and AC-13 (~lines 764-765).
- **Problem:** I checked this one myself. Each `.level` is a plain `<span>`, so its role is `generic`, and ARIA 1.2 doesn't allow names on generic elements. The SVG is `aria-hidden`, so VoiceOver can read just the bare digit ("2") with no level, which breaks AC-13 ("each level exposes an accessible name such as `2 high priority open tasks`"). The current tests only check the raw attribute, so they can't catch this.
- **Expected outcome:**
  - Each level is exposed with its name, for example `role="img"` with the same `aria-label`, which follows TaskRow's carried-over glyph. Visually hidden text would also work.
  - The outer `role="group"` "Open tasks by priority" stays.
  - It stays out of the tab order with no handlers. The visible layout is unchanged.
  - The unit test asserts the computed accessible name (`toHaveAccessibleName` or `getByRole("img", { name })`), not `getAttribute("aria-label")`.
  - Make the same change in the e2e `expectCounts` and AC-13 checks. That makes them stricter, so none of their other assertions get weaker.

### FX-2 (from CONS-1) Move the e2e helpers shared by two or more specs into fixtures.ts
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/priority-marker.spec.ts` `seedComplete` (:74), `seedLink` (:84) and `selectRow` (:217). Existing copies:
  - `calendar-views.spec.ts:54` (`seedComplete`)
  - `links.spec.ts:31` (`seedLink`)
  - `reorder-keyboard.spec.ts:30` (`selectRow`, down-only)
- **Problem:** conventions.md (E2E practice, confirmed) says "A helper used by two or more specs lives in `fixtures.ts`". This feature adds a third copy of each helper instead.
- **Expected outcome:**
  - `seedComplete`, `seedLink` and the bidirectional `selectRow` (j, then k) are exported from `test/e2e/fixtures.ts`.
  - `priority-marker.spec.ts`, `calendar-views.spec.ts`, `links.spec.ts` and `reorder-keyboard.spec.ts` import them and drop their local copies.
  - No assertions change. The full e2e suite still passes (run with `E2E_PORT=<free port>`).
  - The inline `CompleteTask` rpc calls in `reorder.spec.ts`, `reorder-keyboard.spec.ts` and `calendar-drag.spec.ts` can stay (deferred, see below).

### FX-3 (from PRAC-2) Rewrap the TaskRow header comment
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/TaskRow.svelte`, around line 20 of the header comment (one line is about 176 characters).
- **Expected outcome:** the comment block wraps at 100 columns like the lines around it. Comment only, no code change.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| ARCH-1 / CONS-3 | minor | `links.ts:54` still uses inline `Phase.DONE` instead of `isDone` | The code was there before this feature, and the design only named order.ts's copy. Do it the next time links.ts is touched. |
| CONS-1 (part) | major→minor | Inline `CompleteTask` rpc copies in reorder/reorder-keyboard/calendar-drag specs | Older code outside this feature. FX-2 provides the shared `seedComplete`, so they can switch to it the next time those specs are touched. |
| CONS-2 | minor | Header snippet signatures differ between TaskList and CalendarGrid | Follows the existing split. Switch to one object argument if a third argument is ever added. |

## Rejected
| ID | Reason |
|----|--------|
| SPEC-1 | The group label and `title` tooltip are harmless a11y polish with no behaviour change. The reviewer marked it "none needed". |
| SPEC-2 | The pointer-events rule and the `.notes` padding change are forced by the layout and recorded in settled.md and implementation-notes. |

## Re-review scope for next round
practices (FX-1, FX-3), consistency (FX-2), test (e2e/unit assertions and shared helpers change). Run the full e2e suite in checks.

## Learnings candidates
- **conventions.md (UI accessibility):**
  - An element that carries its own `aria-label` needs a role that allows a name. A display-only glyph or number uses `role="img"` (exemplar: TaskRow's carried-over glyph).
  - Tests check the computed name with `toHaveAccessibleName` or `getByRole(..., { name })`, never `toHaveAttribute("aria-label")`.
- **conventions.md (E2E):**
  - The rule that a helper used by two or more specs lives in `fixtures.ts` already exists, but it was missed again. Make it explicit with names: `seedComplete`, `seedLink`, `seedStart` and the bidirectional `selectRow` live in `fixtures.ts`.
  - Test writers grep existing specs for a helper name before defining it locally.
- **abstractions.md:**
  - `isDone` / `isDoing` live in `ui/src/lib/phase.ts`. Pure helpers import them from there, never from the store. The store re-exports them.
  - `priorityCounts` / `PriorityCounts` live in `ui/src/lib/priority.ts`.
  - `PriorityCounter.svelte` is display only. priority-filter #30 is agreed to make it clickable and add a "none" level.
  - The header snippet arguments are now `(counts, PriorityCounts)` for TaskList and `(PriorityCounts)` for CalendarGrid.
- **abstractions.md "Row glyph button idiom":**
  - Replace `.quiet` with `.empty`: the empty ring is always visible.
  - While the title is edited, `span.glyph.slot` keeps the dot's place.
  - Glyph SVGs get `pointer-events: none` so a drag that starts on the dot still drags in WebKit.

Relevant paths:
- /Users/nacx/src/dayplan/.factory/features/priority-marker/review/round-1/
- /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/PriorityCounter.svelte
- /Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/priority-marker.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-priority-marker/test/e2e/fixtures.ts
- /Users/nacx/src/dayplan/.factory/conventions.md (E2E practice, line 95)
