## Reviewer: API
## Scope checked
I reviewed `api/dayplan/v1/sync_control.proto`, which adds `SyncControlService`: 11 RPCs, 2 of them streaming. I also read its handler and mapping (`internal/adapter/syncctl/handler.go`), the controller paths behind it (`pairing.go`, `settings.go`, `status.go`, `discovery.go`), how `main.go` and the harness mount it, and the UI client's error handling (`ui/src/lib/sync.ts`, `sync.svelte.ts`, `PairView.svelte`, `HubSettings.svelte`). I judged it against the project's API/Protobuf and Errors/Validation conventions, using `planner.proto` as the example to match.

Commands run read-only in `/Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/api` (the configured `go tool -modfile=../tools/go.mod buf …`):
- `buf lint`: exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '../.git#ref=0a537bd…,subdir=api'`: exit 0. The change is additive only.

I traced two requests end to end:
- **JoinWorker.** The validate interceptor (`handler.go:49-50`) runs first. Then `Controller.Join` → `synclink.Parse` gives `ErrInvalid`, mapped to INVALID_ARGUMENT. `syncclient.Pair`'s `check` gives `core.ErrInvalid` (INVALID_ARGUMENT); a refused code gives `ErrCodeRefused` (PERMISSION_DENIED); a failed connection or fingerprint mismatch gives `ErrUnreachable`/`ErrFingerprint` (UNAVAILABLE); a Mac whose sync isn't off gives `ErrRole` (FAILED_PRECONDITION). This matches the RPC doc and the UI's mapping in `ui/src/lib/sync.ts:101-110`.
- **SetHubPort.** Protovalidate enforces 1024–65535 and `settings.go:102` checks the same range again.

The rest checks out:
- Every input field is bounded.
- The link fields are `debug_redact`.
- Enums have `_UNSPECIFIED = 0`.
- Timestamps use `_at` (settled).
- REST paths follow the `/v1/…:verb` lowerCamel convention, and the streams have no HTTP binding.
- Both streams send an opening message.
- `page_size` above the maximum is clamped, not rejected, and paging is tested (`devices_test.go:80`).
- The service is mounted only on the webview asset middleware (`main.go:133-136`), never on the hub's listener.

## Findings
### API-1 [minor] Proto doc comment cites an ADR number
- Where: `api/dayplan/v1/sync_control.proto:23-24` (copied into `api/gen/openapi/dayplan.v1.openapi.yaml:4123` and `ui/src/gen/dayplan/v1/sync_control_pb.ts:897`)
- Rule: conventions.md, API/Protobuf, "ADR references": never put ADR numbers in proto doc comments. Renumbering an ADR then forces a regeneration of Go, TS and OpenAPI. Cite ADRs in Go/TS code comments and docs only.
- Evidence: the `SyncControlService` comment says "read sync status (ADR 0036)".
- Fix: drop "(ADR 0036)" from the proto comment and regenerate. The Go handler already cites `docs/adr/0036-…`.

### API-2 [minor] ListSyncDevices page token stops working if its device is revoked, and the call returns INVALID_ARGUMENT
- Where: `internal/adapter/syncctl/handler.go:125-131`; doc at `sync_control.proto:83-84`
- Rule: conventions.md, Errors, "Code split": INVALID_ARGUMENT is only for failures that don't depend on stored state. A valid request that no longer fits the stored state gets FAILED_PRECONDITION. The pagination convention also asks for opaque, stable tokens.
- Evidence: the token is the base64url ID of the previous page's last device, and the handler looks that ID up in the current list (`slices.IndexFunc`). Suppose a device is revoked between two page fetches and it was the last on its page. The well-formed token then returns INVALID_ARGUMENT "invalid page token", and the UI's eager loop (`ui/src/lib/sync.svelte.ts:105-110`) throws. The list is already sorted by (this device, paired_at, id) in `settings.go:42-53`, so a keyset cursor could carry on instead. Exposure is low: it needs more than 50 devices plus a revoke during the listing. That is why this is minor.
- Fix: encode the sort key in the token (paired_at plus device ID) and continue from the first device after it, so a missing device no longer matters. Keep INVALID_ARGUMENT only for a token that doesn't decode.

### API-3 [minor] CreatePairingLink has an undocumented FAILED_PRECONDITION cause, and on a hub it creates the code before that check
- Where: `internal/adapter/syncctl/pairing.go:121-124` and `:137-139`; doc at `sync_control.proto:71-73`
- Rule: conventions.md, API/Protobuf, "Docs (required)": every unary RPC doc's `Errors:` line lists its causes. Protobuf pack review checklist: errors are documented per RPC.
- Evidence: a hub with no address at all (no LAN address, an empty `.local` name, no manual or Tailscale address) gets FAILED_PRECONDITION "this Mac has no network address; add one in Hub settings". The RPC doc lists only "sync is off, hub not serving, device removed". On the hub path, `hub.CreatePairingCode` (`:123`) runs before the `len(l.Addresses) == 0` check (`:137`). So each such call creates a code that is never shown, and it counts toward the worker's 5 outstanding codes (creating another invalidates the oldest).
- Fix: add "or this Mac has no network address" to the FAILED_PRECONDITION clause in the proto doc. Move the empty-address check before `hub.CreatePairingCode`.

## Learnings candidates
- none
