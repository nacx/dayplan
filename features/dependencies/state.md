---
slug: dependencies
title: Dependencies: blocked by (hard) and depends on (soft)
source: https://github.com/nacx/dayplan/issues/12
size: medium
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: dependencies
base: b449b4003444d2624e6a304818b54212bfca5bd2
slice:
review_round: 2
max_rounds: 10
created: 2026-12-02
updated: 2026-12-02
---
## Log
- 2026-12-02 spec: feature created from issue #12, worktree at /Users/nacx/src/git-worktrees/dayplan-dependencies (base b449b40)
- 2026-12-02 spec: spec.md written (lean, 23 ACs), waiting at gate
- 2026-12-02 spec: gate approved → design
- 2026-12-02 design: design.md drafted (6 diagrams render), architecture + API critics running
- 2026-12-02 design: critics (arch 6 major/2 minor, API 1 blocking/1 major/6 minor) all addressed; AC-19 revised; waiting at gate
- 2026-12-02 design: gate approved (incl. AC-19 revision, ADR 0017 written in contracts slice to docs/adr) → plan
- 2026-12-02 plan: plan.md written (slices 0, E1, E2, 1–7), waiting at gate
- 2026-12-02 plan: gate approved
- 2026-12-02 plan: base in sync with origin/main (b449b40) → build
- 2026-12-02 build: slice 0 (contracts) started
- 2026-12-02 build: slice 0 done 4ee9e32 (lint verified, tree clean); acceptance tests next
- 2026-12-02 build: acceptance tests 8fa5d13 (AC-1..15 Go, AC-16..23 e2e fixme); slice E1 started
- 2026-12-02 build: slice E1 done 6c5236a (lint + existing acceptance green, verified); slice E2 started
- 2026-12-02 build: slice E2 done 539514d (lint + vitest verified, e2e 42 pass per report); slice 1 started
- 2026-12-02 build: slice 1 done db41fdb (lint + domain/store tests verified); slice 2 started
- 2026-12-02 build: slice 2 done ccadc2a (AC-1..11 + 15 green; 12/13/14 pending; verified); slice 3 started
- 2026-12-02 build: slice 3 done 6268ef1 (AC-12/13 green, only AC-14 left in acceptance; verified); slice 4 started
- 2026-12-02 build: slice 4 done 2d9a2d0 (AC-1..15 all green, verified); slice 5 started
- 2026-12-02 build: slice 5 done 24cf0b4 (lint + vitest 52/52 verified); slice 6 started
- 2026-12-02 build: slice 6 done 060f12c (AC-20/22 green; e2e 44 pass/6 skip verified); slice 7 started
- 2026-12-02 build: slice 7 done 05b6a01; full toolchain green (lint, test, build, e2e 50/50, check clean); human-only real-app checks listed in implementation-notes → review
- 2026-12-02 review: round 1 started (9 reviewers, range b449b40..05b6a01)
- 2026-12-02 review: round 1 verdict FIX (FX-1..6; 12 deferred, API-1 rejected); fix implementer launched
- 2026-12-02 review: r1 fix f4a5114 verified green; round 2 started (architecture, consistency, practices, api on 05b6a01..HEAD; spec full range)
- 2026-12-02 review: round 2 verdict DONE (2 rounds; fix f4a5114); summary written → learn
- 2026-12-02 learn: brain updated (conventions, project, architecture, abstractions, learnings) → done
- 2026-12-02 done: merged origin/main (priority #26) as a5ce2b6, checks green (e2e 56), PR #27 opened
- 2026-12-02 done: rebased onto origin/main c7a42d4 (drag-reorder #25) as 6a4811f (13 commits, linear; backup branch dependencies-pre-rebase); checks green (e2e 76); force-pushed with lease, PR #27 MERGEABLE, description updated
