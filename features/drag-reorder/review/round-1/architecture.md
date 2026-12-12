## Reviewer: architecture
## Scope checked
I reviewed the diff bfa446f..HEAD in /Users/nacx/src/git-worktrees/dayplan-drag-reorder against the brain (architecture, conventions, abstractions, learnings), ADRs 0003, 0007, 0013, 0014 and 0016, and the feature's design, settled and implementation-notes files. I read the Go diffs for core, undo, domain, the connectapi server and convert, and the bench. I read the UI changes in the store, TaskList, TaskRow, dnd.ts, order.ts and flip.ts, and the acceptance helpers. I compared the branch with `main` using `git ls-tree`, `git show` and `git grep`. I did not rerun lint or tests; checks.md reports them green.

Dependency directions are clean:
- domain → core → adapter, with `ErrPrecondition` mapped only in `toConnectError`.
- The UI reaches the core only through the generated client.
- order.ts is pure; the store imports only its `MoveTarget` type.
- No new interfaces were added.

The code matches the design's components and contracts. Its deviations (the keyboardDrop boundary step, `ondrag`, `play(still)`, the tie target) are listed in implementation-notes and are sound.

## Findings
### ARCH-1 [blocking] Acceptance helpers duplicated a third time instead of moving into the harness
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/test/acceptance/drag-reorder/helpers_test.go:39-267
- Rule: conventions.md, Testing → "Shared acceptance helpers (add, complete, undo, dayOffset, count readers…) live in `test/acceptance/harness` as exported functions … the next feature that needs one moves them into the harness and migrates both" (confirmed: dock-badge learn 2026-12-02). The findings format also treats "duplicates an existing abstraction" as blocking.
- Evidence: The new file privately redefines `dayOffset`, `add`, `complete`, `remove`, `undo`, `redo`, `snapshot` (`equal`/`sameTasks`/`find`), `today`, `snapshotRange`, `watch`/`watcher.next` and `upserted`. These are near-copies of /Users/nacx/src/git-worktrees/dayplan-drag-reorder/test/acceptance/today-list/helpers_test.go:39-263. `main` also has test/acceptance/dock-badge/helpers_test.go, so after the rebase there will be three copies. The harness still exports only clocks and clients (`git show main:test/acceptance/harness/harness.go`).
- Fix: Move the shared helpers into `test/acceptance/harness` as exported functions that take a client (for example `harness.Add`, `harness.Complete`, `harness.Undo`, `harness.DayOffset`, `harness.Snapshot`, `harness.Watch`). Migrate today-list, dock-badge (after the rebase) and drag-reorder to them. Keep only `moveReq`/`move`/`wantOrder` in the feature folder.

### ARCH-2 [major] ADR number 0016 collides with main's ADR 0016
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/docs/adr/0016-explicit-neighbour-moves.md. References to it: docs/adr/0007-pragmatic-dnd.md:4, ui/src/lib/order.ts:17 and :45.
- Rule: design.md → Proposed ADRs: "New ADR 0016 … (re-check the highest number before writing)". architecture.md:16 and :39 and abstractions.md (`core.Option`) already use "ADR 0016" for the dock-badge decision.
- Evidence: `git ls-tree main docs/adr/` lists `0016-pending-count-and-background-lifetime.md`. The branch forked at bfa446f, before dock-badge merged (`main` is 15 commits ahead). Merging would leave two ADR 0016s. Brain references to "ADR 0016" would then point at two different decisions.
- Fix: When rebasing onto main, renumber this ADR to 0017 (`docs/adr/0017-explicit-neighbour-moves.md`). Update the link in ADR 0007, the two comments in order.ts, and the ADR 0016 references in design.md and settled.md.

### ARCH-3 [minor] design.md contracts are stale for flip.ts and keyboardDrop
- Where: /Users/nacx/src/dayplan/.factory/features/drag-reorder/design.md:565 (`createFlip` → `play(): void`, no `reordered`) and :590-592 (keyboardDrop boundary step `{above: visible[i-1], below: visible[i+1]}`)
- Rule: learnings.md, "Design precision: prose, diagrams and contracts must agree … update component props in design.md when a slice deviates".
- Evidence: The code has `play(still?: string | null)` and exports `reordered(prev, next)` (/Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/flip.ts:39-41 and :102). keyboardDrop returns `{below: next.id}` / `{above: prev.id}` (ui/src/lib/order.ts:126 and :131). Both deviations are recorded in implementation-notes and settled.md, but the design's contract text was never updated. (`draggableTask`'s `ondrag` was updated.)
- Fix: Update the TypeScript contract block and the keyboardDrop paragraph in design.md to match the code, so that #8 and #11 build on the real interfaces.

## Learnings candidates
- ADR numbers taken by concurrent feature branches collide at merge time. The build's contracts slice should take the next free number from `main` (`git ls-tree main docs/adr/`), not from its own base, and re-check it at rebase. The design's "re-check the highest number" did not catch this because the branch base was older than main.
