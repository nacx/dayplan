# Review summary: list-inline-add
Mode: lean (max 5 rounds) · Rounds: 2 · Final verdict: DONE (r2)

## Round 1 (475e6c2)
| Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|
| combined, ux, ui | 0 | 1 (TEST-1) | 4 (TEST-2, CONS-1, ARCH-1, UI-1) | TEST-1 (FX-1); ARCH-1/UI-1 partly (comments) | TEST-2, CONS-1, ARCH-1/UI-1 | 0 |

## Round 2 (01a3f53)
| Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|
| combined, ux, ui | 0 | 0 | 0 | — | TEST-2, CONS-1 (carried) | 0 |

## Deferred
- TEST-2 (minor): no e2e for Tab→Shift+Tab on the end line landing after a hidden task at the day's end.
- CONS-1 (minor): brain's focusOnMount debt row → point at ui/src/lib/focus.ts; TaskRow:426 and StatusMenu:103 still hand-roll focusEnd.

## Final checks (01a3f53)
lint 0 · test 0 · check 0 · feature e2e 22/22 + calendar-views/add/edit/subtasks 86 passed · full e2e at 475e6c2: 402 passed, only @perf failures (main worse under the same load) · real app bundle: ui ready, no ui error.
