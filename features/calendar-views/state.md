---
slug: calendar-views
title: Week and month views with drag and drop between days
source: https://github.com/nacx/dayplan/issues/11
size: large
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: calendar-views
base: f81452d9614083eb1d6379f750f6ded689eebd0d
slice:
review_round: 4
max_rounds: 10
created: 2026-12-02
updated: 2026-12-02
---
## Log
- 2026-12-02 spec: feature created from issue #11, worktree at /Users/nacx/src/git-worktrees/dayplan-calendar-views (base c7a42d4)
- 2026-12-02 spec: sized large (full format); explore done, interview started
- 2026-12-02 spec: gate approved (27 ACs); phase → design
- 2026-12-02 design: spec amended (list key Shift+L; l collides with #27 links)
- 2026-12-02 design: visual proposals canvas published (https://claude.ai/artifact/2ajpQEW7gVK5WgnxB7S6UW) — 3 month, 3 week, 3 selector options; gate waits on the user's picks
- 2026-12-02 design: gate approved (visual picks Month C+A markers, Week B, Selector C); ADR 0019 to be written as a committed docs/adr file in the build (repo convention, not BRAIN/decisions); phase → plan
- 2026-12-02 plan: gate approved (12 slices)
- 2026-12-02 build: synced base to f81452d9614083eb1d6379f750f6ded689eebd0d (dependencies #27 merged: touches TaskList, TaskRow, tasks store, undo.go, day.ts)
- 2026-12-02 build: started
- 2026-12-02 build: PAUSED by user mid slice 0 (agent stopped). Do not resume until the user says so.
- 2026-12-02 build: RESUMED by user (/factory:feature calendar-views); continuing slice 0 implementer on its uncommitted WIP
- 2026-12-02 build: slice 0 done (7b6af53); ADR is 0020, local subtasks branch holds 0019
- 2026-12-02 build: slice T done (bee1e4a, 33a47c8): 35 e2e + 3 acceptance tests, all skipped/fixme; 3 spec wording issues (AC-8, AC-14, AC-15) raised with user
- 2026-12-02 build: spec wording of AC-8/14/15 amended (user); continuing with slice E1
- 2026-12-02 build: slice E1 done (7349990)
- 2026-12-02 build: slice E2 done (b6d41df)
- 2026-12-02 build: slice 1 done (5589423); AC-24 + move_test.go green
- 2026-12-02 build: slice 2 done (fbcb35a)
- 2026-12-02 build: slice 3 done (7a40991); AC-4, AC-5 green
- 2026-12-02 build: slice 4 done (a66614b); week parts of AC-1/2/3/7/11, AC-8, AC-21 edge green
- 2026-12-02 build: slice 5 done (d324688); month parts of AC-1/2/3/7/11, AC-9/10/12/13 green; loaded() timeout 10s; expanded toggle reads "Show less"
- 2026-12-02 build: slice 6 done (8428890); AC-14/15/16/26/27 green
- 2026-12-02 build: slice 7 deviation (AC-22 WebKit stale dragleave; done rule scope) resolved with user: fix bug here, done rule everywhere incl. Alt+Up/Down
- 2026-12-02 build: slice 7 done (fe106d7); AC-17..23, AC-25 green; stale-dragleave guard (dragfix.ts) + done rule everywhere
- 2026-12-02 build: user added AC-28 (window fits the view); spec/design/plan amended, slice 9 appended after 8
- 2026-12-02 build: slice 8 done (efec595); AC-6 green (worst 35 ms); Reveal helper + compact-row trim (minor deviation, accepted)
- 2026-12-02 build: slice 9 deviation (month taller than laptop work area) resolved: denser month cards; scroll reset added to slice 9
- 2026-12-02 build: slice 9 done (38ea198); AC-28 green; denser month cards; scroll reset
- 2026-12-02 build: all slices committed, full toolchain green (make check clean, e2e 116/116); phase → review
- 2026-12-02 review: round 1 started (9 reviewers); checks green
- 2026-12-02 review: round 1 verdict FIX (FX-1 harness helpers, FX-2 footer hints + shared Hints/kbd, FX-3 AC-28 traceability + scaffolding, FX-4 grid filter count); 14 deferred, 1 rejected
- 2026-12-02 review: round 1 fix committed (b7ca2f4); round 2 started
- 2026-12-02 review: round 2 verdict DONE; summary written; phase → learn
- 2026-12-02 learn: all 16 candidates approved and promoted (abstractions, architecture, conventions, project, learnings; 2 global; factory feedback); phase → done
- 2026-12-02 build: phase back from done (user request: scroll regions, AC-29); spec/design/plan amended, slice 10
- 2026-12-02 build: slice 10 implementer STOPPED by user (was about to run full checks); work uncommitted in worktree. Do not resume until the user says so.
- 2026-12-02 build: slice 10 implementer resumed by the user; running again
- 2026-12-02 build: slice 10 done (1b2655d); AC-29 green; e2e 123/123
- 2026-12-02 build: user chose per-column scroll in week view; continuing slice 10 implementer
- 2026-12-02 build: slice 10 follow-up done (a0a5b8f, per-column week scroll); phase → review round 3 (scoped to b7ca2f4..HEAD)
- 2026-12-02 review: round 3 verdict FIX (FX-1 month scroll-padding under sticky weekday row, FX-2 e2e drag helper extraction); PRAC-1/2 deferred
- 2026-12-02 review: round 3 fix committed (0f62e0f); round 4 started; checks green incl. perf specs
- 2026-12-02 review: round 4 DONE; phase → learn (AC-29 learnings)
- 2026-12-02 learn: AC-29 learnings promoted (scroll-regions convention, sticky header rule, e2e drag primitives, global sticky/scroll-padding); phase → done
