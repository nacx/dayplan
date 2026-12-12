## Reviewer: test quality
## Scope checked
I read the round-2 diff (c00cde2..HEAD) for the Go core tests, the acceptance errors_test.go and README, and the UI tests (tasks.test.ts, Notice.test.ts). I compared them with the implementation changes in planner.go and tasks.svelte.ts. I did not re-run the suites; checks.md reports make test as exit 0 (Go with -race, vitest, acceptance), plus e2e 33/33.

Checks against the brief:
- **Acceptance-test integrity:** No acceptance assertion was removed or loosened. errors_test.go only gained TestAC11_LimitsCountCharacters, and the README row was extended to list it.
- **Character counting:** Unit tests cover the multibyte boundary for title, notes and client, both at the limit and one over. The acceptance test covers it end to end through the API.
- **UUID check on client-chosen IDs:** Covered in TestAddTaskInvalid. TestAddTaskWithID and TestAddTaskStoreConflict were migrated to UUID constants rather than loosened.
- **Session length:** Covered by "over-long session" in TestUpdateTaskInvalid.
- **Change-stream resync:**
  - The first test checks the watch/snapshot call order, that the reload retires the confirmed op, and that the later removal event is applied.
  - The second test checks the backoff schedule at 500, 1000 and 2000 ms, with exact boundaries.
  - Both use fake timers and fake only setTimeout and clearTimeout, so they are deterministic.
- **Notice ids:** The store test checks that a repeated failure gets a new id. The Notice component test checks that the dismiss timer restarts and that a new DOM node is rendered.

## Findings
### TEST-1 [minor] Resync failure path and the reset of the retry counter are untested
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/stores/tasks.svelte.ts:240-290 (the catch branch of #resync), tests in /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/stores/tasks.test.ts:165-253
- Rule: test strength and AC coverage, from the review checklist.
- Evidence:
  - The backoff test only exercises a stream that fails after its baseline. No test covers getSnapshot failing mid-resync, which should discard the buffer, abort the per-attempt watch and retry.
  - No test checks that #retries resets to 0 after a delivered event.
  - Both are plausible regression points, but no concrete bug is evident.
- Fix: Add a case where getSnapshot throws once and the store then recovers. Add a case where a delivered event resets the backoff to 500 ms.

### TEST-2 [minor] The non-UUID client-chosen ID check is only unit-tested
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/internal/core/planner_test.go:141-146
- Rule: AC-11 (errors change nothing).
- Evidence:
  - The new ErrInvalid path for non-UUID IDs has no acceptance-level assertion.
  - The core unit test is sufficient to catch a break, and the API layer maps ErrInvalid generically, so the risk is low.
- Fix: Optionally add one case to TestAC11_ErrorsChangeNothing sending a non-UUID id and expecting invalid-argument.

No blocking or major findings.

## Learnings candidates
- none
