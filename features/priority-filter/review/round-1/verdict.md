# Round 1 verdict: FIX
All checks are green at a82f709. Spec, security, API and UI found no issues. I verified the one major finding (TEST-1): AC-12's add-while-filtered behaviour has two separate code paths in the week/month grid (`CalendarGrid.svelte:476` `add` and `:499` `submitLine`, both `store.add(..., level())`), and no test covers either. Dropping the level from either one would make a new task vanish from the filtered cell with every test still passing. The spec names "`n`, Enter, or a click on the empty line" explicitly. The fix is test-only and small, so it goes in this round. I also included three cheap minor fixes I verified in the code, since a round is happening anyway.

## Fix brief

### FX-1 (from TEST-1) e2e coverage for adding while filtered in the grid
- **Where:** `test/e2e/priority-filter.spec.ts`. The code under test is `ui/src/lib/components/CalendarGrid.svelte:476` (`add`, reached via `n` in the grid) and `:499` (`submitLine`, the empty-line click in a cell).
- **Problem:** the only AC-12 e2e test (`:314`) covers the day list's `n` path. Neither grid add path has a test.
- **Expected outcome:** add a week-view test with medium active that:
  - adds one task with `n` and one through a cell's empty line;
  - checks for each that the new row stays visible in the filtered cell, its dot reads "Priority: medium", and `corePriority` returns `PRIORITY_MEDIUM`.

  Reuse the existing helpers (`seedWith`, `counter`/`counterLevel`, `corePriority`, and `cellRow` following the `dot` pattern). Optional: a list Enter-below (`submitBelow`) case. Use the fixed clock only, with no `waitForTimeout`. Name the test with an `AC-12:` tag.

### FX-2 (from UX-1) Two footer hints share the label "priority"
- **Where:** `ui/src/lib/components/TaskList.svelte:70` and `ui/src/lib/components/CalendarGrid.svelte:192`. These are the `3 2 1 0` entries; the `p` entries at `:60` and `:184` stay as they are.
- **Problem:** `p` (cycle the selected row's priority) and `3 2 1 0` (filter the view) both read "priority", so the footer is ambiguous. Both grid hint lists do include the digits; I verified that part.
- **Expected outcome:** the digit hint gets a distinct label such as "filter priority" (or "by priority"), the same in both views. Update any e2e or unit assertion on the hint text, and the key table in `docs/design.md` if it uses the label.

### FX-3 (from PRAC-1) Completion-grace end rebuilds rows when nothing is selected
- **Where:** `ui/src/lib/components/TaskList.svelte` `hide` (~:341) and `hidePrio` (~:351), with `moveOff` at ~:361.
- **Problem:** the `!view.selectedId` early return moved into `moveOff`. Now `hide` and `hidePrio` always run `store.rows(...)`, a full tree build for the day, and throw the result away when nothing is selected. That is a regression on the hot completion path compared with the code before the change.
- **Expected outcome:** neither function builds rows when no row is selected, for example with an early return before the `store.rows` call, or by having `moveOff` take a thunk. Behaviour otherwise stays the same.

### FX-4 (from PRAC-2) Over-long JSDoc line in revealTask
- **Where:** `ui/src/lib/components/TaskList.svelte:501`.
- **Problem:** the line is about 160 columns; the rest of the file wraps at about 100.
- **Expected outcome:** the JSDoc block is re-wrapped to the file's width.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| CONS-1 | minor | "New task takes the active level" written three times | One-line idiom, all copies correct. Optional `PriorityFilter.addPriority` getter; not worth a round on its own. |
| CONS-2 | minor | Digit keys and labels duplicated between PriorityCounter `LEVELS` and `PRIORITY_KEYS` | Small static tables, covered by e2e (AC-2, AC-15). Revisit if a level is ever added. |
| CONS-3 | minor | Priority aliases copied into a second acceptance package | Two copies only. Move to `harness` if a third appears. |
| ARCH-1 | minor | ADR 0020 "one Grace and one Filter" wording now stale | docs/architecture.md already records the new ownership. Amend the ADR in the learn phase, following the repo's ADR convention. |
| TEST-2 | minor | Swipe-preview e2e tests have no AC/spec tag | Cosmetic. A `// spec: Swipe previews` comment can be added while touching the file for FX-1. |

## Rejected
| ID | Reason |
|----|--------|
| (none) | |

## Re-review scope for next round
- test (TEST-1 / FX-1)
- consistency
- practices (also checks FX-3 and FX-4)

FX-2 is a copy-only change; consistency can confirm both views and the key table agree.

## Learnings candidates
- **conventions.md, API/Protobuf "Enum request fields" (line 79):** scope the `optional` + `required` rule to RPCs that set or change state. On a create request, where the omitted zero value is the documented default (e.g. `AddTaskRequest.priority`), a plain field with `enum.defined_only` is correct. Raised by API and architecture, and already in the feature's learnings inbox.
- **abstractions.md stale entries:**
  - Line 67, Grace/Filter "one per app": add `PriorityFilter`, the second `Grace` (`prioGrace`) and `Grace.clear()`.
  - Line 117, PriorityCounter: now four `aria-pressed` buttons with props `{counts, active, ontoggle}`, visible while a level is active.
  - Line 52, `tree.ts` rows: mention `RowOpts.also` as the hook for extra filters.
  - Add catalogue entries for `PriorityFilter`, `PRIORITY_KEYS` and the e2e `seedWith` / `counter` / `counterLevel` helpers.

  Raised by architecture, UI and consistency.
- **Test practice:** when an AC lists several triggers (`n` / Enter / empty-line click) and the views implement them in separate call sites, the e2e map should cover at least one trigger per view's call site, not one trigger overall. (TEST-1)

Note: checks.md records the slice-4 full e2e run (286 passed) at this HEAD. The conductor's re-run is still in progress. If it fails, that failure is an automatic fix item.

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/test/e2e/priority-filter.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/CalendarGrid.svelte
- /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/TaskList.svelte
