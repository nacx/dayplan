# Handoff: drag-reorder

## Source: GitHub issue #7 (https://github.com/nacx/dayplan/issues/7), verbatim

### Drag-and-drop ordering within a day

Roadmap item 2. Depends on the today list.

## Scope
- Reorder tasks within a day by drag and drop, using `@atlaskit/pragmatic-drag-and-drop` wrapped in Svelte actions (ADR 0007).
- Every drag has a keyboard equivalent (for example, Alt+Up and Alt+Down move the focused task).
- The order is user-defined and stable. A move rewrites only the moved task's fractional rank (ADR 0006).
- Reorders animate with FLIP in 120–160 ms, respecting reduced motion, and run at 60 fps.
- Moves are optimistic and undoable.
- A `MoveTask` intent RPC (ADR 0011).

## Rules
Tenets 4, 5, 8, 9 and 11.


## Issue metadata
- Type Feature, Priority High, Effort Medium, label `area: list`.
- Blocked by #6 (today list). PR #1, which implemented #6, was merged on 2026-12-02, so the base includes it.
- #8 (subtasks) and #11 (week/month views) are blocked by this feature, so the drag-and-drop mechanism must extend to nesting (tree hitboxes) and to dropping on calendar day cells without being rewritten. Don't build those here; just keep the design open to them (ADR 0007).

## User constraints (from earlier sessions)
- The tenets in docs/tenets.md are non-negotiable: in place, direct manipulation, keyboard parity for every drag, no waiting (60 fps drag, optimistic updates), polish (FLIP animations 120–160 ms, reduced motion), everything undoable.
- ADR 0011: intent RPCs (a `MoveTask`-style RPC, not a generic update), optimistic UI is canonical.
- ADR 0006: fractional ranks per (day, parent); a move rewrites only the moved task.
- Repo conventions: ADRs committed in docs/adr (re-check the highest number before writing one); acceptance tests in test/acceptance/drag-reorder/ with a README listing ACs and `// AC-n:` comments; e2e tests in test/e2e for key flows; `make check` must pass before finishing any change.
- Merge closes the issue: the PR description should say `Closes #7`.

## First step
Run the spec phase.
