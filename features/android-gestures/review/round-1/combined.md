## Reviewer: combined
## Scope checked
Range 72283e5..04cc4a1, the full feature (round 1). I read context.md, checks.md, spec.md (the AC table was written before I opened design.md), design.md (component and AC map, ADR summary), settled.md and implementation-notes.md.

Code read:
- Go: `internal/core/drop.go`; the `core.go`, `dayview.go`, `planner.go` (moveLocked) and `domain/task.go` (ShownOn) diffs; `connectapi/server.go` (DropTask, WatchDay day); the proto diff.
- Kotlin: `Drops.kt`, `DropTarget.kt`, `RowGestures.kt`, `DragLayer.kt`, `EditTiming.kt`; the `Predict.kt`, `Pending.kt`, `TodayUiState.kt`, `TodayViewModel.kt`, `TodayScreen.kt`, `TodayRows.kt`, `Labels.kt`, `strings.xml` and `MainActivity.kt` diffs; the full `Pending.kt` settle/received logic; `AndroidManifest.xml` (activity config).
- Test inventories: `test/acceptance/android-gestures/*.go`, `GesturesAcceptanceTest.kt`, `GesturesTest.kt`.

Greps: LocalDate→proto Date conversions; hardcoded day labels; `LifecycleEventEffect` usages.

Checks: every gate is green except two device failures that were there before this feature: TodayA11yTest.ac20, which fails after 14:30, and AccessTest.ac12, which is flaky on the slice-0 build too. Human checks are still pending: Nord 4 drag, phone gestures and back edge, Remove animations, TalkBack.

Not reviewed, because a specialist owns it: proto/API contract detail (api), security, UX visuals.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `Header` + `dayLabel` ("Today"); Today pill only when `day != today`; GesturesTest |
| AC-2 | met | `go(±1)`; `WatchDay(day)`/`ShownOn`; TestAC2_ViewsOfTomorrowAndYesterday; device |
| AC-3 | met | `goToday` → `shownDay=null`; pill hidden on today |
| AC-4 | met | date row `detectHorizontalDragGestures`, one `go` per drag end past 56 dp |
| AC-5 | met | `listGestures` has no paging; `rowAt` is null off rows; device test |
| AC-6 | met | `domain.Task.ShownOn`; `dayView(day, today)`; TestAC6 |
| AC-7 | met | `WatchDay` fixed-day watcher marked dirty on commit; TestAC7 |
| AC-8 | met | `add` uses `shownDay`; TestAC8 + device |
| AC-9 | partial | ON_START → `goToday` works for background/return, but it also fires on rotation and on returning from the in-app Sync screen (PRAC-1) |
| AC-10 | met | lift then release with `!moved` → `currentOpen(id)` |
| AC-11 | met | `dragDrop` → `DropTask` → `resolveDrop`/`land`; TestAC11 + device |
| AC-12 | met | CHILD edge → `Drop(parent)`; `underParent`; TestAC12 |
| AC-13 | met | `mayNest` gates the CHILD zone (no line, nothing sent); core checkParent; TestAC13 |
| AC-14 | met | subtask at a top-level gap → parent "" → land; TestAC14 |
| AC-15 | met | subtask gaps → underParent; TestAC15 |
| AC-16 | met | block lift; moveLocked carries subtasks; TestAC16 |
| AC-17 | met | `resolveDrop` adopts / nearestEnd; three TestAC17 cases |
| AC-18 | met | `adopts := home == own \|\| !old.Done()`; TestAC18 (Go-seeded) |
| AC-19 | met | `land` over `siblings(day)` (hidden rows included); TestAC19 |
| AC-20 | met | null target → nothing sent; "already there" → same revision; TestAC20 |
| AC-21 | met | FAILED_PRECONDITION → `Notice.MoveRefused`; the view replaces the prediction; TestAC21_AStaleDropIsRefused + JVM |
| AC-22 | met | `toggleDone` (grace when hidden; SetPhase TODO when done) |
| AC-23 | met | CompleteTask cascades in the core |
| AC-24 | met | swipe left → `delete` (existing Undo path, `Delete.day`) |
| AC-25 | met | below the ⅓-width threshold: snap back, no action |
| AC-26 | met | vertical slop ends detection before the long-press; the list scrolls |
| AC-27 | met | `rowMoves` + `customActions` (move up/down, nest, unnest, mark, delete) |
| AC-28 | met | DayButton labels, pill text, `liveRegion = Polite` on the date |
| AC-29 | met | `areAnimatorsEnabled()` skips the slide; Compose-scaled tweens elsewhere; device |
| AC-30 | met (AVD) | GesturesPerfTest numbers in checks.md; the Nord 4 drag is a human check |

