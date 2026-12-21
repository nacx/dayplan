---
slug: android-gestures
title: Android gestures (drag to reorder, swipe actions, day navigation)
source: mobile roadmap feature 14; android-today and android-editing deferrals
size: medium
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: android-gestures
target: mobile
base: 72283e5021079127e4b32356bed095528949aacb
slice: 8
review_round: 2
pr: https://github.com/nacx/dayplan/pull/79
created: 2026-12-21
updated: 2026-12-21
---
## Log
- 2026-12-21: worktree created at origin/mobile 72283e5 (target mobile), after android-alarms (#78) merged.
- 2026-12-21 spec: sized medium, lean spec format
- 2026-12-21 spec: gate approved (30 ACs) → design
- 2026-12-21 design: gate approved (DropTask with the Mac's Drop shape, WatchDay day, visual A header+swipe / B drag; 2 critique rounds) → plan
- 2026-12-21 plan: gate approved (9 slices, lean)
- 2026-12-21 build: base in sync with origin/mobile 72283e5; build starts
- 2026-12-21 build: slice 0 contracts 786c6d5
- 2026-12-21 build: slice 1 day views 1b9e8aa (acceptance AC-6/AC-7 checked once the test writer commits)
- 2026-12-21 build: slice 2 DropTask 49617c6 (test writer's 23 Go acceptance tests pass against it, uncommitted yet)
- 2026-12-21 build: acceptance tests 3b83133 (test writer); slice 3 day navigation 5d7ec68 (JVM AC-1/2/3/7/8/9 + device AC-1..5, 7, 8, 9 green on dayplan-spike)
- 2026-12-21 build: slice 4 drops on the phone 15c8d01 (JVM 24/27 green; the 3 left are slice 6 swipes; device AC-27 waits for slice 6's Mark done/Delete actions)
- 2026-12-21 build: slice 5 drag 74e63d4 (device AC-10, 11, 12, 14, 20 green; EditingTest/TodayTest green but the known ac14 time bomb)
- 2026-12-21 build: slice 6 swipes 595b08f (JVM 27/27; device AC-22, 24, 25, 26, 27 green)
- 2026-12-21 build: slice 7 a11y/motion/perf 92282f6 (AC-28, 29 green; AC-30 on the benchmark AVD: drops 8 ms, swipes ~16 ms in-app, drag 0.1–0.2 % janky, day change ~60 ms; Nord 4 human check pending)
- 2026-12-21 build: slice 8 docs 04cc4a1; full make android-test-device: 126 tests, 2 failures, both pre-existing (TodayA11yTest.ac20 14:30 time bomb; AccessTest.ac12 Settings back-navigation flake, fails 2/3 on the slice-0 build too)
- 2026-12-21 build: done; full toolchain green (make test, lint, check, breaking vs origin/mobile, android-test, e2e 407 passed; device 126 with 2 pre-existing failures) → review
- 2026-12-21 review: round 1 FIX (PRAC-1 foreground reset on rotation/Sync return; UX-1 swipe contrast; 3 minors)
- 2026-12-21 review: round 1 fixes 8470449 (FX-1..5)
- 2026-12-21 review: round 2 DONE (FX-1..5 verified; UX-1 r2 rejected as the spec's rule; 4 deferrals)
- 2026-12-21 review: done → learn
- 2026-12-21 learn: promoted architecture (WatchDay day, Drops ADR 0043, Predict order), abstractions (gestures table + LocalDate→Date duplicate), conventions (lifecycle/gesture/colour rules), project.md (gesture prototype play buttons), project learnings (perf entry extended; porting + device-test traps), global (Compose lessons) → done
- 2026-12-21 pr: opened https://github.com/nacx/dayplan/pull/79 (base mobile)
