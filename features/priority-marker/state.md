---
slug: priority-marker
title: Align the priority marker in every view
source: https://github.com/nacx/dayplan/issues/32
size: small
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: priority-marker
base: d0e8f45032cbc105277cacfe9696ccffb28c930f
slice: 2
review_round: 2
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/41
created: 2026-12-05
updated: 2026-12-06
---
## Log
- 2026-12-05 spec: feature created from issue #32, worktree at /Users/nacx/src/git-worktrees/dayplan-priority-marker (base 0253546)
- 2026-12-05 spec: spec approved (13 ACs, size small, lean); counter in scope, display only
- 2026-12-05 design: approved (option 1 leading dot, empty ring visible; counter in header; lib/phase.ts extract; arch review 5 minor, fixed; no ADR)
- 2026-12-05 plan: approved (4 slices: 0, E1, 1, 2)
- 2026-12-05 build: synced base 0253546 → d0e8f45 (#37 notes icon; touches TaskRow; user confirmed the design holds)
- 2026-12-05 build: slice 0 contracts done (0556ba0)
- 2026-12-05 build: slice E1 extract phase helpers done (1c1e184)
- 2026-12-06 build: slice 1 done (d28ce01) + AC-5 test fix 7650dd4; AC-1..7 green
- 2026-12-06 build: slice 2 done (92f9728) + AC-11 test fix 832926d; AC-1..13 green
- 2026-12-06 build: full toolchain green (lint, test, e2e 147/147, check, build) → review
- 2026-12-06 review: round 1 FIX (FX-1 counter a11y names, FX-2 e2e helpers to fixtures, FX-3 comment wrap); deferred links.ts isDone, inline CompleteTask copies, snippet shape
- 2026-12-06 review: round 2 DONE (all checks green, 147 e2e); 3 minor deferred → learn
- 2026-12-06 learn: promoted to abstractions.md (phase.ts, priorityCounts, PriorityCounter, glyph idiom) and conventions.md (pure helpers/store, a11y role names, e2e helpers + Escape, drag press point); dropped prototype CSS, npx rule, wrap/truncate
- 2026-12-06 done: merged origin/main (4c6cd11, 6 conflicts resolved, toolchain green); PR #41 opened
- 2026-12-06 done: rebased onto ca09ddf (#40 subtasks), AC-14 (top-level-only list counter), NewTaskLine offset; force-pushed 7782582 to PR #41
