---
slug: sync-store
title: Sync-capable store (replica clock, group stamps, outbox, tombstones)
source: ADR 0029 (docs/adr/0029-sync-model.md), mobile roadmap feature 1
size: large
max_rounds: 5
mode: lean
phase: plan
gates: { spec: approved, design: approved, plan: approved }
branch: sync-store
target: mobile
base: 186dc017bf1b0ae7d6fdf80da712024251188caa
slice:
review_round: 0
pr:
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile 186dc01 (target mobile).
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: approved (25 ACs, size large, full format)
- 2026-12-19 design: started
- 2026-12-19 design: architecture critique r1 — 2 major (frozen seed, codec placement) + 3 minor fixed; created_at question to gate
- 2026-12-19 design: approved (created_at carried in alive)
- 2026-12-19 plan: started
- 2026-12-19 plan: approved (6 slices), mode stays lean (user)
