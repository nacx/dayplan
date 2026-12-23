# Review summary: unified-filters
Mode: lean (max 5 rounds) · Range: b35c95cb (origin/main, merged in at 170908e2)..366bbf90

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | combined, ux, ui | 0 | 0 | 11 | 7 (after DONE, at the user's choice: PRAC-1, PRAC-2, CONS-1, UX-1..4) | 3 (PRAC-3, TEST-1, UI-1) | 1 (UI-2 empty state) | DONE |
| 2 | combined, ux, ui | 0 | 0 | 4 | 0 | 4 | 1 | DONE |

## Deferred (follow-ups)
- PRAC-3: a subtask added from the Android detail page isn't kept while filtered (outside AC-11's top-level adds).
- UI-1: StatusCounter repeats PriorityCounter's toggle styles (extract if a third control appears).
- r2 CONS-1: three comments still say "the priority filter" (CommandBar.svelte:55-56,95; TaskList.svelte:591).
- r2 TEST-1: the mac test "keeps no baseline while no filter is on" passes without its fix (reword or drop).
- Flakes, fix at their cause in a separate PR: e2e "the swipe preview shows the filtered rows" (priority-filter.spec.ts:454, peek timing under load); device CalendarViewsTest#ac3 (passes alone; not yet run on main under load); device CalendarA11yTest#ac23 (fails on origin/main too: month slide with animations off).

## Final checks (366bbf90)
make lint 0 · make test 0 · make check 0 · docs-build 0 · android-check 0 · e2e 430/431 (the swipe-preview flake; 3/3 alone) · device: full suite 251/256 on 170908e2 (all 5 explained), affected classes 28/28 on 366bbf90
