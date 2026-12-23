# Round 2 verdict: DONE
None of the three reviews (combined, UX, UI) has a blocking or major finding. The round's fixes hold up against the code:
- **Android tasks added while filtered:** they are now forgotten on a foreground return or a reveal, because `leaveDiff` checks the mode and day/week part of the scope. The new JVM test needs this fix, since `onForeground` never calls `forgetAdded`.
- **Baselines kept while no filter is on:** both platforms now skip them.
- **Docs and help text:** fixed.
- **Android chips and sheet headings:** the chips have a 48 dp touch target and the sheet section titles have heading semantics.

On the checks: lint, unit, acceptance, docs, android-check and the device suites all pass. The e2e run failed once, in the priority-filter swipe-preview test (TEST-2). That step runs with a filter on, and nothing in this round changes that path. It passed alone (3/3) and in both earlier full runs, and the test's own comment from #46 already notes it is sensitive to timing. As with round 1's device failure, I'm deferring it to a separate PR that fixes the cause, following the project's flake rule.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-2 | minor | The e2e test "the swipe preview shows the filtered rows" (`test/e2e/priority-filter.spec.ts:454`) failed once in the full run | Separate PR, per the flake rule: the assertion depends on how long a short slide lasts (hold the swipe until the peek has been checked). This round's changes can't reach that step. |
| TEST-1 | minor | The new mac test "keeps no baseline while no filter is on" passes without its fix | `togglePriority` → `#changed` already empties the baseline. The fix only saves work while no filter is on and needs no test of its own. Drop or reword the test when convenient. |
| CONS-1 | minor | `ui/src/lib/components/CommandBar.svelte:55-56,95` and `ui/src/lib/components/TaskList.svelte:591` still say only "the priority filter" | Comment wording only; they should say priority and status filters. |
| UX (note) | minor | The Android docs say an added task stays "until you move to another day" | Still true. Mode, week and foreground changes also count as moving; that is a wording gap, not a defect. |
| PRAC-3 (r1) | minor | A subtask added from the Android detail page isn't kept while filtered | Still deferred from round 1, as recorded there. |
| TEST-1 (r1) | minor | CalendarViewsTest#ac3 device failure | Still deferred to a separate root-cause PR. |
| UI-1 (r1) | minor | StatusCounter repeats PriorityCounter's toggle styles | Still deferred from round 1. |

## Rejected
| ID | Reason |
|---|---|
| UI's claim that the new test covers the inactive-baseline change | Wrong: the test passes with the old code too (see TEST-1). It is an inaccurate statement, not a defect. |

## Learnings candidates
- Check that a regression test fails with its fix removed. Here a later call (`#changed`) reset the same state, so the new test passed either way.
- When a fix rewords a concept in comments ("priority filter" → "priority and status filters"), search for every occurrence, not only the ones the finding cited.
- Several routes moving the view each had to forget the added tasks. Forgetting them in the one place that sees a scope change (`leaveDiff`'s `moved`) fixed two missed routes at once. This confirms round 1's candidate.
- `abstractions.md` → UI components is still stale (round 1 candidate). It doesn't list `FilterStrip`, `StatusCounter`, `StatusCheck` or `TaskFilters`, and `PriorityCounter`'s props have changed.
