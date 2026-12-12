## Reviewer: test quality
## Scope checked
I reviewed the round-3 diff eff029d..HEAD. It changes two files: test/e2e/priority-filter.spec.ts (+35 lines) and CommandBar.svelte (`onclear` made required). I also read the git log for the acceptance and e2e files, and checked the `<CommandBar>` call sites in TaskList.svelte and CalendarGrid.svelte. I did not re-run the tests. I relied on checks.md (make test, lint and check clean, e2e 289/289).
## Findings
No findings.

- **AC coverage:** The new e2e test "AC-13: Esc in the week's bar clears both filters" covers the week-view bar-side Esc path that the settled round-1 decision added. Bar-side Esc already had a day-list test at line 713. The test asserts both filters clear: the bar value and `expectPressed(null)`. It also asserts the opposite case, where Esc on a new task's draft keeps the level, so it would fail if the behaviour broke.
- **Acceptance-test integrity:** The diff only adds assertions to the e2e file. It removes, loosens and skips nothing.
- **Required `onclear`:** Both call sites pass `onclear` (TaskList.svelte:846, CalendarGrid.svelte:642). No unit test mounts CommandBar.
- **Flakiness:** The new test has no sleeps, wall-clock time or ordering assumptions. It follows the file's existing helpers (`seedMix`, `cellRows`, `expectTitles`, `expectPressed`).
## Learnings candidates
- none
