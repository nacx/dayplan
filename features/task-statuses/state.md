---
slug: task-statuses
title: More status values for tasks
source: https://github.com/nacx/dayplan/issues/35
size: medium
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: task-statuses
base: 5d6fa8e
slice:
review_round: 2
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/43
created: 2026-12-06
updated: 2026-12-06
---
## Log
- 2026-12-06 spec: feature created from issue #35, worktree at /Users/nacx/src/git-worktrees/dayplan-task-statuses (base ca09ddf)
- 2026-12-06 spec: gate approved (21 ACs, lean, medium); phase → design
- 2026-12-06 design: gate approved (option A, SetPhase, StatusMenu; AC-17 amended; no ADR); phase → plan
- 2026-12-06 plan: gate approved (8 slices)
- 2026-12-06 build: base in sync with origin/main (ca09ddf); phase → build
- 2026-12-06 build: slice 0 contracts done (1e1ec04); running E1 before the test writer so AC tests compile against the promoted harness helpers
- 2026-12-06 build: slice E1 done (b71f51a); launching test writer
- 2026-12-06 build: acceptance tests d6d2329 (AC-1..11, failing on stub as expected); slice 1 started
- 2026-12-06 build: slice 1 done (4a06297), AC-1..AC-11 green; slice 2 started
- 2026-12-06 build: slice 2 done (08b53a7); slice 3 started
- 2026-12-06 build: slice 3 done (3ec6fd7), AC-15/AC-17 green; slice 4 started (incl. To do tooltip fix)
- 2026-12-06 build: slice 4 done (6986e02); slice 5 started
- 2026-12-06 build: slice 5 done (c3fa13b), AC-12/13/14/16/19/20(day)/21 green; human mouse checks pending; slice 6 started
- 2026-12-06 build: all 7 slices + acceptance tests committed (1e1ec04..dac8f18); full lint/test/breaking/check green, e2e 235/235; phase → review
- 2026-12-06 review: round 1 verdict FIX (1 blocking: StatusMenu key propagation); 7 deferred, 5 rejected
- 2026-12-06 review: round 2 verdict DONE (fix 579e2bf)
- 2026-12-06 review: real-app checks passed (user); phase → learn
- 2026-12-06 learn: promoted 3 abstractions + 2 conventions + 3 project learnings; 2 factory-feedback items; phase → done
- 2026-12-06 done: PR opened https://github.com/nacx/dayplan/pull/43
- 2026-12-06 done: rebased onto origin/main 5d6fa8e (priority-marker #41, reminders #42); conflicts resolved; lint/test/breaking/check green, e2e 278/278; force-pushed ec83ca7; PR links repointed
