---
slug: android-calendar
title: Android calendar (month view, jump to any date)
source: mobile roadmap feature 15
size: medium
max_rounds: 5
mode: lean
phase: plan
gates: { spec: approved, design: approved, plan: approved }
branch: android-calendar
target: mobile
base: b9c807a4ced413627a7a1e2cbf00d14c3c20d2ae
slice:
review_round: 0
pr:
created: 2026-12-22
updated: 2026-12-22
---
## Log
- 2026-12-22: worktree created at origin/mobile b9c807a (target mobile), after android-gestures (#79) and #80 merged.
- 2026-12-22 spec: explored desktop calendar (list/week/month, DayCell counts, drag between days), Android header (TodayScreen.kt Header), DragLayer chip; size medium, lean format
- 2026-12-22 spec: gate approved (24 ACs); phase → design
- 2026-12-22 design: gate approved (combined visual design v2: C header, B tabs/cards/dots, A nest tab); ADR 0044 to be written in build; phase → plan
- 2026-12-22 plan: gate approved in lean mode (11 slices)
