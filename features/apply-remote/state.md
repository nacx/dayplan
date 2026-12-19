---
slug: apply-remote
title: Merge remote group writes (ApplyRemote) and normalize invariants on read
source: ADR 0029 (docs/adr/0029-sync-model.md), mobile roadmap feature 3
size: large
max_rounds: 5
mode: lean
phase: plan
gates: { spec: approved, design: approved, plan: approved }
branch: apply-remote
target: mobile
base: 4c4b86b01aaf2e62955e32705947fb5100b59b75
slice:
review_round: 0
pr:
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile 4c4b86b (target mobile), after sync-store (#66) and occurrence-ids (#67) merged.
- 2026-12-19 spec: mode unset → full (requested: riskiest change in ADR 0029, needs property tests)
- 2026-12-19 spec: mode full → lean (requested: all mobile features lean)
- 2026-12-19 spec: approved (29 ACs, lean mode); clock-clamp divergence found and fixed by per-group floor
- 2026-12-19 design: approved after 2 critique passes (19 findings fixed); 6 spec revisions applied
- 2026-12-19 plan: approved (13 slices, lean)
