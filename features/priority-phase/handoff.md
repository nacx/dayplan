# Handoff: priority-phase

## Source: GitHub issue #10 (https://github.com/nacx/dayplan/issues/10), verbatim

### Priority and phase

Roadmap item 5.

## Scope
- Priority: none, low, med, high. Phase: todo, doing, done.
- Single keys cycle priority and phase on the focused task. A click on the glyph does the same.
- Both show as small glyphs on the row, with no extra chrome.
- Completing a task sets the phase to done; reopening restores the previous phase.
- Changes are optimistic and undoable.
- Intent RPCs: `SetPriority`, `SetPhase` (ADR 0011).

## Rules
Tenets 3, 5 and 7, and `docs/design.md` for the glyphs.


## Issue metadata
- Type Feature, Priority Medium, Effort Low, label `area: prioritization`.

## What already exists (base b449b40)
- `Priority` (none, low, med, high) and `Phase` (todo, doing, done) enums are in the proto, the domain and the SQLite schema since the scaffold, but nothing sets them yet. Check how complete/reopen in the today list (PR #1) currently treats `phase` before specifying "completing sets done, reopening restores the previous phase".
- Row glyphs live in `ui/src/lib/components/TaskRow.svelte` (14×14 viewBox, stroke, currentColor; the trash icon from #20 is the latest example). `docs/design.md` describes glyphs.

## Parallel work (avoid conflicts)
- **drag-reorder** (#7) is in build: TaskList/TaskRow, keyboard bindings (likely Alt+Up/Down), ranks, a move RPC.
- **scheduling** (#9) is in spec: date popover, single-key shortcuts, recurrence, snooze removal (proto field 9, a migration).
- All three add single-key shortcuts and intent RPCs. Pick keys that don't collide with today-list, drag-reorder or scheduling keys (check `ui/src` keymap on main and the other worktrees' specs under .factory/features/*/spec.md), keep proto/core changes additive, and re-check the highest ADR and migration numbers right before writing one.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable: single keys cycle priority and phase (tenet 3), metadata as small quiet glyphs (tenet 7), everything undoable with no confirmation, optimistic UI, headless core owns the rules.
- ADR 0011: intent RPCs (`SetPriority`, `SetPhase`), optimistic UI is canonical.
- macOS only. Verify by launching the real installed app before saying done.
- Repo conventions: ADRs committed in docs/adr; acceptance tests in test/acceptance/priority-phase/ with a README listing ACs and `// AC-n:` comments; e2e tests in test/e2e for key flows; `make check` must pass before finishing any change.
- The PR description should say `Closes #10`.

## First step
Run the spec phase.
