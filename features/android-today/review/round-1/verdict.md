# Round 1 verdict: FIX
Two items to fix. First, TalkBack never hears the row's title, so AC-20 is only partly met (blocking). Second, the Today list blanks and jumps back to the top every time the app returns after more than 5 s in the background (major, primary flow). I checked the security, API and UX reports: none has a blocking or major finding. All checks are green; the one e2e failure is the known flake that predates this branch.

## Fix brief
### FX-1 (from SPEC-1) TalkBack must read the row's title and status note (AC-20)
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:212` and `rowDescription` (:409). Test: `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayA11yTest.kt:66` (`spoken()`).
- **Problem:**
  - The row node's own `contentDescription` holds only status, priority, carried over, links, progress, cadence, notes and reminder.
  - Compose 1.13.1 puts the node's own (unmerged) ContentDescription in `AccessibilityNodeInfo.contentDescription`.
  - When a node has a contentDescription, TalkBack reads it instead of the node's text and its children. So the title ("Write report") and the status note are never spoken.
  - The test passes only because `spoken()` joins ContentDescription with the merged Text, which is not what an accessibility service reads. The chosen prototype's `describe()` started with the title and included the note.
- **Expected outcome:**
  - The row's spoken description starts with the title, then the existing facts, plus the status note when there is one.
  - AC-20's test asserts on what the platform reads: the row's own unmerged `ContentDescription`, or the `AccessibilityNodeInfo` / UiAutomator `By.desc`. It must contain the title and every fact AC-20 lists.
  - The test must fail against the current code.

### FX-2 (from PRAC-1) Coming back from the background keeps the last view and the scroll position
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt:94` (`onStart { emit(null) }`), :110 and :119. `TodayScreen.kt:175`: the `LazyColumn`'s state lives inside `TaskList`.
- **Problem:**
  - `WhileSubscribed(5_000)` cancels the upstream after 5 s in the background. On return, `onStart { emit(null) }` makes the screen state `Starting` even though the core is Ready.
  - Until the first new view arrives (tens of ms), the list and the counts disappear. `TaskList` leaves composition, so the list comes back scrolled to the top.
  - This happens on every return to the foreground.
- **Expected outcome:**
  - `Starting` shows only before the first view has ever been received. A restarted stream keeps showing the last view until a new one arrives.
  - The scroll position survives a state change, for example a list state hoisted to `TodayScreen`.
  - New JVM test: after a view, stop collecting for more than 5 s and collect again; no `Starting` state may be observed before the next view.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1 / UX-1 | minor | The done toggle is below 48 dp and has no label (`show_completed` string unused) | Polish. The toggle is still announced as a switch with its state, so AC-20 holds. It is cheap to fold into FX-1's TalkBack pass if convenient. |
| UX-2 | minor | The seed gives no result on the adb side | The spec asks only for logcat lines. The tool is debug-only and throwaway. |
| UX-3 | minor | Dangling "·" in `counts_open`; the date has no heading semantics | Polish. |
| API-1 | minor | The `WatchDayResponse.revision` comment overstates what the stream guarantees | Doc-only; the Kotlin client already handles this case safely. Worth fixing with any next proto touch. |
| API-2 | minor | The `Task.notes` comment doesn't say day views leave notes empty | Doc-only. |
| API-minor (combined) | minor | The `DayTask.task` comment refers to "GetTask", which doesn't exist | Doc-only. Fix it together with API-2. |
| PRAC-2 | minor | The seed's emptiness check covers only 10 years back to 1 year ahead | Debug-only and throwaway. A missed case only adds a sample day. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- **Compose accessibility:** setting `contentDescription` on a `mergeDescendants` row replaces its children's text for TalkBack, so the description must include the title. Semantics tests that join merged ContentDescription and Text don't model TalkBack; assert on the node's own description or on `AccessibilityNodeInfo`. (Stacks: kotlin/android. Applies to: build, review.)
- **`stateIn(WhileSubscribed)` with an `onStart { emit(null) }` loading marker:** this re-enters the loading state on every return from the background and drops composable state such as scroll. Emit the loading marker only before the first value. (Stacks: kotlin/android. Applies to: design, build, review.)
- **Compose controls drawn as styled `Text`:** they need a touch target of at least 48 dp and an explicit accessibility label. This should be an Android convention rule. (UX)
- **Stream kinds in conventions.md:** describe two kinds of stream. Replay streams end with ABORTED when the client falls behind. Latest-value streams never abort, and their `revision` doesn't advance with commits that leave the view unchanged. Line 9 currently implies every stream aborts. (API)
