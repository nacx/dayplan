---
slug: recurring-tasks
title: Recurring tasks
source: https://github.com/nacx/dayplan/issues/9 (narrowed to recurrence + snooze removal; carried over from feature 'scheduling')
size: large
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: recurring-tasks
base: f0728f6b61f9f913c2d4289b66c8553c323d91d0
slice: I1
review_round: 4
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/45
created: 2026-12-05
updated: 2026-12-06
---
## Log
- 2026-12-05 spec: feature created from 'scheduling' (spec/design/settled carried over), worktree at /Users/nacx/src/git-worktrees/dayplan-recurring-tasks (base d0e8f45). Scope narrowed by the user during scheduling's plan phase: recurrence only (+ snooze removal); schedule/postpone dropped. Spec and design to be revised, not rewritten.
- 2026-12-05 spec: revised spec approved (24 ACs: recurrence, links copied, snooze removal, r/glyph popover); phase → design (revise the carried-over design).
- 2026-12-05 design: design.md revised for the narrowed scope (old copy design.scheduling.md); fresh architecture + API critique running.
- 2026-12-05 design: r1 critique fixed (nesting any series task, MoveTask docs, event widening, diagram, index/FK/popover notes); user chose a separate Series message in the API (spec amended: AC-1, AC-2, AC-12); r2 API critique running before closing the gate.
- 2026-12-05 design: gate approved (Series message chosen by user; r2 API findings applied); brain note decisions/recurring-tasks-series.md; phase → plan.
- 2026-12-05 plan: gate approved (11 slices).
- 2026-12-05 plan: base fast-forwarded to 4c9d0e35eb66f0badef5896dfc5599cf42bd1adb (swipe-navigation #38: UI PageTrack, ADR 0021; already accounted for in the design's popover mount note). Build WAITS for subtasks (#8) to merge (settled); not on main yet.
- 2026-12-06 build: subtasks (#40) and markdown-notes (#39) merged; base fast-forwarded to ca09ddf. Re-checked: proto field numbers match design (Task 18; series = max+1 per message), migration 0004 free, ADR 0022 free (0023 = markdown-notes), tree/keepView/NestTask present. Watch: reminders (in build) adds a migration NNNN, whoever merges second renumbers. Phase → build.
- 2026-12-06 build: slice 0 contracts committed f95135c (agent reports lint/test/breaking/build/check green; AC-16 and AC-13 rule cases pass). Verification re-run in background; test-writer launched.
- 2026-12-06 build: acceptance + e2e tests committed fc5a960 (all 24 ACs; AC-16 and AC-13 rule cases pass, rest fail on UNIMPLEMENTED).
- 2026-12-06 build: slice E1 Day.DaysUntil committed 451ba24 (verified: Go unit tests green).
- 2026-12-06 build: slice 1 cadence math committed 1cc6639 (verified domain tests).
- 2026-12-06 build: slice 2 store/migration/snooze committed cc7b8ba (AC-17 unit test green, verified).
- 2026-12-06 build: slice 3 set/stop committed 0582fbc (AC-1, AC-12 removal, AC-13 targets/used id, AC-14 set/change/stop green; verified). Minor deviations in implementation-notes (event series diffed vs current state; keepOpen without a flag; used-id set rebuilt from live tasks at startup).
- 2026-12-06 build: slice 4 generation committed 5c72937 (AC-2..6, 8..12, 14 all, 15 green; verified; bench ~90µs). Result.Series added (settled).
- 2026-12-06 build: slice 5 links copy + checkSeries + stop bench committed 6eea16d; all recurring-tasks acceptance tests green (verified). Stop ~4µs constant.
- 2026-12-06 build: slice 6 UI store committed 311a435 (vitest 692 green, verified). seriesOf returns undefined for subtasks.
- 2026-12-06 build: slice 7 popover + list row committed bb6385c (e2e AC-18..23 green, verified; reorder-perf @perf flaky under load, passes alone 2/2). Real-app keyboard check not run (user's app frontmost) → slice 9 / human.
- 2026-12-06 build: slice 8 calendar grid committed 5e9f839 (AC-24 green; e2e 231/231 per agent; anchor uses the focused cell's copy row — minor deviation in notes).
- 2026-12-06 build: slice 9 docs + ADR 0022 committed e55ab9b; real-app keyboard check passed (r 1 → ↻ daily; x → occurrence on 12-07; Cmd+Z undoes). Click checks remain a human step. Full toolchain run started.
- 2026-12-06 build: full toolchain green (lint, test, build, breaking, check; e2e 230/231 — reorder-perf @perf flaky under load ~5–8; main ca09ddf fails it the same way 2/3 runs). Phase → review.
- 2026-12-06 review: round 1 verdict FIX (8 items: nest guard, mayRepeat predicate, year-9999 cap, series integrity, harness helpers, font token, number field, proto docs). 6 deferred, 2 rejected.
- 2026-12-06 review: round 1 fixes committed eae4df3 (FX-1..8). Round 2 starts (scope: architecture, practices, security, consistency, ui + full-range spec).
- 2026-12-06 review: round 2 verdict FIX (FX-1 reactivation guard in checkSeries, FX-2 comment wrap); CONS-1 deferred to the second-merging branch; PRAC-2/SPEC-1/SPEC-2 rejected.
- 2026-12-06 review: round 2 fixes committed b122034. Round 3 (architecture, practices, consistency + full-range spec).
- 2026-12-06 review: round 3 verdict DONE (3 rounds). Summary in review/summary.md. Phase → learn.
- 2026-12-06 learn: lessons promoted (8 items; see learn report). Then: reminders #42 on main collides (r key, Task field 18, migration 0004, 23 files). User chose Shift+R and rebase. Phase back → build, slice I1 (integration).
- 2026-12-06 build: I1 deviation (snooze field contract clash with reminders AC-25); user chose remove+reserve. Resuming I1.
- 2026-12-06 build: I1 rebased onto 5d6fa8e → 88bc50c (series_id 19, migration 0005, Shift+R, reminders AC-25 rewritten, helper dedup; checks green except @perf flake; real-app check passed). Main moved to f0728f6 (#43 waiting statuses); same implementer rebasing again.
- 2026-12-06 build: I1 done: rebased onto f0728f6 (#41–#43), HEAD 0add19b; slice I1 complete. Phase → review, round 4 (integration focus), base f0728f6.
- 2026-12-06 review: round 4 (integration) DONE; conductor doc edits 78612bd. Learn already ran (8 lessons promoted; abstractions RepeatPopover key corrected to Shift+R). Phase → done.
- 2026-12-06 pr: user asked to rebase on latest main before opening the PR; main at 2e319c1 (#44 link glyph) conflicts in 6 UI/doc files; implementer rebasing.
- 2026-12-06 pr: rebased onto 2e319c1 (#44), checks green (e2e 310/310); PR #45 opened (Closes #9); comment posted on #9.
