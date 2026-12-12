## Reviewer: test quality
## Scope checked
I mapped AC-1 to AC-25 and the spec's edge cases to tests using `test/acceptance/reminders/README.md` and the diff `ca09ddf..HEAD`. I read the git history of the acceptance files and grepped the new tests for skips and for sleep, clock and random use. I ran `go test -race -count=1 ./internal/... ./test/acceptance/... ./test/e2e/server/...` (all packages pass). I did not re-run vitest or Playwright; `checks.md` shows `make test` exit 0.

## Findings
No blocking, major or minor findings.

- **AC coverage:** every AC and listed edge case has a test at the level `design.md` chose.
  - API-level ACs (AC-1 to AC-9, AC-12, AC-13, AC-24, AC-25) are acceptance tests, each marked `// AC-n` and listed in the README table.
  - The notify adapter ACs (AC-10, AC-11, AC-15, AC-16, AC-21) are unit tests in `internal/adapter/notify/notify_test.go`. They cover slow Authorize, resubscribe, Send errors, blank title and withdraw-before-send ordering. AC-10, AC-11 and AC-15 also have e2e tests.
  - UI ACs (AC-14, AC-17 to AC-20, AC-22) are vitest plus the four e2e specs `reminders-picker`, `reminders-row`, `reminders-reveal` and `reminders-notify`.
  - AC-23 is covered by the `plist-check` lint. AC-21 to AC-23 also carry human real-app checks, as the README states.
- **Acceptance integrity:** the acceptance tests were not weakened.
  - Commit `81d82f0` added them. `b88cdf7` only edited the README.
  - `4a3dd7a` removed only a stale comment ("subtasks can't be created through the API") and added about 36 lines for the real subtask case, so AC-5 is stronger now.
  - I found no `Skip`, `skip` or `fixme` markers in the new tests.
- **Test strength:** the acceptance tests use the real stack with a settable clock, and I saw no mock of the unit under test. "Nothing else delivered" is checked by a later marker reminder being the next delivery, not by a timeout. Notify tests use a fake `Notifier`, matching the dockbadge pattern. The reminder fixes for subtasks and the test clock extraction (`internal/testutil/clock.go` with its own test) follow the conventions.
- **Flakiness:** the only sleep is a 10 ms poll with a 5 s deadline in `test/e2e/server/server_test.go:200`, used to wait for the server's notification recorder. It is bounded and acceptable. The race run was clean.

## Learnings candidates
- none
