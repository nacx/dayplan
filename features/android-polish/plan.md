# Plan: Android header, drag landing and Day/Week switch polish
Branch: android-polish · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-polish · Mode: lean

All paths below are relative to `android/app/src/` unless they say otherwise:
- `M/` = `main/java/dev/nacx/dayplan/today/`
- `AT/` = `androidTest/java/dev/nacx/dayplan/today/`
- `UT/` = `test/java/dev/nacx/dayplan/today/`

**Green** means all of these pass:
- `make lint`;
- `make android-test` (JVM unit tests and APK checks);
- `make check` (a clean tree);
- for slices that touch the UI, `make android-test-device` on the AVD (instrumented tests, not @Perf).

`@Perf` runs locally with `make android-perf` (slice 8).

There is no Go, API or core change, so `test/acceptance/android-polish/` holds only `README.md`. The README
lists every AC with where it is tested:
- device: instrumented `AT/PolishTest.kt`, `PolishA11yTest.kt` and `PolishPerfTest.kt`, plus the existing
  classes this plan amends;
- JVM: `UT/PolishAcceptanceTest.kt` and the pure-function tests.

The test writer writes these after slice 0, against the contracts.

## Slice 0 — Contracts
- ACs: none (compiles only)
- Goal: every type, signature, tag, string, glyph and constant from design.md "Interfaces & contracts",
  with stubs that change no behaviour. The test writer can then compile against them.
- Files:
  - `M/DropTarget.kt`: add `SnapKind`, `SnapItem`, `SnapRead`, and `snapTargetAt(...)` returning
    `emptyList()` (not wired). `rowTargetAt` stays until slice 4.
  - `M/Drops.kt`: add `dropInPlace(...)` returning `false` (not wired), and name it in the file header's
    list of mirrors.
  - `M/MonthGrid.kt`: add `MonthTargets.gridBounds` (recorded by the grid's `onGloballyPositioned`, into a
    plain field like `cells`) and `cellAbove(root)` returning `null` (not wired).
  - `M/DateLadder.kt` (new): `DateForm`, and `dateForms(...)` returning only the current form (today's
    label).
  - `M/Calendar.kt`: `shortDayDate(day, today, locale)` and `numericWeek(start, locale, spaced)` stubs
    that return `dayDate` / `weekLabel`.
  - `M/Landing.kt` (new): `LandingState`, `LandingTarget`, `landingTarget(...)` returning `null`, and
    `@Composable landingText(...)` returning "Release: no change".
  - `M/HapticTrace.kt` (new): the real object. It is trivial, and it is not yet used at the call sites.
  - `M/TodayScreen.kt`:
    - `TodayTags.HEADER`, `LANDING`, `DRAG_CARD_MORE`, `DROP_HEAD`;
    - the constants `READ_GAP`, `CARD_ABOVE`, `CARD_CLEAR`, `CARD_FLIP`, `CARD_GLIDE_MS`, `GRID_SLACK`;
    - the `HEADER` tag on the header's outer `Column` (`:519`), which is harmless.
  - `M/DragLayer.kt`: `DragState.readGap` (0 until slice 4), `probe`, `endOfDay` (always false).
  - `M/Glyphs.kt`: `Today` (calendar with a dot), and `DayView` / `WeekView` (calendar pages: one filled
    cell, and a filled week row).
  - `res/values/strings.xml`: `go_to_today`, `subtasks_moving` (plural), `landing_gap`, `landing_first`,
    `landing_child`, `landing_end`, `landing_cell`, `release_no_change`.
  - `test/acceptance/android-polish/README.md`: the AC table, with the test writer filling its "where"
    column.
- Done when: green, plus `:app:compileDebugAndroidTestKotlin`. No device run is needed, because nothing
  is wired.

## Slice E1 — Extract drag-test aiming and the per-frame clear check
- ACs: none (no behaviour change)
- Goal: one place for where a test releases a drag, and one per-frame "indicator stays clear" loop. That
  makes slices 4–6 a constant flip instead of edits across about 15 tests.
