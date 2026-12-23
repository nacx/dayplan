# Design: Android UI tweaks: priority fit, Day/Week switch, drag & drop, Today pill
Spec: ./spec.md · Exemplar feature: android-polish (D-A drag layer, `ViewSwitch`, `snapTargetAt`), with android-details (`SubtasksCard`)

## Overview
Four presentation-only changes in the Android `today/` package. Nothing below it changes (no core, API, sync, `Drops.kt` drop rules).
1. **Priority (P-C, dot scale):** `PriorityChoice` stops using M3 `SegmentedButton`. It becomes four equal cells across the card's full width, each with a dot and a label under it. The label picks its full word, or a short form when the full word doesn't fit the measured cell.
2. **Day/Week switch (W-E, sliding pill D | W):** `ViewSwitch` becomes a 32 dp fully rounded track with a raised thumb that slides under the selected letter. The segments stay two 48 × 48 dp `Role.Tab` selectables, "Day view" / "Week view".
3. **Drag (D-C, gap opens):** the lifted task shows as a compact chip. The landing spot opens as a dashed 36 dp gap: the rows after it **slide down visually** (`graphicsLayer.translationY`), while layout and the hit test keep the un-gapped positions. The target is read 64 dp above the finger, so the gap always ends above the thumb zone. The subtask drag in the detail uses the same chip, gap and reading, through one shared set of visuals (**Extract**).
4. **Today pill (T-11, filled):** the Week heading's "Today" text becomes an 11 sp pill, 20 dp tall at font 1.0, with fully rounded ends and an explicit line height. It no longer inherits bodyLarge's 24 sp line height, which made today's heading 44 dp against 40 dp for the other days.

## Visual design
- Prototype (v2, with per-option play bars): https://claude.ai/artifact/VZXAAWmcTRoiX2AjSLkVjL (file `FEATURE/design-options.html`, not committed).
- Picks (settled.md): P-C dot scale · W-E sliding pill with the letters D / W · D-C gap opens · T-11 filled. Build follows only these.
- Measured in the prototype at 393 dp:
  - **P-C:** full words up to font 1.5, "Med" at 2.0. At 360 dp: full words up to 1.3, then "Med".
  - **W-E:** the header stays 154 dp in every state at 360 dp / 1.5 (AC-5).
  - **D-C:** 0 overlapping frames over the 7 plays at 1.0 and at 1.5 / 360, and every drop landed where its gap showed.
  - **T-11:** today's heading is 40 dp, the same as the other days (52 dp each at font 1.5).
