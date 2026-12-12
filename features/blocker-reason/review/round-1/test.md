## Reviewer: test quality
## Scope checked
I mapped every AC (1–24) and the listed edge cases to tests at the levels design.md chose. I read the Go acceptance tests, e2e test titles and several e2e bodies, and the unit tests for domain, core, store and UI. I ran `git log -p` on the acceptance and e2e specs to look for weakening, and grepped for skips, sleeps and wall-clock waits. I did not re-run the suites. I relied on checks.md for the clean `make test` (-race, vitest 1026/1026, all acceptance packages).
## Findings
No findings.

- **AC coverage:** the Go acceptance tests cover AC-1, 4, 6, 7, 8–15, 20, 21 and 22. The e2e spec covers the UI ACs: 2, 3, 5, 16, 17, 18, 19 (week and month), 23 and 24. AC-5 and AC-17 also have TaskRow unit tests, and the StatusMenu, phase, tasks and subtasks tests cover the TS mirrors and the cascade. Domain, core (planner, links, tree, series) and store tests cover the rest, including the migration defaults and the recurring non-copy case.
- **Acceptance-test integrity:** `test/acceptance/blocker-reason/*_test.go` has not changed since the initial commit 88c6c5e. Only the README was edited afterwards. The later e2e commits removed only header comments and helper lines, with no assertions loosened. I found no `skip`, `fixme`, `Sleep` or `waitForTimeout`. The e2e specs use `expect.poll` against the core instead of timing.
- **Test strength:** the e2e tests read the persisted state back from the core (for example `PHASE_BLOCKED:Budget`) and check focus, accessible names and descriptions. Only the outcomes of the picker flow were checked (item 1 and the status/note read-back, not the intermediate focus-staging state).
- **Flakiness:** the only flake is the two `@perf` reorder specs in `make test-e2e`. They are outside this feature, passed when re-run alone, and checks.md records them as a known learning.
## Learnings candidates
- none
