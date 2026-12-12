# Handoff: dependencies

## Source: GitHub issue #12 (https://github.com/nacx/dayplan/issues/12), verbatim

### Dependencies: blocked by (hard) and depends on (soft)

Roadmap item 7.

## Scope
- Link tasks with a hard `blocks` link or a soft `depends_on` link, from a small popover anchored to the task.
- A task is blocked while any of its `blocks` predecessors is unfinished. Blocked is derived, not stored, and shows as a glyph.
- Reject a `blocks` link that would create a cycle.
- `depends_on` is informational and shows as a soft-link glyph.
- Expanding a row shows its links in place.
- Link and unlink are optimistic and undoable.
- Intent RPCs: `LinkTasks`, `UnlinkTasks` (ADR 0011).

## Rules
Tenets 1, 2 and 7, and the dependency rules in `docs/architecture.md`.


## Issue metadata
- Type Feature, Priority Low, Effort Medium, label `area: dependencies`.

## What already exists (base b449b40)
- The `task_links` table (`from_id`, `to_id`, `kind`: `blocks` | `depends_on`) is in `internal/store/sqlite/migrations/0001_init.sql` since the scaffold, but nothing in the domain, core, API or UI uses it yet.
- `docs/architecture.md` already states the rules: blocked is derived (not stored) while any `blocks` predecessor is unfinished; a `blocks` link that would create a cycle is rejected; `depends_on` is informational.
- The core keeps an in-memory graph indexed by link (ADR 0009); the Dock badge (#22) counts pending tasks; decide in the spec whether blocked tasks still count toward the badge (probably yes: they are still today's work, but ask).

## The user's original words (2026-12-01)
"Dependencies (blocked by, depends on)" as hard and soft links between tasks.

## Parallel work (avoid conflicts)
- **drag-reorder** (#7) is in build; **scheduling** (#9) and **priority-phase** (#10) are in spec. All touch TaskRow, keyboard shortcuts, the proto and the core.
- Pick shortcuts and glyphs that don't collide with theirs (check `ui/src` on main and `.factory/features/*/spec.md`), keep proto/core changes additive, and re-check the highest ADR and migration numbers right before writing one.
- The link popover should look and behave like scheduling's date popover (small, anchored, Esc closes). If scheduling hasn't built it yet, coordinate on a shared popover component rather than making two.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable: in place (links shown in the expanded row), small anchored popovers only, quiet glyphs, everything undoable without confirmation, optimistic UI, headless core owns the rules (cycle check and blocked derivation in core).
- ADR 0011: intent RPCs (`LinkTasks`, `UnlinkTasks`), optimistic UI is canonical, paginated reads.
- macOS only. Verify by launching the real installed app before saying done.
- Repo conventions: ADRs committed in docs/adr; acceptance tests in test/acceptance/dependencies/ with a README listing ACs and `// AC-n:` comments; e2e tests in test/e2e for key flows; `make check` must pass before finishing any change.
- The PR description should say `Closes #12`.

## First step
Run the spec phase.