- Values:

  | Item | Values |
  |---|---|
  | P-C | Cells `weight(1f)` with a 4 dp inset inside the card (the row's extra 16 dp padding goes). Cell minimum height 56 dp. Dot 12 dp, with a 1.5 dp accent ring on the selected cell. Label 13 sp, 1 line, `softWrap = false`. Selected cell: label in onSurface, Medium weight, cell tinted with primary at 10 %. |
  | W-E | Track 32 dp tall, fully rounded, filled with onSurface at 7 %. Thumb is the surface colour with a 1 dp shadow, inset 2 dp, and slides over 160 ms (instant when animations are off). Letters 14 sp Medium: accent when selected, onSurfaceVariant otherwise. |
  | D-C gap | `GAP_HEIGHT` 36 dp, a dashed 1.5 dp accent outline with 8 dp corners and an accent tint at 6 %. For a nest, it is indented 42 dp and labelled "→ Subtask of X" inside. Rows slide over `GAP_SLIDE_MS` = 120 ms (instant when animations are off). |
  | D-C chip | The title on one line, plus the "+N subtasks" badge where it applies. 40 dp tall, 10 dp corners, 8 dp shadow. Its bottom sits `CARD_CLEAR` (6 dp) above the gap's top, and it flips below the finger when there's no room above or the target is a month cell. The source rows dim to 0.35, as now. |
  | Reading | The target is read `READ_GAP` = **64 dp** above the finger (was 32 dp), with `snapTargetAt` in the list **and** in the subtasks (critique ARCH-2). The guard `fits` checks the **drawn gap**: the gap's top is where it actually opens (`gapTopOf`, not the read edge), and the candidate is kept only when `gapTop + GAP_HEIGHT ≤ probe + 4 dp` (critique ARCH-1). Every kept gap therefore ends above the thumb zone, whose top is at probe + 64 − 24 = probe + 40 dp. A candidate whose gap would open lower (CHILD of an expanded parent, Week end-of-day of a day with rows) is skipped. The next candidate gives the same drop at an edge that fits: the BOTTOM of P's last subtask, or the BOTTOM of the day's last row. |
  | T-11 | 11 sp Medium, `lineHeight` 14 sp with `LineHeightStyle` trimmed. Padding 7 dp horizontal, 3 dp vertical. `RoundedCornerShape(50)`. Text in onPrimary on a new `pillFill` extra colour (critique ARCH-7). Light uses `0xFFC2410C`, a deeper accent: 5.2:1 with white text, against 3.47:1 for primary. Dark uses primary: 7.1:1 with its dark onPrimary. |

## Diagrams
Placement in the Android app (only the `today/` UI package changes):
```mermaid
flowchart LR
  subgraph core["Go core / API (unchanged)"]
    Planner[Planner + DropTask]:::existing
  end
  subgraph vm["today/ view model (unchanged)"]
    VM[TodayViewModel / DetailModel]:::existing
    Drops[Drops.kt dragDrop / weekDrop]:::existing
  end
  subgraph ui["today/ Compose UI"]
    Controls[TaskControls.kt PriorityChoice]:::changed
    Header[TodayScreen.kt ViewSwitch]:::changed
    Agenda[WeekAgenda.kt heading pill + row shift]:::changed
    List[TodayScreen.kt TaskList rows]:::changed
    Layer[DragLayer.kt DragLayer / DragState]:::changed
    Snap[DropTarget.kt snapTargetAt]:::existing
    Visuals[DragVisuals.kt LiftedChip / LandingGap / gapShift]:::new
    Sub[SubtasksCard.kt SubtaskDrag]:::changed
    Fit[PriorityLabels.kt labelsFit / priorityShort]:::new
    Glyphs[Glyphs.kt DayView/WeekView removed]:::changed
    Theme[ui/theme Color.kt pillFill]:::changed
  end
  Agenda --> Theme
  Controls --> Fit
  List --> Layer
  Agenda --> Layer
  Layer --> Snap
  Layer --> Visuals
  Sub --> Visuals
  Layer --> Drops --> VM --> Planner
  Sub --> VM
  classDef new fill:#c2410c,color:#fff,stroke:#c2410c
  classDef changed fill:#fff,stroke:#c2410c,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999,color:#333
```
Legend: solid accent = new, dashed = changed, grey = unchanged.

Shared drag visuals and who uses them:
```mermaid
classDiagram
  class DragVisuals {
    +LiftedChip(title: String, subtasks: Int, modifier: Modifier)
    +LandingGap(label: String?, indent: Dp, modifier: Modifier)
    +gapShift(order: List~Any~, after: Any?, block: Set~Any~) Set~Any~
  }
  class GapSlide {
    +generation: Int
    +retarget(shifted: Set~Any~)
    +run()
    +shiftOf(key: Any) Float
  }
  class DragState {
    +target: Pair~Drop, DropLine~?
    +gapAfter: Any?
    +slide: GapSlide
    +gapTopOf(line: DropLine) Int?
  }
  class SubtaskDrag {
    +gapAfter: String?
    +slide: GapSlide
  }
  class snapTargetAt {
    +snapTargetAt(items, lifted, probeY, x, width) List~SnapRead~
  }
  DragLayer --> DragVisuals : LiftedChip, LandingGap
  DragState --> DragVisuals : gapShift
  DragState --> GapSlide
  SubtaskDrag --> GapSlide
  SubtaskDrag --> snapTargetAt
  DragState --> snapTargetAt
  SubtaskDrag --> DragVisuals : gapShift, LiftedChip, LandingGap
  DragLayer --> DragState
```

Drag with the gap (reorder in Day, the main flow; and the no-target path):
```mermaid
sequenceDiagram
  participant G as listGestures
  participant S as DragState
  participant N as snapTargetAt
  participant V as gapShift
  participant R as TaskList rows (graphicsLayer)
  participant L as DragLayer
  G->>S: move(finger)
  S->>N: snapTargetAt(items, block, probe.y (64 dp above), x, width)
  Note over S: keep the first candidate whose drawn gap (gapTopOf + GAP_HEIGHT) ends above the probe + 4 dp
  alt a target above the probe
    N-->>S: SnapRead (edge of an item)
    S->>V: gapShift(visible keys, after = edge's item, block)
    V-->>S: keys after the edge → +GAP_HEIGHT
    S-->>R: slide.retarget(shifted), rows read slide.shiftOf(key) in graphicsLayer
    S-->>L: LandingGap at the edge, LiftedChip above it
    G->>S: release → Drops.dragDrop(target) → Edit.Move
  else no target
    N-->>S: empty
    S-->>R: every shift 0 (rows slide back)
    S-->>L: LiftedChip only
    G->>S: release → nothing sent
  end
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `TaskControls.kt` `PriorityChoice` | android `today/` UI | changed | P-C dot scale: four `selectable(Role.RadioButton)` cells in a `selectableGroup`, tags `TodayTags.sheetPriority(p)` kept. Each cell's merged semantics name the full priority. |
| `PriorityLabels.kt` | android `today/` UI | new | Pure `labelsFit(widths, cellPx)` and `priorityShort(p)`: full words when every full label fits the cell, else the short forms (only Medium has one, "Med", `R.string.sheet_priority_medium_short`). `PriorityChoice` measures the four full labels with `rememberTextMeasurer` in composition. The cell width comes from `LocalWindowInfo.containerSize` minus the detail's fixed insets (page 16 dp ×2, card inset 4 dp ×2), divided by 4, and not from a `BoxWithConstraints` (conventions: layout choices come from the window width; critique ARCH-8). |
| `TodayScreen.kt` `ViewSwitch` / `ViewSegment` | android `today/` UI | changed | W-E: track, animated thumb (`animateDpAsState`, snapped when animators are off), letters from `R.string.view_day_letter` / `view_week_letter` (excluded from semantics). Segment semantics stay `Role.Tab`, selected, `contentDescription` "Day view" / "Week view", tags `VIEW_DAY` / `VIEW_WEEK`. |
| `Glyphs.kt` | android `today/` UI | changed | `DayView` / `WeekView` removed (no other caller). |
| `WeekAgenda.kt` heading | android `today/` UI | changed | The T-11 pill (tag `TodayTags.WEEK_TODAY_BADGE`, new; critique ARCH-11), filled with `LocalDayplanColors.current.pillFill`. The rows and the heading items get the same `graphicsLayer { translationY = drag.shiftOf(key) }` as Day. |
| `TodayScreen.kt` `TaskList` rows | android `today/` UI | changed | Each row (and Week's heading items) reads `drag.shiftOf(key)` in a `graphicsLayer` lambda. Dimming stays as is. |
| `DragLayer.kt` `DragState` | android `today/` UI | changed | `READ_GAP` 32 → 64 dp. `fits` guards on the drawn gap (`gapTopOf(line) + GAP_HEIGHT ≤ probe + 4 dp`), which replaces the dot-only `lineExtent`/`LINE_DOT_REACH` (ARCH-1/9). Every retarget sets `gapAfter`, and every retarget or clear calls `slide.retarget(newShifted)`. `TaskList` and `WeekAgenda` run `LaunchedEffect(drag.slide.generation) { drag.slide.run() }` (ARCH-4). It keeps the existing `target`, `endOfDay`, `targetDay` and `clearTarget`. |
| `DragLayer.kt` `DragLayer` | android `today/` UI | changed | Draws `LandingGap` at the gap (instead of the line, dot, nest tint and pill) and `LiftedChip` above it. End-of-day in Week: the gap opens under that day's last row (under its heading when the day has none), and the heading keeps its `DROP_HEAD` tint. Month cell: unchanged (the cell highlight, the chip below the finger). |
| `DragVisuals.kt` | android `today/` UI | new | `LiftedChip`, `LandingGap`, the pure `gapShift`, `GapSlide` (the slide animation holder), and every shared drag constant: `READ_GAP`, `CARD_ABOVE`, `CARD_CLEAR`, `CARD_FLIP`, `CARD_GLIDE_MS`, `DIMMED_ALPHA` (replacing `SubtasksCard`'s `LIFTED_ALPHA`), `GAP_HEIGHT`, `GAP_SLIDE_MS`, `GAP_INDENT` (ARCH-9). They move out of `TodayScreen.kt` and `SubtasksCard.kt`. |
| `SubtasksCard.kt` `SubtaskDrag` | android `today/` UI | changed | Reads its target with **`snapTargetAt`** (Reuse; ARCH-2). It builds `SnapItem`s from `bounds` with `nestZone = false` and applies the same drawn-gap guard. Its own centre rule goes. `gapAfter` is null whenever the drop would change nothing (`landing == null`, ARCH-10). The shift goes into the row's existing `graphicsLayer` (line 123), which sits **inside** the `onGloballyPositioned` that records `bounds`, so the hit test never sees it (ARCH-6). The card draws `LandingGap` (no label, no indent) and `LiftedChip`, and runs `LaunchedEffect(drag.slide.generation) { drag.slide.run() }`. |

## Interfaces & contracts
```kotlin
// today/DragVisuals.kt (new)
internal val GAP_HEIGHT = 36.dp
internal const val GAP_SLIDE_MS = 120
internal val GAP_INDENT = 42.dp

/**
 * Which shown items slide down one gap while a gap is open: every key after [after] in [order] moves,
 * the lifted [block]'s dimmed rows included (they keep their layout space, so they move with the rest;
 * critique ARCH-3). [block] is used only so that [after] and "the first item" skip the lifted keys.
 * With [after] = null the gap opens before the first non-lifted item. Keys not in the result don't move.
 */
internal fun gapShift(order: List<Any>, after: Any?, block: Set<Any>): Set<Any>

/**
 * The gap's slide (critique ARCH-4). [retarget] records each key's current shift as `from`, sets the new
 * `to` (GAP_HEIGHT for the shifted keys, 0 for the rest), resets progress and bumps [generation].
 * [run] animates progress 0 → 1 over GAP_SLIDE_MS, or snaps to 1 when animators are off.
 * shiftOf(key) = lerp(from[key], to[key], progress). A retarget mid-slide starts from where the rows are.
 */
@Stable internal class GapSlide(private val gapPx: Float) {
    val generation: Int
    fun retarget(shifted: Set<Any>)
    suspend fun run()
    fun shiftOf(key: Any): Float
}

/** The lifted task: its title on one line and, for a parent, "+N subtasks". Invisible to TalkBack. Tag DRAG_FLOAT. */
@Composable internal fun LiftedChip(title: String, subtasks: Int, modifier: Modifier = Modifier)

/** The dashed landing gap; [label] ("→ Subtask of X") for a nest, [indent] for a subtask list. Tag DROP_LINE. */
@Composable internal fun LandingGap(label: String?, indent: Dp, modifier: Modifier = Modifier)

// today/DragLayer.kt (DragState, added)
/** The item the gap opens under (null: before the first shown item), or no gap at all when [target] is null. */
val gapAfter: Any?
/** The gap's slide; rows read slide.shiftOf(key) inside graphicsLayer only. */
val slide: GapSlide
/** Where the drawn gap's top is for [line] (px in the list), for the fits guard. */
fun gapTopOf(line: DropLine): Int?

// today/SubtasksCard.kt (SubtaskDrag, added)
val gapAfter: String?          // null when the drop would change nothing
val slide: GapSlide

// today/PriorityLabels.kt (new)
internal fun priorityShort(p: Priority): Int          // R.string id; equals priorityName(p) except Medium
internal fun labelsFit(widths: List<Float>, cellPx: Float): Boolean  // pure: every full label width ≤ cell content width
```
- The test tags are kept as test handles: `DROP_LINE` now tags the landing gap (the landing indicator), and `DRAG_FLOAT` tags the chip. `DROP_CHIP` tags the gap's "Subtask of" label. New: `WEEK_TODAY_BADGE` (the header's Go-to-today button keeps `TODAY_PILL`).
- Where the gap opens, by target. The gap shows where the task will be after the drop (what you see is what you get):

  | Target | Where the gap opens |
  |---|---|
  | `LineEdge.TOP` of item k | before k |
  | `LineEdge.BOTTOM` of item k | after k |
  | `CHILD` of parent P (nest as last subtask) | after P's last shown subtask, or after P itself when it has no shown subtasks; indented, labelled "→ Subtask of P". The guard checks that position, so with P expanded the candidate is usually skipped in favour of the BOTTOM of P's last subtask, which lands in the same place |
  | `LineEdge.AFTER` of P (end of a non-nestable parent's block) | after P's last shown subtask, not indented |
  | Week end-of-day | after that day's last row, or under its heading when the day has none. The guard checks that position; the heading also keeps its `DROP_HEAD` tint |
  | Subtasks (detail) | `TOP` / `BOTTOM` of a subtask from `snapTargetAt`; never CHILD |

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Target reading under the thumb | **Reuse** (list **and** subtasks) | `snapTargetAt` (`DropTarget.kt:51`), with `READ_GAP` 64 dp and a guard on the drawn gap | The snap rule already guarantees the read edge is above the probe. The guard now checks where the gap is actually drawn, and the subtask drag stops using its own centre rule. |
| Drop rules, nesting, Week and month drops | **Reuse** | `Drops.kt`, `Landing.kt`, `WeekAgenda` targeting | The spec forbids behaviour changes. |
| Lifted card and landing indicator for list + subtasks | **Extract** | `DragVisuals.kt` (`LiftedChip`, `LandingGap`, `gapShift`) | There are two copies today: `DragLayer.kt:397-440` (Surface with a shadow) and `SubtasksCard.kt:177-201` (a Box without one), and they already differ, which is the user's complaint. Both move to the shared visuals in this feature, as their own slice. |
| Slide animation off with animators disabled | **Reuse** | `ValueAnimator.areAnimatorsEnabled()` pattern (`DragLayer.kt` glide) | Same rule as the card glide. |
| Fit-to-width label choice | **New** | `PriorityLabels.kt` | No text-fitting helper exists. `DateLadder.kt` picks date forms by measured width with the same `TextMeasurer` approach: imitate its structure (pure fit function plus composable measurement). |
| Segmented switch | **Changed** | `ViewSwitch` (custom `selectable` + `Role.Tab`) | The two-node semantics that the android-calendar and polish tests read stay. |
| Priority control | **Changed** | `PriorityChoice` with `selectable(Role.RadioButton)` | M3 `SegmentedButton` padding (12 dp per side, 58 dp minimum width) is what makes "Medium" wrap. |

## Architecture compliance
| Rule (architecture.md) | How this design honors it |
|---|---|
| Headless core, UI holds no product rules (ADR 0028/0039) | Only presentation changes; drop rules stay in `Drops.kt` and the core. |
| A drag move recomposes only the overlay (android-gestures perf) | Row shifts are read inside `graphicsLayer {}` lambdas (draw phase), and the list reads only `lifted` for dimming, as now. `PolishPerfTest`'s budgets (≤ 3 % janky frames on the AVD) still apply. |
| No state written from layout (android-calendar re-entry lesson); layout choices from the window width, not `BoxWithConstraints` (conventions) | The label form is chosen in composition from a `TextMeasurer` and `LocalWindowInfo.containerSize`, and the gap position comes from the drag state. Nothing is written from a measure pass. |
| A shift that must not move the hit test | The list hit-tests on `LazyListState.layoutInfo`, which ignores layers. The subtasks put the shift in a `graphicsLayer` inside the `onGloballyPositioned` that records their bounds. |
| Indicator contrast: text on a semantic fill ≥ 4.5:1 in both themes (conventions) | The pill uses `pillFill` (5.2:1 light, 7.1:1 dark). |
| LazyColumn scroll anchoring | No item is inserted. The gap is a translation, so `LazyListState` anchoring never sees it, which was the build risk that rejected D-C in android-polish. |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 | `PriorityChoice`, `PriorityLabels` | instrumented (`withScreen(393, 1.0/1.15/1.3)`, each label's `TextLayoutResult` has 1 line and no visual overflow) + JVM unit for `labelsFit` |
| AC-2 | same | instrumented (1.5, 2.0; also 360 dp) |
| AC-3 | `PriorityChoice` → `actions.setPriority` | instrumented |
| AC-4 | `ViewSwitch` | instrumented (existing `ac13` adapted + target sizes) |
| AC-5 | `ViewSwitch` in the header | instrumented (existing `PolishTest` AC-1/2 at 360 / 1.5 stays green) |
| AC-6 | `ViewSwitch` look | human check on the Nord4 against the prototype |
| AC-7 | `WeekAgenda` heading pill | instrumented (pill bounds: radius = h/2 via shape, h < 28 dp, heading height = another day's) |
| AC-8 | `DragState`, `DragLayer`, rows, `DragVisuals` | instrumented (existing `PolishTest` AC-5..11 and `CalendarViewsTest` on the `DROP_LINE`/`DRAG_FLOAT` tags, plus a hold-still check that the gap stays put) + JVM unit for `gapShift` (block after the gap; `after` = null), `GapSlide` (retarget mid-slide) and the drawn-gap guard (CHILD of an expanded parent, AFTER, Week end-of-day) |
| AC-9 | `SubtasksCard`, `DragVisuals` | instrumented (`DetailsTest` subtask drag: gap and chip tags, no overlap with the thumb zone, drop where shown, release with no gap, holding still keeps the gap put) + JVM unit (probe just below a row's centre; next to its own spot shows no gap) |
| AC-10 | all drag code | the existing JVM and instrumented suites, unchanged except for look assertions |

## Security considerations
None: UI-only, no input, storage or network change.

## Alternatives considered
### Insert a real gap item in the LazyColumn — rejected
Scroll anchoring would pull the list as the gap moves, and every key and index used by the hit test would shift. That was android-polish's reason to reject D-C.
### Keep M3 SegmentedButton with smaller padding (P-A) — rejected (user's pick)
It needs `contentPadding` overrides that M3 doesn't expose for `SegmentedButton`, and the user picked P-C.
### Letters in a plain outlined box (W-C) — rejected (user's pick)
The user wanted the sliding pill (W-A), with the letters instead of its glyphs.
### Auto-size the label text (shrink the font) instead of a short form — rejected
The spec allows short forms above 1.3. Shrinking text against the user's font scale defeats the setting.

## Risks & open points
- **W-E thumb in dark mode:** the raised thumb is faint on its track, so the accent letter carries the selection. AC-6's human check covers it.
- **T-11 contrast:** the prototype's filled pill (onPrimary on primary) was 3.47:1 in light, which breaks the 4.5:1 convention. The design fills it with a deeper accent in light (`pillFill` `0xFFC2410C`, 5.2:1), so it still looks filled but slightly darker than the prototype. Confirm at the gate.
- **Tests:** existing tests that measure the line's or card's geometry (`PolishTest` AC-5..11, `CalendarViewsTest` `DRAG_FLOAT`, `GesturesSupport` helpers that drag to a row's edge) assume a 32 dp probe. Their drag helpers need the 64 dp offset, and the build lists each such test in the slice that changes `READ_GAP`.
- **Rows shifted off screen:** with a gap near the bottom of the viewport, the last visible row slides out of view during the drag. That's expected, and it slides back on release.

## Proposed ADRs
None. The change stays within android-polish's drag-layer pattern (ADR 0043's drop model is untouched).
