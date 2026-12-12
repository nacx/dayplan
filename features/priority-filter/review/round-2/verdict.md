# Round 2 verdict: FIX
All checks are green. The only failure was a @perf timing test that was over budget by 2 ms under heavy machine load; it passed on rerun and flakes at the same rate on main. All round-1 items FX-1 to FX-5 are in place, and spec, UX, consistency and practices found nothing above minor. I verified the one major finding, TEST-1. The FX-5 bar-side Esc is wired separately in the grid (`CalendarGrid.svelte:638`, `onclear={() => prio.clear()}`), and no test reaches it. The week part of "AC-13: Esc on the rows" (`priority-filter.spec.ts:611-625`) presses Esc with focus on the body, not the bar. The bar test at `:713` covers the list only. So if the grid's prop were dropped, everything would still pass. This is the same per-view call-site gap that round 1 fixed for AC-12. It is a test-only fix plus a one-line type change, so it goes in this round.

## Fix brief

### FX-1 (from TEST-1, PRAC-1) Guard the grid's bar-Esc wiring for the priority filter
- **Where:**
  - `ui/src/lib/components/CommandBar.svelte:58` (`onclear?: () => void`, called as `onclear?.()` at `:108`).
  - `test/e2e/priority-filter.spec.ts`, next to "AC-13: Esc in the bar clears both filters" (`:713`).
  - The code under test is `ui/src/lib/components/CalendarGrid.svelte:638`.
- **Problem:**
  - `onclear` is optional, so a view that leaves it out compiles, and bar Esc there silently stops clearing the priority filter.
  - No test presses Esc in the bar in the week or month view, so a dropped or broken grid wiring goes unnoticed.
- **Expected outcome:**
  - (a) `onclear` is a required prop, like `onleave` and `onfocus`. Call it directly, without `?.`. Update the JSDoc if needed. Both existing callers already pass it.
  - (b) Add an e2e test tagged `AC-13:` for the week view:
    - Set it up with a level active (optionally a `/` filter too) and a cell row selected.
    - Esc moves focus to the bar. A second Esc in the bar clears the level and the `/` text, and the cell shows all rows.
    - Optionally also check that Esc on new-task text in the bar keeps the level in the week.
  - Use the existing helpers (`seedWith`, `expectPressed`, `cellRows`, `tab`, `bar`), the fixed clock only, and no `waitForTimeout`.
  - Optional, not required: a `CommandBar` component test for the three `onclear` cases (filter active, empty bar, new-task text).

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| CONS-1 | minor | Footer entry `{ keys: ["3","2","1","0"], label: "filter priority" }` duplicated in TaskList and CalendarGrid | Follows the existing per-view hint-array pattern and is a one-line literal in two places. Export a shared constant if a third view appears. |
| TEST-2 | minor | Existing AC-7/AC-12/AC-14 e2e flows changed for the new Esc semantics | The reviewer says no fix is needed: the changes follow the user's round-1 decision, no assertion was lost, and AC-14 got stronger. Recorded for traceability only. |
| (round 1) CONS-1, CONS-2, CONS-3, ARCH-1, TEST-2 | minor | See round-1 verdict | Unchanged. ARCH-1 (ADR 0020 wording) belongs in the learn phase. |

## Rejected
| ID | Reason |
|----|--------|
| (none) | |

## Re-review scope for next round
- test (TEST-1 / FX-1)
- consistency
- practices (PRAC-1, folded into FX-1)

## Learnings candidates
- **Test practice (reinforces round 1):** when a behaviour is wired through a callback prop at each view's call site (for example CommandBar `onclear` in TaskList and in CalendarGrid), the e2e map needs one trigger per view. A list-only test leaves the other view's wiring unguarded. This happened twice in this feature (AC-12 in round 1, AC-13 in round 2), so it is worth promoting.
- **TS practice:** make a component callback prop required when every caller must provide it for a spec'd behaviour. An optional `cb?.()` turns a missing wiring into a silent no-op. (PRAC-1)

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/CommandBar.svelte
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/CalendarGrid.svelte
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/test/e2e/priority-filter.spec.ts
