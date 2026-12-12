---
slug: blocker-reason
title: Blocked status and status notes
source: https://github.com/nacx/dayplan/issues/28
size: medium
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: blocker-reason
base: b37e0e8ac68a8cb234a760068ef12343042c7c68
slice:
review_round: 1
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/50
created: 2026-12-06
updated: 2026-12-06
---
## Log
- 2026-12-06 spec: feature created from issue #28, worktree at /Users/nacx/src/git-worktrees/dayplan-blocker-reason (base 2e319c1)
- 2026-12-06 spec: model A chosen from prototype (Blocked status + note on any status); spec.md written (24 ACs)
- 2026-12-06 spec: gate approved (defaults confirmed); phase → design
- 2026-12-06 design: fast-forwarded to origin/main b37e0e8ac68a8cb234a760068ef12343042c7c68 early (recurring-tasks #45 merged: migration 0005, Task field 19); next free: migration 0006, Task field 20, ADR 0025, PHASE_BLOCKED=7 (domain 6)
- 2026-12-06 design: visual option 1 (inline note) picked; design.md written; architecture + API critiques running
- 2026-12-06 design: gate approved (AC-7/AC-22 amended); phase → plan
- 2026-12-06 plan: gate approved (8 slices)
- 2026-12-06 build: base up to date with origin/main (b37e0e8); phase → build
- 2026-12-06 build: slice 0 done 9a71f3e (contracts; CEL escape fixed to \u; task-statuses errors_test Phase(7)→Phase(8))
- 2026-12-06 build: acceptance tests 88c6c5e (AC-1,4,6–15,20–22; README lists all 24); AC-11 wording issue raised
- 2026-12-06 build: slice E1 done ca2c102 (no behaviour change; reorder-perf flake passed on rerun)
- 2026-12-06 build: slice 1 done 829d686 (3 earlier acceptance tests updated to restore rule per user; AC-11 green; bench snapshot +7–10% on links=5000, within budget)
- 2026-12-06 build: slice 2 done 6ee739c (all blocker-reason acceptance tests green)
- 2026-12-06 build: slice 3 done df923c0 (e2e AC-10/14/16/18/24 green; reorder-perf flakes pass alone)
- 2026-12-06 build: slice 4 done 8bf8c92 (e2e AC-1/2/3/4/19-picker green; full e2e 321 pass)
- 2026-12-06 build: slice 5 done 7fb3a08 (e2e AC-5/6/8/9/17/19/23 green; real-app light-mode check passed; dark mode not checked)
- 2026-12-06 build: slice 6 done 915b71b (ADR 0025, docs, README). origin/main moved to 2a69f65: 4 code conflicts expected (generated pb, phase.ts/test vs #49 statusCounts)
- 2026-12-06 build: merged origin/main 2a69f65 (0adf7fb); full toolchain green (e2e 351 pass, 2 reorder-perf flakes pass alone); phase → review
- 2026-12-06 review: round 1, diff range 2a69f656d105fa01049d6954e7b4bf90c51bc0ad...HEAD (merge-base with origin/main after the merge)
- 2026-12-06 review: round 1 verdict DONE (0 blocking/major, 8 minor deferred, 1 rejected); phase → learn
- 2026-12-06 learn: promoted architecture/abstractions refresh, API/validation conventions, project learning (rule change greps every test layer), global learning (CEL lazy), factory feedback; phase → done
- 2026-12-06 done: PR opened https://github.com/nacx/dayplan/pull/50
- 2026-12-06 done: CI e2e failed on Linux (Meta+a doesn't select all); fixed with ControlOrMeta+a in 3e71ae8, pushed
