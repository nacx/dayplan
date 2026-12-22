---
slug: android-polish
title: Android header, drag landing and Day/Week switch polish
source: split from android-details (user polish requests after using android-calendar on the Nord 4)
size: medium
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: android-polish
target: mobile
base: d046b2fef8189c0859e19e6003cc42ff3da405aa
slice: 8
review_round: 3
pr: https://github.com/nacx/dayplan/pull/83
created: 2026-12-22
updated: 2026-12-22
---
## Log
- 2026-12-22: worktree created at origin/mobile d046b2f (target mobile); split out of android-details, ships before it.
- 2026-12-22 spec: sized medium → lean spec format
- 2026-12-22 spec: gate approved (17 ACs) → design
- 2026-12-22 design: options prototype published https://claude.ai/artifact/1q3QNS9vduTWvocJjXXkjq
- 2026-12-22 design: gate approved (combined prototype https://claude.ai/artifact/L7ctRdMEWLwqRTdFctbSga v3; 2 critique rounds resolved) → plan
- 2026-12-22 plan: gate approved (10 slices, lean)
- 2026-12-22 build: base in sync with origin/mobile d046b2f; build starts
- 2026-12-22 build: slice 0 contracts e59d550
- 2026-12-22 build: slice 3 snap rule cb7afd6 (done before E1 while the test writer works)
- 2026-12-22 build: slice 1 Today control and switch 5629a5a
- 2026-12-22 build: slice 2 date ladder b34aebf
- 2026-12-22 build: acceptance tests 8235a5e (29 JVM green at 1251591)
- 2026-12-22 build: slice 4 probe reading (E1 folded in, Week/month reading pulled forward) 7830b92
- 2026-12-22 build: slices 5–8 4ee0fe4 (card, Week/month presentation, landing label, haptics, docs)
- 2026-12-22 build: slice 8 done 6e45bbc (perf budgets met; AVD drag-jank + multithreaded flake pre-existing on mobile)
- 2026-12-22 build: done (make lint/test/android-test/check green; device today package green but pre-existing AVD flakes) → review
- 2026-12-22 review: r1 FIX (SPEC-1 card count, PRAC-1 grid+autoscroll, FX-3 green device run at HEAD)
- 2026-12-22 review: r1 fixes 181058f (FX-1, FX-2 + regression tests, CONS-1); FX-3 device runs in progress
- 2026-12-22 review: r2 FIX (FX-3: explain EditingTest.ac8 run-1 failure)
- 2026-12-22 review: r3 DONE → learn
- 2026-12-22 learn: promoted to conventions (drag landing/layout, frame-by-frame device tests), abstractions (Android polish), project (variant picker), learnings (known flakes, per-failure checks gate) → done
- 2026-12-22 pr: https://github.com/nacx/dayplan/pull/83
- 2026-12-22 pr: rebased onto origin/mobile b2d9e70 (#82 speedup-e2e); tests follow its no-sleeps rule (cbbe86a); force-pushed PR #83
