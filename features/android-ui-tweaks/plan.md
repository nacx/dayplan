# Plan: Android UI tweaks: priority fit, Day/Week switch, drag & drop, Today pill
Branch: android-ui-tweaks · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-ui-tweaks · Mode: lean

All paths are relative to `android/app/src/` unless they say otherwise:
- `M/` = `main/java/dev/nacx/dayplan/today/`
- `AT/` = `androidTest/java/dev/nacx/dayplan/today/`
- `UT/` = `test/java/dev/nacx/dayplan/today/`

**Green** means all of these pass:
- `make lint`;
- `make android-test` (JVM unit tests and APK checks);
- `make check` (a clean tree);
- for slices that touch the UI, `make android-test-device` on the AVD (instrumented tests, not @Perf).

There is no Go, API or core change. `test/acceptance/android-ui-tweaks/` holds only `README.md`, which lists every AC and where it is tested:
- device: `AT/UiTweaksTest.kt`, plus the existing classes this plan amends;
- JVM: `UT/UiTweaksAcceptanceTest.kt` and the pure-function tests.

The test writer writes these after slice 0, against the contracts. The order puts the drag first, because it is the riskiest part.

## Slice 0 — Contracts
- ACs: none (compiles only)
- Goal: every type, signature, tag, string and colour from design.md "Interfaces & contracts", as stubs that change no behaviour.
- Files:
  - `M/DragVisuals.kt` (new):
    - `GAP_HEIGHT`, `GAP_SLIDE_MS`, `GAP_INDENT`;
    - `gapShift(...)` returning `emptySet()`;
    - `GapSlide` (`generation`, `retarget`, `run` and `shiftOf`, which returns 0);
    - `LiftedChip` and `LandingGap` composables drawing nothing yet.
  - `M/DragLayer.kt` `DragState`: `gapAfter` (always null), `slide`, and `gapTopOf(line)`, which returns the line's current edge.
  - `M/SubtasksCard.kt` `SubtaskDrag`: `gapAfter` (always null) and `slide`.
  - `M/PriorityLabels.kt` (new): `labelsFit(widths, cellPx)` returning `true`, and `priorityShort(p)` returning `priorityName(p)`.
  - `res/values/strings.xml`: `sheet_priority_medium_short` "Med", `view_day_letter` "D", `view_week_letter` "W", plus the other locales the app ships, if any.
  - `M/TodayScreen.kt` `TodayTags`: `WEEK_TODAY_BADGE`.
  - `main/java/dev/nacx/dayplan/ui/theme/Color.kt`: `pillFill` in the extra colours (light `0xFFC2410C`, dark = primary), not used yet.
- Done when: green (JVM + lint + check).

## Slice E1 — Extract shared drag constants and the lifted card
- ACs: none (no behaviour change)
- Goal: one home for the drag visuals before they change.
- Files:
  - Move `READ_GAP`, `CARD_ABOVE`, `CARD_CLEAR`, `CARD_FLIP`, `CARD_GLIDE_MS` and `DIMMED_ALPHA` from `M/TodayScreen.kt` to `M/DragVisuals.kt`.
  - `M/SubtasksCard.kt`'s `LIFTED_ALPHA` becomes the shared `DIMMED_ALPHA` (same 0.35 value).
  - `LiftedChip` gets today's `DragLayer` card body (Surface, 10 dp corners, 8 dp shadow, title and "+N subtasks" badge), and `DragLayer` calls it.
- Existing call sites migrated: `DragLayer`, `TaskList` rows, `WeekAgenda`, `SubtasksCard`. The subtasks' floating Box stays until slice 3, which changes its look anyway.
- Done when: green including `make android-test-device`, with every existing drag test unchanged.
- Depends on: 0

## Slice 1 — Gap reading and guard (list, Day and Week)
- ACs: AC-8 (logic part), AC-10
- Goal: the D-C reading.
  - `READ_GAP` 32 → 64 dp.
  - `DragState.gapAfter` follows the design's table: TOP, BOTTOM, CHILD after P's last shown subtask, AFTER, and Week end-of-day.
  - `gapTopOf(line)` gives the drawn gap's top.
  - `fits` keeps a candidate only when `gapTopOf + GAP_HEIGHT ≤ probe + 4 dp`. This replaces `lineExtent`/`LINE_DOT_REACH`.
  - Implement `gapShift` and `GapSlide` (lerp from the current shifts, snapping when animators are off). `TaskList` and `WeekAgenda` run `LaunchedEffect(drag.slide.generation) { drag.slide.run() }`.
  - The rows don't read the shift yet, and the line is still drawn at the gap's top.
- Files:
  - `M/DragLayer.kt`, `M/DragVisuals.kt`, `M/TodayScreen.kt`, `M/WeekAgenda.kt`;
  - `AT/GesturesSupport.kt`: the drag helpers aim 64 dp above the target edge;
  - the geometry assertions in `AT/PolishTest.kt` and `AT/CalendarViewsTest.kt` that assume 32 dp.
- Reuse: `snapTargetAt`, `Drops.dragDrop` / `weekDrop`, `dropInPlace`.
- Unit tests to add (`UT/GapTest.kt`):
  - `gapShift`: the block after the gap shifts, and `after = null`;
  - `GapSlide`: a retarget mid-slide starts from the current shifts, and it snaps when animators are off;
  - the drawn-gap guard: CHILD of an expanded parent is skipped for its last subtask's BOTTOM, AFTER, and Week end-of-day with rows.
- Acceptance tests to turn green: the AC-8 JVM tests; the existing drag suites stay green (AC-10).
- Done when: green including `make android-test-device`.
- Depends on: E1

