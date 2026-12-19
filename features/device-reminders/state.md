---
slug: device-reminders
title: Reminders across devices (synced consumption, late-reminder hold, WatchNextReminder)
source: ADR 0031 (docs/adr/0031-reminders-across-devices.md), mobile roadmap feature 8
size: medium
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: device-reminders
target: mobile
base: 0001521e61189f45228b5f8d8c0ac836a3ae8093
slice:
review_round: 1
pr: https://github.com/nacx/dayplan/pull/73
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile 0001521 (target mobile), after mac-hub-pairing (#72) merged.
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: approved (22 ACs, size medium, lean format) → design
- 2026-12-19 design: approved (core.Syncer + UseSyncer, hold in fireDue, syncclient pass numbering, WatchNextReminder; ADR 0037 committed in build per repo convention) → plan
- 2026-12-19 plan: approved (5 slices, lean)
- 2026-12-19 build: base up to date with origin/mobile (0001521) → build
- 2026-12-19 build: slice 0 contracts — 37bf1b0
- 2026-12-19 build: slice 1 core hold — d3be3da
- 2026-12-19 build: slice 2 sync client Syncer — 681cbb0
- 2026-12-19 build: acceptance tests cb2d925 (22 ACs); slice 3 WatchNextReminder — 92b15f6, all 22 ACs green
- 2026-12-19 build: slice 4 docs + ADR 0037 — 334eb00
- 2026-12-19 build: done — lint, unit, acceptance (22/22; sync-client AC19 pre-existing load flake, reproduced on base), check, breaking, build, e2e 410/413 (3 @perf under load), app launch ui ready → review
- 2026-12-19 review: round 1 DONE (combined + security + api; 4 minors deferred) → learn
- 2026-12-19 learn: promoted architecture (hold, Syncer, WatchNextReminder), conventions (core logging exception, hold/stream test patterns), abstractions (FakeSyncer, Syncer/attempts), project (breaking base for mobile), learnings (holds vs next-wake + shutdown order; AC19 load flake) → done
- 2026-12-19 pr: https://github.com/nacx/dayplan/pull/73 (→ mobile)
- 2026-12-19 pr: CI lint failed on a pre-existing mobile issue (mdns stubs/consts unused under linux purego, from #72); fixed in 47ac718 fix(mdns)
- 2026-12-19 pr: CI test failed: AC-9 running-client race (9714fc4) and sync-client AC19 streak rule (d00d283, pre-existing); both fixed and pushed
