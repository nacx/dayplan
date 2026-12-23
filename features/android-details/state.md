---
slug: android-details
title: Android task details (notes, links, subtasks, series, reminders, rename)
source: mobile roadmap feature 16; earlier android deferrals; user polish requests
size: large
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: android-details
target: mobile
base: c163f38bd6e793ae21182a5a8677b3e6279edd5f
slice: 11
review_round: 2
pr: https://github.com/nacx/dayplan/pull/85
created: 2026-12-22
updated: 2026-12-22
---
## Log
- 2026-12-22: worktree created at origin/mobile d046b2f (target mobile), after android-calendar (#81) merged.
- 2026-12-22 spec: split — polish items moved to new feature android-polish (ships first); this feature paused at spec with 4 interview answers settled; resume after android-polish merges (sync base first).
- 2026-12-22 spec: resumed after android-polish (#83) merged; fast-forwarded d046b2f → c163f38 (origin/mobile, also #82).
- 2026-12-22 spec: gate approved (26 ACs, full format, size large) → design.
- 2026-12-22 design: gate approved (option B full page; WatchTask; ADR 0045 to write in build) → plan.
- 2026-12-22 plan: gate approved in lean mode (13 slices: 0, E1, 1–11).
- 2026-12-22 build: base up to date (c163f38) → build.
- 2026-12-23 build: slice 0 contracts committed f200990.
- 2026-12-23 build: slice 1 task view in the core committed df44c0b; AC-12 amended to three tasks (user).
- 2026-12-23 build: slice 2 presets + checklist toggle committed d2126ad.
- 2026-12-23 build: E1 599a949, slice 3 pending/predict 468e8b4; side PR agent fixing 3 pre-existing Android test flakes (user).
- 2026-12-23 build: slices 4+5 (detail page, notes) committed 8da6a67; AAR rebuild lesson logged.
- 2026-12-23 build: slice 6 subtasks committed 0a86fb5 (AC-7/8/9 device green); completed subtasks follow the list toggle (user).
- 2026-12-23 build: slice 7 links committed (AC-10..13 device green).
- 2026-12-23 build: slice 8 repeat committed (AC-14 device green).
- 2026-12-23 build: slice 9 reminders committed (AC-15..19, 21, 22 device green).
- 2026-12-23 build: slice 10 a11y/motion/perf committed (AC-23..25 green, perf in-app); side PR #84 opened for pre-existing flakes.
- 2026-12-23 build: slice 11 docs/wrap-up done (0768116, 9584705); full toolchain green; device 205/211 (6: pre-existing/flaky, not this feature); real app checked → review.
- 2026-12-23 review: round 1 FIX (SPEC-1 blocking; PRAC-2, PRAC-1, ARCH-1, SPEC-2 major; SEC-1; checks baseline) — conductor fixing.
- 2026-12-23 review: round 2 DONE (fixes 001886f); summary written → learn.
- 2026-12-23 learn: promoted architecture (entity view), conventions (streams, stored-value rule, device-test rules), abstractions (task detail section), project learnings (cycle ACs, perf in-app, overlays/notices), global (Compose stacks/typed fields) → done.
- 2026-12-23 pr: opened https://github.com/nacx/dayplan/pull/85 (android-details → mobile).
