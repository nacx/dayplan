# Handoff: subtasks

## Source: GitHub issue #8 (https://github.com/nacx/dayplan/issues/8), verbatim

### Subtasks

Roadmap item 3. Depends on drag-and-drop ordering.

## Scope
- Tab nests a task under the previous sibling; Shift+Tab un-nests it. Nesting also works by drag and drop (tree hitboxes).
- Enter on a subtask adds a sibling subtask.
- Subtasks inherit their parent's day and move with it.
- A parent shows a done/total count.
- Expanding a row shows its subtasks in place.
- Completed subtasks hide like top-level tasks and come back with "show completed".
- Decide in the spec whether completing a parent cascades to its children.
- Indent, outdent and moves are undoable.

## Rules
Tenets 1, 3, 4, 5 and 6, and the subtask rules in `docs/architecture.md`.


## Issue metadata
- Type Feature, Priority Medium, Effort High, label `area: list`. Was blocked by #7, which is now merged (PR #25), so the base includes drag-and-drop ordering.

## What already exists (base c7a42d4)
- **drag-reorder (#25):** pragmatic-drag-and-drop wrapped in Svelte actions, Alt+Up/Down keyboard moves, fractional ranks per (day, parent), a move RPC. Its design was told to leave room for nesting (tree hitboxes): extend it, don't rewrite it. Read `.factory/features/drag-reorder/design.md` first.
- **priority-phase (#26):** priority keys `p` / Shift+P and a clickable priority dot on the row. Check how phase is handled.
- **Schema:** `tasks.parent_id` exists since the scaffold; the domain rule is that subtasks inherit the parent's day and move with it (docs/architecture.md). Whether completing a parent cascades to children is explicitly left for this spec to decide; ask the user.
- **Dock badge (#22):** `Task.Pending` counts top-level tasks only (`ParentID == ""`), so subtasks don't count. Keep it that way unless the user says otherwise.

## Parallel work (avoid conflicts)
- **scheduling** (#9) is in design: schedule/postpone/recurrence move a task's day, which must carry its subtasks along; snooze removal; a migration. Coordinate on how moving a parent moves children (core rule), and on what a recurring task's subtasks do (probably out of scope here; ask).
- **dependencies** (#12) has an open PR (#27): links shown in the expanded row. Subtasks will also show in the expanded row, so check its layout once merged and keep the expanded row coherent.
- Re-check the highest ADR and migration numbers right before writing one. Keep shortcuts free of collisions (Tab/Shift+Tab/Enter are the planned keys; check what today-list already binds to Tab and Enter).

## User constraints (from earlier sessions)
- The user's words: "nested subtasks", "Tab and Shift+Tab nest and un-nest", "Enter adds a sibling".
- Tenets in docs/tenets.md are non-negotiable: in place (subtasks right below the row), direct manipulation with keyboard parity, everything undoable without confirmation, optimistic UI, 60 fps drag, FLIP animations, headless core owns the rules.
- ADR 0011: intent RPCs (`IndentTask`, `OutdentTask` or a parent-aware move), optimistic UI is canonical, paginated reads.
- macOS only. Verify by launching the real installed app before saying done.
- Repo conventions: ADRs committed in docs/adr; acceptance tests in test/acceptance/subtasks/ with a README listing ACs and `// AC-n:` comments; e2e tests in test/e2e for key flows; `make check` must pass before finishing any change.
- The PR description should say `Closes #8`.

## Status (2026-12-02)
Spec, design and plan are approved (see spec.md, design.md, plan.md, settled.md). The base was synced to f81452d, which includes the merged dependencies feature (#27). Build is in progress: run `python3 $F status subtasks` and continue at the slice in state.md.

## Resumed (2026-12-05)
The user asked to see 3 visual design options (design-options.html, an interactive prototype published as an Artifact) before the UI slices (7+). The chosen option is recorded in design.md, and slices 7–12 follow it.

## First step
Resume the build: /factory:feature subtasks.
