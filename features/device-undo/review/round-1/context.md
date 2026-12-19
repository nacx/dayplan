# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-device-undo`
- Diff range for this round: `e775f1673bc12f319dfc28df023f6e1efa98c952..673f283decbdc1f795c693a735c0855ef93e7685`
- Full feature range: `e775f1673bc12f319dfc28df023f6e1efa98c952..673f283decbdc1f795c693a735c0855ef93e7685`
- Diff: `/Users/nacx/src/dayplan/.factory/features/device-undo/review/round-1/diff.patch` · 16 files, +1308 −11 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/device-undo/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- 673f283 feat(device-undo): UI mirror drops synced steps
- 9b75d1d feat(device-undo): core drop and ADR
- 85f8289 test(device-undo): acceptance tests
- 899be68 feat(device-undo): contracts

## Changed files

| status | file | lines |
|---|---|---|
| M | `api/dayplan/v1/planner.proto` | +1 −0 |
| M | `api/gen/dayplan/v1/planner.pb.go` | +1 −0 (generated) |
| M | `api/gen/openapi/dayplan.v1.openapi.yaml` | +3 −1 |
| M | `docs/adr/0013-undo-steps.md` | +18 −1 |
| M | `docs/adr/0029-sync-model.md` | +1 −0 |
| M | `internal/core/remote.go` | +5 −2 |
| M | `internal/core/undo.go` | +91 −0 |
| M | `internal/core/undo_test.go` | +170 −0 |
| A | `test/acceptance/device-undo/README.md` | +60 −0 |
| A | `test/acceptance/device-undo/doc.go` | +21 −0 |
| A | `test/acceptance/device-undo/drop_test.go` | +272 −0 |
| A | `test/acceptance/device-undo/helpers_test.go` | +292 −0 |
| A | `test/acceptance/device-undo/kinds_test.go` | +104 −0 |
| M | `ui/src/gen/dayplan/v1/planner_pb.ts` | +1 −0 |
| M | `ui/src/lib/stores/tasks.svelte.ts` | +69 −5 |
| M | `ui/src/lib/stores/tasks.test.ts` | +200 −2 |

## Related code (references a changed file's name; not in the diff)