- Files:
  - `AT/GesturesSupport.kt`:
    - `aim(point)`: the finger position for reading at `point`. It is the identity here, and becomes
      `point + READ_GAP` in slice 4.
    - `drag(...)` overloads that take aimed targets.
  - `AT/CalendarSupport.kt`: `checkIndicatorClear(indicator: () -> Rect?, card, finger, thumb = 24.dp,
    frames)`, extracted from `CalendarViewsTest.checkNestHint` (`:776`) together with `overlapsStrictly`.
    It checks the thumb as a 48 dp circle.
- Existing call sites migrated:
  - `GesturesTest`: `ac10`, `ac11`, `ac12`, `ac14`, `ac20`.
  - `CalendarViewsTest`: `ac6` to `ac10`, `ac17`, `ac21`.
  - `GesturesA11yTest.ac29`.
  - `GesturesPerfTest` at `:166` and `:206`.
  - `CalendarPerfTest.ac24_aCrossDayDrop…`.
- Done when: green, including the device run. The same tests pass unchanged.
- Depends on: 0

## Slice 1 — Today control and Day/Week switch
- ACs: AC-3, AC-13, AC-14, AC-15 (switch and Today parts)
- Files:
  - `M/TodayScreen.kt`:
    - `TodayButton()`: the `DayButton` pattern, `Glyphs.Today`, "Go to today", tag `TODAY_PILL`. The row
      order is ◉ ‹ ›.
    - `ViewSwitch()`: two `selectable(role = Role.Tab)` segments in a `selectableGroup`, tags
      `VIEW_DAY`/`VIEW_WEEK`. It has a hairline `outlineVariant` box, a 1.5 dp accent ring and an accent
      glyph when selected, a muted glyph otherwise, and 48 dp segments.
    - `ViewSwitch` sits on the context line before `syncEntry()`. `ViewTab` and the tabs' `FlowRow` go,
      leaving the counts line with counts only. The done toggle gets a 48 dp target.
    - The ring snaps when `!areAnimatorsEnabled()`.
- Reuse: `DayButton`, `Glyphs.glyph()`, the theme's `primary`/`outlineVariant`.
- Unit tests to add: none (UI only).
- Acceptance tests to turn green:
  - AC-3, AC-13, AC-14 and the AC-15 switch/Today parts (device).
  - The existing `CalendarA11yTest.ac22` keeps its two-node shape.
  - `GesturesSupport.headerDay()` and `GesturesTest.ac1/ac3` are checked against the new layout. The Today
    control has no "Today" text, so `ac3`'s "no 'today' word" holds.
- Done when: green, including the device run.
- Depends on: 0

## Slice 2 — Date ladder: the header never grows
- ACs: AC-1, AC-2, AC-4
- Files:
  - `M/Calendar.kt`: real `shortDayDate` and `numericWeek` (d/M order from the locale's short date
    pattern).
  - `M/DateLadder.kt`: real `dateForms`, in the design's order:
    - Day: full → short month → year moved up to the context line → 92 % → 85 %.
    - Week: range → unspaced → 92 % → 85 % → numeric → numeric at 85 % → numeric unspaced at 85 %.
  - `M/TodayScreen.kt`:
    - `Header()` wraps in `BoxWithConstraints`. With `rememberTextMeasurer`, keyed on the label inputs,
      the width and the font scale, it picks the first form that fits the date row's free width, during
      composition.
    - It passes the form's context override to the context line.
    - `DateRow` keeps the controls on the row and wraps the label at a space only past the ladder.
    - Spoken labels stay unchanged.
- Unit tests to add: `UT/DateLadderTest.kt` (every step, both years, a cross-year week, the en-GB and
  en-US numeric order), plus `CalendarTest` cases.
- Acceptance tests to turn green: AC-1, AC-2 and AC-4. `CalendarHeaderTest` is extended: `HEADER` height
  over the 8 states at 360/1.5 and 411/1.0, and 48 dp targets.
- Done when: green, including the device run.
- Depends on: 1

## Slice 3 — Snap rule and in-place check (pure)
- ACs: AC-5, AC-6, AC-9, AC-10 (unit parts)
- Files:
  - `M/DropTarget.kt`: the real `snapTargetAt`, following design.md's table (including the no-E and
    no-N rows, the halves after an expanded parent, and the CHILD fallback).
  - `M/Drops.kt`: the real `dropInPlace`.
