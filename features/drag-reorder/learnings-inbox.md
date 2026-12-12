- [design] [project] The Dates convention's "not yet applied" note exempts only pre-existing fields; every new or touched google.type.Date input needs the CEL range rule and a strict round-trip — evidence: drag-reorder design API-1 (design deferred it for MoveTask.day).
- [design] [project] Error-code rule: INVALID_ARGUMENT only for failures independent of stored state; checks against stored state (referenced entity missing/deleted, wrong day, not adjacent) are FAILED_PRECONDITION (NOT_FOUND for the primary resource) — evidence: drag-reorder design API-2.
- [design] [project] Undo session coalescing must key on the command kind too, or a reused session string merges different commands — evidence: drag-reorder design API-5.
- [design] [project] Moves set the precedent of UI-owned drop interpretation with explicit neighbours sent to the core; worth an ADR before #8/#11 — evidence: drag-reorder design ARCH-5.
- [build, slice 0] `make check` fails on any uncommitted change, staged included, so it can only be run green after committing; run lint/test first, commit, then `make check` on the clean tree. Worth stating in conventions/plan "Green" line.
- [build, slice 0] `make license` doesn't add headers to `docs/adr/*.md` (0007 has none, 0013+ have an HTML-comment header added by hand); copy the header from a recent ADR when writing a new one.

## Acceptance-test only what the API can set up
- An AC case whose fixture the public API can't create (subtasks: AddTask has no parent_id yet) can't be an acceptance test; the design should name the unit test that covers it (here `TestMoveTaskFails`), and the README says so.
- Why: AC-10's "neighbour is a subtask" / "task is a subtask" cases were assigned to acceptance but are unreachable through the generated client.
- Applies to: design, plan
- Source: features/drag-reorder (2026-12-02, test-writer)

## A canonical-UUID check lives in the core
- `core.canonicalUUID` (`planner.go`) checks a client-sent ID is a canonical UUID (lowercase, hyphenated), as conventions.md requires; abstractions.md should list it. AddTask's `uuid.Parse` check is still lenient and is a candidate to switch.
- Why: the convention existed but no helper did, so slice 1 of drag-reorder had to add one.
- Applies to: design, build
- Source: features/drag-reorder (2026-12-02, implementer slice 1)

## A null result can't carry two reactions
- When a function returns null for two reasons the caller must treat differently (drag-reorder `planMove`: no-op vs rank tie, where only a tie should set the notice), the contract has to carry the distinction; otherwise one reaction is unreachable. Check this in design critique.
- Why: slice 3 implemented both stated behaviours literally, and the store's tie notice can't be reached from a real drop.
- Applies to: design
- Source: features/drag-reorder (2026-12-02, implementer slice 3)

## Table-test small view formulas against every group shape
- Formulas like `keyboardDrop`'s boundary step need checking against every group shape (task alone in its group, another earlier day above, the own section below), not only the AC examples.
- Why: the design's `{above: i-1, below: i+1}` made Alt+Up adopt the viewed day in one such shape; slice 3 adjusted it.
- Applies to: design
- Source: features/drag-reorder (2026-12-02, implementer slice 3)

## npm ignores minimum-release-age
- `ui/.npmrc`'s `minimum-release-age` is ignored by npm (only pnpm/bun honour it); pinning exact versions plus `npm install --before=<date ≥ 7 days ago>` is what actually enforces the release-age rule for transitive deps. conventions.md should say so.
- Applies to: build
- Source: features/drag-reorder (2026-12-02, implementer slice 4)

## Agents can't drive the real app's mouse
- Synthetic CGEvents from the agent are dropped (process not Accessibility-trusted), so drag/click checks in the real Wails app are human-only, like close/Cmd+W in the dock-badge learning. Plans should mark "drag works in the real app" human-only from the start; the agent verifies launch and reasons from the Wails runtime code (`--wails-draggable` is inherited CSS, so only descendants of the drag strip start window drags).
- Applies to: plan, build
- Source: features/drag-reorder (2026-12-02, implementer slice 4)

## Shell rm is interactive in agent sessions
- `rm` is aliased to `rm -i` in the user's shell profile, so a plain `rm file` in a chained command blocks forever; use `/bin/rm -f`.
- Applies to: build
- Source: features/drag-reorder (2026-12-02, implementer slice 4)