- `README.md` (mentions `planner`)
- `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` (mentions `planner`)
- `build/config.yml` (mentions `planner`)
- `build/darwin/Info.dev.plist` (mentions `planner`)
- `build/darwin/Info.plist` (mentions `planner`)
- `docs/adr/0009-in-memory-graph-write-through.md` (mentions `planner`)
- `docs/adr/0023-markdown-notes-and-external-links.md` (mentions `planner`)
- `docs/adr/0024-reminders-and-notifications.md` (mentions `planner`)
- `docs/adr/0030-sync-transport-and-pairing.md` (mentions `planner`)
- `docs/architecture.md` (mentions `planner`)
- `docs/design.md` (mentions `planner`)
- `.golangci.yml` (mentions `dayplan`)
- `CONTRIBUTING.md` (mentions `dayplan`)
- `Makefile` (mentions `dayplan`)
- `api/buf.yaml` (mentions `dayplan`)
- `api/go.mod` (mentions `dayplan`)
- `docs/adr/0005-commands-and-undo.md` (mentions `0013-undo-steps`)
- `docs/adr/0018-task-links.md` (mentions `0013-undo-steps`)
- `docs/adr/0019-subtasks.md` (mentions `0013-undo-steps`)
- `docs/adr/0020-calendar-views.md` (mentions `0013-undo-steps`)
- `docs/adr/0022-recurring-series.md` (mentions `0013-undo-steps`)
- `docs/adr/0031-reminders-across-devices.md` (mentions `0029-sync-model`)
- `docs/adr/0032-sync-store-records.md` (mentions `0029-sync-model`)
- `docs/adr/0033-remote-merge-and-effective-state.md` (mentions `0029-sync-model`)
- `internal/core/core.go` (mentions `0029-sync-model`)
- `internal/core/planner.go` (mentions `0029-sync-model`)
- `docs/adr/0028-android-shell.md` (mentions `remote`)
- `internal/core/effective.go` (mentions `remote`)
- `docs/adr/0003-headless-core-and-seams.md` (mentions `undo`)
- `docs/adr/0011-api-pagination-and-intent-rpcs.md` (mentions `undo`)
- `docs/adr/0014-optimistic-overlay-client-ids.md` (mentions `undo`)
- `docs/adr/0017-explicit-neighbour-moves.md` (mentions `undo`)
- `test/acceptance/blocker-reason/README.md` (mentions `undo_test`)
- `test/acceptance/dependencies/README.md` (mentions `undo_test`)
- `test/acceptance/drag-reorder/README.md` (mentions `undo_test`)
- `test/acceptance/priority/README.md` (mentions `undo_test`)
- `test/acceptance/recurring-tasks/README.md` (mentions `undo_test`)
- `test/acceptance/reminders/README.md` (mentions `undo_test`)
- `test/acceptance/subtasks/README.md` (mentions `undo_test`)
- `test/acceptance/task-statuses/README.md` (mentions `undo_test`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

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
## A scratch checkout for e2e comparisons gets its own npm ci 
- To compare e2e runs against an earlier commit (or main) in a scratch `git worktree`, run `make test-e2e` there with its own dependencies; never symlink `ui/node_modules` or `test/e2e/node_modules` from the feature worktree. `make test-e2e` runs `npm ci`, which follows the link and empties the real worktree's folders (restore with `make ui-deps e2e-deps`). Remove the scratch worktree with `git worktree remove --force` when done.
- Why: shortcut-help's test writer emptied the feature worktree's node_modules this way; the build's later base comparison (main vs feature, perf and layout specs) used a plain scratch worktree and worked.
- Applies to: build, review
- Source: features/shortcut-help (2026-12-12)
## One e2e trigger per view call site, and required callback props 
- When the views wire a behaviour at separate call sites (TaskList `add`/`submitBelow`, CalendarGrid `add`/`submitLine`, a CommandBar callback passed by each view), the e2e map covers at least one trigger per view's call site, not one trigger overall. A callback prop that every caller must pass for a spec'd behaviour is required (`onclear: () => void`), never `cb?.()`, which turns a missing wiring into a silent no-op.
- Why: priority-filter's only major review findings in both rounds were this gap: the grid add paths in r1 (AC-12) and the grid's bar Esc in r2 (AC-13).
- Applies to: design, build, review
- Source: features/priority-filter (2026-12-06)
## Verify what a design leans on: named tests and in-flight branches 
- When a design or note says an existing test guards behaviour being moved or removed, grep for that test first. Before taking a "Do NOT imitate" duty or adding a cross-view recipe, check the in-flight branches the brain names (`branch: …`) and reuse or reconcile with their version.
- Why: link-ui removed a row guard on the strength of a notes-glyph blank-title test that didn't exist (r1 TEST-1); reminders had already done the same duty in another spelling, and task-statuses solved the trigger-toggle race differently (r1 ARCH-1/2).
- Applies to: design, review
- Source: features/link-ui (2026-12-06)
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
## Go: reading untrusted checkouts, MapFS fakes, stray binaries 
- Read an untrusted checkout through `os.OpenRoot(dir).FS()` plus a reader that stats before opening and accepts only regular files (opening a FIFO blocks), never `os.DirFS`, which follows symlinks out of the tree. Test fakes embedding `fstest.MapFS` that override `Open` must override `Stat` too (MapFS.Stat is promoted, so `fs.Stat` bypasses the fake). `go build ./pkg` from the repo root drops a binary in the cwd; compile-check with `go vet` or `go build -o /dev/null`.
- Why: patch-service byor-onboarding-skill review r1 SEC-1/PRAC-3 (`os.DirFS` over a customer repo), FX-2 (FIFO), slice 7 (`statFailFS`), a stray `eval` binary at the worktree root.
- Stacks: go
- Applies to: build, review
- Source: patch-service/features/byor-onboarding-skill (2026-12-07)

## Risk triggers

- api: API contract files: api/dayplan/v1/planner.proto, api/gen/openapi/dayplan.v1.openapi.yaml
