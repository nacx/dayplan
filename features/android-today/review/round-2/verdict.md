# Round 2 verdict: DONE
Both round-1 fix items are resolved and verified against the code and tests.
- **FX-1:** TalkBack reads the title, status note and every AC-20 fact. The test now asserts on the node's own description, which fails without the fix.
- **FX-2:** a return from the background keeps the last view and the scroll position. A JVM test fails without the fix.

All checks are green. No blocking or major findings remain. There were no specialists this round.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 (r2) | minor | After midnight, yesterday's view shows for about 2 frames on return | Only across a date change. The window is the same as the old Starting flash, and the next view fixes it. A one-line date guard on `lastView` if it is touched again. |
| CONS-1 / UX-1, UX-2, UX-3, API-1, API-2, API-minor, PRAC-2 (r1) | minor | As listed in the round-1 verdict | Carried over unchanged. Reasons as in round 1. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- **Compose accessibility:** a `mergeDescendants` row's `contentDescription` replaces its children's text for TalkBack, so it must include the title and the status note. Tests assert on the node's own unmerged `ContentDescription` or on `AccessibilityNodeInfo`, never on merged ContentDescription plus Text. (Stacks: kotlin/android. Applies to: build, review.)
- **`stateIn(WhileSubscribed)` loading markers:** emit the marker only before the first value. On a restart, re-emit the last value, guarded if it is date-bound, and hoist `LazyListState` above any state switch. Otherwise every return from the background flashes the loading state and drops the scroll. (Stacks: kotlin/android. Applies to: design, build, review.)
- **Still open from round 1:** a 48 dp touch-target and label rule for controls drawn as `Text` in Android conventions (UX). Two stream kinds, replay vs latest-value, in conventions.md (API).
