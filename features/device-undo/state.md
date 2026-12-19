---
slug: device-undo
title: Per-device undo that drops steps touched by remote changes
source: ADR 0029 (docs/adr/0029-sync-model.md, "Undo stays per device", amends ADR 0013), mobile roadmap feature 4
size: small
max_rounds: 5
mode: lean
phase: plan
gates: { spec: approved, design: approved, plan: approved }
branch: device-undo
target: mobile
base: e775f1673bc12f319dfc28df023f6e1efa98c952
slice:
review_round: 0
pr:
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile e775f16 (target mobile), after apply-remote (#68) merged.
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: approved (13 ACs, size small, lean format) → design
- 2026-12-19 design: critique fixed ARCH-1..5; approved → plan
- 2026-12-19 plan: approved (3 slices, lean)
