## Reviewer: API design
## Scope checked
I looked at every API contract change in e775f16..673f283: `api/dayplan/v1/planner.proto` (a comment on `WatchChangesResponse.origin_client_id`), the regenerated `planner.pb.go`, `planner_pb.ts` and `dayplan.v1.openapi.yaml`, and the clients that read the new convention. Those are `internal/core/remote.go` (`SyncClient`) and `ui/src/lib/stores/tasks.svelte.ts` (`SYNC_ORIGIN_PREFIX`, `#dropSynced`).

I ran three read-only checks in `/Users/nacx/src/git-worktrees/dayplan-device-undo/api` through `go tool -modfile=../tools/go.mod buf`:
- `buf format -d --exit-code` exited 0.
- `buf lint` exited 0.
- `buf breaking --against '../.git#ref=e775f16…,subdir=api'` exited 0.

There are no wire changes; the only edit is a comment.

I traced one request end to end. `ApplyRemote` publishes a `ChangeEvent` with origin `SyncClient(b.Source)` = `"sync:"+replica` (`internal/core/remote.go:55,125`). `internal/adapter/connectapi/convert.go:226` copies it into `OriginClientId`. The UI checks `originClientId.startsWith("sync:")` (`ui/src/lib/stores/tasks.svelte.ts:101,505`). All three agree with the new doc comment, and the generated files match the source comment.

## Findings
### API-1 [minor] The `origin_client_id` doc doesn't say that `sync:` is a convention, not a reserved namespace
- Where: `/Users/nacx/src/git-worktrees/dayplan-device-undo/api/dayplan/v1/planner.proto:1138`
- Rule: protobuf stack Design checklist, "Every message, field … has a doc comment (it becomes the API reference)". Also `design.md:271-273` ("The `sync:` prefix is a convention, not a reserved client ID").
- Evidence: The comment now tells every API consumer that merged changes carry `"sync:<replica>"`, and the UI acts on that prefix. Command `client_id` fields allow any 1..64-character string (e.g. `planner.proto:661-664`), so a local client can send a `client_id` starting with `sync:`, and its echoes then look exactly like a merge. The design accepted this as harmless for the UI, since the core still wins, and I'm not challenging that. But the API reference only gives the positive half, so a future consumer (CLI, phone UI) reading the OpenAPI doc might treat the prefix as authoritative proof that a change came from another replica.
- Fix: Add one clause to the comment, for example: "Clients should not use client IDs starting with `sync:`. The prefix is not reserved, so it is a hint, not proof of a remote origin." Then run `make gen`. Alternatively, track reserving the prefix in `validClient` as the follow-up the design already noted (ARCH-4).

No other findings. No RPC, message, field or enum changed. Validation, error codes and pagination are unaffected, and buf format, lint and breaking are all clean.

## Learnings candidates
- Once a value-format convention on an output field becomes something clients branch on (here the `sync:` origin prefix), the proto doc comment should state it and say whether the server reserves it on input. Otherwise the API reference reads as a guarantee the input validation doesn't back. This could go in conventions → API/protobuf.