- Unit tests to add, in `UT/SnapTargetTest.kt` (fixture-style, like `DropsTest`):
  - D to first;
  - the last gap;
  - B (last) nests under A;
  - nesting under the row just above the block;
  - the expanded-parent halves;
  - pinned over S1 → no target, via the candidate order (`dragDrop` is checked in slice 4's `DragState`
    test);
  - Week headings, add rows and empty days;
  - x outside the list → none.

  And in `UT/DropInPlaceTest.kt`: own gap, parent ""/null, end of day, carried groups → false.
- Acceptance tests to turn green: the JVM cases of `PolishAcceptanceTest` for AC-5/6/9/10 that call the
  pure functions.
- Done when: green (JVM only; nothing is wired yet).
- Depends on: 0

## Slice 4 — Probe reading in Day
- ACs: AC-9, AC-10
- Files:
  - `M/DragLayer.kt`: `DragState.retarget` reads at the probe:
    - It builds `SnapItem`s from `visibleItemsInfo` and takes candidates from `snapTargetAt`.
    - It keeps the first candidate that `dragDrop` accepts, whose `DropLine` names a visible item and
      ends (line plus dot) at or above the probe, and that `!dropInPlace`.
  - `M/TodayScreen.kt`: `TaskList` sets `drag.readGap = READ_GAP` (px).
  - `rowTargetAt` is deleted. Its cases in `UT/DropTargetTest.kt` and `UT/GesturesAcceptanceTest.kt`
    (`:737-839`) move to `snapTargetAt`, with each superseded android-gestures case marked.
  - `AT/GesturesSupport.aim` becomes `point + READ_GAP`.
- Unit tests to add: `DragState` JVM tests with a fake `LazyListState` layout, if feasible. Otherwise the
  slice 3 tests plus device cover it. These include the indicator check (pinned over S1).
- Acceptance tests to turn green:
  - AC-9: reaching the last and first gap with autoscroll.
  - AC-10: `GesturesTest.ac20` re-aimed; its "own place" path now relies on `dropInPlace`.
  - All re-aimed Day drag tests stay green.
- Done when: green, including the device run.
- Depends on: E1, 3

## Slice 5 — Offset card and nest pill
- ACs: AC-5, AC-6 (Day), AC-11, AC-16 (glide)
- Files:
  - `M/DragLayer.kt`:
    - `DragCard`: one `TaskRow`-styled row, one line with an ellipsis, a "+N subtasks" chip (tag
      `DRAG_CARD_MORE`), width = list − 16 dp, tag `DRAG_FLOAT`.
    - Placement: bottom = min(finger − `CARD_ABOVE`, indicatorTop − `CARD_CLEAR`); flip to finger +
      `CARD_FLIP` above the list top.
    - The glide is `CARD_GLIDE_MS`, snapped when animations are off.
    - The nest pill sits inside the tinted row, and `HintTab` is removed.
- Reuse: `TaskRow` pieces (check, priority dot), `pluralStringResource(subtasks_moving)`.
- Acceptance tests to turn green:
  - AC-5: `checkIndicatorClear` per frame, for left and right touches.
  - AC-6 (Day): supersedes `CalendarViewsTest.ac21`, which is replaced or retargeted to the pill.
  - AC-11: card text and "2 subtasks".
  - AC-16: the glide part.
- Done when: green, including the device run.
- Depends on: 4

## Slice 6 — Week and month cells
- ACs: AC-6 (Week), AC-7, AC-8
- Files:
  - `M/DragLayer.kt`: `retargetWeek` reads at the probe with agenda `SnapItem`s (list keys, `hasRows`).
    An `EndOf` read becomes `weekDrop(..., null, null)` with `endOfDay = true`. Lifted keys are those of
    the lifted day only.
  - `DragLayer` draws no line while `endOfDay`, and `indicatorTop` is the heading's top.
  - `M/WeekAgenda.kt`: the heading highlight (accent tint, 1.5 dp inset ring, tag `DROP_HEAD`) for
    `drag.endOfDay && targetDay`; `drag.readGap`.
  - `M/MonthGrid.kt`: the real `cellAbove`, bounded by `gridBounds` + `GRID_SLACK`. `dayAt` is deleted,
    and `UT/MonthTargetsTest` moves to it, adding the case "probe in the list → null".
  - `TaskList` and `WeekAgenda`: hover via `cellAbove(originBox + drag.probe)`. A hover clears the list
    target, and the card sits below the finger over the grid.
