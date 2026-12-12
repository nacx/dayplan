## Reviewer: API
## Scope checked
I reviewed the proto diff `api/dayplan/v1/planner.proto` (b449b40..HEAD): LinkTasks, UnlinkTasks, SearchLinkCandidates, LinkKind, LinkRole, TaskLink, `Task.links`/`blocked`, `GetSnapshotResponse.related`, and the doc changes to Undo, Redo, Complete, Delete and Watch. I also reviewed ADR 0017, the adapter (`internal/adapter/connectapi/server.go`, `convert.go`), the core paths (`internal/core/planner.go` LinkTasks/UnlinkTasks/SearchLinkCandidates/validPair, `internal/core/links.go` checkCycles/wouldCycle), the UI's use of candidates and the acceptance tests in `test/acceptance/dependencies/`. I checked each of these against conventions.md (API / Protobuf section, plus the Errors and Validation sections), settled.md and design.md.

Commands I ran from `api/`, all read-only, the project's `go tool -modfile=../tools/go.mod buf` versions of the Makefile targets:
- `buf lint`: exit 0.
- `buf format --diff --exit-code`: exit 0.
- `buf breaking --against '../.git#ref=b449b40,subdir=api'`: exit 0. The changes only add to the API, so nothing breaks.

I did not regenerate code. checks.md reports `make check` clean, so the committed generated code is fresh.

I traced one request end to end, LinkTasks. The protovalidate interceptor checks the UUIDs, that the two IDs differ, and that the kind is defined and not 0. Then:
1. The handler calls `linkKindFromProto`. An unknown kind maps to 0, and the core rejects 0 again.
2. `core.validPair` checks the client, that both IDs are canonical UUIDs, and that a != b (ErrInvalid otherwise).
3. `getBoth` returns ErrNotFound for an unknown or deleted task.
4. An identical existing link returns early with the unchanged revision.
5. `apply`/`checkCycles` return ErrPrecondition on a cycle, and `toConnectError` maps that to FAILED_PRECONDITION.

The response carries both ends of the link with their relations. This matches the doc comments.

Points the contract gets right:
- The REST bindings follow the existing `:verb` and lowerCamelCase patterns, and the GET has no body.
- LinkKind follows the enum-request convention (`defined_only` plus `not_in: [0]`, because 0 carries no meaning).
- The new date input has the CEL range rule and uses `dayFromProtoStrict`.
- `page_size` is clamped to 20, as settled in ADR 0017.
- Every new element has a doc comment, and comments are within the 100-column limit.
- Output-only fields are documented as such.
- The UI never upserts candidate tasks into the store, so not having a `revision` on SearchLinkCandidatesResponse is harmless.

## Findings
### API-1 [minor] LinkTasks/UnlinkTasks return NOT_FOUND for the second (referenced) task, against the confirmed code-split rule
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/api/dayplan/v1/planner.proto:175-176,186`; `/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/core/planner.go:398,423` (`getBoth`, which wraps ErrNotFound for both IDs)
- Rule: conventions.md, Errors, "Code split" (confirmed in the drag-reorder learn): "`FAILED_PRECONDITION` … for a valid request that no longer fits the stored state (a referenced task missing, deleted …); `NOT_FOUND` only for the resource the request is about. Exemplar: `MoveTask`."
- Evidence: the binding is `/v1/tasks/{task_id}:link`, so the resource is `task_id`, and `prerequisite_task_id` / `other_task_id` are referenced tasks. If another client deletes the prerequisite, the request still returns NOT_FOUND, while MoveTask's referenced neighbours return FAILED_PRECONDITION. The design (design.md:371,695) chose NOT_FOUND for both IDs, and it was approved as is. That is why this is minor and not major. It is still a second precedent that disagrees with the exemplar.
- Fix: either map a missing or deleted prerequisite/other task to `ErrPrecondition` (FAILED_PRECONDITION), update the RPC docs and AC-11's acceptance expectation to match, and keep NOT_FOUND for `task_id`. Or, if you see the pair as jointly "the resource", record that exception in conventions.md (see Learnings).

### API-2 [minor] Some documented error codes are never asserted through the API
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/test/acceptance/dependencies/search_test.go`, `/Users/nacx/src/git-worktrees/dayplan-dependencies/test/acceptance/dependencies/undo_test.go`
- Rule: conventions.md, Testing, "Adapter mapping (field masks, error codes) is tested only through `test/acceptance`". Also conventions.md, Validation, "Dates": every new date input applies `dayFromProtoStrict`.
- Evidence: none of the acceptance tests asserts these documented outcomes:
  - SearchLinkCandidates with an impossible day (e.g. 2026-02-30) returns INVALID_ARGUMENT from `dayFromProtoStrict`. This is the strict-date path the convention requires.
  - SearchLinkCandidates on an unknown or deleted `task_id` returns NOT_FOUND.
  - The new Undo/Redo contract: FAILED_PRECONDITION when a step would recreate a cycle, and the step is kept.

  The core covers the Undo/Redo case (`internal/core/links_test.go:277,317`), and the shared `toConnectError` mapping is exercised by the LinkTasks cycle test (`links_test.go:106`). So these contracts work today, but nothing guards them at the API boundary.
- Fix: in `test/acceptance/dependencies/`, add a search case with an impossible date and one with a deleted task, plus an undo-recreates-cycle case that asserts `connect.CodeFailedPrecondition` and that a second Undo after the conflicting link is removed still succeeds.

### API-3 [minor] SearchLinkCandidates docs don't say the query is trimmed
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/api/dayplan/v1/planner.proto:194-199,654-655`; `/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/core/planner.go:448`
- Rule: conventions.md, API / Protobuf, "Docs (required)": comments say meaning, defaults and limits.
- Evidence: the core runs `strings.TrimSpace` on the query before both the length check and matching. A whitespace-only query therefore behaves as empty and lists the day's tasks, and `" report "` matches "report". The docs say only "empty lists the tasks of day" and "whose title contains the query".
- Fix: state it in the `query` field comment, e.g. "Leading and trailing spaces are ignored; a blank query lists the tasks of day."

## Learnings candidates
- conventions.md, Errors, "Code split": say how an RPC that names two tasks as peers (LinkTasks, UnlinkTasks) classifies its second ID. Either it is a referenced task (FAILED_PRECONDITION, like MoveTask's neighbours), or both IDs are "the resource" (NOT_FOUND). The dependencies feature shipped NOT_FOUND for both, which disagrees with the MoveTask exemplar.
- conventions.md, API / Protobuf: record the "bounded type-ahead" exception to the pagination rule (ADR 0017): clamped `page_size`, no page token, cap of 20 or less. Future reviewers will otherwise flag it under the "list-like RPCs paginate" rule.
