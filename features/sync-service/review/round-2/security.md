## Reviewer: security
## Scope checked
I read the round-2 diff (ebeaf11..c942bd6), the round-1 verdict (FX-1, FX-2), settled.md and checks.md. I also read the current `requireToken` and `Handler()` in /Users/nacx/src/git-worktrees/dayplan-sync-service/internal/syncworker/handler.go and checked the idempotency options in sync.proto and the server timeouts in cmd/dayplan-sync/main.go. I ran no tests (checks.md reports `make lint`, `make test` and `make check` green). The review was read-only.

## Findings
None.

What I verified:
- **The Pair bypass is exact.** `requireToken` (handler.go:85) skips the token only when the path is exactly `SyncServicePairProcedure`. Every other path still needs a Bearer token before the handler that allows 8 MiB reads. The second handler, built with `connect.WithReadMaxBytes(maxPairBytes)`, is reached only from that branch. Because it is a full service handler, the only route into it is that exact path.
- **Both size bounds hold.** `http.MaxBytesReader` caps the wire body at 4 KiB. The Pair handler's own `WithReadMaxBytes(4 KiB)` caps the decoded size, so a gzip body can no longer expand to the 8 MiB service-wide limit. The new test sends a gzip request that is about 256 KiB decoded and gets RESOURCE_EXHAUSTED, which closes round-1 SEC-1. Per checks.md, the test was mutation-checked against each cap.
- **No query-string path around the body cap.** Pair is not `NO_SIDE_EFFECTS` (the only `NO_SIDE_EFFECTS` method is at sync.proto:54), so Connect GET is not available for it. The server also sets `ReadHeaderTimeout`.
- **The CLI help change is safe.** It prints only static usage text and flag defaults, with no secrets or data-dir contents. Treating `flag.ErrHelp` as exit 0 is harmless.
- **Error codes match the docs.** The added RESOURCE_EXHAUSTED line in Pair's documented errors matches what the server returns, and the error leaks nothing.

## Learnings candidates
- Round 1 already proposed a learning about capping unauthenticated Connect procedures. This round confirms its fix pattern: give the procedure its own handler with its own `WithReadMaxBytes`, route it by exact path, and also cap the wire body. Fold that pattern into the learning. Nothing new beyond it.
