## Reviewer: API
## Scope checked
I reviewed the `api/dayplan/v1/planner.proto` diff (the SearchTasks RPC and the SearchTasksRequest, TaskMatch and SearchTasksResponse messages), the regenerated Go/TS/Kotlin/OpenAPI clients (presence only), the handler in `internal/adapter/connectapi/server.go:424-442` and `convert.go:194-201`, the core in `internal/core/search.go` and `core.go`, ADR 0046 and the ADR 0011 amendment, and how the client pages in `android/app/src/main/java/dev/nacx/dayplan/today/SearchModel.kt`. I compared all of it against the existing GetSnapshot and SearchLinkCandidates contracts.

I ran three read-only buf checks in `/Users/nacx/src/git-worktrees/dayplan-mobile-search/api`, all exit 0:
- `go tool -modfile=../tools/go.mod buf format -d --exit-code`
- `buf lint` (STANDARD + COMMENTS)
- `buf breaking --against '<repo>/.git#ref=057fcc88…,subdir=api'`. I ran it against both the worktree's `.git` and the main repo's `.git`.

I traced one request end to end. The validate interceptor (`server.go:49`) enforces the query `max_len` of 1000, `page_size` ≥ 0 and `page_token` `max_len` of 2048. The core then re-checks the limit, the query length and the token, which ADR 0011 requires ("the core never trusts the validator alone"). `ErrInvalid` maps to INVALID_ARGUMENT through `toConnectError`. The page size is bounded server-side (0 → 50, capped at 200). `total_count` is guarded against int32 overflow. The page token is opaque: base64url of a version, an offset and the query hash. Tampering with the offset only moves within the caller's own results, and an offset outside 0..MaxInt32 is refused. Notes are cleared on every returned task, as SearchLinkCandidates already does. The documented error codes match the code, and acceptance test `order_test.go:118-135` exercises them over the RPC.

The contract is consistent with the project's conventions:
- `GET` with `NO_SIDE_EFFECTS`.
- The custom verb follows the existing `/v1/history:undo` and `/v1/tasks/{task_id}:verb` style.
- The pagination field names match GetSnapshot (`page_size` gte 0 with a clamp; `page_token` with a 2048 max; `next_page_token`).
- Each RPC has its own request and response messages.
- Every element has a doc comment.
- No field numbers are reused.

The Android client uses the generated types, sends the trimmed query, and removes duplicate task ids across pages as the RPC comment asks (`SearchModel.kt:140-141`).

## Findings
### API-1 [minor] `total_count` departs from the AIP-158 name `total_size`
- Where: `api/dayplan/v1/planner.proto:1641` (`SearchTasksResponse.total_count`)
- Rule: protobuf stack pack, Method step 1 (AIP guidance applies where the project has no convention). This is the first total field in the API (ADR 0046, "`total_count`, new to the API"), so there is no project convention, and AIP-158 names it `int32 total_size`.
- Evidence: the new field is `int32 total_count = 2;`. No other response in `planner.proto` has a total field.
- Fix: rename it to `total_size` now, while it is still unreleased on this branch. A rename later is a wire-compatible but source-breaking change (JSON/OpenAPI names change). Otherwise, record in ADR 0046 that `total_count` is the project's name on purpose.

## Learnings candidates
- none
