## Reviewer: test quality
## Scope checked
I mapped every AC (AC-1..21) and the spec's edge cases to tests at the level design.md chose. The inputs were the diff stat, the acceptance tests in `test/acceptance/task-statuses`, `test/e2e/task-statuses.spec.ts`, the unit tests and `checks.md`. I ran `git log` on the acceptance and e2e files for weakening. I did not re-run the test suites: `checks.md` reports make test (including -race), make lint and make test-e2e all passing at HEAD.

Findings on the five checks:
- **AC coverage:** complete. AC-1..11 each have an acceptance test (`errors_test.go`, `statuses_test.go`, `undo_test.go`). AC-12..21 each have an e2e test, including AC-18 in both the week and month views and AC-20 for the day, week and month hints. The domain `WithPhase`, `store_test` round trip, `pending_test`, `tree_test` and `planner_test` tests back these up. The UI has unit tests for `status`, `StatusMenu`, `Popover`, `TaskRow`, `actions` and the tasks store.
- **Strength:** the tests are strong. The AC-3 test checks the revision, the response task, the upserted list, the event stream and that Undo still reaches the earlier action. The e2e tests assert real state (accessible description, tag, tooltip, `aria-checked`, dashed border, focus return, menu position) rather than only "no error". The AC-19 test sets a delay and `failNextWrites`, so it proves the optimistic state shows before the rollback.
- **Acceptance-test integrity:** `d6d2329` is the only commit that touches the acceptance files, and nothing after it changes them. The later commits only add to the e2e spec. There was no weakening, and no skips or fixmes.
- **Conventions:** helpers were promoted to `harness/helpers.go` as the design said, and `dependencies` and `subtasks` were switched over to them. The e2e tests use shared fixtures (`statusMenu`, `statusItem`). The tests are table-driven where it makes sense.
- **Flakiness:** I found no sleeps or `waitForTimeout`. The one timing-sensitive check, menu position in the week view, uses `expect.poll`. The reorder-perf and swipe-perf frame-timing flakes that `checks.md` lists as known are unrelated to this feature.

## Findings
### TEST-1 [minor] Edge cases without a test: Ctrl+click, and the picker closing when its task disappears
- Where: `/Users/nacx/src/git-worktrees/dayplan-task-statuses/test/e2e/task-statuses.spec.ts`, `/Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/TaskRow.test.ts`
- Rule: spec.md "Edge cases & errors" (picker closes if the task disappears) and the spec text on Ctrl+click opening the picker. Design Risks says Ctrl+click on macOS WebKit needs a human check.
- Evidence: a grep for `ctrlKey`, `ctrl`, `disappear` and `deleted` in the e2e spec and `TaskRow.test.ts` finds nothing. The spec gives these cases no AC, so they are not blocking. The close-on-selection-change and close-on-task-removal effects in the `TaskList` and `CalendarGrid` hosts, and the `ctrlKey` early return in `TaskRow`'s `onclick`, therefore have no regression test.
- Fix: add a `TaskRow` unit test where a Ctrl+click calls `onstatus` and does not cycle the status. Optionally add an e2e test that deletes the task, or moves the selection, while the picker is open and checks the picker closes. Confirm the real-app Ctrl+click behaviour by hand, as the design notes.

## Learnings candidates
- none
