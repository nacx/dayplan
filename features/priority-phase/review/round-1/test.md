## Reviewer: test quality
## Scope checked
I checked the priority acceptance tests (AC-1 to AC-9), the e2e spec (AC-10 to AC-15), the core and domain unit tests, and the vitest store tests. I reviewed the git history of the acceptance and e2e files, and ran `go test -race` on core, domain, adapter, harness and `test/acceptance/priority`. All passed.
## Findings
### TEST-1 [minor] Undo run is not tested with an interleaved no-op set
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/priority/undo_test.go (TestAC5), /Users/nacx/src/git-worktrees/dayplan-priority-phase/internal/core/undo_test.go (TestHistoryPushMerges)
- Rule: spec AC-6 and the proto doc on SetPriority ("no-op calls don't break the run").
- Evidence: I found no test of this case: set LOW, set LOW again (no-op), set HIGH, then Undo, expecting one step back to none. The vitest "stay sealed" case only covers a no-op after a redo. I did not confirm that `planner_test.go` lacks it, because I only skimmed its test names.
- Fix: Add one case that sets LOW, no-op LOW, then HIGH, and expects a single Undo to return to the original priority. Put it either in TestAC5 or in `planner_test.go`.

## Assessment (no blocking or major findings)
- **AC coverage:** every AC is covered at the level the design chose, with one test per AC, each marked `// AC-n`. AC-7 is a table of 9 cases, including omitted, out-of-enum and negative priority, deleted id and over-long client id. Each case also asserts the snapshot is unchanged. AC-3 uses a real restart on the same SQLite file. AC-14 is covered by both vitest and e2e.
- **Test strength:** assertions check real state (priority after undo, snapshot equality, revision, event stream ordering), not just "no error". The AC-6 test uses a marker event to prove no event was published. The AC-1 test uses a non-default phase and checks that other tasks are untouched. The merge-rule tests are table-driven, check the merged step's before and after, and cover sealing. The vitest fakeCore mirrors the Go merge rule. There is no over-mocking; the acceptance tests use the real stack.
- **Acceptance-test integrity:** I diffed `4e6f1ed` (the acceptance tests) against `490af94`. The only change was migrating local helpers to `harness.*`. No assertions were removed, loosened or skipped. The README change only adds a note that AC-14 also has an e2e check.
- **Conventions:** helpers were extracted into the shared harness as the conventions require. Other acceptance folders were migrated, and the files are in the expected places.
- **Flakiness:** I found nothing flaky. There are no sleeps or wall-clock dependencies. e2e uses auto-retrying `expect` and `poll`. The clock is the settable clock.
## Learnings candidates
- none