### PRAC-1 [major] "Foreground returns to today" also fires on rotation and on in-app navigation back from Sync
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:241`, `LifecycleEventEffect(Lifecycle.Event.ON_START) { actions.foreground() }`. `MainActivity.kt` switches `Screen.TODAY`/`Screen.SYNC` with `when (screen)`. The manifest activity has no `configChanges`.
- **Rule:** the spec (Day header and navigation) resets the day only "when the app returns to the foreground, and when a reminder notification is tapped". Correctness: bugs need a failure scenario.
- **Evidence:** `LifecycleEventEffect` registers a `LifecycleEventObserver` when it enters composition, and `LifecycleRegistry.addObserver` replays ON_CREATE, ON_START and ON_RESUME up to the current state. Three ways to hit it:
  1. The user shows tomorrow, taps the sync glyph (`screen = Screen.SYNC` removes TodayScreen from composition), then goes back. TodayScreen re-enters composition, ON_START is replayed, and `goToday()` runs: they land on today.
  2. Rotating the phone (or switching light/dark) recreates the activity. The ViewModel keeps `shownDay`, but the new composition's ON_START resets it.
  3. The AC-9 device test only covers a real background/return, so it passes.
- **Fix:** reset only after a real stop. Two options:
  - In `MainActivity.onStop`, when `!isChangingConfigurations`, mark the VM as backgrounded (for example `today.stopped()`). `onForeground()` then calls `goToday()` only when that flag is set, and clears it. Keep the composable hook or move it to `MainActivity.onStart`; either way the flag guards it.
  - Or use `ProcessLifecycleOwner` ON_START, which ignores config changes and in-app screen switches.

  Add device tests: show tomorrow, open Sync and come back, and it is still tomorrow; `activityScenario.recreate()` keeps the day; AC-9's background/return still shows today.

### CONS-1 [minor] `dayLabel` hardcodes English labels while a `today` string resource exists
- **Where:** `Labels.kt:67-73` ("Today", "Yesterday", "Tomorrow"); `strings.xml` adds `<string name="today">Today</string>` for the pill.
- **Rule:** reuse the existing mechanism; user-facing text lives in resources (the rest of the screen uses `stringResource`).
- **Fix:** add `yesterday`/`tomorrow` resources and let `Header` resolve them (pass `today` in, or have `dayLabel` return a key or take labels). Also move the orphaned `reminderLabel` KDoc back above `reminderLabel`: `dayLabel` was inserted between that KDoc and its function, so the doc now sits above `dayLabel`'s doc.

### CONS-2 [minor] LocalDate → `google.type.Date` is built inline four times
- **Where:** `TodayViewModel.kt:283, 383, 561`; `Predict.kt:189`. The inverse, `Date.toLocalDate()`, already exists in `TodayRows.kt:95`.
- **Fix:** add `fun LocalDate.toProtoDate()` next to `toLocalDate()` and use it in all four places.

### PRAC-2 [minor] Starting header and the swipe-back animation
- **Starting header clock:** `TodayScreen.kt` Starting branch calls `Header(state.day, LocalDate.now(), …)`. That is the system clock, not the VM's `clock`, so under a fixed test clock (or across midnight) the Starting label can disagree with Ready. Carry `today` in `TodayUiState.Starting` instead.
- **Overlapping swipe animations:** the `onSwipeEnd` animation writes `swipe.dx` for 160 ms and then calls `swipe.end()`. If a second row's swipe starts inside that window, the old coroutine overwrites the new row's `dx` and resets `rowId`, so the second row jitters and its background drops for a frame. Cancel the previous slide-back job when a swipe starts, or skip `end()` when `rowId` changed.

### UX-note [minor] A day change passes through `Starting`
- When there is no cached view for the target day, `views` emits null, so for one view's time (~55–68 ms) the header drops its counts and sync glyph. The design says "the sync glyph stays visible in every header layout". This is for the UX specialist to judge; noted only.

No ARCH or SPEC findings. The landing rule lives in Go (`resolveDrop`). The Kotlin mirrors (`predictDrop`, `mayNest`, `rowMoves` heuristic) are named in ADR 0043, and one fixture file (`test/fixtures/drops.json`) drives the TS, Go and Kotlin tests. The dependency direction holds, and the core is never called on the main thread (EditWriter).

No TEST findings beyond the missing PRAC-1 regression test. Every AC has a test at the level the design planned, and the mutation checks are recorded (boundary rule, keyboardDrop group step).

## Learnings candidates
- A Compose `LifecycleEventEffect(ON_START/ON_RESUME)` also fires every time the composable enters composition: in-app screen switches and configuration changes replay the lifecycle events. Behaviour meant for "the app came back" belongs to a real stop/start: `!isChangingConfigurations` in the activity, or `ProcessLifecycleOwner`. Test it with `recreate()` and an in-app round trip.
