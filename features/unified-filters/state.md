---
slug: unified-filters
title: Unified task filters (priority + state) on mac and Android
source: free text (see handoff.md)
size: medium
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: unified-filters
target: main
base: b35c95cb04398db30536a4dc15e47f29a62ff72a
slice: 7
review_round: 3
max_rounds: 5
pr: https://github.com/nacx/dayplan/pull/96
created: 2026-12-23
updated: 2026-12-23
---
## Log
- 2026-12-23 spec: feature created from free-text idea, worktree at /Users/nacx/src/git-worktrees/dayplan-unified-filters (base 057fcc8)
- 2026-12-23 spec: mode unset → lean (flag)
- 2026-12-23 spec: sized medium → lean spec format
- 2026-12-23 spec: gate approved (24 ACs; selection mode deferred to design gate)
- 2026-12-23 design: options prototype (3 mac, 3 Android, single/multi switch) published https://claude.ai/artifact/62xEoyVopUBZnpdN2mswpq
- 2026-12-23 design: gate approved (rev 3; ADR 0047 to be committed in docs/adr during build, per project convention — BRAIN/decisions unused)
- 2026-12-23 plan: gate approved (slices 0, E1, 1-7; lean)
- 2026-12-23 build: base in sync with origin/main (057fcc8); build starts
- 2026-12-23 build: slice 0 contracts done (bb37929); make lint/test-unit/check/android-check green
- 2026-12-23 build: slice E1 StatusCheck extracted (3acff88); lint + task-statuses/blocker-reason e2e green
- 2026-12-23 build: slice 1 done (889968f): vitest 1260 green, priority-filter/priority-marker/shortcut-help/list-inline-add e2e green
- 2026-12-23 build: slice 2 done (ec324c4): vitest 1287, fixture rows+counts, priority-filter/priority-marker/shortcut-help/calendar-views/task-statuses/today-list e2e green; real-app look deferred to slice 3
- 2026-12-23 build: acceptance tests committed by test writer (37b0b56): mac e2e 24, fixture 20 cases, Android JVM 23, Android device (compiled)
- 2026-12-23 build: slice 3 done (d709576): vitest 1290, full e2e 431 passed (incl. unified-filters spec); @perf calendar-perf/reorder-perf fail on base 057fcc8 by the same margins at load 15-30 (base 54/51/54 ms vs feature 52/58/55 ms) — load, not a regression; make check clean; real app (throwaway DB) light+dark matches the prototype, log has no ui error
- 2026-12-23 build: incident — first real-app attempt sent keystrokes to the user's front window (app not frontmost); user told; retried with a per-keystroke frontmost-PID guard at the user's request
- 2026-12-23 build: slice 4 done (1ad2c33): Android JVM 370 tests, only the 7 slice-5 ACs (10/11/24) still failing as tracked; FiltersTest reads the 20 shared cases
- 2026-12-23 build: slice 5 done (6d150e11): make android-check green (all 23 FiltersAcceptanceTest + stream-stops-in-background test)
- 2026-12-23 build: slice 6 code committed (75c1a765): android-check green, FiltersTest 11/11 on the AVD, APK checked on the AVD light+dark against the prototype; full device suite running (started 22:41, ETA ~23:35); ThemeTest.ac18 failed once on a dark-switch timeout (background was dark when read) — rerun alone after the suite
- 2026-12-23 build: slice 7 done (7978d972): ADR 0047 (refines 0039/0028), design/architecture/user docs; docs-build, lint, make check green
- 2026-12-23 build: origin/main moved (mobile-search merged, ADR 0046 + TodayRows/TodayScreen/TodayViewModel changes): the branch needs syncing before review/PR
- 2026-12-23 build: first full device run cancelled — sync tests hung on a stale test peer (pid 34424, 11 h old, from the dayplan-baseline-c163f38 worktree); user approved stopping it; this branch's peer started
- 2026-12-23 build: merged origin/main (170908e2, mobile-search #94): conflicts in TodayRows/TodayViewModel resolved (reveal + filters; search reveal clears hiding filters); android-check, lint, test-unit, docs-build, make check green; full device suite restarted on the merged code at 23:06 (ETA ~01:00-01:15)
- 2026-12-23 build: slice 6 done (75c1a765, merged 170908e2): full device suite on the merged code 251/256; re-runs: AccessTest + AccessDetailsTest pass on a fresh install (the manually installed APK had notifications granted), CalendarViewsTest.ac3 passes alone (timing under load), CalendarA11yTest.ac23 fails on origin/main too (same assertion, 2/2) — pre-existing, month slide from #92: fix at its cause in a separate PR
- 2026-12-23 build: done — full toolchain green on 170908e2: make lint, make test (unit + acceptance), make check, mac e2e 431 + @perf 6, make android-check, device suite 251/256 with all 5 failures explained (4 pass on re-run, 1 pre-existing on main)
- 2026-12-23 review: base moved to origin/main b35c95cb04398db30536a4dc15e47f29a62ff72a (merged into the branch at 170908e2), so the review range holds only this feature
- 2026-12-24 review: round 1 (combined + ux + ui) verdict DONE; 10 minor deferred, 1 rejected; no blocking/major
- 2026-12-24 review: round 2 verdict DONE; summary in review/summary.md; phase learn
- 2026-12-24 learn: promoted to learnings.md (3 new entries + device-run hygiene merged into 'Long device runs'), abstractions.md (TaskFilters, filter-rules, FilterStrip/StatusCounter/StatusCheck, filters.json, PriorityCounter props), architecture.md (Android filters row, UI recipe); global learnings and factory feedback declined by the user; learnings.md is 387 lines (over the ~300 budget)
- 2026-12-24 pr: opened https://github.com/nacx/dayplan/pull/96 (feat: priority and status filters on mac and Android)
- 2026-12-24 build: reopened after the PR — user changes (mac strip hidden behind a filter icon, in-progress count always, Android badge circle) and the CI drag regression
- 2026-12-24 build: user changes shipped to PR #96: bf553832 (mac strip behind a header filter icon, in-progress always shown, Clear always present; Android badge circle beside the funnel) and 5e1edbdc (Clear beside the filters, Android in-progress accent, centred badge digit). Checks: lint, test, check, e2e 432, android-check, device FiltersTest/TodayTest/TodayA11yTest 28/28 (emulator only; the user's phone stayed untouched).
- 2026-12-24 build: CI drag regression root-caused in a Linux WebKit container: with the filter strip open, the month bottom-edge drag autoscroll fails on WebKitGTK only (height alone passes; removing the priority group from layout passes; macOS WebKit passes 9/9). With the strip hidden by default the drag suite is 65/65 on Linux like main. Follow-up: find the WebKitGTK interaction (priority group layout in the strip) in a separate PR.
- 2026-12-24 review: round 3 on the post-PR user changes
- 2026-12-24 review: round 3 verdict DONE; spec/design aligned with the revisions; brain abstractions fixed; phase done
