---
slug: reminders
title: Task reminders with macOS notifications
source: https://github.com/nacx/dayplan/issues/34
size: large
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: reminders
base: 6ca9f26
slice:
review_round: 2
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/42
created: 2026-12-05
updated: 2026-12-05
---
## Log
- 2026-12-05 spec: feature created from issue #34, worktree at /Users/nacx/src/git-worktrees/dayplan-reminders (base 0253546)
- 2026-12-05 spec: sized large, full format
- 2026-12-05 spec: gate approved (25 ACs, full format); phase → design
- 2026-12-05 design: visual option B v2 chosen (hover bell at the chip's spot, 14 px); design.md written; architecture + API reviewers running
- 2026-12-05 design: critique applied (API-1..7, ARCH-2..10); gate waiting
- 2026-12-05 design: gate approved (shell-events rule widened); phase → plan
- 2026-12-05 plan: gate approved (12 slices)
- 2026-12-05 plan: base fast-forwarded 0253546 → d0e8f45 (notes-icon-opens #37: TaskRow notes glyph button)
- 2026-12-05 build: started (design holds after base sync, user)
- 2026-12-05 build: slice 0 contracts f85866a (2 minor deviations noted in implementation-notes)
- 2026-12-05 build: acceptance tests 81d82f0 (22 tests, expected failing until slices 3/4)
- 2026-12-05 build: slice E1 test clocks 86ce4e5
- 2026-12-05 build: slice E2 waitFor 13d92b8
- 2026-12-06 build: slice 1 shell wiring 824baa4 (auto checks pass; human probe pending)
- 2026-12-06 build: slice 2 store+core 97d458e (migration 0004)
- 2026-12-06 build: slice 3 RPCs 0676ca9 (15 acceptance tests green)
- 2026-12-06 build: slice 4 scheduler 02f16b8 (all 22 acceptance green)
- 2026-12-06 build: slice 5 notify+shell d10984c (e2e 139 green)
- 2026-12-06 build: slice 6 row chip 207e132 (option A: 6 e2e assertions moved to titles)
- 2026-12-06 build: slice 7 picker 98df9d3 (full e2e 149/150 on first run, @perf flake; later runs starved by host sleep — full e2e to re-run at build end)
- 2026-12-06 build: slice 8 reveal ede53ec (e2e 160/161, reorder-perf @perf fails on base too)
- 2026-12-06 build: slice 9 docs+ADR 0024 b88cdf7 (fixed slice 8 lint break); human real-app checklist pending
- 2026-12-06 build: all slices committed; full toolchain green (lint, test, build, check; e2e 161 in slice 9); phase → review
- 2026-12-06 review: merging origin/main ca09ddf before review (user)
- 2026-12-06 review: merged origin/main 85d2725 + fix 4a3dd7a (remind_at → field 18; AC-5 subtask acceptance test)
- 2026-12-06 review: diff base for review = ca09ddf614909181a04c39770eb31f3acce779bb (origin/main merged)
- 2026-12-06 review: round 1 verdict FIX (FX-1..5; 9 minors deferred)
- 2026-12-06 review: round 1 fix ce7f259; round 2 starts
- 2026-12-06 review: round 2 verdict DONE; summary.md written; phase → learn
- 2026-12-06 learn: 12 approved lesson groups promoted (architecture, abstractions, conventions, project learnings, project.md, global learnings, factory feedback); phase → done
- 2026-12-06 done: PR opened https://github.com/nacx/dayplan/pull/42 (real-app checklist still to run)
- 2026-12-06 done: PR #42 rebased on main 6ca9f26 and squashed to f9d1379 (user); lint/test/e2e 265 green; backup branch reminders-pre-rebase
- 2026-12-06 done: CI fix d081b53 (portable plist-check, darwin build tag for bundle id); lint+test green on PR #42
