# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-list-inline-add`
- Diff range for this round: `f49bbf0f202cb47180969f5ee57a439c9ee69981..475e6c29d92fa77e562f54357cc8ae5e11e44f37`
- Full feature range: `f49bbf0f202cb47180969f5ee57a439c9ee69981..475e6c29d92fa77e562f54357cc8ae5e11e44f37`
- Diff: `/Users/nacx/src/dayplan/.factory/features/list-inline-add/review/round-1/diff.patch` · 9 files, +1125 −26 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/list-inline-add/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- 475e6c2 feat(list-inline-add): hover hint where the new-task line opens
- 13ca365 feat(list-inline-add): a click below the list opens the line at the end
- e955465 refactor(list-inline-add): day cells use AddArea, the line uses focus.ts
- e9d6ea1 test(list-inline-add): acceptance tests
- 3178552 feat(list-inline-add): contracts for the add area and line focus

## Changed files

| status | file | lines |
|---|---|---|
| M | `docs/design.md` | +4 −1 |
| A | `test/acceptance/list-inline-add/README.md` | +41 −0 |
| A | `test/e2e/list-inline-add.spec.ts` | +778 −0 |
| A | `ui/src/lib/components/AddArea.svelte` | +142 −0 |
| M | `ui/src/lib/components/DayCell.svelte` | +10 −10 |
| M | `ui/src/lib/components/NewTaskLine.svelte` | +10 −8 |
| M | `ui/src/lib/components/TaskList.svelte` | +57 −7 |
| A | `ui/src/lib/focus.test.ts` | +51 −0 |
| A | `ui/src/lib/focus.ts` | +32 −0 |

## Related code (references a changed file's name; not in the diff)

- `CONTRIBUTING.md` (mentions `design`)
- `docs/adr/0007-pragmatic-dnd.md` (mentions `design`)
- `docs/adr/0026-shortcut-help-popover.md` (mentions `design`)
- `docs/architecture.md` (mentions `design`)
- `docs/tenets.md` (mentions `design`)
- `internal/core/tree_test.go` (mentions `design`)
- `test/acceptance/blocker-reason/README.md` (mentions `design`)
- `test/acceptance/markdown-notes/README.md` (mentions `design`)
- `test/e2e/markdown-notes.spec.ts` (mentions `design`)
- `test/e2e/recurring-tasks.spec.ts` (mentions `design`)
- `ui/src/lib/components/CalendarGrid.svelte` (mentions `design`)
- `docs/adr/0020-calendar-views.md` (mentions `TaskList`)
- `test/e2e/link-click.spec.ts` (mentions `TaskList`)
- `ui/src/App.svelte` (mentions `TaskList`)
- `ui/src/lib/components/TaskRow.svelte` (mentions `TaskList`)
- `ui/src/lib/components/TaskRow.test.ts` (mentions `TaskList`)
- `ui/src/lib/linking.svelte.ts` (mentions `TaskList`)
- `ui/src/lib/order.test.ts` (mentions `TaskList`)
- `ui/src/lib/stores/tasks.test.ts` (mentions `TaskList`)
- `ui/src/lib/tree.test.ts` (mentions `TaskList`)
- `ui/src/lib/tree.ts` (mentions `TaskList`)
- `docs/adr/0027-theme-choice.md` (mentions `focus`)
- `test/acceptance/link-ui/README.md` (mentions `focus`)
- `test/acceptance/notes-icon-opens/README.md` (mentions `focus`)
- `test/acceptance/priority-filter/README.md` (mentions `focus`)
- `test/acceptance/priority-marker/README.md` (mentions `focus`)
- `test/acceptance/recurring-tasks/README.md` (mentions `focus`)
- `test/acceptance/reminders/README.md` (mentions `focus`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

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
## Re-read the brain at the build/review boundary 
- Parallel features promote conventions mid-flight. Before review, re-read conventions.md for rules newer than this feature's design (e.g. "the next feature extracts X"), and have the design's reuse analysis list any pending extraction duty in the area it touches.
- Why: dock-badge's "shared acceptance helpers" rule landed after drag-reorder's design; the feature added a third copy, which became a blocking review finding.
- Applies to: design, review
- Source: features/drag-reorder (2026-12-02)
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
## protovalidate CEL compiles lazily: test new rules through the real validator 
- `buf lint` (and `buf breaking`) only check that CEL rules are well-formed proto options; the expressions compile at the first request, and a bad one makes every request on that RPC fail INVALID_ARGUMENT ("compilation error"). Every new CEL rule gets a request-level test through the real validate interceptor. CEL string escapes are `\xHH` (exactly two hex digits) and `\uHHHH`: RE2's `\x{85}` inside a CEL string literal doesn't compile; write `\u0085`.
- Why: dayplan blocker-reason's design (and its API critique, which "ran buf lint") carried a `\x{2028}` rule that broke every SetPhase/SetStatusNote request; slice 0's validator test caught it.
- Stacks: protobuf, go
- Applies to: design, build, review
- Source: dayplan/features/blocker-reason (2026-12-06)
## Callback props every caller must pass are required 
- A component callback that implements a spec'd behaviour at each call site is a required prop, not `cb?.()`. An optional call turns a forgotten wiring into a silent no-op that type-checks. Cover each call site with its own end-to-end trigger.
- Why: dayplan priority-filter review r2 (PRAC-1, TEST-1): an optional `onclear` and a grid wiring that no test reached.
- Stacks: typescript
- Applies to: build, review
- Source: dayplan/features/priority-filter (2026-12-06)
## Server-computed values stay within the ranges the API validates on input 
- A value the server computes (a generated next day, a derived count, a shifted timestamp) must stay inside the range the API accepts on input, or the server emits something no client could send and round-trip formats break. Cap it at the same bound (dayplan: `domain.LastDay`, 9999-12-31, because `google.type.Date` inputs are year 1..9999 and `String`/`ParseDay` round-trip 4-digit years only), and say what happens past it (nothing generated).
- Why: dayplan recurring-tasks review r1 SEC-1: a series near year 9999 could generate an occurrence past the API's range.
- Stacks: any
- Applies to: design, review
- Source: dayplan/features/recurring-tasks (2026-12-06)
## An implementer "accepting" a design-contract case is a deviation 
- When an implementer meets a case the design's contract covers but the code doesn't, deciding on its own that the case is "accepted" is a deviation: raise it as a question at the build gate, don't write the acceptance into the ADR or implementation notes as if settled.
- Why: dayplan recurring-tasks review r2: implementation notes and the ADR called a nested former series member "the accepted case", which hid that undoing a stop then revived a series with a subtask member; the approver flagged the drift and the round fixed it.
- Stacks: any
- Applies to: build, review
- Source: dayplan/features/recurring-tasks (2026-12-06)

## Risk triggers

- ui: frontend UI files: ui/src/lib/components/AddArea.svelte, ui/src/lib/components/DayCell.svelte, ui/src/lib/components/NewTaskLine.svelte, ui/src/lib/components/TaskList.svelte
- ux: a user-facing surface (CLI or UI): ui/src/lib/components/AddArea.svelte, ui/src/lib/components/DayCell.svelte, ui/src/lib/components/NewTaskLine.svelte, ui/src/lib/components/TaskList.svelte
