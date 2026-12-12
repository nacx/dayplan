## Reviewer: PRAC
## Scope checked
Diff a82f709..eff029d in /Users/nacx/src/git-worktrees/dayplan-priority-filter: CommandBar.svelte (Esc runs `onclear`), TaskList.svelte (lazy `moveOff`, `onclear` wiring, doc reflow), CalendarGrid.svelte (`onclear` wiring, hint label), docs/design.md, and test/e2e/priority-filter.spec.ts (new AC-13 bar-Esc test and AC-12 week test, adjusted AC-7/AC-12/AC-14). I checked the diff against the TypeScript stack review checklist and settled.md. That includes the round-1 entry "Esc in the command bar, when it is filtering or empty, also clears the priority filter". I ran `make lint` in the worktree. It exited 0: svelte-check/tsc and prettier passed for ui and test/e2e. The worktree is clean.

## Findings
### PRAC-1 [minor] `onclear` is optional, but both callers rely on it
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/CommandBar.svelte:58
- Rule: TypeScript checklist (types should state the contract). Settled [review] round 1: bar Esc clears the priority filter.
- Evidence: `onclear?: () => void` is called as `onclear?.()`. Both places that render CommandBar pass it (TaskList.svelte:846, CalendarGrid.svelte:638). If a future caller leaves it out, bar Esc would quietly stop clearing the priority filter in that view, and the type checker would not catch it. There is no bug today.
- Fix: Make `onclear` required, the same way `onleave` and `onfocus` are.

Correctness checks with no findings:
- **The `typing` flag.** It is computed before `filter.clear()`, which is the right order. It works out as follows:
  - A filter with text: clears both filters.
  - An empty filter: clears both filters.
  - An empty bar: clears both filters.
  - A new task's text: clears only the text.
  
  This matches the settled round-1 decision. The IME `isComposing` guard still runs first.
- **Lazy `moveOff`.** The closure runs synchronously inside `moveOff`, so it reads the same reactive values the eager version read. It only skips building the rows when nothing is selected. No behaviour changes.
- **E2E edits.** They follow the new semantics:
  - AC-7 now ends the `/` filter with Backspace instead of Esc.
  - AC-14 presses `3` again after the Esc that clears both.
  - AC-12 blurs instead of pressing Esc.
  
  The new tests use `boundingBox())!`, which matches the existing pattern in fixtures.ts and calendar-views.spec.ts.

## Learnings candidates
- none
