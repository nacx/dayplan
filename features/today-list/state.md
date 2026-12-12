---
slug: today-list
title: Today list — add, edit, complete and delete tasks in place, with undo and show-completed
source: dayplan roadmap item 1 (free text)
size: medium
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: today-list
base: f3aec77a45114cacead22fbb5fff66a44076fb35
slice:
review_round: 2
max_rounds: 10
created: 2026-12-01
updated: 2026-12-02
---
## Log
- 2026-12-01 spec: feature created, worktree at /Users/nacx/src/git-worktrees/dayplan-today-list (base 4d1d5b8)
- 2026-12-01 spec: explored code (only add + read paths exist; no undo/edit/complete/delete); sized medium, lean format
- 2026-12-01 spec: gate approved (24 ACs); phase → design
- 2026-12-01 design: design.md written; architecture + API critique round 1, all findings fixed
- 2026-12-01 design: gate approved with change (full API doc comments + buf lint COMMENTS; recorded in brain conventions per user); phase → plan
- 2026-12-01 plan: plan.md written; changes requested at gate (per-feature acceptance folder + README + AC comments, harness extraction slice E2)
- 2026-12-01 plan: gate approved (13 slices)
- 2026-12-01 plan: synced base 4d1d5b8 → a297123 (ff: go tool modules ADR 0012, Makefile/CI tool vars, app icon); feature ADRs renumbered 0013–0015
- 2026-12-01 build: user confirmed design holds after sync; phase → build
- 2026-12-01 build: slice 0 done 29b00b1 (verified: lint, test, check green; breaking clean)
- 2026-12-01 build: slice E1 done f360b58 (verified green); test writer deferred until after E2 per plan (needs importable harness)
- 2026-12-01 build: slice E2 done d1d87cb (verified green); launching acceptance-test writer
- 2026-12-01 build: acceptance tests 2199592 (AC-1 green; AC-2..12 expected failing, verified)
- 2026-12-01 build: slice 1 done 04bd229 (verified; AC-4/5/6 green)
- 2026-12-01 build: slice 2 done 999d128 (verified; AC-1/2/3/11 green). Gap: no acceptance test for AddTask with a used task_id → test-writer adds it to AC-11
- 2026-12-01 build: AC-11 used/deleted/malformed task_id acceptance cases added 879af24 (pass)
- 2026-12-01 build: slice 3 done a11ec3c (verified; AC-7..10 green; only AC-12 failing). Open: undo store-failure step kept (design) vs dropped (spec edge case) → asked user
- 2026-12-01 build: user chose keep-step on undo failure; spec edge case amended
- 2026-12-01 build: slice 4 done 02c31f8 (verified; make test fully green, AC-1..12 all pass; snapshot 1.9 ms/page)
- 2026-12-01 build: slice 5 done 682d0bf (verified: lint, test, check, test-e2e 4 smoke specs green)
- 2026-12-01 build: slice 6 done 1e653d3 (verified incl. e2e 8 passed/2 fixme; AC-23 green, AC-13/22 partial pending slices 7/8)
- 2026-12-01 build: slice 7 done 8d09968 (verified incl. e2e 20 passed/2 fixme; AC-13/14/19/21 green, AC-15 partial). TaskRow props extended (onedit, oncommit(title,next)); row locator now role=option. Open: new-task line below an edited row vs AddTask appending at end → asked user
- 2026-12-01 build: user chose insert-right-below; spec (AC-14 amended, AC-25 added), design (after_task_id) and plan (slice 7b) revised
- 2026-12-01 build: slice 7b done e98750e (verified incl. e2e). Accepted: after a later-day anchor → end; the line below moves down after each add (typed order kept); rank.ts mirrors domain.RankBetween
- 2026-12-01 build: AC-25 acceptance test 17269b4 (pass)
- 2026-12-01 build: slice 8 done 440514c (verified incl. e2e 28 passed/1 fixme; AC-16/17/18/22 green). Gap noted: keyboard.spec (AC-21) doesn't yet exercise x/Space/h → slice 9 adds it
- 2026-12-01 build: slice 9 done 5508590 (verified incl. e2e 32/32, no fixmes; AC-15/20/21 green). Known limit: UI undo mirror may drift if an op fails with undos queued behind it; screen stays correct
- 2026-12-01 build: slice 10 done c00cde2; full toolchain green (lint, test, test-e2e 33/33, breaking, build, check); phase → review
- 2026-12-01 review: round 1 verdict FIX (FX-1..5; 11 deferred incl. API-2 date validation, UX-2 contrast; 0 rejected)
- 2026-12-01 review: round 1 fix 79ebe60 (FX-1..5; verified full toolchain green); round 2 starts
- 2026-12-01 review: round 2 verdict DONE (0 fixes; 8 minor/deferred); summary.md written; phase → learn
- 2026-12-02 learn: promoted to architecture, abstractions, conventions, project, project learnings (3) and global learnings (3); factory feedback dropped by user; phase → done
- 2026-12-02 done: rebased onto origin/main f3aec77 (api/gen layout, new license holder, split Linux CI): 18 commits, each normalized and building; added a Linux e2e CI job; full toolchain green at ad3f381. Backup branch today-list-pre-rebase
- 2026-12-02 done: pushed and opened PR https://github.com/nacx/dayplan/pull/1
- 2026-12-02 done: rewrote branch to drop 512 accidentally committed files (test/e2e/node_modules, test-results) and broadened .gitignore; force-pushed PR #1 (82 files)
- 2026-12-02 done: PR #1 title/body rewritten as squash commit message; follow-up issues #2 (date validation), #3 (contrast), #4 (resync cleanup), #5 (canonical UUIDs)
