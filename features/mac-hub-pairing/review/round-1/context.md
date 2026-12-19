# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing`
- Diff range for this round: `0a537bd62a6850b40fcc1807eb4e04ecd92d813b..4bf79fa60046e31bd73979771b220b1eedab1df8`
- Full feature range: `0a537bd62a6850b40fcc1807eb4e04ecd92d813b..4bf79fa60046e31bd73979771b220b1eedab1df8`
- Diff: `/Users/nacx/src/dayplan/.factory/features/mac-hub-pairing/review/round-1/diff.patch` · 99 files, +14053 −129 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/mac-hub-pairing/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- 4bf79fa docs(mac-hub-pairing): ADR 0036, architecture and the sync panel
- 682fdbd feat(mac-hub-pairing): sync panel
- cbacaad feat(mac-hub-pairing): local network and Bonjour plist keys
- eafb7d7 feat(mac-hub-pairing): discovery in the sync client and the join hint
- 18c0a32 feat(mac-hub-pairing): devices and hub settings
- d6c814e feat(mac-hub-pairing): pairing links and join
- 206939e feat(mac-hub-pairing): become the hub, sync status and hub lifetime
- b4a7238 feat(mac-hub-pairing): hub host
- ed30189 test(mac-hub-pairing): acceptance tests
- 55ee3ca feat(mac-hub-pairing): store the hub state and the sync key
- 39fba9f feat(mac-hub-pairing): worker ID, last seen and setup link
- 7643913 feat(mac-hub-pairing): mDNS adapter on macOS
- c34cd24 feat(mac-hub-pairing): pairing link codec and addresses
- e4ca43a refactor(mac-hub-pairing): extract Worker.NewServer
- bdbe535 refactor(mac-hub-pairing): extract syncclient.Pair
- 38f7d3c feat(mac-hub-pairing): contracts

## Changed files

