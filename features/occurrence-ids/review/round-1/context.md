# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-occurrence-ids`
- Diff range for this round: `acc27ee6fc1b6423160eed6f41b0ac0c94cd1786..e40ef31e7b9cb17b0cb0c71800dae7f555a61954`
- Full feature range: `acc27ee6fc1b6423160eed6f41b0ac0c94cd1786..e40ef31e7b9cb17b0cb0c71800dae7f555a61954`
- Diff: `/Users/nacx/src/dayplan/.factory/features/occurrence-ids/review/round-1/diff.patch` · 24 files, +1400 −69 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/occurrence-ids/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- e40ef31 docs(occurrence-ids): state the derivation in ADR 0022
- 336da63 docs(occurrence-ids): record derived occurrence IDs
- f954b15 test(occurrence-ids): acceptance tests
- d13d9c2 feat(occurrence-ids): revive a deleted generated occurrence
- a8acf39 feat(occurrence-ids): derive generated occurrence IDs
- dce80e0 feat(occurrence-ids): contracts

## Changed files

| status | file | lines |
|---|---|---|
| M | `docs/adr/0009-in-memory-graph-write-through.md` | +8 −1 |
| M | `docs/adr/0022-recurring-series.md` | +8 −1 |
| M | `docs/adr/0029-sync-model.md` | +18 −5 |
| M | `docs/architecture.md` | +10 −6 |
| M | `internal/adapter/connectapi/bench_test.go` | +8 −7 |
| M | `internal/core/core.go` | +3 −0 |
| M | `internal/core/planner.go` | +17 −4 |
| M | `internal/core/planner_test.go` | +20 −2 |
| M | `internal/core/series.go` | +38 −5 |
| M | `internal/core/series_test.go` | +201 −31 |
| M | `internal/core/tree.go` | +7 −4 |
| M | `internal/core/undo.go` | +7 −3 |
| A | `internal/domain/occurrence.go` | +72 −0 |
| A | `internal/domain/occurrence_test.go` | +77 −0 |
| M | `internal/store/sqlite/store.go` | +24 −0 |
| M | `internal/store/sqlite/store_test.go` | +24 −0 |
| A | `test/acceptance/occurrence-ids/README.md` | +42 −0 |
| A | `test/acceptance/occurrence-ids/doc.go` | +22 −0 |
| A | `test/acceptance/occurrence-ids/fallback_test.go` | +73 −0 |
| A | `test/acceptance/occurrence-ids/golden_test.go` | +81 −0 |
| A | `test/acceptance/occurrence-ids/helpers_test.go` | +227 −0 |
| A | `test/acceptance/occurrence-ids/lineage_test.go` | +165 −0 |
| A | `test/acceptance/occurrence-ids/replicas_test.go` | +146 −0 |
| A | `test/acceptance/occurrence-ids/upgrade_test.go` | +102 −0 |

## Related code (references a changed file's name; not in the diff)

