# Round 1 verdict: FIX
All 31 ACs are met in code and all checks are green. Two findings hold up on verification and are cheap to fix.
- **Pair body cap:** the 4 KiB cap on unauthenticated `Pair` bodies has no test. It also counts only wire bytes, so a gzip body inflates past it. This merges TEST-1, SEC-1 and API-1.
- **`--help`:** `dayplan-sync --help` exits 1 and never names the subcommands (UX-1).

Everything else is minor and deferred.

## Fix brief
### FX-1 (from TEST-1, SEC-1, API-1) Make the Pair size cap bound the decoded request, document its code, and test it
- **Where:**
  - `internal/syncworker/handler.go`: `Handler()` at lines 46-51 and `requireToken` at lines 75-95.
  - `api/dayplan/sync/v1/sync.proto`: Pair's doc comment, then `make gen`.
  - A test in `internal/syncworker` and/or `test/acceptance/sync-service`.
- **Problem:**
  - `requireToken` wraps the Pair body in `http.MaxBytesReader(…, 4 KiB)`. That counts wire bytes only.
  - connect-go enables gzip on every handler by default (`handler.go:383`). It limits decompressed size only by the handler-wide `WithReadMaxBytes(MaxReadBytes)` (8 MiB) (`compression.go:83-107`, verified).
  - So a 4 KiB gzip Pair body from a caller with no token inflates to about 4 MiB, which is decoded and validated before it is refused. That breaks the bound stated in the spec, `settled.md`, ADR 0034 and the comment at `handler.go:53-54`.
  - No test sends an oversized Pair body at all: deleting the `MaxBytesReader` line leaves the suite green.
  - Pair's `Errors:` doc line omits RESOURCE_EXHAUSTED.
- **Expected outcome:**
  - A Pair request whose body, compressed or decoded, is over 4 KiB fails `RESOURCE_EXHAUSTED` before it is unmarshalled. One way is a second `syncv1connect.NewSyncServiceHandler` built with `connect.WithReadMaxBytes(maxPairBytes)`, which `requireToken` routes the Pair path to. Refusing compressed Pair bodies also works.
  - Tests that fail with the cap removed:
    - an uncompressed Pair just over 4 KiB with no token gets `RESOURCE_EXHAUSTED`;
    - a gzip-compressed Pair whose decoded body is over 4 KiB (while the wire body is under) gets `RESOURCE_EXHAUSTED`;
    - a Pair under the limit still reaches the handler.
  - Pair's proto doc `Errors:` line lists RESOURCE_EXHAUSTED for a request over 4 KiB, with the generated code and OpenAPI regenerated.

### FX-2 (from UX-1) `dayplan-sync --help` lists the subcommands and exits 0
- **Where:**
  - `cmd/dayplan-sync/main.go`: `main` at lines 55-58 calls `os.Exit(1)` even for `flag.ErrHelp`.
  - `cmd/dayplan-sync/main.go`: the flag set in `run` at lines 71-79 uses the default `Usage`, and its name `"dayplan-sync "+cmd` leaves a stray space when `cmd` is empty.
- **Problem:** `--help` prints only the server flags, with the header "Usage of dayplan-sync :". `devices`, `revoke <id>`, `setup-code` and `fingerprint` appear nowhere in the binary's output. A successful help request exits 1, which breaks scripts.
- **Expected outcome:**
  - `dayplan-sync --help` (and `-h`) prints a synopsis with every subcommand and its arguments, matching the package doc comment, plus the flags with their defaults (`:7443` must stay visible for AC-28's test). It exits 0.
  - Each subcommand's `--help` shows its own usage.
  - No stray space in the header.
  - The unit test in `main_test.go` still passes or is updated so `run` returns `flag.ErrHelp` and only `main` maps it to exit 0.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | Shutdown waits the full 5 s while a Watch stream is open (handler contexts aren't cancelled) | Only delays exit, no data loss; worth fixing with a `BaseContext` cancelled on shutdown when hub mode (feature 7) embeds the server |
| PRAC-2 | minor | Cert temp file not fsynced before rename; a first-start cert generation race with a subcommand | Windows are first start only and milliseconds wide; add `tmp.Sync()` opportunistically |
| API-adjacent (combined) | minor | An empty code or one over 64 characters gets INVALID_ARGUMENT instead of PERMISSION_DENIED | Format validation only, leaks nothing about codes; keep it or record it in `settled.md` |
| SEC-adjacent (combined) | minor | Pairing codes created by a revoked device stay valid up to 10 min | The spec defines revocation as deleting the token; candidate for a later hardening (bind codes to their creator) |
| TEST-2 | minor | No worker-level test of CLI writes from another process during Push/Pair | `sqlitedb`'s `TestConcurrentWritersFromTwoHandles` guards the mechanism and fails without `_txlock=immediate` |
| API-2 | minor | The sync OpenAPI declares no bearer `securityScheme` | The planner API has no auth either, so there is no precedent; the proto docs state the requirement; revisit when feature 6's client docs are written |
| UX-2 | minor | CLI errors and empty results give no next step | Polish; `devices` printing nothing for an empty list is conventional for tab-separated output |
| UX-3 | minor | No "pin this fingerprint" guidance next to the setup code | Feature 7's pairing UI carries this guidance; optional for the standalone binary |

## Rejected
| ID | Reason |
|---|---|
| none | |

## Learnings candidates
- A size cap on an unauthenticated Connect/gRPC procedure applied in an HTTP wrapper (`http.MaxBytesReader`) bounds only the compressed body: connect-go enables gzip by default and limits decoded size only by its own `WithReadMaxBytes`. Build that procedure's handler with its own read limit (or refuse compressed bodies), list RESOURCE_EXHAUSTED in its `Errors:` line, and test both plain and gzip bodies. Each cap guarding an unauthenticated path gets a test that fails with the cap removed. (Stacks: go, protobuf; applies to design, build, review.)
- A hand-rolled `flag`-based CLI with subcommands needs a custom `fs.Usage` listing them and exit 0 for `flag.ErrHelp`. Make this a convention before more standalone binaries are added. (Stacks: go; applies to design, build.)
- Brain is stale: `.factory/conventions.md`/`architecture.md` still say generated API code is imported only by connectapi and main. The sync worker now imports the sync API. Update this in the learn phase.