| status | file | lines |
|---|---|---|
| M | `.golangci.yml` | +42 −0 |
| M | `Makefile` | +8 −0 |
| A | `api/dayplan/v1/sync_control.proto` | +426 −0 |
| A | `api/gen/dayplan/v1/dayplanv1connect/sync_control.connect.go` | +599 −0 |
| A | `api/gen/dayplan/v1/sync_control.pb.go` | +1959 −0 (generated) |
| M | `api/gen/openapi/dayplan.v1.openapi.yaml` | +771 −0 |
| M | `build/darwin/Info.dev.plist` | +6 −0 |
| M | `build/darwin/Info.plist` | +6 −0 |
| M | `cmd/dayplan-sync/main.go` | +86 −25 |
| M | `docs/adr/0027-theme-choice.md` | +2 −1 |
| M | `docs/adr/0030-sync-transport-and-pairing.md` | +2 −1 |
| M | `docs/adr/0034-sync-worker.md` | +2 −1 |
| M | `docs/adr/0035-sync-client.md` | +3 −1 |
| A | `docs/adr/0036-hub-mode-and-sync-control.md` | +89 −0 |
| M | `docs/architecture.md` | +12 −4 |
| M | `docs/design.md` | +25 −0 |
| A | `internal/adapter/mdns/mdns.go` | +147 −0 |
| A | `internal/adapter/mdns/mdns_darwin.go` | +376 −0 |
| A | `internal/adapter/mdns/mdns_darwin_test.go` | +90 −0 |
| A | `internal/adapter/mdns/mdns_other.go` | +51 −0 |
| A | `internal/adapter/mdns/mdns_test.go` | +76 −0 |
| M | `internal/adapter/syncclient/client.go` | +12 −2 |
| M | `internal/adapter/syncclient/command.go` | +5 −7 |
| M | `internal/adapter/syncclient/command_test.go` | +8 −0 |
| A | `internal/adapter/syncclient/discovery.go` | +33 −0 |
| M | `internal/adapter/syncclient/loop.go` | +19 −3 |
| A | `internal/adapter/syncclient/pairing.go` | +143 −0 |
| M | `internal/adapter/syncclient/push_test.go` | +4 −4 |
| M | `internal/adapter/syncclient/session.go` | +63 −26 |
| A | `internal/adapter/syncctl/controller.go` | +169 −0 |
| A | `internal/adapter/syncctl/discovery.go` | +69 −0 |
| A | `internal/adapter/syncctl/discovery_test.go` | +72 −0 |
| A | `internal/adapter/syncctl/doc.go` | +20 −0 |
| A | `internal/adapter/syncctl/fakes_test.go` | +267 −0 |
| A | `internal/adapter/syncctl/handler.go` | +295 −0 |
| A | `internal/adapter/syncctl/hub.go` | +183 −0 |
| A | `internal/adapter/syncctl/hub_test.go` | +202 −0 |
| A | `internal/adapter/syncctl/pairing.go` | +160 −0 |
| A | `internal/adapter/syncctl/pairing_test.go` | +172 −0 |
| A | `internal/adapter/syncctl/ports.go` | +104 −0 |
| A | `internal/adapter/syncctl/settings.go` | +242 −0 |
| A | `internal/adapter/syncctl/settings_test.go` | +157 −0 |
| A | `internal/adapter/syncctl/status.go` | +175 −0 |
| M | `internal/core/syncstate.go` | +34 −0 |
| A | `internal/store/sqlite/hub_test.go` | +253 −0 |
| A | `internal/store/sqlite/migrations/0010_sync_hub.sql` | +32 −0 |
| M | `internal/store/sqlite/syncstate.go` | +212 −32 |
| M | `internal/store/sqlite/syncstate_test.go` | +9 −2 |
| A | `internal/synchub/hub.go` | +296 −0 |
| A | `internal/synchub/hub_test.go` | +290 −0 |
| A | `internal/synclink/addresses.go` | +184 −0 |
| A | `internal/synclink/addresses_test.go` | +139 −0 |
| A | `internal/synclink/link.go` | +262 −0 |
| A | `internal/synclink/link_test.go` | +145 −0 |
| M | `internal/syncworker/devices.go` | +33 −4 |
| M | `internal/syncworker/handler.go` | +2 −0 |
| M | `internal/syncworker/handler_test.go` | +16 −0 |
| A | `internal/syncworker/lastseen_test.go` | +144 −0 |
| A | `internal/syncworker/migrations/0002_last_seen.sql` | +26 −0 |
| M | `internal/syncworker/worker.go` | +43 −3 |
| M | `main.go` | +34 −2 |
| A | `syncwiring.go` | +62 −0 |
| A | `test/acceptance/harness/mac.go` | +140 −0 |
| A | `test/acceptance/mac-hub-pairing/README.md` | +72 −0 |
| A | `test/acceptance/mac-hub-pairing/devices_test.go` | +166 −0 |
| A | `test/acceptance/mac-hub-pairing/discovery_test.go` | +243 −0 |
| A | `test/acceptance/mac-hub-pairing/doc.go` | +24 −0 |
| A | `test/acceptance/mac-hub-pairing/helpers_test.go` | +727 −0 |
| A | `test/acceptance/mac-hub-pairing/hub_test.go` | +237 −0 |
| A | `test/acceptance/mac-hub-pairing/join_test.go` | +236 −0 |
| A | `test/acceptance/mac-hub-pairing/links_test.go` | +190 −0 |
| A | `test/acceptance/mac-hub-pairing/settings_test.go` | +309 −0 |
| A | `test/acceptance/mac-hub-pairing/standalone_test.go` | +87 −0 |
| A | `test/acceptance/mac-hub-pairing/status_test.go` | +138 −0 |
| M | `test/acceptance/sync-service/cli_test.go` | +13 −6 |
| M | `test/e2e/server/server.go` | +79 −4 |
| A | `test/e2e/server/sync.go` | +203 −0 |
| A | `test/e2e/sync-panel.spec.ts` | +229 −0 |
| A | `test/syncfake/syncfake.go` | +177 −0 |
| M | `ui/package-lock.json` | +16 −1 (generated) |
| M | `ui/package.json` | +3 −1 |
| M | `ui/src/App.svelte` | +21 −0 |
| A | `ui/src/gen/dayplan/v1/sync_control_pb.ts` | +1080 −0 |
| A | `ui/src/lib/api/sync.ts` | +28 −0 |
| A | `ui/src/lib/components/DevicesList.svelte` | +161 −0 |
| A | `ui/src/lib/components/HubSettings.svelte` | +312 −0 |
| A | `ui/src/lib/components/InlineConfirm.svelte` | +137 −0 |
| A | `ui/src/lib/components/JoinForm.svelte` | +175 −0 |
| A | `ui/src/lib/components/PairView.svelte` | +224 −0 |
| A | `ui/src/lib/components/SyncMenu.svelte` | +406 −0 |
| A | `ui/src/lib/components/SyncMenu.test.ts` | +115 −0 |
| A | `ui/src/lib/qr.test.ts` | +52 −0 |
| A | `ui/src/lib/qr.ts` | +39 −0 |
| A | `ui/src/lib/sync.svelte.ts` | +153 −0 |
| A | `ui/src/lib/sync.test.ts` | +124 −0 |
| A | `ui/src/lib/sync.ts` | +113 −0 |
| M | `ui/src/lib/time.test.ts` | +14 −0 |
| M | `ui/src/lib/time.ts` | +14 −0 |
| M | `ui/src/styles/tokens.css` | +3 −0 |

