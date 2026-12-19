---
slug: occurrence-ids
title: Deterministic IDs for generated recurring occurrences
source: ADR 0029 (docs/adr/0029-sync-model.md, "Generated IDs are deterministic"), mobile roadmap feature 2
size: small
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: occurrence-ids
target: mobile
base: acc27ee6fc1b6423160eed6f41b0ac0c94cd1786
slice: 3
review_round: 1
pr: https://github.com/nacx/dayplan/pull/67
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile acc27ee (target mobile), after sync-store (#66) merged.
- 2026-12-19 spec: mode unset → lean (default)
- 2026-12-19 spec: gate approved (12 ACs, size small, lean format)
- 2026-12-19 design: architecture review r1 (2 major, 4 minor) all fixed
- 2026-12-19 design: gate approved
- 2026-12-19 plan: gate approved (4 slices, lean)
- 2026-12-19 build: base up to date with origin/mobile
- 2026-12-19 build: slice 0 contracts dce80e0
- 2026-12-19 build: slice 1 derived IDs a8acf39
- 2026-12-19 build: slice 2 revive d13d9c2
- 2026-12-19 build: slice 3 docs 336da63; waiting for acceptance tests
- 2026-12-19 build: done; acceptance tests f954b15, ADR 0022 fix e40ef31; lint, test, e2e (401) green
- 2026-12-19 review: r1 DONE (combined + security + ux; PRAC-1 minor deferred to feature 3)
- 2026-12-19 learn: 6 learnings promoted (architecture, abstractions, conventions x2, learnings, factory feedback); phase done
- 2026-12-19 done: PR https://github.com/nacx/dayplan/pull/67 (base mobile)