- Acceptance tests to turn green:
  - AC-7 and AC-8 (device, per-frame clear).
  - AC-6 (Week).
  - `CalendarViewsTest.ac6`–`ac10` and `ac17`, re-aimed (via E1).
- Done when: green, including the device run.
- Depends on: 5

## Slice 7 — Pinned landing label
- ACs: AC-15 (label live region), pinned-label behaviour (design Visual design)
- Files:
  - `M/Landing.kt`: the real `landingTarget`, and `landingText` with `stringResource` /
    `pluralStringResource`.
  - `M/TodayScreen.kt`:
    - `TodayScreen` remembers a `LandingState` and passes it to `TaskList`, `WeekAgenda` and `Header`.
    - The lists set `dragging` on lift and release, and `target` when the target or hover changes (not on
      every move).
    - The header's counts slot shows `landingText` (accent, one line, ellipsis, polite live region, tag
      `LANDING`) while dragging.
  - `M/WeekAgenda.kt`: the same writes.
- Unit tests to add: `UT/LandingTest.kt`: `landingTarget` for a gap in the same day, a gap on another
  day, a top-level gap after an expanded parent (it names the parent's block), child, end of day, cell,
  and null.
- Acceptance tests to turn green: the label texts on the device ("→ Thu 24 Dec · after P · …", "→ Subtask
  of A · …", "→ 30 December", "Release: no change"), and the live region.
- Done when: green, including the device run.
- Depends on: 6

## Slice 8 — Haptics trace, reduced motion, speed and docs
- ACs: AC-12, AC-16, AC-17
- Files:
  - `M/TodayScreen.kt` and `M/WeekAgenda.kt`: the 4 `performHapticFeedback` calls go through
    `HapticTrace.perform`.
  - Any animation left without its `areAnimatorsEnabled()` snap (Today's appearance, the switch ring, the
    card glide) gets one.
  - The perf tests are re-aimed (`GesturesPerfTest`, `CalendarPerfTest`).
  - `docs/design.md`:
    - Android gestures: the offset card and the probe replace "floats under the finger".
    - The stale `:315-319` text is removed.
    - A short Android calendar/polish section covers the header (◉ ‹ ›, ladder), the switch and the
      landing label.
- Acceptance tests to turn green:
  - AC-12: `HapticTrace.events`, one LongPress on lift, none on target changes, the swipe tick.
  - AC-16: `GesturesA11yTest.ac29` and `CalendarA11yTest.ac23`, extended.
  - AC-17: `make android-perf` on the AVD. The Nord 4 at ≤ 1 % janky is a human check.
- Done when: green, including the device run, and `make android-perf` within budget (re-run under load
  per learnings).
- Depends on: 7

## Human checks (on the Nord 4, before done)
- The landing feels right one-handed: the line sits above the thumb, the card is readable, and the last
  gap is reachable by moving into the New task bar.
- The calendar-page switch glyphs are readable at 1× next to the Today glyph.
- Dragging through the week stays at ≤ 1 % janky frames.

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 header never grows | 2 (+ context-line ladder bbd093b) |
| AC-2 label whole, 48 dp | 2 |
| AC-3 Today control | 1 |
| AC-4 spoken date | 2 |
| AC-5 reorder line clear | 3 (unit), 5 (device) |
| AC-6 nesting clear | 3 (unit), 5 (Day + Week) |
| AC-7 Week other day | 4 (reading), 5–8 commit 4ee0fe4 (heading) |
| AC-8 month cell | 4 |
| AC-9 edges and autoscroll | 4 |
| AC-10 no indicator, no change | 3 (unit), 4 (device) |
| AC-11 card says what moves | 5 |
| AC-12 vibration unchanged | 8 (4ee0fe4) |
| AC-13 one-tap switch | 1 |
| AC-14 no gesture switches | 1 |
| AC-15 TalkBack | 1, 7 |
| AC-16 reduced motion | 5, 8 |
| AC-17 speed | 8 (budgets met on the AVD; week-drag jank is the Nord 4 human check — injected touches don't lift rows on the AVD, as on mobile) |
