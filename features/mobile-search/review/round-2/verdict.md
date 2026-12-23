# Round 2 verdict: DONE
Both round-1 fix items are resolved: `SetStatusNote` is in the harness, and AC-6 now sends every stale query and fails without `flatMapLatest`. The only new finding is a minor misplaced doc comment. `make lint`, `make test` and the JVM suite are green.

One check has no result yet: the full instrumented device suite, started at 66ec5d6, was still running with no failures so far. The production code hasn't changed since 66ec5d6, so this round's fixes can't affect that run. Its result must still be green before merge. If it fails, that failure is an automatic fix item and the round reopens.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 | minor | KDoc of `SearchModel.results` orphaned above `awaitRequested` | Cosmetic, test-only; fix in a one-line move whenever the file is next touched (or fold into the merge commit) |
| CONS-2, CONS-3, CONS-4, PRAC-1/UX-1, PRAC-2, TEST-2, API-1, UX-2, UX-3 | minor | Carried from round 1 | Reasons unchanged (see round-1 verdict) |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- A "latest query wins" test that sets several values on a `StateFlow` in one block may never send the intermediate values, because a `StateFlow` conflates. The test must wait for each stale request to reach the fake before setting the next, assert that they were sent, count a cancelled (interrupted) held call as finished, and fail when the cancellation is removed. This was confirmed in round 2.
- Promote `SetStatusNote` to the harness; done here. Add blocker-reason's remaining `setStatusNote` to the "Feature-local copies of generic helpers" row of the "Do NOT imitate" table.
- Checks can be green while the full device suite is still running: it takes longer than a review round. The factory should record its result against the SHA it ran on and fold it in when it lands, not report it as "running" in every round.
- Inserting a helper between a KDoc and its function orphans the KDoc. Check the lines around inserted declarations.
