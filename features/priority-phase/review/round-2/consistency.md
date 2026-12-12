## Reviewer: consistency & duplication (CONS)
## Scope checked
I read the diff `fc24da0..HEAD` in full and grepped `test/` and `internal/` for remaining copies of the snapshot, setNotes and updateReq helpers and of the priority conversion. I did not read the brain files, so I did not check against `conventions.md` or `abstractions.md`.

## Findings
### CONS-1 [minor] SetNotes in the harness builds the UpdateTask request by hand, beside the today-list `updateReq`
- Where: `test/acceptance/harness/helpers.go:110` (SetNotes), `test/acceptance/today-list/helpers_test.go:46` (updateReq, setTitle)
- Rule: no duplicate helpers.
- Evidence: the harness `SetNotes` builds the `UpdateTaskRequest` and `FieldMask` inline. today-list `setTitle` and `updateReq` do the same for the title, and `updateReq` is still used from five places.
- Fix: this is not a real duplicate yet, because there are only two near-copies. If a third mask-based update helper appears, move `updateReq` or a `SetTitle` into the harness too.

### CONS-2 [minor] Removing `TestPriorityFromProto` leaves the unspecified-priority check without a unit test
- Where: `internal/adapter/connectapi/convert_test.go` (deleted), `internal/adapter/connectapi/server.go:146`
- Rule: tests for new abstractions.
- Evidence: the unit test for `priorityFromProto` was deleted. The new nil-priority guard in `SetPriority` has no unit test either. It is exercised only through the acceptance tests, and I did not confirm that one of them sends an omitted priority.
- Fix: check that an acceptance case in `test/acceptance/priority/errors_test.go` sends a request with no priority. If none does, add one, or restore the converter test.

## Learnings candidates
- Acceptance helpers shared by two or more features belong in `test/acceptance/harness`. The diff does this, but I did not confirm the rule is documented in `conventions.md`.
