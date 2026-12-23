---
slug: android-ui-tweaks
title: Android UI tweaks: priority fit, Day/Week switch, drag & drop, Today pill
source: free text (user request 2026-12-23)
size: small
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: android-ui-tweaks
target: mobile
base: 656161a858affb12574980f60cc20c4e0201e742
slice:
review_round: 3
max_rounds: 5
pr: https://github.com/nacx/dayplan/pull/88
created: 2026-12-23
updated: 2026-12-23
---
## Log
- 2026-12-23 spec: worktree created from latest origin/mobile (c26c484)
- 2026-12-23 spec: approved (10 ACs, small, lean format)
- 2026-12-23 design: options prototype published https://claude.ai/artifact/VZXAAWmcTRoiX2AjSLkVjL
- 2026-12-23 design: approved (P-C, W-E D|W pill, D-C gap, T-11 with pillFill; 11 critique findings fixed)
- 2026-12-23 plan: approved (8 slices, lean)
- 2026-12-23 build: fast-forwarded to origin/mobile 656161a (signed sideload release; no design paths touched)
- 2026-12-23 build: slice 0 contracts d2f2c53
- 2026-12-23 build: E1 45ac9ea, slice 1 c866665, slice 4 c041d37 (AC-1..3 green on device)
- 2026-12-23 build: slices 2 4d495e1, 3 d020c90, 5 e61511b; slice 6 running full device suite
- 2026-12-23 build: done (slice 6 358cf1c, fix d64a2e3); perf budgets hold; 3 autoscroll @Perf drags fail/hang on mobile too (pre-existing); AC-6 human check pending (Nord4 not connected)
- 2026-12-23 review: r1 FIX (divider slide, switch thumb, full checks, cleanups)
- 2026-12-23 review: r2 FIX (checks only: full device + perf at HEAD; indent nit)
- 2026-12-23 review: r3 DONE; AC-6 human check open
- 2026-12-23 learn: promoted drag/slide/animation rules and Compose text facts (conventions), DragVisuals/PriorityLabels (abstractions), long device runs (learnings), review-waits-for-checks (factory feedback)
- 2026-12-23 done: PR https://github.com/nacx/dayplan/pull/88
