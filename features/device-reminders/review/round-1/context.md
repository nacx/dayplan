# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-device-reminders`
- Diff range for this round: `0001521e61189f45228b5f8d8c0ac836a3ae8093..334eb002f78d77e7a2394048fcf2366f8e518028`
- Full feature range: `0001521e61189f45228b5f8d8c0ac836a3ae8093..334eb002f78d77e7a2394048fcf2366f8e518028`
- Diff: `/Users/nacx/src/dayplan/.factory/features/device-reminders/review/round-1/diff.patch` · 33 files, +2577 −49 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/device-reminders/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- 334eb00 docs(device-reminders): ADR 0037 and consumption across devices
- 92b15f6 feat(device-reminders): WatchNextReminder
- cb2d925 test(device-reminders): acceptance tests for AC-1..AC-22
- 681cbb0 feat(device-reminders): the sync client as the core's Syncer
- d3be3da feat(device-reminders): late-reminder hold in the core scheduler
- 37bf1b0 feat(device-reminders): contracts

## Changed files

| status | file | lines |
|---|---|---|
| M | `api/dayplan/v1/planner.proto` | +32 −7 |
| M | `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` | +69 −12 |
| M | `api/gen/dayplan/v1/planner.pb.go` | +203 −111 (generated) |
| M | `api/gen/openapi/dayplan.v1.openapi.yaml` | +16 −1 |
| M | `docs/adr/0024-reminders-and-notifications.md` | +4 −2 |
| M | `docs/adr/0031-reminders-across-devices.md` | +3 −2 |
| M | `docs/adr/0035-sync-client.md` | +2 −1 |
| A | `docs/adr/0037-late-reminder-hold.md` | +81 −0 |
| M | `docs/architecture.md` | +9 −3 |
| M | `internal/adapter/connectapi/server.go` | +20 −0 |
| A | `internal/adapter/syncclient/attempt.go` | +116 −0 |
| A | `internal/adapter/syncclient/attempt_test.go` | +147 −0 |
| M | `internal/adapter/syncclient/client.go` | +14 −3 |
| M | `internal/adapter/syncclient/loop.go` | +10 −0 |
| M | `internal/core/core.go` | +38 −0 |
| A | `internal/core/hold_test.go` | +340 −0 |
| A | `internal/core/next.go` | +65 −0 |
| A | `internal/core/next_test.go` | +130 −0 |
| M | `internal/core/planner.go` | +15 −0 |
| M | `internal/core/reminders.go` | +121 −8 |
| M | `internal/core/remote.go` | +1 −0 |
| M | `main.go` | +3 −1 |
| A | `test/acceptance/device-reminders/README.md` | +55 −0 |
| A | `test/acceptance/device-reminders/crossdevice_test.go` | +128 −0 |
| A | `test/acceptance/device-reminders/desktop_test.go` | +176 −0 |
| A | `test/acceptance/device-reminders/doc.go` | +22 −0 |
| A | `test/acceptance/device-reminders/helpers_test.go` | +210 −0 |
| A | `test/acceptance/device-reminders/hold_test.go` | +338 −0 |
| A | `test/acceptance/device-reminders/next_test.go` | +199 −0 |
| M | `test/acceptance/harness/desktop.go` | +12 −1 |
| M | `test/acceptance/harness/helpers.go` | +33 −0 |
| A | `test/acceptance/harness/syncer.go` | +101 −0 |
| M | `ui/src/gen/dayplan/v1/planner_pb.ts` | +67 −8 |

## Related code (references a changed file's name; not in the diff)

