---
slug: android-calendar
title: Android calendar (month view, jump to any date)
source: mobile roadmap feature 15
size: medium
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: android-calendar
target: mobile
base: b9c807a4ced413627a7a1e2cbf00d14c3c20d2ae
slice:
review_round: 2
pr: https://github.com/nacx/dayplan/pull/81
created: 2026-12-22
updated: 2026-12-22
---
## Log
- 2026-12-22: worktree created at origin/mobile b9c807a (target mobile), after android-gestures (#79) and #80 merged.
- 2026-12-22 spec: explored desktop calendar (list/week/month, DayCell counts, drag between days), Android header (TodayScreen.kt Header), DragLayer chip; size medium, lean format
- 2026-12-22 spec: gate approved (24 ACs); phase → design
- 2026-12-22 design: gate approved (combined visual design v2: C header, B tabs/cards/dots, A nest tab); ADR 0044 to be written in build; phase → plan
- 2026-12-22 plan: gate approved in lean mode (11 slices)
- 2026-12-22 build: base in sync with origin/mobile (b9c807a); phase → build
- 2026-12-22 build: slice 0 contracts ✓ 3459a4c
- 2026-12-22 build: E1 2e5c961, E2 fecceeb, slice 1 4a4d62d (acceptance run pending the test writer)
- 2026-12-22 build: slice 2 e688aa3 (cross-day drops; gestures errors_test inverted; ADR 0044)
- 2026-12-22 build: slice 3 0b55afe (header; AC-19/20 device runs pending the writer's classes)
- 2026-12-22 build: slice 4 0d53ee6 (week agenda; device AC-1/3/4/5(reminder)/11/19 green; AC-10 drag part → slice 5; AC-5 foreground-grid → slice 6)
- 2026-12-22 build: slice 5 40218fb (week drags, nest tab; device AC-6..10, AC-21 + GesturesTest 20/20 green; writer fixed AC-9 test ordering 40fca61)
- 2026-12-22 build: slice 6 c7ad121 (month grid, cell drops, Move to day; JVM 228/228; device AC-5/13/15/16/17/18/20 + Gestures/Editing green)
- 2026-12-22 build: slice 7 bf6c1c4 (a11y 5/5; perf on dayplan-spike: Day↔Week 70, week step 77, grid open 97, month page 61, pick 83 ms, cross-day drop 12 ms in-app; week-drag jank test blocked by an AVD injection problem that fails origin/mobile's GesturesPerfTest.ac30 too)
- 2026-12-22 build: slice 8 5cade95 (docs); full device suite on Medium_Phone_API_37.0: 152/152 (the 19 sync tests with `make android-peer`); real app checked via the accessibility tree (Week, grid, Move to day…); full toolchain green (lint, test, breaking, check clean, android-test); phase → review
- 2026-12-22 review r1: FIX (FX-1 delete in any Week section, FX-2 stale month-cell targets, FX-3 Week rows' TalkBack moves)
- 2026-12-22 review: r2 DONE (2 rounds); phase → learn
- 2026-12-22 learn: promoted to project.md (combined prototype gate), conventions.md (API period views/validation; Compose layout state + idle frame loops), architecture.md (period views, DropTask dispatch), abstractions.md (Android calendar table), learnings.md (Mac-rule ports, multi-day screens, known flakes); phase → done
- 2026-12-22 pr: https://github.com/nacx/dayplan/pull/81 (into mobile)
