## Reviewer: consistency & duplication
## Scope checked
Diff eff029d..HEAD, which touches two files: `test/e2e/priority-filter.spec.ts` and `ui/src/lib/components/CommandBar.svelte`. I read the full diff and `settled.md`. I grepped for `<CommandBar` usages and for `onclear`, and compared the new test with the existing Esc tests in the same spec. I did not run the tests or read the checks file.
## Findings
No findings.
- `onclear` is now a required prop on `CommandBar`. Both callers pass it: `TaskList.svelte:846` and `CalendarGrid.svelte:638` each use `onclear={() => prio.clear()}`. There is no third caller.
- The new week-view Esc test follows the same structure as the list-view test at `priority-filter.spec.ts:713`. It uses the same helpers (`seedMix`, `expectPressed`, `cellRows`, `selectRow`). It covers the week view, which that test does not, so it is not a duplicate.
## Learnings candidates
none