## Related code (references a changed file's name; not in the diff)

- `docs/adr/0012-go-tool-modules.md` (mentions `Makefile`)
- `CONTRIBUTING.md` (mentions `dayplan`)
- `README.md` (mentions `dayplan`)
- `api/buf.yaml` (mentions `dayplan`)
- `api/dayplan/sync/v1/sync.proto` (mentions `dayplan`)
- `api/dayplan/v1/planner.proto` (mentions `dayplan`)
- `api/gen/dayplan/sync/v1/syncv1connect/sync.connect.go` (mentions `dayplan`)
- `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` (mentions `dayplan`)
- `build/config.yml` (mentions `Info`)
- `docs/adr/0016-pending-count-and-background-lifetime.md` (mentions `Info`)
- `internal/adapter/apphttp/apphttp.go` (mentions `Info`)
- `internal/adapter/dockbadge/dockbadge.go` (mentions `Info`)
- `docs/adr/0024-reminders-and-notifications.md` (mentions `0027-theme-choice`)
- `docs/adr/0026-shortcut-help-popover.md` (mentions `0027-theme-choice`)
- `internal/adapter/syncclient/transport.go` (mentions `0030-sync-transport-and-pairing`)
- `internal/syncworker/doc.go` (mentions `0030-sync-transport-and-pairing`)
- `docs/adr/0011-api-pagination-and-intent-rpcs.md` (mentions `0034-sync-worker`)
- `internal/sqlitedb/sqlitedb.go` (mentions `0034-sync-worker`)
- `docs/adr/0003-headless-core-and-seams.md` (mentions `0035-sync-client`)
- `docs/adr/0033-remote-merge-and-effective-state.md` (mentions `0035-sync-client`)
- `internal/adapter/syncclient/doc.go` (mentions `0035-sync-client`)
- `internal/core/remote.go` (mentions `0035-sync-client`)
- `synccmd.go` (mentions `0035-sync-client`)
- `docs/adr/0015-completion-keeps-day.md` (mentions `architecture`)
- `docs/adr/0020-calendar-views.md` (mentions `architecture`)
- `docs/tenets.md` (mentions `architecture`)
- `docs/adr/0007-pragmatic-dnd.md` (mentions `design`)
- `internal/core/tree_test.go` (mentions `design`)
- `test/acceptance/blocker-reason/README.md` (mentions `design`)
- `test/acceptance/markdown-notes/README.md` (mentions `design`)
- `test/acceptance/sync-store/README.md` (mentions `design`)
- `test/acceptance/sync-store/helpers_test.go` (mentions `design`)
- `docs/adr/0005-commands-and-undo.md` (mentions `command`)
- `docs/adr/0009-in-memory-graph-write-through.md` (mentions `command`)
- `docs/adr/0013-undo-steps.md` (mentions `command`)
- `docs/adr/0014-optimistic-overlay-client-ids.md` (mentions `command`)
- `ui/src/gen/google/api/http_pb.ts` (mentions `discovery`)
- `internal/adapter/notify/notify.go` (mentions `loop`)
- `internal/adapter/syncclient/client_test.go` (mentions `loop`)
- `internal/core/wait.go` (mentions `loop`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

## Clamp ACs reach the clamp; mutation notes name each guard 
- An AC that tests a page-size clamp names a page sequence that actually reaches it (with 1200 records, page 500 then 5000 never hits the 1000 clamp: pull 5000 from 0). A mutation check recorded in `checks.md` or the notes names each guard removed separately ("fails without cap A; fails without cap B"), so a redundant guard isn't recorded as tested.
- Why: sync-service AC-6 was amended at build after the test writer found the clamp unreachable; round 2 TEST-1 found the Pair wire cap untested on its own although the notes said "fails without either cap".
- Applies to: spec, build, review
- Source: features/sync-service (2026-12-19)
- An AC that names undo steps uses the step contents from the code: `Nest` holds only the nested task, a completion cascade holds the parent and its subtasks, a link step holds only the pair, a reminder step only the reminder. An AC that undoes a kept step after a remote merge checks that the undo is still valid in the merged state: steps hold whole values, so the old parent/day is re-applied and command validation can refuse it; of two conflicting nestings the **newer** is the one ignored (apply-remote AC-19).
- Why: device-undo's AC-4 assumed a nest step held the parent too, and AC-7's nesting scenario neither normalized the task nor undid cleanly (FAILED_PRECONDITION); both were amended at build after the test writer and slice 1 hit them.
- Applies to: spec, design
- Source: features/device-undo (2026-12-19)
## Vitest fake cores: catch up before a later event; order races with deferreds 
- The fake cores in `ui/src/lib/stores/tasks.test.ts` never stream this client's own commands, while the store's revision advances only on stream events: a test that pushes a later event (sync or another client) first pushes a catch-up event (the core's state at its revision), or the revision jump discards confirmed answers. To test a race between an answer and an event, compute the answer before the event and deliver it after (deferreds in the handler), use `setCollapsed` (never in the undo mirror, same serial queue) as a marker that the queue drained, and check the test fails with the fix disabled.
- Why: device-undo's first AC-12 tests passed for the wrong reason (discarded answers), and the in-flight redo test passed without its fix until the ordering and marker were added; it then also showed the design's guard couldn't work.
- Applies to: build, review
- Source: features/device-undo (2026-12-19)
## <short rule>
- Why: <what went wrong / right>
- Applies to: <phase(s): spec|design|plan|build|review>
- Source: features/<slug> (<YYYY-MM-DD>)
-->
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
## Bound "start of the current run" lookups with an index, and plan-check the worst case 
- A SQL lookup that dates a run (the latest row NOT matching a predicate, scanned backwards with LIMIT 1) costs as much as the run is long when no index covers the predicate, and the longest runs are often the ones the feature exists to catch. Cover the predicate with a partial index and check the plan on the worst case (a long history with no breaking row), not a small fixture. A partial index serves only a query that repeats its predicate: comment the dependency at both sites.
- Why: patch-service sidecars-unobserved-alarm review r1 major (PRAC-1): an append-only, never-pruned table scanned every 5 minutes; fixed by a partial index (one probe, 0.08 ms over 35k flagged rows).
- Stacks: any (PostgreSQL)
- Applies to: design, review
- Source: patch-service/features/sidecars-unobserved-alarm (2026-12-13)
## Hand-edited generated files: validate path fields; render-and-compare skew is per value 
- Once a generated file becomes the hand-edited source of truth, every reader that turns its fields into paths validates them first (or renders first and bails out on failure), so a `..` name can't steer reads or deletions outside the tree.
- Render-and-compare checks with a template-skew downgrade decide per value whether skew may downgrade: values derived from the hand-edited input always fail; template literals follow the skew rule; renaming a literal other files depend on needs an input-version bump. Key the skew digest on everything that shapes the output (templates plus rendering code, or a manual render-version constant), not on the binary's version.
- Why: patch-service byor-onboarding-skill revision R review round 4 SEC-1 (a bad product name in hand-edited setup.yaml produced stale-dir items that could lead the coding agent to delete the customer's directories outside `.tetrate`), round 4 PRAC-1/PRAC-2 and round 5 PRAC-1 (skew hid the input-derived podNamespaces rule; the digest ignores the Go rendering code; the settings item's fixed template literals).
- Stacks: any, go
- Applies to: design, review
- Source: patch-service/features/byor-onboarding-skill (2026-12-07)

## Risk triggers

- api: API contract files: api/dayplan/v1/sync_control.proto, api/gen/openapi/dayplan.v1.openapi.yaml
- ui: frontend UI files: ui/src/App.svelte, ui/src/lib/components/DevicesList.svelte, ui/src/lib/components/HubSettings.svelte, ui/src/lib/components/InlineConfirm.svelte …
- ux: a user-facing surface (CLI or UI): cmd/dayplan-sync/main.go, ui/src/App.svelte, ui/src/lib/components/DevicesList.svelte, ui/src/lib/components/HubSettings.svelte …
- security: security-sensitive paths: internal/adapter/syncclient/session.go, ui/src/styles/tokens.css; dependency changes: ui/package.json; added code uses .exec(, .query(, bearer, crypto, exec.command, filepath.join
