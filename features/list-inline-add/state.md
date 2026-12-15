---
slug: list-inline-add
title: Add a task in place by clicking below the last task in the list view
source: "in the list view, I want a similar behavior as in the Week or calendar views: when clicking int he list view below the last task, I want to eba ble to add a new task in-place"
size: small
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: list-inline-add
base: f49bbf0f202cb47180969f5ee57a439c9ee69981
slice: 2
review_round: 2
max_rounds: 5
pr: https://github.com/nacx/dayplan/pull/63
created: 2026-12-15
updated: 2026-12-15
---
## Log
- 2026-12-15 spec: feature created, worktree from origin/main f49bbf0
- 2026-12-15 spec: gate approved (12 ACs, size small, lean)
- 2026-12-15 design: user picked prototype option B and extended the hint to week/month; spec amended (AC-13, AC-14)
- 2026-12-15 design: gate approved (AddArea extract, option B hint in all views, no ADR)
- 2026-12-15 plan: gate approved (4 slices, lean)
- 2026-12-15 build: start (base f49bbf0 up to date)
- 2026-12-15 build: slice 0 contracts 3178552
- 2026-12-15 build: acceptance tests e9d6ea1 (21 e2e); slice E1 extract e955465 (calendar-views, calendar-drag, priority-filter e2e 69/69)
- 2026-12-15 build: slice 1 13ca365 (AC-1..12 green; full e2e 398 passed, perf fails reproduce worse on main f49bbf0 under load)
- 2026-12-15 build: slice 2 475e6c2 (21/21 feature e2e; full e2e 402 passed, 4 @perf fail worse on main under load)
- 2026-12-15 build: done; real bundle launched with fresh DB: ui ready, no ui error. Human hover check pending (light/dark).
- 2026-12-15 review: r1 FIX (FX-1 test the fit path; TEST-2, ARCH-1/UI-1, CONS-1 deferred)
- 2026-12-15 review: r1 fix 01a3f53 (FX-1 test + mutation-checked; geometry comments)
- 2026-12-15 review: r2 DONE (2 rounds); deferred TEST-2, CONS-1
- 2026-12-15 learn: promoted AddArea + focus.ts (abstractions), focus debt row (conventions), negative-tests/e2e-pitfalls lesson (learnings); dropped Svelte children gotcha, hint geometry rule
- 2026-12-15 done: PR https://github.com/nacx/dayplan/pull/63