## Keyed reorders drop the focus of a moved row
- Svelte's keyed `#each` moves DOM nodes on a reorder, and a focused element that is moved loses the focus in WebKit. Components with roving focus must re-assert it when the item's sort key changes (TaskRow's focus effect reads `task.day`/`task.rank`). Worth a line next to roving focus in conventions.
- Applies to: ui
- Source: features/drag-reorder (2026-12-02, implementer slice 5)

## Motion moves rows off their layout place: e2e must settle before measuring
- Any FLIP/slide (WAAPI) leaves rows transformed for `--motion`; e2e that measures `boundingBox()` right after a reorder points at the wrong place. Use `settled(page)` (fixtures.ts) before measuring. WAAPI runs on the real document timeline: Playwright's `clock.install` doesn't freeze it (it does fake rAF), so `getAnimations()`/`finished` are usable in e2e. Worth a line in conventions next to the fake clock.
- Applies to: ui, e2e
- Source: features/drag-reorder (2026-12-02, implementer slice 6)
- [drag-reorder slice 7] e2e fixtures had no way to opt out of the fake clock; frame-timing specs need real rAF. Now `test.use({ fakeClock: false })` (fixtures.ts) — abstractions.md e2e fixtures should list it, and `answers`/`settled`.
- [drag-reorder slice 7] WebKit (Playwright) applies a native drag's pointer moves one move late: the last `mouse.move` before an assertion/drop isn't seen until another move. Worth a conventions.md e2e line next to the drag helper pattern.
- [drag-reorder slice 7] `make check` fails on any uncommitted change (it checks generated code/format are committed), so run it after committing, not before.
- [review] [project] A brain convention promoted by a parallel feature (dock-badge learn, 2026-12-02: shared acceptance helpers in the harness) landed after this feature's design, so the design's reuse analysis missed it; designs should re-read conventions at the build/review boundary — evidence: drag-reorder r1 CONS-1.
- [review] [project] ADR numbers must be taken from origin/<default> (git ls-tree), not the branch base, and re-checked at rebase: drag-reorder's ADR 0016 collides with dock-badge's 0016 merged meanwhile — evidence: drag-reorder r1 ARCH-2.
- [review] [project] Carried-over rows show only part of their own day: UI logic about another day's order (neighbours, ranks, no-ops) must read that day's full order, not the viewed day's projection — evidence: drag-reorder r1 PRAC-1.
- [review] [project] Designs should list pending "next feature extracts" duties from conventions.md when the feature touches that area — evidence: drag-reorder r1 CONS-1.
- [review] [project] abstractions.md needs the drag-reorder additions (siblings, compareTasks, canonicalUUID, dayFromProtoStrict, ErrPrecondition, stepKind, dayOrder/move, order.ts, dnd.ts, flip.ts, motion.ts, e2e answers/settled) — evidence: drag-reorder r1 CONS/UI.
- [review] [project] For #8: MoveTask changes only the parent's Day; moving a parent across days would strand its subtasks — evidence: drag-reorder r1 PRAC learnings.
- [build round 1] [project] Days before the UI's loaded range are only partly loaded (their unfinished tasks, carried over); any UI logic about such a day's full order needs that day loaded (TaskStore `#coverEarlierDays` does it for carried-over days) — evidence: drag-reorder r1 FX-1.
- [build round 1] [project] Shared acceptance helpers now live in `test/acceptance/harness/helpers.go`; `today` is `TodayList` (since `harness.Today` is the date) and every action helper takes an explicit client ID — evidence: drag-reorder r1 FX-2.
- [build round 1] [project] The @perf drag spec (32.3 ms budget) fails under heavy machine load (load avg ~10 → 37–43 ms worst gap); consider running it alone or excluding it from the default e2e run — evidence: drag-reorder r1 merge e2e.
- [review] [project] Earlier-day coverage must follow every way a task enters the store (events too), not only start/resync — evidence: drag-reorder r2 PRAC-1 (deferred).
- [review] [project] architecture.md error sentinels: add ErrPrecondition → FailedPrecondition, plus the error-code split precedent — evidence: drag-reorder r1/r2 API.
- [review] [project] Proto doc comments wrap at ~100 columns; buf format doesn't enforce it — evidence: drag-reorder r2 API-1.
- [review] [project] Load-sensitive perf e2e specs are tagged and kept out of the gate or given a tolerance — evidence: drag-reorder r2 TEST-1.
- [review] [project] Confirm the mid-feature conventions.md edit ("Shared acceptance helpers" → harness/helpers.go) made by the round-1 fixer — evidence: drag-reorder r1 FX-2.

## Triaged in learn (2026-12-02)
All entries above were promoted (conventions.md, architecture.md, abstractions.md, project learnings.md, global learnings.md, factory-feedback.md) or recorded as follow-ups (#23, #24; notes on #2, #5, #8, #11). The rm alias went to the user's memory.
- [ci] [project] Local e2e reuses any server on port 4791 (reuseExistingServer: !CI), so parallel worktrees running e2e collide and fail unrelated specs; set a per-worktree E2E_PORT — evidence: drag-reorder PR #25 CI fix, 9 spurious local failures.
