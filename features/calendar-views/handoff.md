# Handoff: calendar-views

## Source: GitHub issue #11 (https://github.com/nacx/dayplan/issues/11), verbatim

### Week and month views with drag and drop between days

Roadmap item 6.

## Scope
- Custom CSS-grid week and month views (ADR 0008). Day cells reuse `TaskRow`.
- Switch between the list, week and month views with a key or a tab, in under 50 ms. All views show the same tasks.
- Drag tasks between days, the same way as in the list, with a keyboard equivalent.
- "Show completed" and the `/` filter apply in every view.
- Load wider ranges ahead of scrolling (paginated reads with eager prefetch, ADR 0011). No page buttons, no loading states.
- Moves are optimistic and undoable.

## Rules
Tenets 2, 4, 9 and 10.


## Issue metadata
- Type Feature, Priority Medium, Effort High, label `area: calendar`. Was blocked by #7, which is merged (PR #25).

## The user's original words (2026-12-01)
"monthly and weekly calendar views with drag and drop between days"; day granularity only; everything in place; the same tasks in every view, switched with a key or a tab.

## What already exists (base c7a42d4)
- **drag-reorder (#25):** pragmatic-drag-and-drop wrapped in Svelte actions, Alt+Up/Down, fractional ranks, a move RPC. Its design left room for dropping onto calendar day cells: extend it, don't rewrite it. Read `.factory/features/drag-reorder/design.md` first.
- **ADR 0008:** custom CSS-grid week and month views; day cells reuse `TaskRow`. **ADR 0011:** paginated reads with eager prefetch as the user scrolls, no page buttons, no loading states. `GetSnapshot` loads today ± 6 weeks.
- **priority-phase (#26):** the priority dot on rows. **Dock badge (#22)** and the today list's carry-over rule (unfinished past tasks show on today).

## Parallel work (avoid conflicts)
- **scheduling** (#9) is in design: it adds a date popover and a schedule/move-to-day RPC, and recurring tasks. Moving a task between days by drag in the calendar is the same operation as scheduling it: share one core command and RPC rather than adding a second one. Decide in the spec how recurring occurrences and carried-over tasks appear on past and future days.
- **subtasks** (#8) is in spec: subtasks move with their parent between days; decide whether calendar cells show subtasks (probably collapsed, a count).
- **dependencies** (#27, PR open): blocked glyphs on rows; cells reuse TaskRow, so they'll appear for free.
- Re-check the highest ADR and migration numbers right before writing one. Keep the view-switch keys free of collisions with other features' keys (check `ui/src` keymap on main and `.factory/features/*/spec.md`).

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable: one screen (views switch in place, under 50 ms), direct manipulation the same way in every view with a keyboard equivalent for moving a task to another day, everything undoable without confirmation, optimistic UI, 60 fps drag, FLIP animations 120–160 ms with reduced motion, "show completed" and the `/` filter apply in every view.
- macOS only. Verify by launching the real installed app before saying done.
- Repo conventions: ADRs committed in docs/adr; acceptance tests in test/acceptance/calendar-views/ with a README listing ACs and `// AC-n:` comments; e2e tests in test/e2e for key flows; `make check` must pass before finishing any change.
- The PR description should say `Closes #11`.

## First step
Run the spec phase.

## PAUSED 2026-12-02 (build, slice 0)
The user stopped all work to save tokens. Do not start any agent until the user explicitly says to continue.
Spec, design (visual picks) and plan are approved; base synced to f81452d. Slice 0 (contracts) was interrupted:
its partial work is UNCOMMITTED in the worktree. On resume: inspect `git status`/`git diff`, then relaunch the
slice 0 implementer telling it to continue from (or discard) that WIP. Proposals canvas: https://claude.ai/artifact/2ajpQEW7gVK5WgnxB7S6UW

## 2026-12-02 (build, slice 10: scroll regions, AC-29)
The slice 10 implementer was stopped and then resumed by the user, and it's running again. After it commits, run a scoped review round 3 (ui, ux, practices, test, plus spec over the full range) before learn/done.