## Slice 2 — Gap opens and the chip (list, Day and Week)
- ACs: AC-8
- Goal: the D-C look in the list.
  - The rows, and Week's heading items, read `drag.slide.shiftOf(key)` in a `graphicsLayer` lambda.
  - `LandingGap`: dashed outline, tint, and the "→ Subtask of X" label, tagged `DROP_LINE` and `DROP_CHIP`.
  - `LiftedChip` gets the compact D-C look (40 dp tall, title on one line, "+N subtasks" badge). It sits `CARD_CLEAR` above the gap, and flips below the finger as now.
  - The nest tint, line, dot and pill go. Week end-of-day keeps its heading tint. Month cells don't change.
- Files: `M/DragLayer.kt`, `M/DragVisuals.kt`, `M/TodayScreen.kt`, `M/WeekAgenda.kt`, and the look assertions in `AT/PolishTest.kt` / `AT/GesturesTest.kt` that check the line's height or dot.
- Unit tests: none new (visuals). Device: holding still keeps the gap where it is, and the gap and chip never overlap the thumb zone (in the AC-8 tests).
- Acceptance tests to turn green: AC-8 device tests.
- Done when: green including `make android-test-device`. Check that `PolishPerfTest` still runs (`make android-perf` runs in slice 6).
- Depends on: 1

## Slice 3 — Subtask drag matches the list
- ACs: AC-9
- Goal:
  - `SubtaskDrag` reads its target with `snapTargetAt` (`SnapItem`s from `bounds`, `nestZone = false`) at `READ_GAP`, with the drawn-gap guard. Its centre rule goes.
  - `gapAfter` is null when the drop would change nothing.
  - The rows' shift goes in their existing `graphicsLayer`, inside the `onGloballyPositioned` that records `bounds`.
  - The card draws `LandingGap` (no label, no indent) and `LiftedChip`, and runs the slide.
- Files: `M/SubtasksCard.kt`, `AT/DetailsTest.kt` (the subtask drag helper's aim).
- Unit tests to add: in `UT/GapTest.kt`, the subtask reading with a probe just below a row's centre, and no gap next to its own spot.
- Acceptance tests to turn green: AC-9.
- Done when: green including `make android-test-device`.
- Depends on: 2

## Slice 4 — Priority dot scale
- ACs: AC-1, AC-2, AC-3
- Goal: P-C `PriorityChoice`.
  - Four `selectable(Role.RadioButton)` cells in a `selectableGroup`, `weight(1f)`, 4 dp inset, and no extra 16 dp row padding.
  - A 12 dp dot, with a ring on the selected cell. The label is 13 sp, one line, `softWrap = false`.
  - The label form comes from `labelsFit` over the four measured full labels (`rememberTextMeasurer`), with the cell width from `LocalWindowInfo.containerSize`.
  - The merged semantics carry the full name, and the tags stay `sheetPriority(p)`.
- Files: `M/TaskControls.kt`, `M/PriorityLabels.kt`; `AT/DetailsTest.kt` and `AT/EditingTest.kt` if they read segment roles.
- Unit tests to add: `UT/PriorityLabelsTest.kt` (`labelsFit` edges, `priorityShort`).
- Acceptance tests to turn green: AC-1, AC-2, AC-3.
- Done when: green including `make android-test-device`.
- Depends on: 0

## Slice 5 — Sliding D | W switch and the Today pill
- ACs: AC-4, AC-5, AC-6, AC-7
- Goal:
  - **Switch (W-E):** `ViewSwitch` becomes a 32 dp track with an animated thumb (snapped when animators are off) and the letters D / W, which are excluded from semantics. The segments stay 48 × 48 dp `Role.Tab`, "Day view" / "Week view", tagged `VIEW_DAY` / `VIEW_WEEK`. `Glyphs.DayView` / `WeekView` are removed.
  - **Today pill (T-11):** the Week heading's chip is 11 sp with a 14 sp line height (trimmed), 7×3 dp padding, `RoundedCornerShape(50)`, onPrimary on `pillFill`, tagged `WEEK_TODAY_BADGE`.
- Files: `M/TodayScreen.kt`, `M/Glyphs.kt`, `M/WeekAgenda.kt`.
- Acceptance tests to turn green: AC-4, AC-5 (the existing `PolishTest` AC-1/2 header checks), AC-7.
- Done when: green including `make android-test-device`.
- Depends on: 0

## Slice 6 — Perf, README and device check
- ACs: AC-6 (human), AC-8 and AC-10 (perf)
- Goal:
  - Run `make android-perf`: the drag budgets still hold with rows shifting.
  - Finish `test/acceptance/android-ui-tweaks/README.md`.
  - Install on the Nord4, if it's connected, and run AC-6's human check against the prototype in light and dark. Otherwise hand the check to the user.
- Done when: green, perf passes (re-run alone before calling a regression, per the learnings), and the README lists every AC.
- Depends on: 2, 3, 4, 5

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 4 (c041d37) ✓ |
| AC-2 | 4 (c041d37) ✓ |
| AC-3 | 4 (c041d37) ✓ |
| AC-4 | 5 (e61511b) ✓ |
| AC-5 | 5 (e61511b) ✓ |
| AC-6 | 6 (human) |
| AC-7 | 5 (e61511b) ✓ |
| AC-8 | 1 (c866665, JVM) ✓, 2 (4d495e1, device) ✓ |
| AC-9 | 3 (d020c90) ✓ |
| AC-10 | every slice; full suite in 6 |
