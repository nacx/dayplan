---
slug: theme-switch
title: Choose the light or dark theme from the app
source: "add a way to change the theme light/dark from the app"
size: small
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: theme-switch
base: 726162b7db78a79f903c225cade3bac325e75329
slice:
review_round: 1
max_rounds: 3
pr:
created: 2026-12-13
updated: 2026-12-13
---
## Log
- 2026-12-13 spec: feature created, worktree from origin/main 726162b
- 2026-12-13 spec: gate approved (14 ACs, small, lean format)
- 2026-12-13 design: gate approved (option A corner menu; ADR 0027 proposed; critique ARCH-1 fixed)
- 2026-12-13 plan: gate approved (5 slices, lean)
- 2026-12-13 build: start (base 726162b, up to date)
- 2026-12-13 build: slice 0 contracts a4afe32
- 2026-12-13 build: slice 1 theme state + tokens 583c732
- 2026-12-13 build: slice 2 appearance menu de05213 (all 18 theme-switch e2e green)
- 2026-12-13 build: slice 3 native appearance 6add2ff (launch verified on a bundle copy; live checks handed to the user)
- 2026-12-13 build: done (5 slices; @perf failures reproduce on main); review starts
- 2026-12-13 review: round 1 DONE (combined + security/ux/ui; 4 minor deferred)
- 2026-12-13 learn: start
- 2026-12-13 learn: done (all 8 candidates promoted)
- 2026-12-13 done: PR https://github.com/nacx/dayplan/pull/60 (live native checks still with the user)
