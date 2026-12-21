## Reviewer: API design
## Scope checked
I reviewed the API change in 7b52c38..a179776. It adds `UndoRequest.step_revision` and rewrites the `Undo` RPC doc in `api/dayplan/v1/planner.proto`. I also read the regenerated OpenAPI, Go, TS and Kotlin output, the `connectapi.Server.Undo` handler, `core.Planner.UndoAt` and `Service.undo`/`apply`/`Redo` in `internal/core/planner.go`, step stamping in `internal/core/undo.go` (`push`, `merges`, `drop`), the acceptance tests in `test/acceptance/android-editing/undo_test.go`, and the phone's single caller (`TodayViewModel.undoDelete`). I checked all of it against conventions.md (API/protobuf section) and settled.md.

I ran these read-only in `api/`, using the project's pinned buf (`go tool -modfile=../tools/go.mod buf`):
- `buf format -d`: exit 0, no diff.
- `buf lint`: exit 0.
- `buf breaking --against '../.git#ref=7b52c38…,subdir=api'`: exit 0.

checks.md also records `make breaking BREAKING_BASE=origin/mobile` passing.

I traced one request end to end: Connect → protovalidate interceptor (`server.go:48`, so `uint64.gt = 0` is enforced) → `StepRevision != nil` → `UndoAt` → guard under `mu` → `ErrPrecondition` → `toConnectError` → FAILED_PRECONDITION. Nothing changes before the guard fails.

## Findings
### API-1 [minor] The `step_revision > 0` rule has no test
- Where: `api/dayplan/v1/planner.proto:1122`; `test/acceptance/android-editing/undo_test.go`
- Rule: conventions.md → API "Zero-value request fields": check presence and empty-value semantics against the pinned protovalidate runtime (exemplar `internal/adapter/connectapi/validate_test.go`).
- Evidence: Nothing sends `step_revision: 0` and expects INVALID_ARGUMENT. The acceptance tests cover a missing step, a later command, a revision the step never had, and a remote drop, but not the validation rule. The impact is low. If the rule were dropped, the handler would call `UndoAt(…, 0)`, which still fails closed with FAILED_PRECONDITION, because no step is stamped 0 (revisions start after the first publish). So this is a gap in documented-contract coverage, not a safety hole.
- Fix: Add one case to `TestAC12_UndoAtOfAnotherStepChangesNothing` or a new one that calls `harness.UndoAtErr(c, phone, 0)` and expects `CodeInvalidArgument` and no change.

### Contract assessment (no finding)
- The change is additive (`optional uint64 step_revision = 2`), so wire and JSON stay compatible. Old clients keep the unguarded behaviour.
- Presence (`optional`) is correct here: unset and "guard" mean different things, as the conventions' tri-state rule requires.
- The type matches every other `revision` field (`uint64`, which JSON encodes as a string).
- The field comment is a descriptive phrase, wrapped at about 100 columns, with no ADR number in the proto. The ADR is cited only in Go comments.
- Per the "Changed RPC behaviour" convention, the `Undo` RPC doc was rewritten. Its `Errors:` line now lists the new FAILED_PRECONDITION cause and says "A failed undo keeps the step", which `undo_test.go` "a later command" checks.
- Stamping is sound:
  - `apply` stamps the top step after `push`, so a merged run takes the newest revision, as documented.
  - Delete steps never merge (`merges` default false), so a later edit can't change the delete's revision.
  - `Redo` restamps with the redo's revision, as documented.
  - Revisions are global and unique per process, and history lives only in memory, so a restart can't produce a false match.
- No authz surface is new: `client_id` was already caller-supplied, and the guard only narrows what an unguarded Undo could already do.
- Every AC that needs it can reach the API surface: the phone sets `step_revision` from the delete's answered revision, after the ordered writer has run the delete.

## Learnings candidates
- none
