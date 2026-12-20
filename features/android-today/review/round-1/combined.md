## Reviewer: combined
## Scope checked
Full feature range 79ee9b3..c330d07: core day view (`internal/core/dayview.go`, `pending.go`, `planner.go`), the connect adapter, proto, bridge zone, the Kotlin Today VM, rows, labels, screen, prefs, CoreHolder, debug seed, manifest, check-apk, and the Go/JVM/instrumented acceptance tests (git log: no weakening after 3563121 beyond the settled AC-22 change). I also compared against the desktop `ui/src/lib/time.ts` and `TaskRow.svelte`, and against prototype option A (`design-options.html`).

Commands run:
- `go test -race -count=3 -run 'Day|AC' ./internal/core/ ./test/acceptance/android-today/`: ok.
- `javap` on Compose UI 1.13.1 `AndroidComposeViewAccessibilityDelegateCompat`, to see how a node's contentDescription and text reach the platform node.

checks.md: all green. The one e2e failure is the documented flake that predates this branch.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `internal/core/dayview.go` dayView/`DayCounts.add` (top-level only, all phases); header `TodayScreen.kt` Header |
| AC-2 | met | `dayview.go` InRange(day,day) + `sortTasks` (day, rank, id); Go `TestAC2_ContentsAndOrder` |
| AC-3 | met | `TodayRows.kt` rows(): skips done when hidden, progress counts every subtask |
| AC-4 | met | `prefs/SharedLocalPrefs.kt` (SharedPreferences, listener flow) |
| AC-5 | met | `tree.go` children (sorted) → `dayTask` Subtasks; depth-1 rows indented |
| AC-6 | met | `rows()` uses `task.collapsed` unless overridden |
| AC-7 | met | `TodayViewModel.toggleCollapsed` override + SetCollapsed off main thread |
| AC-8 | met | ConnectException → `drop` + `Log.w("collapse failed: task $id: code")` |
| AC-9 | met | `StatusCheck`, `tagOf`, status note `maxLines = 1` |
| AC-10 | met | `PriorityDot` (empty ring for none). Subtasks carry no dot: matches the chosen prototype A (settled) |
| AC-11 | met | `dayTask` CarriedOver = `t.Day.Before(day)` |
| AC-12 | met | has_notes, `cadenceText` from the view's series |
| AC-13 | met | core `BlockedByPrerequisite` (prerequisite on any day); `linked = links>0 && !blocked`; publish → notifyDay |
| AC-14 | met | `isSoon` + `minutes()` ticker; `reminderLabel` ports `time.ts` faithfully |
| AC-15 | met | `publish` → `notifyDay` → latest-value view |
| AC-16 | met | `dayViews` backoff 500 ms→30 s, reset on a view, dropped/recovered log pair |
| AC-17 | met | `TodayScreen` empty text when rows empty and omitted == 0 |
| AC-18 | met | Starting = header date only; all client calls on `calls` |
| AC-19 | met | core day watcher notifies day subs at midnight; the stream restarts after the 5 s background grace |
| AC-20 | **partially met** | see SPEC-1: TalkBack reads the row's own contentDescription, which lacks the title |
| AC-21 | met | debug-only receiver (DUMP), skip log, check-apk source grep |
| AC-22 | met (settled amendment) | `TodayPerfTest`, benchmark build |
| AC-23 | met | `Color.kt` extras, `TodayThemeTest` |
| AC-24 | met | `dayView` cap/Omitted; `TaskList` omitted line |

### SPEC-1 [blocking] TalkBack doesn't read the row's title (AC-20)
- Where: `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:212` (`.semantics(mergeDescendants = true) { contentDescription = description }`), `rowDescription` at :409. Test: `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayA11yTest.kt:66` (`spoken()`).
- Rule: AC-20 says the row's description contains the title, status, priority, carried over, n of m done and the reminder time.
- Evidence:
  - The row sets its own contentDescription to the facts only (status, priority, carried, links, progress, cadence, notes, reminder), without the title.
  - Compose 1.13.1 copies the node's own (unmerged) ContentDescription into `AccessibilityNodeInfo.contentDescription` (javap of the delegate, offsets 867–906). The merged children's Text goes to `text`.
  - TalkBack speaks contentDescription instead of text when it is set (`AccessibilityNodeInfoUtils.getNodeText` prefers it). It also doesn't append the children of a focusable node that has a description.
  - So TalkBack announces "In progress, High priority, Carried over, … Reminder 14:30" without "Write report". The tag and the status note are lost the same way.
  - The test passes only because `spoken()` concatenates ContentDescription **and** merged Text from the Compose semantics config, which is not what an accessibility service reads.
  - The chosen prototype's `describe()` (`design-options.html:290`) starts with `t.title` and includes the status note.
  - implementation-notes slice 7: "TalkBack by hand on the AVD: left for the review gate". So this path has never been heard on a device.
