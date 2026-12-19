---
slug: sync-service
title: SyncService API and the relay worker
source: ADR 0030 (docs/adr/0030-sync-transport-and-pairing.md), mobile roadmap feature 5
size: large
max_rounds: 5
mode: lean
phase: plan
gates: { spec: approved, design: approved, plan: approved }
branch: sync-service
target: mobile
base: 8c3d9c4b3b14266d395489ecfb020f37e0d2e611
slice:
review_round: 0
pr:
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile 8c3d9c4 (target mobile), after device-undo (#69) merged.
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: spec approved (31 ACs, full format, size large) → design
- 2026-12-19 design: approved (sqlitedb extract, ADR 0034, spec refinements) → plan
- 2026-12-19 plan: approved in lean mode (8 slices: 0, E1, 1-6); user kept lean over the full-mode recommendation
