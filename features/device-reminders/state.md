---
slug: device-reminders
title: Reminders across devices (synced consumption, late-reminder hold, WatchNextReminder)
source: ADR 0031 (docs/adr/0031-reminders-across-devices.md), mobile roadmap feature 8
size: medium
max_rounds: 5
mode: lean
phase: plan
gates: { spec: approved, design: approved, plan: approved }
branch: device-reminders
target: mobile
base: 0001521e61189f45228b5f8d8c0ac836a3ae8093
slice:
review_round: 0
pr:
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile 0001521 (target mobile), after mac-hub-pairing (#72) merged.
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: approved (22 ACs, size medium, lean format) → design
- 2026-12-19 design: approved (core.Syncer + UseSyncer, hold in fireDue, syncclient pass numbering, WatchNextReminder; ADR 0037 committed in build per repo convention) → plan
- 2026-12-19 plan: approved (5 slices, lean)
