## Reviewer: test quality
## Scope checked
I reviewed the diff 38ea198..HEAD for the Go acceptance tests, the e2e specs, `windowfit.test.ts` and the checks file. Round 2 checks all passed: lint, test, build and test-e2e (117 passed). I did not re-run the tests or use the race detector. I did not re-examine the Svelte component changes in depth, only the Hints and CommandBar diffs.
## Findings
No findings.

- **Acceptance-test integrity:** The round-1 edits to `test/acceptance/calendar-views/move_test.go` and the drag-reorder tests only move the `moveTo` and `sameDay` helpers into `harness.Move` and `harness.SameDay`. No assertions were removed or loosened, and no cases were skipped.
- **e2e specs:** The `slice(n)` annotation helper was dropped, which is fine because the specs are no longer `fixme`. The one test I read whole, the carried-over drag (AC-23), keeps all its assertions.
- **New coverage:** A new e2e test, "the filter count covers the whole period" (AC-27), covers the new `reachable` prop on `CommandBar`. It checks that carried-over tasks count once, that rows past a cell's cap still count, and that Enter does nothing on a day with no match.
- **AC-28:** It is covered by the `windowfit.test.ts` unit tests, now annotated with `// AC-28:`, plus an e2e test that a view switch resets the scroll. The wiring that needs a real Wails runtime is verified by hand, and the README says so.
- **Flakiness:** I saw no sleeps, wall-clock dependence or ordering assumptions in the changed tests. The e2e specs use a fake clock, and the perf test deliberately opts out of it.
## Learnings candidates
- None.
