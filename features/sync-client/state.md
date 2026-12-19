---
slug: sync-client
title: Sync client wiring replicas to the worker, with a desktop-to-desktop e2e
source: ADR 0029/0030, mobile roadmap feature 6
size: large
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: sync-client
target: mobile
base: 66ebdd19b832cc719682e57a1e1e0621027859b9
slice: 7
review_round: 2
pr: https://github.com/nacx/dayplan/pull/71
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile 66ebdd1 (target mobile), after sync-service (#70) merged.
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: spec approved (26 ACs, size large, full format) → design
- 2026-12-19 design: approved (ADR 0035 amends 0003 for the adapter storage port; 6 spec refinements) → plan
- 2026-12-19 plan: approved in lean mode (12 slices; full mode declined)
- 2026-12-19 build: base up to date with origin/mobile (66ebdd1); build starts
- 2026-12-19 build: slice 0 contracts — 9d3eabb
- 2026-12-19 build: slice E1 extract pinned client + bearer — e54f107
- 2026-12-19 build: slice E2 extract harness.History — 06076a2
- 2026-12-19 build: slice E3 harness (Proxy, Calls, Desktop, RunSync) — 897447c
- 2026-12-19 build: slice 1 store sync state — c67ebe8
- 2026-12-19 build: acceptance tests 50940ab (test writer); slices 2 536d0b5, 3a cdf02ce, 3b dfe43b4, 4 689183e, 5a a9caba8, 5b ed3b82e (refused records dropped+reported: user decision), 6 250307b, 7 483fb8f
- 2026-12-19 build: fixes f266aab (AC-12, AC-19) and 2460717 (value caps derived: user decision); all 26 ACs green
- 2026-12-19 build: full toolchain green (check, lint, test, e2e 401 passed) + real-app check → review
- 2026-12-19 review: round 1 FIX (FX-1 https only, FX-2 log lines, FX-3 one state derivation; 11 minors deferred)
- 2026-12-19 review: round 1 fix 3313bbc; round 2 DONE (4 minors deferred) → learn
- 2026-12-19 learn: learnings promoted (architecture, abstractions, conventions, project + global learnings) → done
- 2026-12-19 pr: https://github.com/nacx/dayplan/pull/71 (→ mobile)
