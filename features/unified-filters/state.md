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
slice: 3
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
- 2026-12-23 build: acceptance tests committed by test writer (37b0b56): mac e2e 24, fixture 20 cases, Android JVM 23, Android device (compiled)
- 2026-12-23 build: slice 3 done (d709576): vitest 1290, full e2e 431 passed (incl. unified-filters spec); @perf calendar-perf/reorder-perf fail on base 057fcc8 by the same margins at load 15-30 (base 54/51/54 ms vs feature 52/58/55 ms) — load, not a regression; make check clean; real app (throwaway DB) light+dark matches the prototype, log has no ui error
- 2026-12-23 build: incident — first real-app attempt sent keystrokes to the user's front window (app not frontmost); user told; retried with a per-keystroke frontmost-PID guard at the user's request
