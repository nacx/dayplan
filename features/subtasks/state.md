---
slug: subtasks
title: Subtasks
source: https://github.com/nacx/dayplan/issues/8
size: large
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: subtasks
base: 9f42b7dd50d340515864e5feda3032a4ea27bde2
slice:
review_round: 3
max_rounds: 10
created: 2026-12-02
pr: https://github.com/nacx/dayplan/pull/40
updated: 2026-12-02
---
## Log
- 2026-12-02 spec: feature created from issue #8, worktree at /Users/nacx/src/git-worktrees/dayplan-subtasks (base c7a42d4)
- 2026-12-02 spec: spec.md written (full, 32 ACs), gate approved
- 2026-12-02 design: design.md written, critiqued (architecture + API), all findings fixed, gate approved with spec amendments (AC-4 code, last subtask)
- 2026-12-02 plan: plan.md written (13 slices), gate approved
- 2026-12-02 plan: synced base to f81452d9614083eb1d6379f750f6ded689eebd0d (brings dependencies #27: ADR 0018, migration 0002, Task fields 14/15, links in core/undo/UI)
- 2026-12-02 build: user confirmed the design holds on the new base (#27 merged)
- 2026-12-02 build: slice 0 contracts committed cc4952a, green (lint/test/check/breaking)
- 2026-12-02 build: PAUSED by the user (needs tokens elsewhere); acceptance-test writer stopped mid-run, its uncommitted files left in the worktree. Resume only when the user says so: rerun the acceptance-test writer, then slice 1.
- 2026-12-05 build: RESUMED by the user. Test writer relaunched; 3 visual design options to be shown and chosen before the UI slices (7+).
- 2026-12-05 build: acceptance tests committed 7d3342d (AC-1..21, all expected-failing; README lists 32 ACs); design-options.html published
- 2026-12-05 build: slice 1 committed 4a98b38, green; AC-20 partly green (CollapsedParent waits for slice 4)
- 2026-12-05 build: slice 2 committed 495bcf6, green (bench: pre-existing BenchmarkSearchLinkCandidates failure on main; writes slower but in budget)
- 2026-12-05 build: bench fix c5d1a60; slice 3 committed 169fcee (cascades + parent→children index), green incl. make bench; writes back to pre-slice-2 cost
- 2026-12-05 build: slice 4 committed 3817cfc, green; acceptance AC-1,2,4,5,6,7,10,14-21 green; move cases (AC-3 move row, 8 moves, 11, 12, 13) wait for slice 5
- 2026-12-05 build: slice 5 committed f41db79; ALL acceptance tests green (AC-1..21); make test/lint/check/bench green
- 2026-12-05 build: core refinement a75bf8b (reorder under done parent); slice 6 committed e4286d5 (store, cascade mirror, multi-task undo; fixed a pre-existing UndoMirror run bug), green incl. e2e 76/76
- 2026-12-05 build: slice 7 committed 3152ca5 (Outline rows, count/collapse, notes above), green incl. e2e 81/81; AC-22/23/24 green
- 2026-12-05 build: slice 8 committed a6ec371 (Tab/Shift+Tab, nudge, sideways slide), green incl. e2e 85/85; AC-25/26 green
- 2026-12-05 build: slice 9 committed f241b6b (typing flows), green incl. e2e 90/90; AC-27/32 green. Bar Tab moves text into an inline nested line (flagged to user)
- 2026-12-05 build: slice 10 committed e324bd8 (Alt+arrows in parent, parent blocks), green incl. e2e 91/91; AC-29 green
- 2026-12-05 build: slice 11 committed 6437a1f (drag to nest/un-nest), green incl. e2e 95/95 on a private port (E2E_PORT=4877; the shared 4791 clashed with other worktrees); AC-30 green; real-app drag = human step
- 2026-12-05 build: slice 12 committed 79b2974 (filter context, complete by keys); ALL slices done. Full toolchain green: lint, test, build, check, bench, e2e 98/98 (private port). origin/main moved 3 PRs (#29 week/month, #37 notes icon, #38 swipe): merge preview conflicts in proto/gen, ADR 0013/0017, core planner/undo, dnd/order/flip, TaskList/TaskRow, store, tokens.
- 2026-12-05 build: done. Full toolchain green on 50315dc (lint, test, build, bench, check; e2e 220/222, the 2 failures are @perf frame-gap tests that CI excludes and that main also misses under load). Phase → review.
- 2026-12-05 review: base for review = 9f42b7dd50d340515864e5feda3032a4ea27bde2 (merge-base with origin/main after the two merges)
- 2026-12-06 review: round 1 verdict FIX (0 blocking, 1 major CONS-1, ~20 minor); fix brief FX-1..FX-7, 10 deferred, perf rejected (settled)
- 2026-12-06 review: round 1 fixes committed 8e71318; verified lint/test/check green
- 2026-12-06 review: round 2 verdict FIX (1 major: AddTask retry doc over-promises after a delete); doc-only fix + test
- 2026-12-06 review: round 2 fix committed beffc40; verified lint/test/check green
- 2026-12-06 review: round 3 verdict DONE; summary in review/summary.md. Phase → learn.
- 2026-12-06 learn: promoted to abstractions.md (subtask core/UI pieces), architecture.md (Subtasks ADR 0019, Moves), conventions.md (fixture/rejection guards, checklists, e2e notes), learnings.md (spec, design); factory feedback filed. Phase → done.
- 2026-12-06 done: PR opened https://github.com/nacx/dayplan/pull/40
