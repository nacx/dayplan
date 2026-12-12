## Reviewer: API
## Scope checked
I reviewed the round-2 range e13839d..HEAD, which is the merge of origin/main at 88b2d72 plus the round-1 fixes in 57eb783. I also checked the feature as a whole against main with `git diff origin/main...HEAD`, covering `api/dayplan/v1/planner.proto`, the generated Go, connect, TS and OpenAPI files, and `internal/adapter/connectapi/server.go`. I also read `internal/core/planner.go` and `internal/core/pending.go`, `docs/adr/0017-explicit-neighbour-moves.md`, and the feature's `design.md` and `settled.md`.

I ran these read-only in `api/`, using the Makefile's `go tool -modfile=tools/go.mod buf`. All four exited 0:
- `buf format -d --exit-code`
- `buf lint` (STANDARD+COMMENTS)
- `buf breaking --against '../.git#ref=origin/main,subdir=api'`
- `buf breaking --against '../.git#ref=e13839d,subdir=api'`

`make check` (clean tree after regeneration) exit 0 comes from checks.md; I did not re-run it.

**Merge:** main brought in `GetPendingCount` and `WatchPendingCount`, and they combine cleanly with this feature's `MoveTask`:
- Both sets of RPCs and messages are present in the proto and in the regenerated code. Message indexes were regenerated, not merged by hand.
- No field numbers collide.
- The handlers coexist in `server.go`.

**Pending count and MoveTask:** `MoveTask` goes through `apply` and then `publish`, and `publish` now calls `notifyPending`. So a move that changes a task's day (for example, a today task moved to a later day) updates pending-count watchers, as the `WatchPendingCount` contract says it should.

**Round-1 contract fix, traced end to end:** a subtask `task_id` hits `planner.go:333` and returns `ErrInvalid`. `toConnectError` maps that to `CodeInvalidArgument`. The RPC doc comment now lists this case, the field comment already did, and `planner_test.go:651` covers it.

## Findings
### API-1 [minor] Reflowed MoveTask doc comment exceeds the file's comment wrap width
- Where: `/Users/nacx/src/git-worktrees/dayplan-drag-reorder/api/dayplan/v1/planner.proto:116`
- Rule: protobuf stack review checklist (doc comments become the API reference); the file's existing comment style, which wraps prose at about 100 columns. The only other lines over 100 columns are CEL expressions.
- Evidence: the round-1 edit put the new subtask clause on line 116, making it 134 characters ("…or when the task to move is a subtask; NOT_FOUND for an unknown or deleted task; FAILED_PRECONDITION when"). The long line is copied into the generated `planner.connect.go`, `planner.pb.go`, `planner_pb.ts` and OpenAPI descriptions. `buf format` does not reflow comments, so nothing caught it.
- Fix: rewrap the "Errors:" paragraph to about 100 columns, then run `make generate`.

### API-2 [minor] Feature design.md contract still lacks the subtask INVALID_ARGUMENT case
- Where: `/Users/nacx/src/dayplan/.factory/features/drag-reorder/design.md:369-370` and `:434`
- Rule: `settled.md` [review] round-1 FX-5, which requires that design.md contracts match the code.
- Evidence: the `MoveTask` proto snippet in design.md still says "INVALID_ARGUMENT for a malformed request (bad UUID or date, a neighbour equal to the task, equal neighbours); NOT_FOUND…". The error-code table at line 434 also leaves out the subtask case. The real proto (line 116) and the core step list in design.md (line 241, `t.ParentID != ""` → `ErrInvalid`) both include it. This is private design text and the code is correct.
- Fix: copy the final proto comment into the design.md snippet. Add "task to move is a subtask" to the INVALID_ARGUMENT cell of the table.

## Learnings candidates
- **Comment wrap width.** `buf format` does not wrap comments, so the about-100-column wrap for proto doc comments is enforced only by convention. Consider adding it to conventions.md under API/protobuf ("doc comments wrapped at 100 columns; buf format does not enforce it"), or adding a cheap line-length check to `make lint`.
