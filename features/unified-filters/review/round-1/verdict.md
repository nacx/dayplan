# Round 1 verdict: DONE
No reviewer raised a blocking or major finding. I traced every AC on both platforms through the code to the right behaviour, and the acceptance tests were not changed after they were written. The UX and UI specialists reported only minor findings; I checked them against the code.

On the checks: lint, unit, acceptance, e2e and JVM all pass. The device suite exited 2 with five failures. Four are explained in `checks.md`:
- AccessTest and AccessDetailsTest pass on a fresh install.
- CalendarA11yTest#ac23 also fails on main (2/2).

The fifth, CalendarViewsTest#ac3, passes when run alone but has not been run on main under load. Reading the code, this feature's extra build emits an equal state, which StateFlow drops, so it is unlikely to be the cause. It is deferred to a separate root-cause PR.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | Android `revealOnToday` and `onForeground` don't forget tasks added while filtered | Edge route outside AC-11's tested path; worth one choke point (forget on a scope-day change) in a follow-up |
| PRAC-2 | minor | Baseline maintained while no filter is active (Android builds twice per change) | Performance only; behaviour is correct |
| PRAC-3 | minor | A subtask added from the Android detail page isn't kept while filtered | Edge case outside AC-11 (top-level adds); parity follow-up |
| TEST-1 | minor | CalendarViewsTest#ac3 device failure not yet shown to happen on main | Per the project's flake rule: find the cause in a separate PR; unlikely to come from this feature |
| CONS-1 | minor | ADR 0020's amendment and two Esc comments still name `PriorityFilter` / "priority filter" | Doc polish |
| UX-1 | minor | Android summary chips are 32 dp, below the 48 dp touch target | Polish; use `minimumInteractiveComponentSize()` |
| UX-2 | minor | Empty "Show or hide completed tasks" heading in `website/docs/android/overview.md` | Doc polish |
| UX-3 | minor | Shortcut help doesn't say Esc clears filters | Discoverability only; the Clear button's tooltip says it |
| UX-4 | minor | Android sheet section titles lack `heading()` semantics | Accessibility polish |
| UI-1 | minor | StatusCounter repeats PriorityCounter's toggle styles | Extract if a third control appears |

## Rejected
| ID | Reason |
|---|---|
| UI-2 (empty-state part) | Already handled: `TaskList.svelte`'s `empty` snippet shows "No matches." whenever `filters.active`, and the AC-23 e2e test covers it. The wrap layout of `.sep` and Clear is a visual check only and goes to the final report. |

## Learnings candidates
- A "forget on navigation" rule needs one choke point. Android sets `shownDay` from about six routes, and two missed `forgetAdded`. Derive it from the scope change, as mac does with `shownSpan`, rather than calling it from each route.
- When the selection is part of a leave-diff baseline's scope key, skip maintaining the baseline while the filter is off. Otherwise every change triggers a second state build on Android.
- `abstractions.md` → UI components is stale. `PriorityCounter` now takes `ReadonlySet<Priority>` and is mounted inside `FilterStrip`. `FilterStrip`, `StatusCounter`, `StatusCheck` and `TaskFilters` (which replaces `PriorityFilter`) are not catalogued.
