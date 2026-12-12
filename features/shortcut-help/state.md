---
slug: shortcut-help
title: Hide the keyboard shortcuts behind a ? help icon
source: https://github.com/nacx/dayplan/issues/57
size: small
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: shortcut-help
base: fc71b51
slice: 4
review_round: 2
max_rounds: 3
pr: https://github.com/nacx/dayplan/pull/58
created: 2026-12-12
updated: 2026-12-12
---
## Log
- 2026-12-12 spec: feature created from issue #57, worktree at /Users/nacx/src/git-worktrees/dayplan-shortcut-help (base fc71b51)
- 2026-12-12 spec: mode unset → lean (--lean flag)
- 2026-12-12 spec: spec approved (9 ACs) → design
- 2026-12-12 design: approved (corner ? + Popover, option C placement with A look; ADR 0026 claimed) → plan
- 2026-12-12 plan: approved (5 slices, lean)
- 2026-12-12 build: base in sync (fc71b51), build starts
- 2026-12-12 build: slice 0 1b64591, acceptance tests 6af0af2, slice 1 8bf3d2f (AC-2, AC-3, AC-9 green)
- 2026-12-12 build: slice 2 0315be1 (AC-1 green; user chose to use the footer's space, 3 layout/drag tests adjusted)
- 2026-12-12 build: slice 3 f275f7c (AC-4..AC-8 green; all 9 ACs green)
- 2026-12-12 build: slice 4 b685d22 (docs, ADR 0026)
- 2026-12-12 build: done, full toolchain green (perf specs = load noise, same on main) → review
- 2026-12-12 review: r1 FIX (FX-1 shared e2e locators, FX-2 tokenise ShortcutHelp sizes); deferred PRAC-1, UX-2
- 2026-12-12 review: r2 DONE
- 2026-12-12 review: summary written; real app launch ok → learn
- 2026-12-12 learn: promoted 8 items (architecture recipe, abstractions x2, conventions x5, project learning, plugin feedback) → done
- 2026-12-12 pr: https://github.com/nacx/dayplan/pull/58
