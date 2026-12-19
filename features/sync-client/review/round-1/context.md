# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-sync-client`
- Diff range for this round: `66ebdd19b832cc719682e57a1e1e0621027859b9..483fb8f9dcbb3cb8475db6d6076bff63cff90102`
- Full feature range: `66ebdd19b832cc719682e57a1e1e0621027859b9..483fb8f9dcbb3cb8475db6d6076bff63cff90102`
- Diff: `/Users/nacx/src/dayplan/.factory/features/sync-client/review/round-1/diff.patch` · 68 files, +7145 −681 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/sync-client/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- 483fb8f docs(sync-client): ADR 0035 and the architecture
- 2460717 fix(sync-client): size the value caps so every valid write syncs
- f266aab fix(sync-client): one backoff, and no cursor reset from stale Watch heads
- 50940ab test(sync-client): acceptance tests
- 250307b feat(sync-client): wire the sync client into the app
- ed3b82e feat(sync-client): failures: watchdog and refused records
- a9caba8 feat(sync-client): continuous sync
- 689183e feat(sync-client): worker limits for large values
- dfe43b4 feat(sync-client): pull and apply
- cdf02ce feat(sync-client): push
- 536d0b5 feat(sync-client): dayplan sync commands
- c67ebe8 feat(sync-client): store sync state
- 897447c test(sync-client): harness for real sync-client tests
- 06076a2 refactor(sync-client): extract the random-history driver into the harness
- e54f107 refactor(sync-client): extract the pinned client and bearer interceptor
- 9d3eabb feat(sync-client): contracts

## Changed files

| status | file | lines |
|---|---|---|
| M | `.golangci.yml` | +19 −2 |
| M | `api/dayplan/sync/v1/sync.proto` | +8 −5 |
| M | `api/gen/dayplan/sync/v1/sync.pb.go` | +6 −4 (generated) |
| M | `api/gen/dayplan/sync/v1/syncv1connect/sync.connect.go` | +4 −2 |
| M | `api/gen/openapi/dayplan.sync.v1.openapi.yaml` | +13 −6 |
| M | `docs/adr/0003-headless-core-and-seams.md` | +1 −1 |
| M | `docs/adr/0033-remote-merge-and-effective-state.md` | +2 −1 |
| M | `docs/adr/0034-sync-worker.md` | +2 −1 |
| A | `docs/adr/0035-sync-client.md` | +95 −0 |
| M | `docs/architecture.md` | +11 −0 |
| M | `go.mod` | +3 −1 |
| M | `go.sum` | +4 −0 (generated) |
| A | `internal/adapter/syncclient/backoff.go` | +45 −0 |
| A | `internal/adapter/syncclient/client.go` | +313 −0 |
| A | `internal/adapter/syncclient/client_test.go` | +140 −0 |
| A | `internal/adapter/syncclient/codec.go` | +71 −0 |
| A | `internal/adapter/syncclient/command.go` | +398 −0 |
| A | `internal/adapter/syncclient/command_test.go` | +192 −0 |
| A | `internal/adapter/syncclient/doc.go` | +24 −0 |
| A | `internal/adapter/syncclient/failure_test.go` | +149 −0 |
| A | `internal/adapter/syncclient/fakes_test.go` | +273 −0 |
| A | `internal/adapter/syncclient/loop.go` | +291 −0 |
| A | `internal/adapter/syncclient/pull.go` | +97 −0 |
| A | `internal/adapter/syncclient/pull_test.go` | +184 −0 |
| A | `internal/adapter/syncclient/push.go` | +142 −0 |
| A | `internal/adapter/syncclient/push_test.go` | +208 −0 |
| A | `internal/adapter/syncclient/session.go` | +152 −0 |
| A | `internal/adapter/syncclient/transport.go` | +105 −0 |
| A | `internal/adapter/syncclient/transport_test.go` | +134 −0 |
| M | `internal/core/remote.go` | +11 −0 |
| M | `internal/core/remote_test.go` | +20 −0 |
| A | `internal/core/syncstate.go` | +53 −0 |
| M | `internal/domain/groups.go` | +5 −3 |
| M | `internal/domain/groups_test.go` | +23 −0 |
| M | `internal/sqlitedb/sqlitedb.go` | +12 −0 |
| M | `internal/sqlitedb/sqlitedb_test.go` | +30 −0 |
| M | `internal/store/sqlite/merge.go` | +51 −43 |
| A | `internal/store/sqlite/migrations/0009_sync_client.sql` | +34 −0 |
| M | `internal/store/sqlite/store.go` | +4 −2 |
| A | `internal/store/sqlite/syncstate.go` | +170 −0 |
| A | `internal/store/sqlite/syncstate_test.go` | +247 −0 |
| M | `internal/syncworker/limits_test.go` | +12 −0 |
| M | `internal/syncworker/records.go` | +8 −1 |
| M | `internal/syncworker/records_test.go` | +46 −0 |
| M | `internal/syncworker/worker.go` | +7 −2 |
| M | `main.go` | +10 −0 |
| A | `synccmd.go` | +51 −0 |
| A | `synccmd_test.go` | +35 −0 |
| M | `test/acceptance/apply-remote/convergence_test.go` | +28 −535 |
| M | `test/acceptance/apply-remote/helpers_test.go` | +5 −19 |
| M | `test/acceptance/apply-remote/materialise_test.go` | +1 −1 |
| M | `test/acceptance/apply-remote/merge_test.go` | +3 −3 |
| A | `test/acceptance/harness/desktop.go` | +153 −0 |
| M | `test/acceptance/harness/harness.go` | +3 −0 |
| A | `test/acceptance/harness/history.go` | +568 −0 |
| A | `test/acceptance/harness/proxy.go` | +151 −0 |
| A | `test/acceptance/harness/proxy_test.go` | +75 −0 |
| M | `test/acceptance/harness/sync.go` | +40 −47 |
| A | `test/acceptance/sync-client/README.md` | +64 −0 |
| A | `test/acceptance/sync-client/commands_test.go` | +384 −0 |
| A | `test/acceptance/sync-client/convergence_test.go` | +285 −0 |
| A | `test/acceptance/sync-client/doc.go` | +23 −0 |
| A | `test/acceptance/sync-client/endtoend_test.go` | +128 −0 |
| A | `test/acceptance/sync-client/helpers_test.go` | +821 −0 |
| A | `test/acceptance/sync-client/lifecycle_test.go` | +279 −0 |
| A | `test/acceptance/sync-client/mechanics_test.go` | +223 −0 |
| M | `test/acceptance/sync-service/README.md` | +2 −2 |
| M | `test/acceptance/sync-service/records_test.go` | +4 −4 |

