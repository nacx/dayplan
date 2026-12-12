# Handoff: priority-marker

## Source: GitHub issue #32 (https://github.com/nacx/dayplan/issues/32), verbatim

### Rearrange priority marker in the different views

Right now, the priority colored marker/dot appears after the task text. This causes the priority to be placed at a different position on every task. I would like to have the priority dots in the same position for every task so it is easier to see.

Optional: Have a place where we show a counter for each priority so it's easy to know how many tasks of each priority there are.

## Issue metadata
- Type Feature, label `area: prioritization`.

## What already exists (base 0253546)
- priority-phase (#26) added the priority dot after the task title in `ui/src/lib/components/TaskRow.svelte`; `p` / Shift+P and a click on the dot cycle it. The week and month cells reuse TaskRow (#29), so the fix must hold in the list, week and month views ("in the different views").
- Other row glyphs (check, notes, links/blocked from #27, disclosure, trash) also sit on the row: the spec must settle where the dot goes relative to them, and how tasks without a priority keep the column aligned (empty slot vs. no slot).
- **Optional per-priority counter:** decide in the spec whether it's in scope. If it is, settle where it lives (header? per day? per view?), what it counts (visible tasks only? respects "show completed" and the `/` filter? subtasks?), whether it's clickable (e.g. filter by priority), and whether the count belongs in the core (tenet 13: headless core owns behaviour; compare with the Dock badge's pending count from #22) or is a pure UI projection of the loaded tasks.

## Visual design rule (user, 2026-12-05)
This feature is visual. Before the design gate, produce **3 visual design options in one interactive HTML prototype** (`design-options.html` in the feature folder, published as a private Artifact): list, week and month rows with tasks of every priority and with/without other glyphs, light/dark, and the counter if in scope. Let the user choose before approving the design. See `.factory/project.md` → Quality bars.

## Parallel work (avoid conflicts)
- TaskRow is busy: **subtasks** (#8, build), **markdown-notes** (#17, in progress), **notes-icon-opens** (#31, PR #37) and **scheduling** (#9, design, adds a repeat glyph) all touch it. Keep this change to the dot's placement and styling, and coordinate the glyph order with scheduling's repeat glyph (read `.factory/features/scheduling/` design when it exists).

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md: minimal chrome, metadata as small quiet glyphs, minimal but beautiful, design tokens in light and dark.
- macOS only. Verify by launching the real installed app before saying done.
- e2e tests in test/e2e for the key flows; acceptance tests only if the API changes; `make check` must pass before finishing.
- The PR description should say `Closes #32`.

## First step
Run the spec phase.
