---
slug: unified-filters
title: Unified task filters (priority + state) on mac and Android
source: free text (see handoff.md)
size: medium
mode: lean
phase: build
gates: { spec: approved, design: approved, plan: approved }
branch: unified-filters
target: main
base: 057fcc88ca3d3a0f240618472280fca7cd10f7af
slice: 2
review_round: 0
max_rounds: 5
pr:
created: 2026-12-23
updated: 2026-12-23
---
## Log
- 2026-12-23 spec: feature created from free-text idea, worktree at /Users/nacx/src/git-worktrees/dayplan-unified-filters (base 057fcc8)
- 2026-12-23 spec: mode unset → lean (flag)
- 2026-12-23 spec: sized medium → lean spec format
- 2026-12-23 spec: gate approved (24 ACs; selection mode deferred to design gate)
- 2026-12-23 design: options prototype (3 mac, 3 Android, single/multi switch) published https://claude.ai/artifact/62xEoyVopUBZnpdN2mswpq
- 2026-12-23 design: gate approved (rev 3; ADR 0047 to be committed in docs/adr during build, per project convention — BRAIN/decisions unused)
- 2026-12-23 plan: gate approved (slices 0, E1, 1-7; lean)
- 2026-12-23 build: base in sync with origin/main (057fcc8); build starts
- 2026-12-23 build: slice 0 contracts done (bb37929); make lint/test-unit/check/android-check green
- 2026-12-23 build: slice E1 StatusCheck extracted (3acff88); lint + task-statuses/blocker-reason e2e green
- 2026-12-23 build: slice 1 done (889968f): vitest 1260 green, priority-filter/priority-marker/shortcut-help/list-inline-add e2e green
- 2026-12-23 build: slice 2 done (ec324c4): vitest 1287, fixture rows+counts, priority-filter/priority-marker/shortcut-help/calendar-views/task-statuses/today-list e2e green; real-app look deferred to slice 3
