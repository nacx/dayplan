# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-sync-store`
- Diff range for this round: `186dc017bf1b0ae7d6fdf80da712024251188caa..aa628b787693188475164d5cf02becf1c7f123a9`
- Full feature range: `186dc017bf1b0ae7d6fdf80da712024251188caa..aa628b787693188475164d5cf02becf1c7f123a9`
- Diff: `/Users/nacx/src/dayplan/.factory/features/sync-store/review/round-1/diff.patch` · 30 files, +3423 −106 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/sync-store/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- aa628b7 feat(sync-store): write cost and docs
- 202bf3d feat(sync-store): tombstones and side entities
- bb1f095 feat(sync-store): record task writes
- ba3d4c8 feat(sync-store): schema, replica and migration seed
- c919baf test(sync-store): acceptance tests
- c79f9eb feat(sync-store): domain clock and group codec
- 69f9ca2 feat(sync-store): contracts

## Changed files

| status | file | lines |
|---|---|---|
| M | `docs/adr/0029-sync-model.md` | +2 −1 |
| A | `docs/adr/0032-sync-store-records.md` | +66 −0 |
| M | `docs/architecture.md` | +13 −2 |
| M | `internal/adapter/connectapi/bench_test.go` | +2 −0 |
| M | `internal/core/core.go` | +44 −12 |
| M | `internal/core/planner_test.go` | +4 −0 |
| A | `internal/domain/groups.go` | +145 −0 |
| A | `internal/domain/groups_test.go` | +169 −0 |
| A | `internal/domain/sync.go` | +121 −0 |
| A | `internal/domain/sync_test.go` | +185 −0 |
| A | `internal/store/sqlite/bench_test.go` | +93 −0 |
| A | `internal/store/sqlite/migrations/0007_sync.sql` | +60 −0 |
| A | `internal/store/sqlite/seed0007.go` | +217 −0 |
| M | `internal/store/sqlite/store.go` | +172 −83 |
| M | `internal/store/sqlite/store_test.go` | +15 −3 |
| A | `internal/store/sqlite/sync.go` | +276 −0 |
| A | `internal/store/sqlite/sync_test.go` | +539 −0 |
| M | `main.go` | +2 −2 |
| M | `test/acceptance/harness/harness.go` | +5 −1 |
| M | `test/acceptance/harness/helpers.go` | +52 −0 |
| A | `test/acceptance/sync-store/README.md` | +57 −0 |
| A | `test/acceptance/sync-store/doc.go` | +22 −0 |
| A | `test/acceptance/sync-store/helpers_test.go` | +289 −0 |
| A | `test/acceptance/sync-store/links_test.go` | +141 −0 |
| A | `test/acceptance/sync-store/outbox_test.go` | +157 −0 |
| A | `test/acceptance/sync-store/reminders_test.go` | +85 −0 |
| A | `test/acceptance/sync-store/replica_test.go` | +93 −0 |
| A | `test/acceptance/sync-store/series_test.go` | +117 −0 |
| A | `test/acceptance/sync-store/tasks_test.go` | +278 −0 |
| M | `test/e2e/server/server.go` | +2 −2 |

## Related code (references a changed file's name; not in the diff)

- `docs/adr/0030-sync-transport-and-pairing.md` (mentions `0029-sync-model`)
- `docs/adr/0031-reminders-across-devices.md` (mentions `0029-sync-model`)
- `.golangci.yml` (mentions `architecture`)
- `CONTRIBUTING.md` (mentions `architecture`)
- `docs/adr/0015-completion-keeps-day.md` (mentions `architecture`)
- `docs/adr/0020-calendar-views.md` (mentions `architecture`)
- `docs/tenets.md` (mentions `architecture`)
- `test/acceptance/drag-reorder/README.md` (mentions `bench_test`)
- `Makefile` (mentions `core`)
- `api/dayplan/v1/planner.proto` (mentions `core`)
- `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` (mentions `core`)
- `api/gen/openapi/dayplan.v1.openapi.yaml` (mentions `core`)
- `docs/adr/0001-wails-as-shell.md` (mentions `core`)
- `docs/adr/0002-local-sqlite-store.md` (mentions `core`)
- `docs/adr/0003-headless-core-and-seams.md` (mentions `core`)
- `docs/adr/0004-protobuf-connect-api.md` (mentions `core`)
- `docs/adr/0005-commands-and-undo.md` (mentions `core`)
- `docs/adr/0009-in-memory-graph-write-through.md` (mentions `core`)
- `test/acceptance/calendar-views/README.md` (mentions `planner_test`)
- `docs/adr/0017-explicit-neighbour-moves.md` (mentions `groups`)
- `docs/adr/0028-android-shell.md` (mentions `sync`)
- `internal/adapter/dockbadge/dockbadge.go` (mentions `sync`)
- `internal/adapter/dockbadge/dockbadge_test.go` (mentions `sync`)
- `docs/adr/0013-undo-steps.md` (mentions `store`)
- `docs/adr/0014-optimistic-overlay-client-ids.md` (mentions `store`)
- `docs/adr/0016-pending-count-and-background-lifetime.md` (mentions `store`)
- `docs/adr/0024-reminders-and-notifications.md` (mentions `store`)
- `docs/adr/0026-shortcut-help-popover.md` (mentions `store`)
- `test/acceptance/recurring-tasks/README.md` (mentions `store_test`)
- `test/acceptance/blocker-reason/blocked_test.go` (mentions `harness`)
- `test/acceptance/blocker-reason/doc.go` (mentions `harness`)
- `test/acceptance/blocker-reason/errors_test.go` (mentions `harness`)
- `test/acceptance/blocker-reason/helpers_test.go` (mentions `harness`)
- `test/acceptance/blocker-reason/lifetime_test.go` (mentions `harness`)
- `test/acceptance/blocker-reason/note_test.go` (mentions `harness`)
- `test/acceptance/blocker-reason/undo_test.go` (mentions `harness`)
- `test/acceptance/calendar-views/doc.go` (mentions `harness`)
- `test/acceptance/calendar-views/move_test.go` (mentions `harness`)
- `test/acceptance/dependencies/doc.go` (mentions `harness`)
- `test/acceptance/dependencies/helpers_test.go` (mentions `harness`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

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
## Spec precision: fixed clock, rollout lines, mid-build ACs 
- ACs about the current week account for the fixed e2e NOW (Tuesday 2026-12-01, so Monday's unfinished tasks carry into Tuesday). Rollout and observability bullets are requirements too: the spec reviewer traces them like ACs. An AC added mid-build gets its acceptance README row and `// AC-n:` comments in the same slice.
- Why: calendar-views AC-14 wasn't testable as written; the footer-hints rollout line was missed until review; AC-28 had no README row in r1.
- Applies to: spec, build, review
- Source: features/calendar-views (2026-12-02)
## Real-app interaction checks are a human step 
- Agents can't drive the mouse in the real Wails app (synthetic events are dropped without macOS Accessibility trust). Plans mark real-app drag/click checks as a human step, and the review gate asks for them explicitly instead of leaving them as a footnote.
- Why: drag-reorder slice 4 built and launched the app but could not drag a row; the check stayed open through review.
- Applies to: plan, build, review
- Source: features/drag-reorder (2026-12-02)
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

- security: added code uses .exec(, filepath.join, select "+seriescolumns+" from, select "+seriescolumns+", present from, select "+taskcolumns+", deleted_at from, select count(*) from
- ux: added code prints output, defines flags or returns user-facing errors