## Related code (references a changed file's name; not in the diff)

- `Makefile` (mentions `sync`)
- `api/dayplan/v1/planner.proto` (mentions `sync`)
- `api/gen/openapi/dayplan.v1.openapi.yaml` (mentions `sync`)
- `cmd/dayplan-sync/main.go` (mentions `sync`)
- `cmd/dayplan-sync/main_test.go` (mentions `sync`)
- `CONTRIBUTING.md` (mentions `dayplan`)
- `README.md` (mentions `dayplan`)
- `api/buf.yaml` (mentions `dayplan`)
- `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` (mentions `dayplan`)
- `docs/adr/0028-android-shell.md` (mentions `0003-headless-core-and-seams`)
- `internal/core/core.go` (mentions `0003-headless-core-and-seams`)
- `test/e2e/README.md` (mentions `0003-headless-core-and-seams`)
- `docs/adr/0009-in-memory-graph-write-through.md` (mentions `0033-remote-merge-and-effective-state`)
- `docs/adr/0018-task-links.md` (mentions `0033-remote-merge-and-effective-state`)
- `docs/adr/0019-subtasks.md` (mentions `0033-remote-merge-and-effective-state`)
- `docs/adr/0022-recurring-series.md` (mentions `0033-remote-merge-and-effective-state`)
- `docs/adr/0029-sync-model.md` (mentions `0033-remote-merge-and-effective-state`)
- `docs/adr/0032-sync-store-records.md` (mentions `0033-remote-merge-and-effective-state`)
- `internal/core/effective.go` (mentions `0033-remote-merge-and-effective-state`)
- `internal/core/series.go` (mentions `0033-remote-merge-and-effective-state`)
- `internal/core/tree.go` (mentions `0033-remote-merge-and-effective-state`)
- `docs/adr/0011-api-pagination-and-intent-rpcs.md` (mentions `0034-sync-worker`)
- `internal/syncworker/doc.go` (mentions `0034-sync-worker`)
- `docs/adr/0015-completion-keeps-day.md` (mentions `architecture`)
- `docs/adr/0020-calendar-views.md` (mentions `architecture`)
- `docs/tenets.md` (mentions `architecture`)
- `docs/adr/0030-sync-transport-and-pairing.md` (mentions `backoff`)
- `internal/adapter/notify/notify.go` (mentions `backoff`)
- `ui/src/lib/stores/tasks.svelte.ts` (mentions `backoff`)
- `docs/adr/0005-commands-and-undo.md` (mentions `command`)
- `docs/adr/0013-undo-steps.md` (mentions `command`)
- `docs/adr/0014-optimistic-overlay-client-ids.md` (mentions `command`)
- `internal/core/wait.go` (mentions `loop`)
- `.github/workflows/ci.yml` (mentions `push`)
- `internal/adapter/connectapi/server.go` (mentions `transport`)
- `docs/adr/0017-explicit-neighbour-moves.md` (mentions `groups`)
- `internal/store/sqlite/store_test.go` (mentions `sqlitedb`)
- `internal/syncworker/devices.go` (mentions `sqlitedb`)
- `docs/adr/0025-status-notes-and-reopen-restore.md` (mentions `merge`)
- `docs/adr/0002-local-sqlite-store.md` (mentions `store`)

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
## Negative tests reach the mechanism; e2e locators and clicks measure what settles 
- When something can be hidden for two separate reasons (a prop that turns it off, a measured fit), each reason gets its own negative test. A test that relies on a layout condition ("the area is shorter than the hint") measures and asserts it first, and a mutation run (remove the mechanism, the test must fail) shows it reaches it.
- e2e pitfalls for the test writer: Playwright `filter({ has })` is queried inside each match, so its inner locator is rooted at the page, never at the outer scope (it never matches otherwise); a click point is measured after `settled(page)` when a day change slides the page in; in the week, a click on an unfocused column focuses and widens it, so pixel-alignment checks focus the column first.
- Why: list-inline-add's only major review finding was a "too short" case covered only through the "+N more" prop (r1 TEST-1); the build fixed three acceptance-test bugs (a scope-rooted `has`, a click measured mid-slide, the week column widening on click).
- Applies to: design, build, review
- Source: features/list-inline-add (2026-12-15)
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

- api: API contract files: api/dayplan/sync/v1/sync.proto, api/gen/openapi/dayplan.sync.v1.openapi.yaml
- security: security-sensitive paths: internal/adapter/syncclient/session.go; dependency changes: go.mod; added code uses bearer, chmod, crypto, exec.command, filepath.join, insecureskipverify
- ux: added code prints output, defines flags or returns user-facing errors
