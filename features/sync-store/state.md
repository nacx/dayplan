---
slug: sync-store
title: Sync-capable store (replica clock, group stamps, outbox, tombstones)
source: ADR 0029 (docs/adr/0029-sync-model.md), mobile roadmap feature 1
size: large
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: sync-store
target: mobile
base: 186dc017bf1b0ae7d6fdf80da712024251188caa
slice: 5
review_round: 2
pr: https://github.com/nacx/dayplan/pull/66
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
- 2026-12-19 build: started (base up to date with origin/mobile)
- 2026-12-19 build: slice 0 contracts — 69f9ca2
- 2026-12-19 build: slice 1 domain clock + codec — c79f9eb (AC-23, AC-24 green)
- 2026-12-19 build: acceptance tests c919baf (20 tests, failing as expected)
- 2026-12-19 build: slice 2 schema + seed — ba3d4c8 (AC-20, AC-21 green)
- 2026-12-19 build: slice 3 task writes — bb1f095 (AC-1–8, 15–17, 19 green; AC-18 moves to slice 4: its fixture links tasks)
- 2026-12-19 build: slice 4 tombstones — 202bf3d (AC-9–14, AC-18 green; all sync-store acceptance green)
- 2026-12-19 build: slice 5 bench + docs — aa628b7; full toolchain green (check, lint, test, e2e 401, breaking, bench); real-DB copy migrated identically
- 2026-12-19 review: started
- 2026-12-19 review: round 1 DONE (combined + security + ux); 3 minor deferred (HLC counter overflow, stale ADR 0032 wording, post-record failure test)
- 2026-12-19 review: round 1 deferred minors fixed (585774a); round 2 DONE, nothing deferred
- 2026-12-19 learn: started
- 2026-12-19 learn: promoted sync records + frozen seeds (architecture), sync abstractions, 2 project learnings; dropped UnknownID todo and global counter-overflow lesson (user)
- 2026-12-19 done
- 2026-12-19 pr: https://github.com/nacx/dayplan/pull/66
