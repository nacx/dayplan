---
slug: link-ui
title: Link tasks by click and color the link glyphs
source: https://github.com/nacx/dayplan/issues/33
size: small
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: link-ui
base: ca09ddf614909181a04c39770eb31f3acce779bb
slice:
review_round: 2
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/44
created: 2026-12-06
updated: 2026-12-06
---
## Log
- 2026-12-06 spec: feature created from issue #33, worktree at /Users/nacx/src/git-worktrees/dayplan-link-ui (base ca09ddf)
- 2026-12-06 spec: interview done (4 decisions), spec.md written: 17 ACs, lean
- 2026-12-06 spec: gate approved; design starts
- 2026-12-06 design: prototype published (https://claude.ai/artifact/WFe9v4s18Ar3iQ8Wm3sVt3), 3 options A/B/C
- 2026-12-06 design: user picked option A (rose + blue); design.md written; architecture critique running
- 2026-12-06 design: architecture critique: 1 blocking + 1 major + 3 minor, all fixed in design.md
- 2026-12-06 design: gate approved (no ADR); plan starts
- 2026-12-06 plan: plan.md written (slices 0, E1, 1, 2, 3)
- 2026-12-06 plan: gate approved
- 2026-12-06 build: base in sync with origin/main (ca09ddf); build starts
- 2026-12-06 build: slice 0 done (27a47c6); acceptance test writer launched
- 2026-12-06 build: acceptance tests committed (159fdc0): 20 expected failing, AC-11 green; AC-15 test-driver note corrected in design
- 2026-12-06 build: slice E1 done (6e379c7), no behavior change
- 2026-12-06 build: slice 1 done (fb740f6), AC-1..5,17 green; reorder-perf @perf flaky under load (same before slice)
- 2026-12-06 build: slice 2 done (33f29a1), AC-6..10 green, AC-11 green
- 2026-12-06 build: slice 3 deviation (AC-15 test premise); user chose fix-the-test; test fix 7c24280; implementer continued to commit
- 2026-12-06 build: slice 3 done (98ca091), AC-12..16 green; full toolchain run started
- 2026-12-06 build: full toolchain green (lint, test, e2e 238 passed non-perf, build, check); review starts
- 2026-12-06 review: round 1 verdict FIX (FX-1: e2e for blank-title glyph click); deferred CONS-1/ARCH-1/ARCH-2/CONS-2/CONS-3/PRAC-2/TEST-2
- 2026-12-06 review: round 2 verdict DONE; summary written
- 2026-12-06 review: real-app click check passed (user); learn starts
- 2026-12-06 learn: brain updated; feature done
- 2026-12-06 done: PR opened https://github.com/nacx/dayplan/pull/44 (conflicts with main from #41/#42 pending)
- 2026-12-06 done: rebased onto origin/main f0728f6 (#41/#42/#43): kept known() as the per-view guard spelling, removed duplicate seedLink, glyph locators in new specs → button; full toolchain green apart from task-statuses week-picker flake under load (135/135 on re-run); force-pushed c6c9e18, PR mergeable
