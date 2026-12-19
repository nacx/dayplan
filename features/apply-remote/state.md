---
slug: apply-remote
title: Merge remote group writes (ApplyRemote) and normalize invariants on read
source: ADR 0029 (docs/adr/0029-sync-model.md), mobile roadmap feature 3
size: large
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: apply-remote
target: mobile
base: 4c4b86b01aaf2e62955e32705947fb5100b59b75
slice:
review_round: 3
pr: https://github.com/nacx/dayplan/pull/68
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
- 2026-12-19 build: base in sync with origin/mobile 4c4b86b; build starts
- 2026-12-19 build: slice 0 contracts c4facaf; test-writer launched
- 2026-12-19 build: all 13 slices committed (c4facaf..89dabac) + acceptance tests 534e9d4; full toolchain green; e2e 401 passed
- 2026-12-19 review: r1 FIX (combined + security + ux): FX-1 bound remote stamps; 6 minors deferred
- 2026-12-19 review: r2 FIX (stamp bound round trip); user chose refusing the local write at the limit
- 2026-12-19 review: r3 DONE (3 rounds, lean); final e2e 401 passed; 7 minors deferred
- 2026-12-19 learn: promoted architecture (merge + effective state, undo/bookkeeping step rule, FK rule updated), abstractions (HLC row fixed; decoders, validators, normalize, merge seam, replica harness), learnings (replicated merge rules; sync spec precision), global (untrusted HLC stamps); dropped: test-writer scratch-worktree note
- 2026-12-19 pr: opened https://github.com/nacx/dayplan/pull/68 (apply-remote → mobile)
