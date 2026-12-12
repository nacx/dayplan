---
slug: dock-badge
title: Dock badge with pending tasks; close keeps the app running
source: https://github.com/nacx/dayplan/issues/13
size: medium
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: dock-badge
base: bfa446f036e48ac1a4c7812b3e88f14c8f3e1d46
slice:
review_round: 2
max_rounds: 10
created: 2026-12-02
updated: 2026-12-02
---
## Log
- 2026-12-02 spec: feature created from issue #13, worktree at /Users/nacx/src/git-worktrees/dayplan-dock-badge (base bfa446f)
- 2026-12-02 spec: gate approved (9 ACs, lean); moving to design
- 2026-12-02 design: gate approved (API + architecture critiques applied; ADR to be committed in docs/adr in slice 0); moving to plan
- 2026-12-02 plan: gate approved (4 slices, no extraction)
- 2026-12-02 build: base in sync with origin/main; build started
- 2026-12-02 build: slice 0 contracts done (d3707fe), lint+test verified
- 2026-12-02 build: acceptance tests AC-1..AC-4 committed (37826fc), failing as expected
- 2026-12-02 build: slice 1 done (d813301), AC-1/AC-2 green, AC-5 core unit
- 2026-12-02 build: slice 2 done (2e66f17), AC-3/AC-4 green; watcher adds ~190µs per count-changing command at 10k tasks (design guessed tens of µs; within budget)
- 2026-12-02 build: snooze dropped from the count (user, via the architecture-tenets session); AC-5 withdrawn; spec/design/plan revised; slice 4 added
- 2026-12-02 build: slice 3 done (5c1f70b); full toolchain green; badge=10 and quit verified on the worktree bundle; close/Cmd+W/Dock-click/Cmd+Q need the human
- 2026-12-02 build: slice 4 done (91b0077); full toolchain green; build complete → review
- 2026-12-02 review: round 1 verdict FIX (FX-1 watcher fan-out on registration, FX-2 depguard for dockbadge, FX-3 docs/guards); deferred CONS-1, CONS-2, SPEC-1 residual race, UX-1, PRAC-5
- 2026-12-02 review: r1 fix committed (c931e07), green; round 2 started
- 2026-12-02 review: round 2 verdict DONE; PRAC-1 doc fixed at sign-off (c5243db); summary in review/summary.md → learn
- 2026-12-02 learn: promoted brain drift fixes + dock-badge abstractions, API int32/lowerCamelCase, shared acceptance helpers rule, test-clock extraction rule, shell verification recipe (project), latest-value fan-out (global); dropped the rest; feature done
- 2026-12-02 done: PR opened https://github.com/nacx/dayplan/pull/22 (manual installed-app checks listed as unchecked in the test plan)
