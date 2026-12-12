# Handoff: today-list

## Source (roadmap item 1, verbatim)
today-list: add, edit, complete and delete tasks in place, with undo and a "show completed" toggle.

## What the user already said (scope, preferences, constraints)
- Main screen: one list focused on today. **No buttons.** Clicking the empty line starts typing a new task. Clicking a row edits it in place. A row can be expanded to show details, also in place. There is no bloated editor, and the rest of the context never disappears.
- New tasks go to **today's schedule** automatically.
- Mark tasks completed: they **hide automatically**, and there is an option (a toggle) to show completed tasks.
- Delete with no confirmation; everything is undoable (Cmd+Z).
- It must be **minimal but nicely looking** and **never make the user wait**: optimistic UI, no spinners, no loading states.
- Keyboard parity: every action has a key binding.
- Day-granular only: no clock times.
- Out of scope here (later roadmap items): drag-and-drop ordering, subtasks, schedule/postpone/snooze, priority/phase, week/month views, dependencies.
- The design tenets in `docs/tenets.md` are non-negotiable (in place, one screen, minimum clicks, no confirmations plus undo, done gets out of the way with a ~600 ms grace period, never wait).

## Constraints from onboarding (confirmed, see .factory/project.md)
- **Intent RPCs** (`CompleteTask`, `DeleteTask`, `Undo`, …; free-text edits may use `UpdateTask` with a FieldMask). See ADR 0011.
- **Optimistic UI is canonical.** The current await-first `TaskStore.add` (`ui/src/lib/stores/tasks.svelte.ts`) must become optimistic in this feature.
- **Pagination from day zero, loaded eagerly as the user scrolls** (no page buttons). `GetSnapshot` must be brought in line when touched (ADR 0011).
- Undo follows ADR 0005: core commands with Do/Undo, a per-ClientID stack, soft deletes.
- **This feature sets up e2e** (Playwright/WebKit in `test/e2e`, UI over HTTP against the real core) and ships e2e tests for its key flows.
- ADRs are committed in `docs/adr/NNNN-*.md` (0011 is the highest). Acceptance tests go in `test/acceptance`, one per acceptance criterion.
- `make check` must pass, with a clean tree, before anything is finished. Factory files stay private.

## Status (2026-12-01)
Spec, design and plan are approved (see spec.md, design.md, plan.md, settled.md). The base was synced to a297123, and the ADRs are renumbered 0013–0015. Build done (slices 0–10 + 7b, all ACs green, full toolchain green at c00cde2). Review DONE after 2 rounds (fix commit 79ebe60; see review/summary.md). Learn done. Phase: done. Next: the user opens the PR.
