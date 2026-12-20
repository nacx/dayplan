---
slug: android-today
title: Android Today view (read-only)
source: ADR 0028, mobile roadmap feature 10
size: large
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: android-today
target: mobile
base: 79ee9b3c721c550d04d4849a0921ae93c4c72028
slice: 10
review_round: 2
pr: https://github.com/nacx/dayplan/pull/75
created: 2026-12-20
updated: 2026-12-20
---
## Log
- 2026-12-20: worktree created at origin/mobile 79ee9b3 (target mobile), after android-skeleton (#74) merged.
- 2026-12-20 spec: mode unset → lean (requested)
- 2026-12-20 spec: gate approved (23 ACs, full format) → design
- 2026-12-20 design: gate approved (WatchDay read model, option A, zone fix, ADR 0039; AC-16 amended, AC-24 added) → plan
- 2026-12-20 plan: gate approved (11 slices, lean)
- 2026-12-20 build: base in sync with origin/mobile (79ee9b3); build starts
- 2026-12-20 build: slice 0 contracts 0d9c08f
- 2026-12-20 build: slice 1 zone d72c093
- 2026-12-20 build: slice 2 core day view b6674f2
- 2026-12-20 build: slice 3 live views 404e74b
- 2026-12-20 build: slice 4 rows and labels 67b0276
- 2026-12-20 build: slice 5 view model aafc874
- 2026-12-20 build: acceptance tests 3563121 (test writer); slice 6 Today screen ded4414
- 2026-12-20 build: stream-timeout fix faa9ee4; slice 7 accessibility cfb7f8d
- 2026-12-20 build: slice 8 debug seed db5b57c
- 2026-12-20 build: slice 9 perf 8ac2ae5
- 2026-12-20 build: slice 10 docs + ADR 0039 c330d07
- 2026-12-20 build: done, toolchain green (e2e list-inline-add AC-4 flake pre-existing on base) → review
- 2026-12-20 review: r1 FIX (SPEC-1 blocking TalkBack title, PRAC-1 major background blank); 7 minors deferred
- 2026-12-20 review: r1 fix 6d926bd (FX-1 TalkBack title, FX-2 keep last view/scroll); uiautomator dump confirms row content-desc starts with the title
- 2026-12-20 review: r2 DONE → learn
- 2026-12-20 learn: promoted to architecture (bridge zone, Android app row, screen views), abstractions (WatchDay/DayView), conventions (stream kinds, Compose UI, client config, Android testing), project learnings (shared worktree with the test writer), global learnings (Go UTC on Android, connect-kotlin stream timeout, Compose a11y/loading/perf, JUnit runBlocking); e2e flake note dropped → done
- 2026-12-20 pr: https://github.com/nacx/dayplan/pull/75 (base mobile)
- 2026-12-20 pr: CI e2e failed on list-inline-add AC-4 (pre-existing flake, also on mobile's CI). Fixed in e367003: the test waited for no slide before measuring; now settled(page) — 5/5 local runs
