---
slug: scheduling
title: Schedule, postpone and recurring tasks
source: https://github.com/nacx/dayplan/issues/9
size: large
phase: done
gates: { spec: approved, design: approved, plan: pending }
branch: scheduling
base: 02535467a2d3fb0afe967c85c7a54fc15cfdb59a
slice:
review_round: 0
max_rounds: 10
created: 2026-12-02
updated: 2026-12-05
---
## Log
- 2026-12-02 spec: feature created from issue #9, worktree at /Users/nacx/src/git-worktrees/dayplan-scheduling (base b449b40)
- 2026-12-02 spec: spec written (full, 32 ACs), gate approved
- 2026-12-02 design: investigation done; PAUSED by the user until #7 drag-reorder, #8 subtasks and #10 priority are merged
- 2026-12-05 design: RESUMED by the user. The old worktree and branch had been removed (nothing was committed); recreated from origin/main at 0253546, which now includes drag-reorder (#25), priority (#26), dependencies (#27) and calendar-views (#29). subtasks (#8) is still in build (slice 7) and not merged.
- 2026-12-05 design: decisions: drag bumps postpone (shared Reschedule), next occurrence not predicted, build after subtasks merges, no postpone key (p stays priority). design.md drafted; critique running.
- 2026-12-05 design: critique (architecture 8 findings, API 6 incl. buf breaking blocker) fixed; visual option A chosen; gate approved. ADR 0022 to be written in the build (repo convention: docs/adr, not brain decisions)
- 2026-12-05 plan: SUPERSEDED. The user narrowed the scope to recurring tasks only; continued as feature 'recurring-tasks' (new worktree /Users/nacx/src/git-worktrees/dayplan-recurring-tasks). Nothing was committed on branch 'scheduling'.
