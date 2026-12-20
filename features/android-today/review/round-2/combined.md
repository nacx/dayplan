## Reviewer: combined
## Scope checked
- **Round range** c330d07..6d926bd (one commit, `fix(android-today): review round 1`, 4 files). I checked both round-1 fix items against the code: `TodayViewModel.kt` (the `views` flow, `received`, `lastView`, `stateIn`), `TodayScreen.kt` (`TodayScreen`, `TaskList`, `TaskRow` semantics, `rowDescription`), `TodayA11yTest.ac20_…`, and the new `TodayViewModelTest.aRestartedStreamKeepsTheLastView`.
- **AC table** carried over from round 1 for the full feature range 79ee9b3..6d926bd. Only AC-20 changes status.
- **Checks** (`round-2/checks.md`): all green, including:
  - lint and `make check`.
  - android-test. The new JVM test is recorded as failing with the old `onStart { emit(null) }`.
  - connected tests on the AVD: 21/21.
  - A uiautomator dump of the seeded screen. It shows the row content-desc as the platform exposes it, starting with the title and including the status note ("Reply to Marta…, Needs follow-up, waiting for the final numbers, …").
- **Commands:** I ran no new ones. Review was read-only from the diff and source.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 to AC-19, AC-21 to AC-24 | met | Unchanged since round 1 (see round-1 `combined.md`). AC-18 and AC-19 still hold: Starting shows only while `lastView` is null, and the core's midnight notify still drives the live stream. |
| AC-20 | met | `rowDescription` now starts with `row.title`, then the status, then `statusNote`. The test reads the row's own unmerged `ContentDescription`, which is what goes to `AccessibilityNodeInfo.contentDescription`, and checks every listed fact. Against the old code it fails on "title". The uiautomator dump confirms what the platform reads. |

**FX-1: resolved.** The description holds the title, the status note and every AC-20 fact. The assertion now models TalkBack, not the merged Text.

**FX-2: resolved.**
- `onStart { emit(lastView) }` emits null only before the first view. Re-emitting `lastView` through `received` is idempotent: same revision, and the override filter has the same result.
- `stateIn` keeps its last value while unsubscribed. So on return the state stays `Ready` and never passes through `Starting`.
- The `LazyListState` is now hoisted to `TodayScreen` via `rememberLazyListState`, which is also saveable. Scroll survives the empty-state toggle and config changes.
- The new JVM test does what the brief asked: a view, then more than 5 s unsubscribed, then a new stream that sends no view. It asserts no `Starting` and that the last rows are still shown.

### PRAC-1 [minor] Back after midnight: yesterday's rows show for about 2 frames
- **Where:** `TodayViewModel.kt:96` (`onStart { emit(lastView) }`).
- **Evidence:** A return after midnight, more than 5 s in the background, re-emits yesterday's view. It shows until the new stream's first view (today's) arrives, which takes tens of ms. Before this fix the same window showed `Starting` with today's date.
- **Fix (optional):** emit `lastView` only when `lastView.day` is today in `clock`'s zone, and null otherwise.
- **Why minor:** the window is the same length as the one FX-2 removed, it happens only across a date change, and the right view replaces it.

## Learnings candidates
- Same as the round-1 candidates: a Compose `mergeDescendants` row with a `contentDescription` must include the title, and tests must assert on the node's own description. Use a `stateIn(WhileSubscribed)` loading marker only before the first value, and hoist list state.
