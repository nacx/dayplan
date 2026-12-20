---
slug: android-skeleton
title: Android app skeleton (Go core AAR, bridge, Compose shell, build and CI)
source: ADR 0028 (docs/adr/0028-android-shell.md), branch spike/android, mobile roadmap feature 9
size: large
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: android-skeleton
target: mobile
base: 90f57e58e38a31e15bbe624d7708be7e96ad31fe
slice: 8
review_round: 2
pr: https://github.com/nacx/dayplan/pull/74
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
- 2026-12-20 build: base up to date with origin/mobile; build starts
- 2026-12-20 build: slice 0 contracts 1f4d28b
- 2026-12-20 build: slice 1 toolchain 5b51299
- 2026-12-20 build: slice 2 bridge transport bf5f82b (acceptance check pending the test writer)
- 2026-12-20 build: slice 3 bridge sync wiring 191e414 (acceptance check pending)
- 2026-12-20 build: slice 4 kotlin core 63b9531 (device ACs pending)
- 2026-12-20 build: slice 5 shell/theme/packaging a449ad3 (verified on AVD; instrumented ACs pending)
- 2026-12-20 build: slice 6 android-perf target 779d5fe (run pending AC-21 test)
- 2026-12-20 build: slice 7 CI job c9cf4e5 (green run verified on the PR)
- 2026-12-20 build: slice 8 docs 86d33bc; AC-16 fix 32a3048; spec AC-4/9/13 amended; full toolchain green → review
- 2026-12-20 review: r1 FIX (PRAC-1 major; wrapper check, retry hint)
- 2026-12-20 review: r1 fixes 4f82b07
- 2026-12-20 review: r2 DONE → learn
- 2026-12-20 learn: promoted architecture (mobile/bridge, android app), conventions (Android, CI, Android testing), 1 project learning, roadmap android-sync, 1 global learning, 1 factory feedback → done
- 2026-12-20 done: PR https://github.com/nacx/dayplan/pull/74 (into mobile)
- 2026-12-20 done: CI android job failed on a fresh clone (no android/app/libs); fixed in d9939f7, verified in a clean clone
- 2026-12-20 done: CI green on 7ae0d29 (ci-checks pass) after fixing the Popover ResizeObserver loop that failed e2e on CI
