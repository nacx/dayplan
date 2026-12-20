---
slug: android-skeleton
title: Android app skeleton (Go core AAR, bridge, Compose shell, build and CI)
source: ADR 0028 (docs/adr/0028-android-shell.md), branch spike/android, mobile roadmap feature 9
size: large
max_rounds: 5
mode: lean
phase: plan
gates: { spec: approved, design: approved, plan: approved }
branch: android-skeleton
target: mobile
base: 90f57e58e38a31e15bbe624d7708be7e96ad31fe
slice:
review_round: 0
pr:
created: 2026-12-20
updated: 2026-12-20
---
## Log
- 2026-12-20: worktree created at origin/mobile 90f57e5 (target mobile), after device-reminders (#73) merged.
- 2026-12-20 spec: mode unset → lean (requested)
- 2026-12-20 spec: spec.md written (large, full format, 25 ACs); gate waiting
- 2026-12-20 spec: gate approved → design
- 2026-12-20 design: design.md written; architecture critique (1 blocking, 6 major, 6 minor) all addressed; gate waiting
- 2026-12-20 design: gate approved (ADR 0038 written in build as docs/adr, per repo convention) → plan
- 2026-12-20 plan: plan.md written (9 slices incl. contracts); gate waiting
- 2026-12-20 plan: gate approved (lean)