- `docs/adr/0025-status-notes-and-reopen-restore.md` (mentions `0022-recurring-series`)
- `docs/design.md` (mentions `0022-recurring-series`)
- `docs/adr/0030-sync-transport-and-pairing.md` (mentions `0029-sync-model`)
- `docs/adr/0031-reminders-across-devices.md` (mentions `0029-sync-model`)
- `docs/adr/0032-sync-store-records.md` (mentions `0029-sync-model`)
- `.golangci.yml` (mentions `architecture`)
- `CONTRIBUTING.md` (mentions `architecture`)
- `docs/adr/0015-completion-keeps-day.md` (mentions `architecture`)
- `docs/adr/0020-calendar-views.md` (mentions `architecture`)
- `docs/tenets.md` (mentions `architecture`)
- `test/acceptance/drag-reorder/README.md` (mentions `bench_test`)
- `test/acceptance/sync-store/README.md` (mentions `bench_test`)
- `Makefile` (mentions `core`)
- `api/dayplan/v1/planner.proto` (mentions `core`)
- `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` (mentions `core`)
- `api/gen/openapi/dayplan.v1.openapi.yaml` (mentions `core`)
- `docs/adr/0001-wails-as-shell.md` (mentions `core`)
- `docs/adr/0002-local-sqlite-store.md` (mentions `core`)
- `docs/adr/0003-headless-core-and-seams.md` (mentions `core`)
- `docs/adr/0004-protobuf-connect-api.md` (mentions `core`)
- `docs/adr/0005-commands-and-undo.md` (mentions `core`)
- `README.md` (mentions `planner`)
- `build/config.yml` (mentions `planner`)
- `build/darwin/Info.dev.plist` (mentions `planner`)
- `build/darwin/Info.plist` (mentions `planner`)
- `docs/adr/0023-markdown-notes-and-external-links.md` (mentions `planner`)
- `docs/adr/0024-reminders-and-notifications.md` (mentions `planner`)
- `test/acceptance/calendar-views/README.md` (mentions `planner_test`)
- `docs/adr/0028-android-shell.md` (mentions `series`)
- `test/acceptance/recurring-tasks/README.md` (mentions `series_test`)
- `docs/adr/0007-pragmatic-dnd.md` (mentions `tree`)
- `docs/adr/0019-subtasks.md` (mentions `tree`)
- `internal/core/tree_test.go` (mentions `tree`)
- `test/acceptance/subtasks/README.md` (mentions `tree`)
- `test/acceptance/subtasks/errors_test.go` (mentions `tree`)
- `docs/adr/0011-api-pagination-and-intent-rpcs.md` (mentions `undo`)
- `docs/adr/0013-undo-steps.md` (mentions `undo`)
- `docs/adr/0014-optimistic-overlay-client-ids.md` (mentions `undo`)
- `docs/adr/0017-explicit-neighbour-moves.md` (mentions `undo`)
- `docs/adr/0018-task-links.md` (mentions `undo`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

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
## @perf e2e specs flake under load: re-run before calling a regression 
- The frame-budget specs (`reorder-perf`, `swipe-perf`) can fail in a full `make test-e2e` on a busy machine (several worktrees building at once) and pass alone. Re-run the failing spec alone, and on the previous slice's UI if it still fails, before treating it as a regression; report the rerun in the slice report and checks. Compare `reorder-perf` against main before treating it as a regression: main itself fails it about 2 runs in 3 at load average 5–8 (parallel worktree sessions). 
- Why: task-statuses slices 3, 5 and r1 each saw one or more perf failures (33 ms vs 32.3 ms) that reproduced on the pre-slice UI and passed alone; recurring-tasks' full toolchain (2026-12-06) saw the same spec fail on main ca09ddf.
- Applies to: build, review
- Source: features/task-statuses (2026-12-06)
## Reuse analysis checks the twin mechanism in the other language 
- When a design extracts a helper in one language to avoid a second copy, it checks whether the same mechanism has a twin in the other language that needs the same extraction.
- Why: reminders extracted Go `waitFor` for the day watcher and the scheduler, but copied TS `Today` into `Minute`; review r1 ARCH-1/CONS-2 (major) made it `Ticker` with `Today`/`Minute` instances.
- Applies to: design, review
- Source: features/reminders (2026-12-06)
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
## Assert whole safety sentences; trace UI states before calling a branch unreachable 
- Tests of generated safety or instruction text assert the whole negated/imperative sentence, not a keyword, so inverting the rule fails the test. Before calling a UI branch unreachable, trace loading, error and empty-state values, not only the server contract; keep guards on values that build command strings (no line may start with an empty interpolation).
- Why: patch-service byor-onboarding-skill review r1 TEST-1; r2 UI-1 rejected as unreachable, reversed in r3.
- Stacks: any
- Applies to: build, review
- Source: patch-service/features/byor-onboarding-skill (2026-12-07)

## Risk triggers

- security: added code uses crypto, filepath.join, select id, created_at from, sha1
- ux: added code prints output, defines flags or returns user-facing errors
