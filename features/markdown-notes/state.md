---
slug: markdown-notes
title: Support Markdown in task notes
source: https://github.com/nacx/dayplan/issues/17
size: medium
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: markdown-notes
base: 4c9d0e3
slice:
review_round: 2
max_rounds: 10
pr: https://github.com/nacx/dayplan/pull/39
created: 2026-12-05
updated: 2026-12-05
---
## Log
- 2026-12-05 spec: feature created from issue #17, worktree at /Users/nacx/src/git-worktrees/dayplan-markdown-notes (base 0253546)
- 2026-12-05 spec: spec approved (lean, 20 ACs); phase → design
- 2026-12-05 design: visual option C chosen; architecture review r1 (11 findings) fixed; design approved; ADR 0023 to be written in the build docs slice (repo convention); phase → plan
- 2026-12-05 plan: approved (7 slices: 0, E1, 1-5); base in sync with origin/main (0253546); phase → build
- 2026-12-05 build: slice 0 contracts committed 66df001
- 2026-12-05 build: slice E1 committed d32bb1a
- 2026-12-05 build: slice 1 committed 9437717 + fix 196c485 (www-only autolinks)
- 2026-12-05 build: slice 2 committed 87ebda6; AC-18 selection works with design approach; 2 acceptance assertions (AC-18, AC-8 row text) sent back to the test writer
- 2026-12-05 build: acceptance assertions fixed ed0c583 (AC-18 green)
- 2026-12-05 build: slice 3 committed 6586a13 (AC-17, AC-19 green)
- 2026-12-05 build: slice 4 committed d184e72 (AC-8, 9, 11, 15 green; markdown-notes.spec 31/31); AC-20 100k perf 55-58 ms vs 50 budget
- 2026-12-05 build: slice 5 committed b6d7e50 (AC-20: content-visibility, 100k 35-38 ms) + a9bbed2 (docs, ADR 0023); full lint/test/build green; phase → review
- 2026-12-05 review: merged origin/main (#37) as 6adb42f; base now d0e8f45; round 1 starts
- 2026-12-05 review: round 1 verdict FIX (FX-1 ADR 0001 back-ref, FX-2 e2e helpers to fixtures, FX-3 link context menu + Space); 6 minor deferred
- 2026-12-05 review: round 1 fixes committed cc73643; round 2 starts
- 2026-12-05 review: round 2 verdict DONE (0 blocking/major); summary in review/summary.md; human real-app check pending
- 2026-12-05 review: user-requested fix 923f4f5 (neutral editing margin rule)
- 2026-12-05 review: user confirmed the neutral margin rule in the real app; real-app check passed; phase → learn
- 2026-12-05 learn: promoted to architecture, abstractions, conventions, project, project learnings, global learnings, factory-feedback; phase → done
- 2026-12-05 done: PR opened https://github.com/nacx/dayplan/pull/39
- 2026-12-05 done: rebased onto origin/main 4c9d0e3 (#38) → 69096ee, force-pushed; PR #39 description links updated
