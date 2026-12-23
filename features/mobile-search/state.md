---
slug: mobile-search
title: Search in the mobile app
source: free-text idea (user request)
size: medium
phase: review
gates: { spec: approved, design: approved, plan: approved }
branch: mobile-search
target:
base: 057fcc88ca3d3a0f240618472280fca7cd10f7af
slice: 5
created: 2026-12-23
updated: 2026-12-23
mode: lean
max_rounds: 5
---
## Log
- 2026-12-23: worktree created at origin/main 62a2642 (target main)
- 2026-12-23 spec: mode unset → lean (requested)
- 2026-12-23 spec: approved (17 ACs, size medium) → design
- 2026-12-23 design: approved (option B, SearchTasks RPC, ADR 0046 to be committed in docs/adr at slice 0 per repo convention) → plan
- 2026-12-23 plan: approved (7 slices, lean)
- 2026-12-23 build: synced base 62a2642 → 057fcc8 (#92 UI polish; TodayScreen 3-line month-grid change, no design impact)
- 2026-12-23 build: slice 0 contracts ba3b2fe
- 2026-12-23 build: E1 c60e3fa, slice 1 core SearchTasks a1049e0 (bench: 4 ms all-title, 7 ms notes-only, RPC 4.2 ms for 200 matches)
- 2026-12-23 build: acceptance tests 0a4453a; slice 2 Android model d26a1f3; AC-13 parent-look settled (expanded)
- 2026-12-23 build: slice 3 overlay a1e5151 (device: AC-1,2,8,9,10,15 green); test helper fix a52ee36
- 2026-12-23 build: slice 4 reveal 0ff0b67 (device SearchTest 16/16, RevealTest 3/3; JVM all green); test setup fixes 43c9824
- 2026-12-23 build: slice 5 docs 66ec5d6; make lint/test/check green, android-test green; full device suite running
- 2026-12-23 review: start (full device suite still running; its result is folded into round 1)
