---
slug: priority-filter
title: Filter tasks by priority
source: https://github.com/nacx/dayplan/issues/30
size: small
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: priority-filter
base: b37e0e8
slice:
review_round: 3
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/46
created: 2026-12-05
updated: 2026-12-06
---
## Log
- 2026-12-05 spec: feature created from issue #30, worktree at /Users/nacx/src/git-worktrees/dayplan-priority-filter (base 0253546)
- 2026-12-05 spec: explored code; sized small (UI-only projection, no API change), lean format
- 2026-12-05 spec: interview done (3 batches); filter = clickable #32 counter + digit keys; depends on priority-marker (#32)
- 2026-12-05 spec: spec approved (15 ACs, small, lean); depends on priority-marker #32's counter
- 2026-12-05 design: user chose option 1 (pressed counter) and an optional priority on AddTask; spec revised (non-goal + AC-12 undo + AC-16)
- 2026-12-05 design: approved (option 1 pressed counter; PriorityFilter + prioGrace; AddTaskRequest.priority = 6; arch review 3 major + 3 minor and api review 1 minor, all fixed; no ADR)
- 2026-12-05 plan: approved (5 slices: 0 contracts, 1 AddTask priority, 2 list filter, 3 grace+add, 4 grids/Esc)
- 2026-12-05 plan: synced base 0253546 → d0e8f45 (notes-icon-opens #37; touches TaskRow, command/keyboard specs, not the design's paths)
- 2026-12-05 build: paused before slice 0, waiting for priority-marker (#32) to merge to main (user choice)
- 2026-12-06 build: #32 merged (#41); synced base d0e8f45 → 5d6fa8e (also subtasks #40, swipe #38, markdown-notes #39, reminders #42); re-validating design before slice 0
- 2026-12-06 spec: back from build: main now renders subtasks (#40) and swipe previews (#38), and AddTask field 6 is taken. Revising spec, design and plan (user chose to mirror the `/` rule for subtasks)
- 2026-12-06 spec: revision approved (AC-17 subtasks, AC-18 reminder reveal, swipe previews)
- 2026-12-06 design: revised for main 5d6fa8e (tree.rows also, field 7, add(parent, priority), peeks, reveal, generic hide); architecture re-review running
- 2026-12-06 design: revision approved (arch r2: 1 blocking, 1 major, 3 minor; all fixed)
- 2026-12-06 plan: revision approved; base 5d6fa8e up to date; build starts
- 2026-12-06 build: slice 0 contracts ✓ 0b91e96 (lint + test verified)
- 2026-12-06 build: acceptance tests f5796ca (AC-16; 3 expected failing)
- 2026-12-06 build: slice 1 ✓ 84fbb5d, AC-16 green
- 2026-12-06 build: slice 2 ✓ 0e27f43, AC-1,2,3,4,8,9,10,14,15,17 green (minor deviations in implementation-notes)
- 2026-12-06 build: slice 3 ✓ 8def056, AC-11 (list) and AC-12 green; full e2e 279 passed
- 2026-12-06 build: slice 4 ✓ a82f709, AC-5,6,7,13,18 + AC-11 week green; full e2e 286 passed; all ACs green
- 2026-12-06 build: done (6 commits, full toolchain green); review starts
- 2026-12-06 review: round 1 FIX (TEST-1 major + 3 minors; 5 minors deferred)
- 2026-12-06 review: round 1 fix eff029d (FX-1..FX-5)
- 2026-12-06 review: round 2 FIX (TEST-1 major: grid bar-Esc untested; onclear required)
- 2026-12-06 review: round 2 fix 4b54029
- 2026-12-06 review: round 3 DONE (3 rounds; 2 majors fixed, 7 minors deferred)
- 2026-12-06 learn: promoted 3 conventions items, 2 project learnings, 2 global learnings; ADR 0020 amended (a57e61b); real app launch ok (ui ready, no errors); done
- 2026-12-06 pr: user asked to rebase onto latest main (b37e0e8: statuses #43, link glyph #44, recurrence #45) and open the PR; rebase in progress (implementer)
- 2026-12-06 pr: rebased onto main b37e0e8 (9 commits kept, no adaptation; full e2e 334 passed); opened https://github.com/nacx/dayplan/pull/46
- 2026-12-06 pr: CI e2e (Linux runner) failed 2 tests: Meta+a select-all and a two-step peek assertion; fixed in b98f5fe and pushed