- `.golangci.yml` (mentions `planner`)
- `README.md` (mentions `planner`)
- `build/config.yml` (mentions `planner`)
- `build/darwin/Info.dev.plist` (mentions `planner`)
- `build/darwin/Info.plist` (mentions `planner`)
- `docs/adr/0009-in-memory-graph-write-through.md` (mentions `planner`)
- `docs/adr/0023-markdown-notes-and-external-links.md` (mentions `planner`)
- `docs/adr/0030-sync-transport-and-pairing.md` (mentions `planner`)
- `CONTRIBUTING.md` (mentions `dayplan`)
- `Makefile` (mentions `dayplan`)
- `api/buf.yaml` (mentions `dayplan`)
- `api/dayplan/sync/v1/sync.proto` (mentions `dayplan`)
- `api/dayplan/v1/sync_control.proto` (mentions `dayplan`)
- `api/gen/dayplan/sync/v1/syncv1connect/sync.connect.go` (mentions `dayplan`)
- `docs/adr/0001-wails-as-shell.md` (mentions `0024-reminders-and-notifications`)
- `docs/adr/0016-pending-count-and-background-lifetime.md` (mentions `0024-reminders-and-notifications`)
- `docs/adr/0027-theme-choice.md` (mentions `0024-reminders-and-notifications`)
- `docs/design.md` (mentions `0024-reminders-and-notifications`)
- `internal/adapter/notify/doc.go` (mentions `0024-reminders-and-notifications`)
- `docs/adr/0003-headless-core-and-seams.md` (mentions `0035-sync-client`)
- `docs/adr/0033-remote-merge-and-effective-state.md` (mentions `0035-sync-client`)
- `docs/adr/0034-sync-worker.md` (mentions `0035-sync-client`)
- `docs/adr/0036-hub-mode-and-sync-control.md` (mentions `0035-sync-client`)
- `internal/adapter/syncclient/doc.go` (mentions `0035-sync-client`)
- `internal/core/syncstate.go` (mentions `0035-sync-client`)
- `internal/sqlitedb/sqlitedb.go` (mentions `0035-sync-client`)
- `internal/store/sqlite/syncstate.go` (mentions `0035-sync-client`)
- `docs/adr/0015-completion-keeps-day.md` (mentions `architecture`)
- `docs/adr/0020-calendar-views.md` (mentions `architecture`)
- `docs/tenets.md` (mentions `architecture`)
- `internal/adapter/syncclient/session.go` (mentions `attempt`)
- `internal/adapter/notify/notify.go` (mentions `loop`)
- `internal/adapter/syncclient/client_test.go` (mentions `loop`)
- `internal/core/wait.go` (mentions `loop`)
- `docs/adr/0002-local-sqlite-store.md` (mentions `core`)
- `docs/adr/0004-protobuf-connect-api.md` (mentions `core`)
- `docs/adr/0005-commands-and-undo.md` (mentions `core`)
- `api/gen/openapi/dayplan.sync.v1.openapi.yaml` (mentions `next`)
- `docs/adr/0010-test-layout.md` (mentions `next`)
- `docs/adr/0011-api-pagination-and-intent-rpcs.md` (mentions `next`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

## Fakes model the real environment; each OS adapter meets the real thing once 
- An acceptance or e2e fake must model what every real machine has (a Bonjour host name, a real responder's timing), and each OS-facing adapter gets at least one test against the real dependency, called exactly as its real caller calls it (same deadline, same options). Links and QR codes carry the issuer's port for any address without one, never leaving it to the reader's default.
- Why: mac-hub-pairing r1 blocking PRAC-1 — the fake mDNS bus hid that `Discover` returned nothing under the sync client's 3 s deadline (the darwin test called it with `context.Background()`); the e2e network had no host name and exposed an addressless link failing INVALID_ARGUMENT; r1 blocking PRAC-2 — a port-less manual address reached joiners as 7443.
- Applies to: design, build, review
- Source: features/mac-hub-pairing (2026-12-19)
## Clamp ACs reach the clamp; mutation notes name each guard 
- An AC that tests a page-size clamp names a page sequence that actually reaches it (with 1200 records, page 500 then 5000 never hits the 1000 clamp: pull 5000 from 0). A mutation check recorded in `checks.md` or the notes names each guard removed separately ("fails without cap A; fails without cap B"), so a redundant guard isn't recorded as tested.
- Why: sync-service AC-6 was amended at build after the test writer found the clamp unreachable; round 2 TEST-1 found the Pair wire cap untested on its own although the notes said "fails without either cap".
- Applies to: spec, build, review
- Source: features/sync-service (2026-12-19)
## Vitest fake cores: catch up before a later event; order races with deferreds 
- The fake cores in `ui/src/lib/stores/tasks.test.ts` never stream this client's own commands, while the store's revision advances only on stream events: a test that pushes a later event (sync or another client) first pushes a catch-up event (the core's state at its revision), or the revision jump discards confirmed answers. To test a race between an answer and an event, compute the answer before the event and deliver it after (deferreds in the handler), use `setCollapsed` (never in the undo mirror, same serial queue) as a marker that the queue drained, and check the test fails with the fix disabled.
- Why: device-undo's first AC-12 tests passed for the wrong reason (discarded answers), and the in-flight redo test passed without its fix until the ordering and marker were added; it then also showed the design's guard couldn't work.
- Applies to: build, review
- Source: features/device-undo (2026-12-19)
## Observability lines are traced like ACs; contracts checked in a scratch worktree 
- Every log line a spec's Observability section lists (start/stop, first error, **recovery**, **stopped**) is traced to a logger call in build and review, like an AC: no acceptance test exercises them. When build slices land while the test writer works, "compile and fail against the contracts" is checked in a scratch `git worktree add --detach <contracts-sha>` with the test folder copied in, and the branch-head run shows which ACs are already green.
- Why: sync-client r1 SPEC-2 (major): "sync recovered" and "sync stopped" were missing; the test writer's run overlapped slices 1–5a.
- Applies to: spec, build, review
- Source: features/sync-client (2026-12-19)
## Replicated merge rules are deterministic, closed, and never defeat a command's own write 
- A clamp or bound in a replicated merge is a pure function of the write (every replica decides alike) or applies only to the local clock; clamping a stored stamp to the receiver's own `now` diverges replicas. One validity predicate covers received **and** issued values, with a round-trip test (the value issued above the highest accepted one passes the peers' check, or the write is refused). Then list every path that writes registers the user didn't target (override flushes, generation, follow-up writes): a refusal or a normalization reaches each of them. Normalization overrides must never make a command's accepted write ineffective (a greedy-by-stamp rule judges the newest write last).
- Why: apply-remote's spec found sync-store's `HLC.Receive` clamp diverging replicas; design critique ARCH-1 found an override out-ranking the user's own nesting; review took 3 rounds on the stamp bound (r1 int64 wrap, r2 the bound itself, r3 the flush reaching a frozen register).
- Applies to: spec, design, review
- Source: features/apply-remote (2026-12-19)
## A revive lists every check that treats brought-back rows specially 
- When a design brings a soft-deleted row back under the same ID, list every invariant check that treats "brought back" rows specially (`checkCycles` re-checks a revived task's stored links, `checkTree`, reminders kept for deleted tasks) and decide for each whether the revive may fail the command or resurrect hidden state. Links and reminders kept for undo come back with the row.
- Why: occurrence-ids revived a deleted successor; review r1 PRAC-1 found its stored Blocks links (added by another client) can close a cycle and fail the completion, which the spec said always succeeds. Deferred to feature 3.
- Applies to: design, review
- Source: features/occurrence-ids (2026-12-19)
## "Nothing recorded" asserts first prove the fixture was recorded; store rollback via a trigger 
- An assertion that something stays empty (a no-op write records nothing, a rejected write leaves no trace) first asserts the fixture's own changes *were* recorded; otherwise it passes against a stub that records nothing. To prove a store transaction rolls back everything it wrote, fail its **last** statement with a test-only SQLite `BEFORE UPDATE … RAISE(ABORT)` trigger (check the statement is a real UPDATE: `INSERT OR REPLACE` doesn't fire UPDATE triggers), then assert rows and in-memory state are unchanged.
- Why: sync-store's AC-4 and AC-18 acceptance tests passed against the slice-0 stub until the test writer added the guard; review r1 TEST-1 found the store failure test only failed before anything was recorded.
- Applies to: build, review
- Source: features/sync-store (2026-12-19)
## A build deviation from a mechanism an ADR states updates the ADR in the same slice 
- When a slice deviates from the design in a way that changes what a committed ADR (or the design text it came from) says happens, the same slice rewrites those ADR sentences, not only `docs/architecture.md` and `implementation-notes.md`.
- Why: sync-store slice 3 replaced the in-memory mutation fold with before/after reads; architecture.md and the notes were updated, ADR 0032 wasn't, and review r1 raised it (ARCH-1).
- Applies to: build, review
- Source: features/sync-store (2026-12-19)
## Test an OS-call adapter under its caller's deadline; untrusted discovery is capped and stops on a match 
- An adapter wrapping a synchronous OS call (an mDNS browse, a resolve) is tested under the deadline its real caller passes, not `context.Background()`: a browse that always waits its full timeout and then checks `ctx.Err()` returns nothing when the caller's deadline equals that timeout. Budget the deadline (browse for part, resolve with the rest).
- Discovery keyed on a public value (a fingerprint in an mDNS TXT record) is untrusted input: cap and time-box the candidates it adds to a connection try list as a whole, keep the pin/auth check on every candidate, and an early stop waits for the first *matching* answer, not any answer (one unrelated or spoofed advert otherwise cuts the search short).
- Why: dayplan mac-hub-pairing review r1 blocking PRAC-1 (the client's rediscovery found nothing in the real app; a fake bus hid it) and SEC-1; r2 SEC-1/PRAC-1 (early stop on a non-matching batch, deferred).
- Stacks: go, any
- Applies to: design, build, review
- Source: dayplan/features/mac-hub-pairing (2026-12-19)
## A client mirror allowed to diverge must say what the user sees next
- When a spec lets an optimistic client mirror drop (or keep) more than the authority, it states what the user sees on the next action: a mirror that dropped more doesn't predict "nothing", it predicts the next older step, so the user sees a wrong-step flash and the stacks stay misaligned until a new step clears redo. Decide it at spec time (accept, send the authority's dropped refs, or resync on a mismatched answer).
- Why: dayplan device-undo review r1 PRAC-1 (deferred): sync events list every visibly changed task, the core drops by stored entity kind, so the UI mirror over-drops on reminder/link changes.
- Stacks: any
- Applies to: spec, design, review
- Source: dayplan/features/device-undo (2026-12-19)
## Cap unauthenticated Connect procedures on the decoded size, not only the wire 
- An `http.MaxBytesReader` in front of a Connect/gRPC handler bounds only the compressed body: connect-go accepts gzip by default and limits the decoded size only by `WithReadMaxBytes`, so a 4 KiB gzip body inflates to MiB before it is refused. Serve the unauthenticated procedure from a second handler (same implementation) built with its own `WithReadMaxBytes`, routed by its exact path in the auth wrapper; keep the wire cap too (connect streams an over-limit gzip body to the end to report its size, so the wire cap bounds CPU); list RESOURCE_EXHAUSTED in its documented errors; test plain and gzip bodies on both sides of the cap, each test failing with its own cap removed.
- Why: dayplan sync-service review r1 TEST-1/SEC-1/API-1 (Pair, the only unauthenticated RPC); fixed and confirmed in r2.
- Stacks: go, protobuf
- Applies to: design, build, review
- Source: dayplan/features/sync-service (2026-12-19)
## Validate untrusted logical-clock stamps at the boundary, and refuse issuing at the limit
- Check a received hybrid-logical-clock stamp's wall time and counter, not only its replica: a "+1 above the stored stamp" carry into a wider field overflows at that field's limit, and a MaxInt sentinel can tie a planted value. No finite bound is closed under +1, so share one validity rule between received and issued stamps and refuse a local write whose stamp would break it, rather than issue one peers reject (which silently splits the register).
- Why: dayplan apply-remote review r1 (int64 wrap from a planted `MaxInt64` stamp), r2 (a stamp exactly at the new bound), r3 (bulk writes reaching the frozen register).
- Stacks: any
- Applies to: design, review
- Source: dayplan/features/apply-remote (2026-12-19)
## Azure custom roles: no condition on a built-in role, and one role name per scope 
- An ABAC delegation condition narrows only the roleAssignments actions; every other action of a built-in role stays unconditioned (Role Based Access Control Administrator also carries `*/read` and `Microsoft.Support/*`). Grant a custom role holding exactly the conditioned actions. Custom role display names are unique per Entra tenant, so a fixed-name role assignable at one subscription breaks the customer's second subscription: name custom roles per scope (or manage AssignableScopes tenant-wide) and say which in the design.
- Why: patch-service azure-aks-discovery r1 SEC-1 (install tier was Reader-wide), r2 PRAC-1 (second subscription's setup collided).
- Stacks: azure, terraform, any
- Applies to: design, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## Hand-written adapters to third-party APIs: every documented status, faithful fakes 
- Handle every documented success code (an upsert of an existing object may answer 204 with no body, whatever `Prefer` asks) and model "already exists" in the fake, not only "created". A probe that turns "no useful answer" into "not found" must whitelist the statuses that mean absence (404, a challenge naming nothing); throttling and outages are ours, or they become INVALID_ARGUMENT that clients never retry.
- Why: patch-service azure-aks-discovery r1 PRAC-1 (Graph upsert 204 would fail every second connect), API-1 (ARM 429/5xx reported as "subscription not found").
- Stacks: any
- Applies to: design, build, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## Review customer-run setup against every multi-account case; copied constructs inherit defects 
- Scripts and Terraform the customer runs are never exercised by fakes: walk them through each multi-account case the spec lists (second account, same tenant/org, reconnect), not only the first connect. A fix that adds a second instance of an existing construct copies its latent defects, so re-check the original's assumptions in the same pass.
- Why: patch-service azure-aks-discovery r2 PRAC-1 (the discovery role's fixed name had been wrong since round 1; the new install role copied it).
- Stacks: any
- Applies to: design, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## A UI list that gates other controls needs its own error state 
- When a fetched list decides what is enabled (available providers, permissions), a failed read must show as a failure with a retry, never as "none offered"; label items unavailable only once the answer has arrived.
- Why: patch-service azure-aks-discovery r1 UX-1/UI-1 (a 5xx rendered every cloud "Not available").
- Stacks: typescript, any
- Applies to: design, build, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)

## Risk triggers

- api: API contract files: api/dayplan/v1/planner.proto, api/gen/openapi/dayplan.v1.openapi.yaml
- security: added code uses passw
