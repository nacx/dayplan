---
slug: notes-icon-opens
title: Open notes by clicking the notes icon
source: https://github.com/nacx/dayplan/issues/31
size: small
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: notes-icon-opens
base: 02535467a2d3fb0afe967c85c7a54fc15cfdb59a
slice: 1
review_round: 3
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/37
created: 2026-12-05
updated: 2026-12-05
---
## Log
- 2026-12-05 spec: feature created from issue #31, worktree at /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens (base 0253546)
- 2026-12-05 spec: spec approved (7 ACs, lean, small); moving to design
- 2026-12-05 design: design approved (option A, TaskRow-only, no ADR); moving to plan
- 2026-12-05 plan: plan approved (2 slices)
- 2026-12-05 build: base in sync with origin/main (0253546); starting build
- 2026-12-05 build: slice 0 contracts committed 3d986cc (lint/unit/notes e2e green; reorder-perf @perf fails on parent too, machine load)
- 2026-12-05 build: acceptance e2e written 36e4f8d (7 expected failing, AC-7 green; WebKit title-edit risk resolved: mousedown commits)
- 2026-12-05 build: slice 1 committed 9947ad3 (all notes-glyph e2e green; title-edit edge fixed in TaskRow via end("notes"))
- 2026-12-05 build: full toolchain: lint/test green, make check clean, e2e 132/133 (priority undo-run flake, passes alone); moving to review
- 2026-12-05 review: round 1 FIX (FX-1 glyph doesn't collapse an expanded row during title edit; FX-2 share notesSaved via fixtures.ts); 3 minors deferred
- 2026-12-05 review: round 2 FIX (blank-title edit + glyph click on expanded row re-selects the deleted task); PRAC-2, SPEC-1 deferred
- 2026-12-05 review: round 3 DONE (3 rounds; minors deferred); moving to learn
- 2026-12-05 learn: learnings promoted (conventions, abstractions, learnings, factory feedback); README fix 7a0f8de; phase done
- 2026-12-05 done: PR opened https://github.com/nacx/dayplan/pull/37
- 2026-12-05 done: PR title set to 'feat(ui): open notes by clicking the notes icon' (user choice over the project's plain-title convention)
