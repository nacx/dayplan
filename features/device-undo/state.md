---
slug: device-undo
title: Per-device undo that drops steps touched by remote changes
source: ADR 0029 (docs/adr/0029-sync-model.md, "Undo stays per device", amends ADR 0013), mobile roadmap feature 4
size: small
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: device-undo
target: mobile
base: e775f1673bc12f319dfc28df023f6e1efa98c952
slice: 2
review_round: 1
pr: https://github.com/nacx/dayplan/pull/69
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile e775f16 (target mobile), after apply-remote (#68) merged.
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: approved (13 ACs, size small, lean format) → design
- 2026-12-19 design: critique fixed ARCH-1..5; approved → plan
- 2026-12-19 plan: approved (3 slices, lean)
- 2026-12-19 build: base up to date with origin/mobile → build
- 2026-12-19 build: slice 0 contracts 899be68
- 2026-12-19 build: acceptance tests 85f8289 (AC-7 substituted); AC-4/AC-7 scenarios amended (user); slice 1 core drop + ADR 9b75d1d, AC-1..11 green
- 2026-12-19 build: slice 2 UI mirror 673f283, AC-12 green; full toolchain running
- 2026-12-19 build: full toolchain green (make test; e2e 404 passed; 3 @perf specs flaky at load 5-6, also failing on base e775f16 UI; reorder-perf:120 passed 2/3 alone) → review
- 2026-12-19 review: r1 DONE (combined + api; 4 minor deferred) → learn
- 2026-12-19 learn: 6 lessons promoted (architecture, abstractions, conventions x2, project learnings x2, global x1) → done
- 2026-12-19 done: PR #69 opened against mobile
