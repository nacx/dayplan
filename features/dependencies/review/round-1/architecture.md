## Reviewer: architecture
## Scope checked
I reviewed the diff b449b40..HEAD (56 files): domain `link.go`, core `links.go`/`planner.go`/`core.go`/`undo.go`, the sqlite store and migration 0002, the connectapi handlers and `convert.go`, ADR 0017, `docs/architecture.md`, the UI store, `links.ts`, the Popover/LinkPopover/TaskLinks/TaskList components and the test layout. I checked them against design.md, implementation-notes.md, settled.md, the brain's architecture.md and abstractions.md, and the repo ADRs. I also compared `docs/adr` on main and on the sibling branches (`git ls-tree`). I did not re-run the gates: checks.md reports `make lint` (depguard) and `make test` green.

## Findings
### ARCH-1 [major] ADR number 0017 is already used by drag-reorder, and the brain treats it as drag-reorder's
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/docs/adr/0017-task-links.md`. It is also referenced in `api/dayplan/v1/planner.proto:657` (and so in the generated `api/gen/dayplan/v1/planner.pb.go:2222` and `ui/src/gen/dayplan/v1/planner_pb.ts:1107`), `internal/core/links.go:29`, `internal/core/planner.go:515`, `internal/core/undo.go:33`, `ui/src/lib/links.ts:17` and `docs/architecture.md:63,74,86`.
- Rule: committed factory ADRs are numbered NNNN and unique (repo convention). Design › Proposed ADRs says "ADR 0017 (number re-checked at write time)". The brain's `architecture.md:43` and `abstractions.md:38` already cite "ADR 0017" for moves (`<!-- confirmed: drag-reorder learn 2026-12-02 -->`).
- Evidence: `git ls-tree drag-reorder docs/adr/` contains `0017-explicit-neighbour-moves.md`. drag-reorder has already been through learn, so it will land first and this branch would merge a second 0017. That leaves "ADR 0017" meaning two different decisions in the proto docs, code comments and architecture.md. The collision is noted in `learnings-inbox.md:7` but not in implementation-notes.md, and nothing has been renumbered.
- Fix: renumber to 0018 (or the next free number when you merge). Update every reference listed above, including the proto comment, then run `make gen` so the generated Go, TS and OpenAPI follow. Record the renumber in implementation-notes.md.

### ARCH-2 [minor] General-purpose helpers placed in links.go
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/core/links.go:148` (`step.touched`) and `:276` (`Service.result`)
- Rule: Design › Components & placement puts `step` behaviour in `core/undo.go` and command plumbing in `core/planner.go`. Brain abstractions.md lists `step` in `undo.go`.
- Evidence: `touched()` is a `step` method that `apply` uses for every command, not just links. `result()` builds the `Result` for AddTask, UpdateTask, Complete and every other command. Both sit in the link file, so someone reading undo.go or planner.go won't find them.
- Fix: move `touched` to `undo.go` next to `mutation`, and `result` to `planner.go` next to `get`. This is a pure move.

### ARCH-3 [minor] LinkPopover depends on a sibling component's module export for link-role labels
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/ui/src/lib/components/LinkPopover.svelte:38` imports `LINK_GROUPS` from `TaskLinks.svelte` (`<script module>`, `TaskLinks.svelte:27`)
- Rule: Design › Components puts link presentation rules in `ui/src/lib/links.ts`, shared and non-component. Brain abstractions.md keeps shared UI helpers in `lib/*.ts` (e.g. `order.ts`, `day.ts`).
- Evidence: the role-to-label table is now owned by one leaf component and imported by another. Extracting `shortDay` into `day.ts` in the same slice (implementation-notes slice 7) shows that shared presentation helpers belong in a lib module.
- Fix: move the role-to-label table to `ui/src/lib/links.ts`, e.g. `LINK_ROLE_LABELS` or `roleLabel(role)`, and import it from both components.

No other findings. The dependency rules hold:
- Domain uses the stdlib only.
- Core declares `LoadLinks` and the link fields on `Mutation` as its own types.
- The store maps only `domain.Link`.
- The adapter reaches only `core.Planner`, and all proto mapping is in `convert.go`.
- The UI goes only through the generated client.

`apply` is still the single write path, with the cycle check and event widening inside it. Undo/redo are extended through the step link maps, as ADR 0013 (refined) requires.

The documented deviations are architecturally sound:
- LinkPopover takes `store`: it is a container component like TaskList.
- `searchCandidates` returns `null` when a search is superseded or fails.
- The core also rejects a zero `Near` and an over-long query.
- `relationsOf` was dropped in favour of `TaskStore.linksOf`.

The `#loadRange` and acceptance-helper extractions match the design and conventions.

## Learnings candidates
- To pick an ADR number, scan every in-flight sibling branch (`git ls-tree <branch> docs/adr/`), not just the worktree and main. Also avoid hard-coding ADR numbers in proto doc comments, because a renumber then means regenerating code. This was already raised in the dependencies learnings-inbox; it should be promoted to conventions › ADRs.