- Fix:
  - Put the title first in the row description, plus the status note (the tag is already covered by the status name). Alternatively, stop setting contentDescription and expose the facts some other way that TalkBack appends.
  - Make the test assert on what the platform node reads: the row's own `SemanticsProperties.ContentDescription` (unmerged config), or `AccessibilityNodeInfo` / UiAutomator `By.desc`, must contain the title and each fact.

### PRAC-1 [major] Back from background: the list blanks for a moment and loses its scroll position
- Where: `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt:94` (`dayViews(s.planner).onStart { emit(null) }`), :110, :119. `TodayScreen.kt:175` (the LazyColumn's state lives inside `TaskList`).
- Rule: tenets "in-place UX, never wait"; spec States (Starting is only "while the core opens"); spec Live updates ("keeps showing its last state").
- Evidence:
  1. With `SharingStarted.WhileSubscribed(5_000)`, leaving the app for more than 5 s cancels the upstream.
  2. On return, `flatMapLatest` restarts `dayViews` and `onStart { emit(null) }` emits null at once. `combine` then produces `TodayUiState.Starting`, because `view == null` even though the core is Ready.
  3. The first WatchDay view takes tens of ms to arrive: JNI, then javalite parse of about 500 rows. The perf run's remote-change median is 31 ms, about 2 frames.
  4. For that time the screen shows the header date with no counts and no list. `TaskList` leaves composition, so its `LazyListState` is discarded and the list comes back scrolled to the top.
  - Scenario: scroll to the afternoon tasks, check a message for 10 s, come back. The list flickers empty and jumps to the top. This happens on every return to the foreground, which is the spec's primary "glance at the day" flow.
- Fix:
  - Emit null only while no view has been received, or keep the last view when the stream restarts. The new view replaces it within a frame or two; on a new day the core's view brings the new heading.
  - Hoist the list state, e.g. a `rememberLazyListState` at `TodayScreen` level, so a Starting frame can't reset the scroll.
  - Add a JVM test: after a view, stop collecting for more than 5 s and collect again; no `Starting` state may be observed before the next view.

### CONS-1 [minor] Unused string `show_completed`
- Where: `android/app/src/main/res/values/strings.xml` (`show_completed`).
- Evidence: no reference in Kotlin. The done toggle has no click label: TalkBack says "2 done, switch, off". Probably the string was meant as its `onClickLabel` or description (UX specialist's area).
- Fix: use it as the toggle's click label, or delete it.

### API-minor (noted in passing) proto comment points to a nonexistent RPC
- Where: `api/dayplan/v1/planner.proto` DayTask.task comment: "notes is always empty here (see has_notes; GetTask reads it)".
- Evidence: there is no GetTask; settled.md says so.
- Fix: name the RPCs that actually return notes (GetSnapshot or the change events). Left to the API specialist.

### PRAC-2 [minor] The seed's "database has any task" check is a bounded range
- Where: `android/app/src/debug/java/dev/nacx/dayplan/debug/Seed.kt`, run(): GetSnapshot from today − 10 years to today + 1 year.
- Evidence: a database whose only tasks are planned more than a year ahead, or done more than 10 years ago, is treated as empty and gets seeded. The spec says "any task". This is debug-only and throwaway.
- Fix: widen the range to the API's limits, or leave as is and document it.

## Learnings candidates
- Compose a11y: setting `contentDescription` on a `mergeDescendants` row replaces its children's text for TalkBack: the description must carry the title. Semantics tests that concatenate merged ContentDescription and Text don't model TalkBack. Assert on the node's own contentDescription (or on AccessibilityNodeInfo) instead. (Stacks: kotlin/android. Applies to: build, review.)
- `stateIn(WhileSubscribed)` combined with an `onStart { emit(null) }` "loading" marker re-enters the loading state on every return from the background, which drops composable state such as scroll. Emit the loading marker only before the first value. (Stacks: kotlin/android. Applies to: design, build, review.)
