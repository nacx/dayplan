## Reviewer: API design
## Scope checked
I reviewed the `api/dayplan/sync/v1/sync.proto` diff (Record.value `max_len` raised from 65536 to 608204, plus the Pull, PullRequest.page_size and PullResponse.more docs), the regenerated OpenAPI and connect code, and the matching worker changes (`internal/syncworker/worker.go` MaxValueBytes/MaxPullBytes, the `records.go` Pull byte budget, `handler.go` Push/Pull). On the client side I read the request path in `internal/adapter/syncclient/{push,pull,codec,session}.go`.

I traced one Push and one Pull end to end. Push: the client chunks at 3.5 MiB of `proto.Size` plus 8 bytes per record (`push.go:33-60`), under the worker's 4 MiB check (`handler.go:127`). The worker's INVALID_ARGUMENT, mapped in `toConnectError`, is what triggers the client's bisect. Pull: page size is clamped (not rejected) and the page stops at 4 MiB of values, always with at least 1 record. The client reads up to 16 MiB per response (`session.go:34`). The worst-case page is about 4 MiB of values plus at most 1000×~1 KiB of routing fields, so it fits. The client also stops on a page with `more` set but no records (`pull.go:62`), so a broken worker can't make it loop forever.

Commands I ran in `api/` via `go tool -modfile=../tools/go.mod buf`:
- `buf format -d --exit-code` exited 0.
- `buf lint` exited 0.
- `buf breaking --against '../.git#ref=66ebdd19…,subdir=api'` exited 0.

checks.md also records `make breaking` against `origin/mobile` passing. Relaxing `max_len` is wire-compatible, and `settled.md` [build] covers it. `TestValueBoundMatchesProto` (`internal/syncworker/limits_test.go:34`) pins the proto literal to `syncworker.MaxValueBytes` and checks that it leaves headroom over `domain.MaxGroupValue`.

## Findings
### API-1 [minor] PullResponse.more doc reads as if every page holds a record
- Where: `/Users/nacx/src/git-worktrees/dayplan-sync-client/api/dayplan/sync/v1/sync.proto:169-170` (also in `api/gen/openapi/dayplan.sync.v1.openapi.yaml`, PullResponse.more)
- Rule: conventions.md API/Protobuf "Docs (required)": every comment states meaning and limits accurately.
- Evidence: "A page ends early, with more set, before its values exceed 4 MiB; it always holds at least one record." Taken alone, the second clause says every Pull response has a record. But a pull at or above the head returns an empty page (`records.go` Pull; `TestPullLimits` asserts "an empty page at the cursor"). The Go doc (`worker.go:57-58`) has the same wording, but there it reads in context. Generated API docs (OpenAPI) show this sentence without that context.
- Fix: reword to "A page that ends early (more set, before its values exceed 4 MiB) always holds at least one record." Regenerate.

### API-2 [minor] A newer client and an older worker disagree on the value cap without saying so
- Where: `/Users/nacx/src/git-worktrees/dayplan-sync-client/api/dayplan/sync/v1/sync.proto:130-134`, `/Users/nacx/src/git-worktrees/dayplan-sync-client/internal/adapter/syncclient/push.go:86-101`
- Rule: protobuf stack "Evolution" checklist; spec decision "Every valid write syncs" (`settled.md` [spec] Value cap).
- Evidence: the larger cap is a contract change that only the worker enforces. Suppose a worker built before this change (64 KiB cap) is already running, and this client pushes a group value between 64 KiB and 594 KiB. The old worker answers INVALID_ARGUMENT, and the client bisects down to that record and then drops it from the outbox for good (`settled.md` [build 5b]). The write never syncs, and the only signals are a log line and the skipped count. This matters only if a sync-service worker has been deployed from an earlier build. I couldn't confirm that from the repo: sync-service and sync-client both land on `mobile`. If no worker is out yet, this finding doesn't apply.
- Fix: if a deployed worker is possible, state in ADR 0035 that the worker must be upgraded before (or together with) clients. Alternatively, have the client look for the old worker's "value is over 65536 bytes" refusal and keep the write rather than drop it. If no worker is deployed, no change is needed.

## Learnings candidates
- A contract change that relaxes a server-side limit is wire-compatible for `buf breaking`, but a client that relies on the new limit and drops what the server refuses needs a stated deployment order (server first). Add this to conventions.md "Breaking changes" if the sync worker can be deployed separately from clients.
