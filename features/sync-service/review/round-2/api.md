## Reviewer: API
## Scope checked
Round-2 diff (c942bd6): the Pair doc comment in `api/dayplan/sync/v1/sync.proto` and the regenerated connect/OpenAPI files, the two-handler routing in `internal/syncworker/handler.go` (`Handler`, `requireToken`, `maxPairBytes`), and `internal/syncworker/handler_test.go`. I checked the changes against the round-1 FX-1 brief and `settled.md`.

I ran these read-only in `/Users/nacx/src/git-worktrees/dayplan-sync-service/api`:
- `buf format -d`: exit 0, no diff.
- `buf lint`: exit 0.
- `buf breaking --against '../.git#ref=ebeaf11…,subdir=api'`: exit 0.

I traced one request end to end: an unauthenticated Pair goes to `requireToken`. An exact match on the Pair path gets `http.MaxBytesReader` at 4 KiB, then the Pair-only Connect handler with `WithReadMaxBytes(maxPairBytes)` and the same validate interceptor. Every other path, including a near-miss on the Pair path, still goes through the token check, so it fails closed. The 4 KiB read limit applies to the decoded bytes before unmarshal for both codecs. The documented `Errors:` line now matches the codes the handler produces (RESOURCE_EXHAUSTED for a request over 4 KiB). The test covers plain and gzip bodies on both sides of the cap.

## Findings
No findings. FX-1's API part is resolved:
- The contract documents RESOURCE_EXHAUSTED.
- The generated code and OpenAPI were regenerated in sync.
- The cap bounds the decoded request.
- buf reports no wire or source break against the round-1 base.

## Learnings candidates
- none beyond round 1's candidate on capping unauthenticated Connect procedures with a per-handler `WithReadMaxBytes`, which this fix confirms.
