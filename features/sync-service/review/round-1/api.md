## Reviewer: API design
## Scope checked
I reviewed `api/dayplan/sync/v1/sync.proto`, the generated OpenAPI (`api/gen/openapi/dayplan.sync.v1.openapi.yaml`) and `api/buf.gen.yaml` against conventions.md's API/Protobuf section, the exemplar `api/dayplan/v1/planner.proto`, the design's contract section, settled.md and the ADR 0011 amendment. I traced Push, Pull, Pair and Watch end to end: `requireToken`, then the validate interceptor, then the handler in `internal/syncworker/handler.go`, then the `records.go`/`devices.go` checks, then `toConnectError`. I also checked that the worker's stamp bound (`domain.ValidStamp`, which uses `MaxStampWall`) matches the client's, as the learnings ask, and it does. In `api/` I ran these commands read-only (buf through `go tool -modfile=../tools/go.mod`):
- `buf format -d --exit-code`: exit 0
- `buf lint`: exit 0
- `buf breaking --against '../.git#ref=8c3d9c4b…,subdir=api'`: exit 0, additions only

## Findings
### API-1 [minor] Pair's doc comment leaves out RESOURCE_EXHAUSTED for a body over 4 KiB
- Where: `/Users/nacx/src/git-worktrees/dayplan-sync-service/api/dayplan/sync/v1/sync.proto:77-81`; `/Users/nacx/src/git-worktrees/dayplan-sync-service/internal/syncworker/handler.go:77-80`
- Rule: conventions.md API/Protobuf "Docs (required)": every unary RPC doc ends with an `Errors:` line listing its codes. The stack checklist also says to document the codes each RPC returns. Settled [design] decides "Pair body > 4 KiB refused" but doesn't say which code.
- Evidence: `requireToken` wraps the Pair body in `http.MaxBytesReader(rw, r.Body, maxPairBytes)`. connect-go v1.21.1 turns `*http.MaxBytesError` into `CodeResourceExhausted` (`protocol_connect.go:1159` → `error.go:483-495`). So an oversized Pair gets RESOURCE_EXHAUSTED, but Pair's `Errors:` line lists only INVALID_ARGUMENT and PERMISSION_DENIED. Push, by contrast, documents its RESOURCE_EXHAUSTED case. No acceptance test sends an oversized Pair body; a grep for 4 KiB / `maxPairBytes` under `test/acceptance/sync-service` finds nothing.
- Fix: add "RESOURCE_EXHAUSTED for a request over 4 KiB" to Pair's `Errors:` line and regenerate. Optionally, add a WantCode row for it next to the Push 8 MiB case (`records_test.go:482`).

### API-2 [minor] The sync OpenAPI says no RPC needs auth
- Where: `/Users/nacx/src/git-worktrees/dayplan-sync-service/api/gen/openapi/dayplan.sync.v1.openapi.yaml:389`
- Rule: stack checklist, AuthZ: "each RPC states which principal/permission it requires". The OpenAPI file is the generated API reference (conventions "Docs").
- Evidence: the file ends with `security: []` and has no `securitySchemes`. Yet every operation except `/sync/v1/devices:pair` needs `Authorization: Bearer <token>`. The proto service comment says this in prose only. The planner has no auth, so there is no project precedent.
- Fix: give protoc-gen-connect-openapi a `base` document in `buf.gen.yaml` that declares a bearer `securityScheme` and a global `security` requirement, and override Pair with `security: []`. Alternatively, accept the gap and say in ADR 0034 that the prose in the proto is the reference.

Everything else checks out:
- **Paths and comments:** REST paths follow the lowerCamel/custom-verb conventions under the design's `/sync/v1` prefix. Every element has a doc comment, and every unary RPC has an `Errors:` line.
- **Number types:** counts are `int32` and identifiers `uint64`/`uint32`, as conventions require.
- **Paging:** `page_size` is clamped, not rejected. Using a seq cursor instead of a page token is recorded in the ADR 0011 amendment.
- **Watch:** it sends an opening message, as the convention requires.
- **Redaction:** `debug_redact` is set on the value, the codes and the token.
- **Validation:** protovalidate bounds every untrusted field. The worker's Go checks repeat them for its own API but don't contradict them.
- **Error mapping:** codes match the doc comments. Every pairing refusal gives the same PERMISSION_DENIED message. An unauthenticated request is refused before its body is read.

## Learnings candidates
- A body cap applied outside Connect (`http.MaxBytesReader` in a wrapper) answers RESOURCE_EXHAUSTED through connect-go. The RPC's `Errors:` line should list that code, and an acceptance row should pin it, the same as for Connect's own `WithReadMaxBytes`.
