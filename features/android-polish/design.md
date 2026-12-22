# Design: Android header, drag landing and Day/Week switch polish
Spec: ./spec.md · Exemplar feature: android-calendar (`d046b2f`, #81), with android-gestures (#79) for the drag layer

## Overview
This feature changes only the phone's presentation, in the Compose UI package `dev.nacx.dayplan.today`.
Drop rules, the core, the API and sync don't change. ADR 0043 still holds: Kotlin reads rows into a
`Drop` with `dragDrop`/`weekDrop`, and the core's `DropTask` lands it. There are three changes.

1. **Header (H-B).**
   - The Today pill becomes a 48 dp icon button (`Glyphs.Today`, "Go to today") just left of ‹.
   - The date row no longer wraps its controls onto a second row. The label form is chosen during
     composition, from a ladder of shorter forms and sizes: the first one that fits beside the controls.
   - The Day/Week text tabs leave the counts line. A 2-segment icon switch (calendar-page glyphs in S-B1's ring
     style) sits on the context line, left of the sync entry.
2. **Drag landing (D-A + pinned label).**
   - `DragState` reads its target at a **probe** `READ_GAP` (32 dp) above the finger, with the
     **snap rule** (`snapTargetAt`). The target is always read from an item that lies wholly above the
     probe, so its indicator ends above the thumb zone.
   - The lifted block becomes a compact card (one row, plus "+N subtasks"). It floats with its bottom
     40 dp above the finger, higher when the indicator needs room, and below the finger when there's no
     room above or over the month grid.
   - The end of a day in Week is shown on the day's heading.
   - Month-cell hovering uses the probe, bounded to the grid.
   - The lists publish the landing to a screen-level `LandingState`, so while dragging the header's counts
     line can show the landing in words ("→ Thu 24 Dec · after P · Wrap the presents").
3. **Test seams.** A `HapticTrace` hook (AC-12) and a `HEADER` tag (AC-1).

## Diagrams

Placement: the components this feature adds or changes inside the Android app. Legend: solid accent =
new, dashed accent = changed, grey = existing.
```mermaid
flowchart LR
  classDef new fill:#fde2d6,stroke:#f2541b,stroke-width:2px
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3
  classDef existing fill:#f4f4f5,stroke:#a1a1aa
  subgraph UI["android/app · dev.nacx.dayplan.today (Compose UI)"]
    Screen["TodayScreen(): owns LandingState"]:::changed
    Header["Header(): ladder pick, ViewSwitch, TodayButton, label"]:::changed
    Ladder["DateLadder.kt: dateForms()"]:::new
    Cal["Calendar.kt: shortDayDate(), numericWeek()"]:::changed
    TaskList["TaskList()"]:::changed
    Week["WeekAgenda()"]:::changed
    DragState["DragLayer.kt: DragState (probe)"]:::changed
    Snap["DropTarget.kt: snapTargetAt()"]:::new
    DragLayerC["DragLayer(): card, line, nest pill"]:::changed
    Landing["Landing.kt: LandingState, landingTarget()"]:::new
    Month["MonthGrid.kt: MonthTargets.cellAbove()"]:::changed
    Drops["Drops.kt: dragDrop / weekDrop / mayNest"]:::existing
    Haptics["HapticTrace"]:::new
  end
  subgraph Core["bridge / core (unchanged)"]
    DropTask["DropTask"]:::existing
  end
  Screen --> Header
  Screen --> TaskList
  Screen --> Week
  Header --> Ladder --> Cal
  Header --> Landing
  TaskList --> DragState
  Week --> DragState
  TaskList --> Landing
  Week --> Landing
  TaskList --> Month
  Week --> Month
  DragState --> Snap
  DragState --> Drops
  DragLayerC --> DragState
  TaskList --> Haptics
  Week --> Haptics
  Drops --> DropTask
```

Types and functions this design introduces or changes, with their signatures as in "Interfaces & contracts".
```mermaid
classDiagram
  class DragState {
    +lifted: Lifted?
    +finger: Offset
    +probe: Offset
    +readGap: Float
    +inset: Float
    +target: Pair~Drop, DropLine~?
    +targetDay: LocalDate?
    +endOfDay: Boolean
    +lift(rowId, at, rows, key, day)
    +move(at, rows, dropRows)
    +moveInWeek(at, sections, done)
    +release() Drop?
    +scrollSpeed(edge, max) Float
  }
  class SnapItem {
    +key: Any
    +top: Int
    +size: Int
    +kind: SnapKind
    +day: LocalDate?
    +nestZone: Boolean
  }
  class SnapRead {
    <<sealed>>
    RowEdge(rowId, edge)
    EndOf(day)
  }
  class snapTargetAt {
    <<function>>
    +snapTargetAt(items, lifted, probeY, x, width) List~SnapRead~
  }
  class MonthTargets {
    +cells
    +gridBounds: Rect?
    +hover: LocalDate?
    +cellAbove(root: Offset) LocalDate?
  }
  class LandingState {
    +dragging: Boolean
    +target: LandingTarget?
  }
  class LandingTarget {
    <<sealed>>
    Gap(day, crossDay, afterTitle, subtask, movedTitle)
    Child(parentTitle, movedTitle)
    EndOfDay(day)
    Cell(day)
  }
  class landingTarget {
    <<function>>
    +landingTarget(drop, line, targetDay, fromDay, endOfDay, cell, movedTitle, titleOf) LandingTarget?
  }
  class DateForm {
    +text: String
    +context: String?
    +scale: Float
  }
  class dateForms {
    <<function>>
    +dateForms(day, mode, today, context, locale) List~DateForm~
  }
  class HapticTrace {
    <<object>>
    +enabled: Boolean
    +events: MutableList~HapticFeedbackType~
    +perform(haptic, type)
  }
  DragState --> snapTargetAt : retarget / retargetWeek
  snapTargetAt --> SnapItem
  snapTargetAt --> SnapRead
  landingTarget --> LandingTarget
  LandingState --> LandingTarget
  dateForms --> DateForm
```

Interaction: a reorder drag in Day (AC-5), the happy path and the no-target path.
```mermaid
sequenceDiagram
  participant F as listGestures
  participant T as TaskList
  participant D as DragState
  participant N as snapTargetAt
  participant L as DragLayer
  participant S as LandingState
  participant H as Header (counts slot)
  participant C as core DropTask
  F->>T: onLift(row, at) after 400 ms
  T->>D: lift(rowId, at, rows)
  T->>T: HapticTrace.perform(haptic, LongPress)
  T->>S: dragging = true
  loop every move / autoscroll step
    F->>T: onDrag(at)
    T->>D: move(at, rows, dropRows)
    D->>N: snapTargetAt(items, block, probe.y, probe.x - inset, width)
    N-->>D: candidates in order
    D->>D: target = first candidate dragDrop accepts and that doesn't land in place, or null
    D-->>L: line / tint at an item edge above the probe
    L->>L: card bottom = min(finger - 40 dp, indicatorTop - 6 dp), else 30 dp below the finger
    T->>S: target = landingTarget(...)
    S-->>H: "→ after P · Wrap the presents" replaces the counts
  end
  F->>T: onRelease
  T->>D: release()
  T->>S: dragging = false, target = null
  alt a target was shown
    D-->>T: Drop
    T->>C: dropTask(id, drop)
    C-->>T: new rows, composed in the next frame (EditTiming)
  else no indicator
    D-->>T: null
    T->>T: nothing sent (AC-10)
  end
```

Interaction: Week's end of day and a month cell (AC-7 and AC-8).
```mermaid
sequenceDiagram
  participant W as WeekAgenda / TaskList
  participant D as DragState
  participant N as snapTargetAt
  participant M as MonthTargets
  W->>M: cellAbove(originBox + probe)
  alt grid open, probe inside the grid (or ≤ 24 dp below it)
    M-->>W: day (not the shown day, not for a done task)
    W->>M: hover = day (cell highlighted, card below the finger)
  else probe in the agenda
    W->>D: moveInWeek(at, sections, done)
    D->>N: snapTargetAt(agenda items, block, probe.y, ...)
    alt E = Friday's heading and the probe in N's top 60 % (or Friday empty), or E = Friday's add row and Friday empty
      N-->>D: EndOf(Fri)
      D->>D: weekDrop(rows, Fri, from, task, null, null), endOfDay = true
    else a row edge
      N-->>D: RowEdge(rowId, edge)
      D->>D: weekDrop(rows, day, from, task, rowId, edge)
    end
  end
  W->>D: release()
  alt hover cell
    W->>W: moveToDay(id, day)
  else row or end-of-day target
    W->>W: dropIn(id, day, drop)
  end
```

## Visual design
- **Options prototype:** `design-options.html` (https://claude.ai/artifact/1q3QNS9vduTWvocJjXXkjq). Its tabs
  are header H-A to H-D, drag D-A to D-C plus the pinned label, switch S-A to S-C, and six S-B variants.
- **Chosen mix** (settled.md): H-B with the Today icon just left of ‹, the switch with calendar-page
  glyphs in S-B1's ring style, D-A, and the pinned label.
- **Combined prototype:** `design-chosen.html` (https://claude.ai/artifact/L7ctRdMEWLwqRTdFctbSga, v3).
  The build follows it.

**Header: H-B, icon-only Today.**
- The rows are:
  - the context line: context text, then the view switch, then sync;
  - the date row: date ▾, then ◉ ‹ › (Today just left of ‹);
  - the counts line: counts only, or the landing label while dragging.
- Today is a 48 dp button with a calendar-with-dot glyph in accent, labelled "Go to today". It shows
  under today's rule.
- The date row never wraps its controls. The label takes the first form that fits on one line beside
  them (`dateForms`):
  - Day: "30 December" → "30 Dec" → in another year, "5 Feb" with the year moved to the context line
    ("Friday · 2027") → that form at 92 % → at 85 %.
  - Week: "28 Dec – 3 Jan" → "28 Dec–3 Jan" → 92 % → 85 % → "28/12 – 3/1" → 85 % → "28/12–3/1" at 85 %.
- As a last resort, only beyond the spec's 1.5 / 360 dp envelope, the label wraps at a space. It is
  never ellipsized.
- Spoken labels don't follow the visible form:
  - a day reads "$context, <full date>" (`dayDate`);
  - a week reads its full `weekLabel` range.

**Day/Week switch: calendar-page glyphs in S-B1's style.**
- Day is a calendar page with one filled cell; Week is a calendar page with a filled week row
  (`cal1`/`cal7` in the prototype).
- They share the page outline with the Today glyph, which sits one row below; the user chose them knowing
  this.
- A hairline box (`outlineVariant`) holds both segments. Each segment is a 48 × 48 dp target.
- The selected segment has a 1.5 dp accent ring and an accent glyph; the other is muted.
- Two selectable `Role.Tab` nodes, "Day view" and "Week view", with no animation when animations are
  removed.

**Drag: D-A, offset card.**
- **The card.** On lift, the block becomes a card:
  - one row, the list's width minus 16 dp;
  - the title on one line with an ellipsis;
  - a "+N subtasks" chip when the task has subtasks.

  It glides in 140 ms (instantly when animations are off) so that its bottom sits 40 dp above the finger.
- **The probe and the snap rule** (`snapTargetAt`). The target is read at the probe, `READ_GAP` (32 dp)
  above the finger. The lifted block's own items are left out, and their space counts as part of the
  next item. Let E be the last item whose bottom is at or above the probe, and N the item that holds the
  probe.

  | E | Probe in N | Reads |
  |---|---|---|
  | none | N is the first item and a row | TOP of N (the first gap, AC-9) |
  | none | N is the first item and a heading (Week) | no target (the heading is under the probe) |
  | a row | no N: trailing lifted space, or below the last item | CHILD of E when the probe is in the top 60 % of the band (the lifted space, or 48 dp when there is none) with x past 55 %; otherwise BOTTOM of E (the last gap, AC-9) |
  | a top-level row that allows nesting | top 60 % of N, x past 55 % of the width | CHILD of E; if `dragDrop` refuses it, the half rule below |
  | a row, with N the next row | upper half | BOTTOM of E |
  | a row, with N the next row | lower half | TOP of N |
  | a row, with N an add row or heading | any | BOTTOM of E |
  | Day's heading | top 60 % of N, or Day has no rows | end of Day |
  | Day's heading | otherwise | TOP of Day's first row |
  | Day's add row | Day has rows | BOTTOM of Day's last row |
  | Day's add row | Day is empty | end of Day |

  - When BOTTOM of E and TOP of N are different gaps (E is the last subtask of an expanded parent), the
    upper half reads the subtask gap and the lower half the top-level one.
  - **The returned indicator is checked.** `dragDrop`/`weekDrop` can return a `DropLine` on a row other
    than the one read: `LineEdge.AFTER` at the end of a parent's block, or the first subtask's TOP. A
    candidate is accepted only when its `DropLine` names a visible item, and that line plus its dot ends
    at or above the probe. Otherwise it counts as refused, and the next candidate is tried (TOP of N
    after BOTTOM of E).
    - Example: a pinned task over S1 of an expanded parent P reads BOTTOM of P. `dragDrop` returns
      `AFTER` Sn, which is below the probe, so it is refused. TOP of S1 is a subtask gap that the pinned
      task can't take, so the drag has no target there.
    - The after-block gap stays reachable from E = Sn.
    - This check also covers the rule "a target whose indicator is off screen isn't taken". It uses the
      same visible-item lookup as `DragLayer`.
  - A candidate whose drop leaves the task where it is gives no target (`dropInPlace`, below).
  - Because E lies wholly above the probe, every indicator (the line and its 8 dp dot, E's tint, a
    heading) ends at or above it. With `READ_GAP` at 32 dp, that leaves ≥ 4 dp of clearance above the
    48 dp thumb zone.
- **Placing the card.**
  - Its bottom is whichever of `finger − 40 dp` and `indicatorTop − 6 dp` is higher on screen (the min
    y), so when nesting it rises over the rows above the target.
  - If its top would go above the list's top, it sits 30 dp below the finger instead.
  - Over the month grid it always sits below the finger.
- **Indicators.**
  - Nesting: the target row's 10 % tint plus a pill "→ Subtask of X" inside the tinted row, right
    aligned. This replaces android-calendar's hanging tab.
  - Week's end of day: the day's heading gets an accent tint and a 1.5 dp inset ring.
    - It is the only indicator: while `drag.endOfDay` is set, `DragLayer` draws no line or dot, even
      though `weekDrop`'s `DropLine("a:<day>", TOP)` is unchanged.
    - `indicatorTop` is the heading's top.
  - Month cell: the cell above the probe, at the probe's x, inside the grid, is highlighted as now. A
    non-null `cellAbove` clears the list target: no line, and the landing is `Cell`.
  - A target whose indicator would be off screen isn't taken.
- **Pinned label.** During a drag the counts line shows the landing in words: accent, one line with an
  ellipsis, and a polite live region (`TodayTags.LANDING`). Examples:
  - "→ Thu 24 Dec · after P · Wrap the presents" (another day, after P)
  - "→ first · Buy milk"
  - "→ Subtask of A · Buy milk"
  - "→ End of Fri 25 Dec"
  - "→ 30 December"
  - "Release: no change"
- **Kept:** rows, swipes, the line with its dot, the dimmed source rows, autoscroll (keyed on the finger),
  tokens, and the 14 × 14 stroke glyphs. Three new glyphs: Today, DayView and WeekView.

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `TodayScreen()` | UI | changed | `remember { LandingState() }`, passed to `TaskList`, `WeekAgenda` and `Header` |
| `Header()` (TodayScreen.kt) | UI | changed | `BoxWithConstraints`: computes the date row's free width (row width − 3 × 48 dp − caret), picks the first `DateForm` whose text fits (`rememberTextMeasurer`, measured at the form's scale) **during composition**, then emits the context line (with the form's context override, `ViewSwitch`, sync), the date row and the counts line (counts, or the landing label while `landing.dragging`); tag `TodayTags.HEADER` on the whole header |
| `DateRow` | UI | changed | lays the chosen label out beside the controls; wraps the label only beyond the ladder (no second controls row) |
| `DateLadder.kt` (`dateForms`) | UI (pure) | new | the ordered label forms per state; unit-tested |
| `Calendar.kt` | UI (pure) | changed | `shortDayDate(day, today, locale)` ("30 Dec", "5 Feb 2027"), `numericWeek(start, spaced)` ("28/12 – 3/1") |
| `TodayButton()` | UI | new | 48 dp icon button (the `DayButton` pattern), `Glyphs.Today`, "Go to today", tag `TODAY_PILL` (kept for tests) |
| `ViewSwitch()` | UI | new | 2 `selectable(role = Role.Tab)` segments in a `selectableGroup`, tags `VIEW_DAY`/`VIEW_WEEK`, ring style; replaces `ViewTab` |
| `Glyphs.kt` | UI | changed | `Today`, `DayView`, `WeekView` (14 grid, 1.5 stroke) |
| `TaskList()` (TodayScreen.kt:698) | UI | changed | sets `drag.readGap`; month hover via `cellAbove(originBox + drag.probe)`; writes `LandingState`; `HapticTrace.perform` at its 2 haptic sites |
| `WeekAgenda()` | UI | changed | the same as `TaskList`, plus agenda `SnapItem`s (headings, add rows) and the heading highlight for `drag.endOfDay` |
| `DragState` (DragLayer.kt) | UI | changed | `readGap`, `probe`, snap reading in `retarget`/`retargetWeek` (candidate order + `dragDrop`/`weekDrop` + the in-place check), `endOfDay` |
| `snapTargetAt` (DropTarget.kt) | UI (pure) | new | replaces `rowTargetAt` (deleted, with its tests moved; see Reuse) |
| `DragLayer()` | UI | changed | `DragCard` (one row + "+N subtasks"), placed by the rule above; nest pill inside the tinted row; `HintTab` removed |
| `MonthTargets.cellAbove()` (MonthGrid.kt) | UI | changed | replaces `dayAt`; bounded to the grid |
| `Landing.kt` | UI | new | `LandingState` (snapshot state), the pure `landingTarget(...)` (unit-tested), and the composable `landingText(target)`, which resolves the words with `stringResource`/`pluralStringResource` |
| `HapticTrace` | UI | new | wraps `performHapticFeedback`; records events when `enabled` (tests), like `EditTiming` |
| `strings.xml` | res | changed | `go_to_today`, `subtasks_moving` (plural), `landing_gap`, `landing_first`, `landing_child`, `landing_end`, `landing_cell`, `release_no_change` |
| androidTest support | test | changed | `aim(point)` (the finger for a probe at `point`), a shared per-frame `checkIndicatorClear` loop (from `checkNestHint`), `HEADER` height helpers |
| `docs/design.md` | docs | changed | Android gestures: the offset card and the probe replace "floats under the finger"; a short Android calendar/polish section (header, switch, landing label); the stale :315-319 removed |

## Interfaces & contracts
```kotlin
// DropTarget.kt: replaces rowTargetAt
enum class SnapKind { ROW, HEADING, ADD }
/**
 * A laid-out item in the list's viewport (px), keyed by its list key: a task ID in Day; "r:<day>/<id>",
 * "h:<day>" or "a:<day>" in Week (WeekAgenda.kt:101-114), which retargetWeek maps back with weekRowId.
 * Day: rows only (the "omitted" note is left out). Week: headings and add rows too ([day] set).
 * [hasRows]: for a HEADING or ADD item, whether its day has rows, shown or not.
 */
data class SnapItem(val key: Any, val top: Int, val size: Int, val kind: SnapKind = SnapKind.ROW,
                    val day: LocalDate? = null, val nestZone: Boolean = true, val hasRows: Boolean = false)
// lifted: the list keys of the lifted block, in the lifted day's section only (as DragLayer.kt:149 does).
// RowEdge.rowId is a list key.
sealed interface SnapRead {
    data class RowEdge(val rowId: String, val edge: Edge) : SnapRead
    data class EndOf(val day: LocalDate) : SnapRead
}
/**
 * The snap rule (android-polish D-A, design.md table). Lifted items are left out and their space
 * counts as part of the next item. Returns the candidates in preference order (empty: no target). Each
 * names an item wholly above [probeY].
 */
fun snapTargetAt(items: List<SnapItem>, lifted: Set<String>, probeY: Float, x: Float, width: Float): List<SnapRead>

// DragLayer.kt: DragState
var readGap = 0f                                   // px, READ_GAP; set by the list like inset
val probe: Offset get() = finger - Offset(0f, readGap)
var endOfDay by mutableStateOf(false); private set // Week: the target is the end of targetDay
// retarget/retargetWeek: the first candidate that dragDrop/weekDrop accepts, whose DropLine is on a
// visible item and ends (line + dot) at or above the probe, and that !dropInPlace(...); otherwise null.

// Drops.kt: a presentation mirror of planMove's no-op check (ui/src/lib/order.ts:118/149), listed in
// Drops.kt's header with the other mirrors (predictDrop, mayNest).
/**
 * True when [drop] would leave task [id] where it is. The block is removed from [visible], [drop] is
 * applied, and the shown order and parent are compared with the current ones. Parent "" and null both
 * mean top level. Drop() (the end of a day in Week) is in place only when the task's block is already
 * last among its day's top-level rows. False whenever it can't tell (carried rows of different
 * groups), so a real move never loses its indicator.
 */
fun dropInPlace(visible: List<DropRow>, id: String, drop: Drop): Boolean

// MonthGrid.kt: replaces dayAt
/**
 * The shown day under the probe at [root] (root coordinates): only while [root] is inside the grid's
 * bounds, or ≤ 24 dp below its bottom (that slack reaches about 16 dp into the list's top). The cell
 * whose bottom is the nearest at or above [root].y, in the column at [root].x. Null elsewhere. When it
 * is non-null, the list target is cleared, so a cell and a line never show together.
 */
fun MonthTargets.cellAbove(root: Offset): LocalDate?
// MonthTargets also records the grid's bounds (gridBounds: Rect?), written by onGloballyPositioned like the cells.

// DateLadder.kt
data class DateForm(val text: String, val context: String? = null, val scale: Float = 1f)
fun dateForms(day: LocalDate, mode: ViewMode, today: LocalDate, context: String, locale: Locale): List<DateForm>

// Calendar.kt
fun shortDayDate(day: LocalDate, today: LocalDate, locale: Locale): String  // "30 Dec", "5 Feb 2027"
fun numericWeek(start: LocalDate, locale: Locale, spaced: Boolean = true): String // "28/12 – 3/1" (d/M order per locale)

// Landing.kt
@Stable class LandingState {
    var dragging by mutableStateOf(false)
    var target by mutableStateOf<LandingTarget?>(null)
}
sealed interface LandingTarget {
    data class Gap(val day: LocalDate, val crossDay: Boolean, val afterTitle: String?, val subtask: Boolean, val movedTitle: String) : LandingTarget
    data class Child(val parentTitle: String, val movedTitle: String) : LandingTarget
    data class EndOfDay(val day: LocalDate) : LandingTarget
    data class Cell(val day: LocalDate) : LandingTarget
}
/** Pure: the landing of a drag in words' terms. Null: no target ("Release: no change"). */
fun landingTarget(drop: Drop?, line: DropLine?, targetDay: LocalDate?, fromDay: LocalDate, endOfDay: Boolean,
                  cell: LocalDate?, movedTitle: String, titleOf: (String) -> String?): LandingTarget?
@Composable fun landingText(target: LandingTarget?, today: LocalDate): String

// HapticTrace.kt
object HapticTrace {
    @Volatile var enabled = false
    val events: MutableList<HapticFeedbackType>      // Collections.synchronizedList
    fun perform(haptic: HapticFeedback, type: HapticFeedbackType)
}

// TodayTags additions: HEADER, LANDING, DRAG_CARD_MORE, DROP_HEAD
// Constants (TodayScreen.kt, beside AUTOSCROLL_*): READ_GAP = 32.dp, CARD_ABOVE = 40.dp,
// CARD_CLEAR = 6.dp, CARD_FLIP = 30.dp, CARD_GLIDE_MS = 140, GRID_SLACK = 24.dp
```

## API design
None: no `.proto`, bridge or core change.

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Edge → drop point (Mac rules, fixtures) | reuse | `dragDrop`, `weekDrop`, `mayNest` (Drops.kt) | unchanged (ADR 0043); the snap rule hands them the same `(rowId, Edge)` |
| Reading a point into an edge | **replace** | `snapTargetAt` replaces `rowTargetAt` (DropTarget.kt) | no production caller remains. `DropTargetTest` and `GesturesAcceptanceTest`'s reading cases (:737-839) move to `snapTargetAt`, with each superseded case (android-gestures "the row under the finger") marked |
| Lifted state, autoscroll | extend | `DragState`, `autoscroll` | the probe derives from `finger`; autoscroll keeps keying on the finger (the thumb is at the edge) |
| Month hit test | **replace** | `MonthTargets.cellAbove` replaces `dayAt` | `dayAt`'s only callers are the 2 drag callbacks (TodayScreen.kt:742, WeekAgenda.kt:176); the sheet's grid takes no targets (TaskSheet.kt:124) |
| Segmented switch | new (stock parts) | `ViewSwitch` with `selectable` / `Role.Tab` | `PriorityChoice`'s `SegmentedButton` gives filled segments with labels, not the ring-and-glyph look; stock `selectable` keeps the two-node semantics the android-calendar tests read |
| Icon buttons | reuse pattern | `DayButton` (TodayScreen.kt:683) for `TodayButton` | same 48 dp circle and ripple |
| Glyphs | extend | `Glyphs.glyph()` | 3 new glyphs |
| Date strings | extend | `Calendar.kt` (with `locale`, like its siblings) | short and numeric forms beside `dayDate`/`weekLabel` |
| Frame timing | reuse | `EditTiming` | AC-17 unchanged |
| Haptics seam | new | `HapticTrace` (the `EditTiming` pattern) | nothing observes haptics today (AC-12) |
| Reduced motion | reuse | `ValueAnimator.areAnimatorsEnabled()` (conventions :53) | card glide, Today appearance and the switch ring snap |
| Per-frame overlap check | extract | `checkNestHint` (CalendarViewsTest.kt:776) + `overlapsStrictly` (CalendarSupport.kt:280) → one `checkIndicatorClear` in the androidTest support | AC-5 to AC-9 share one loop instead of four copies |
| Drag test aiming | extract | `aim(point)` in GesturesSupport, used at every `drag()` call site | about 15 drag tests release at the finger today; one helper moves them all |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| ADR 0043: Kotlin reads rows, not landings; the core lands drops | only the read point and the presentation change; `dragDrop`/`weekDrop` and `DropTask` are untouched |
| ADR 0044: no header day swipe; days change by ‹ ›, Today and the grid | unchanged; the switch is tap-only (AC-14) |
| No product rule in Kotlin (ADR 0028/0039) | the snap rule, the in-place check and the ladder are UI policy, like android-calendar's own-cell rule |
| Conventions :49 (≥ 48 dp styled controls; gesture data outside snapshot state; no state written from layout) | 48 dp header targets; `probe`/`readGap` are plain fields; the ladder is picked in composition (`BoxWithConstraints`), never by writing state from a measure pass (ARCH-5) |
| Conventions :53 (strings in `strings.xml` resolved in the composable; on-colours; `areAnimatorsEnabled()` snaps) | `landingTarget` stays pure, and `landingText` resolves the words in the composable; accent ring/glyph ≥ 3:1 (non-text); snaps when animations are off |
| Recomposition scope (a move recomposes only the overlay) | the card and line read `finger`/`target` in the drag layer; the header's counts slot reads `LandingState` only, which changes when the target changes, not on every move |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 header height | `Header` (ladder pick), `dateForms`, `ViewSwitch`, `TodayButton` | device: `CalendarHeaderTest`, `HEADER` height over 8 states at 360/1.5 and 411/1.0. unit: `dateForms` |
| AC-2 label whole, 48 dp | `Header`, `DateRow` | device: `checkLabel` plus touch-target checks on every header control |
| AC-3 Today control | `TodayButton` | device: `GesturesTest.ac3`, `CalendarViewsTest.ac4/ac15`, "Go to today" |
| AC-4 spoken date | `Header` semantics | device: `CalendarA11yTest` |
| AC-5 reorder line clear | `snapTargetAt`, `DragState`, `DragLayer` | unit: snap table incl. the expanded-parent halves. device: `checkIndicatorClear`, left and right touches |
| AC-6 nesting clear | snap rule (nesting under the row just above the block), nest pill | unit. device (supersedes `ac21`) |
| AC-7 Week other day | `retargetWeek` with agenda `SnapItem`s, heading highlight | unit (headings / add rows). device |
| AC-8 month cell | `cellAbove` (bounded), card below the finger | unit: `MonthTargetsTest` incl. "probe in the list → null". device |
| AC-9 edges and autoscroll | `autoscroll`, probe reach | device (40 tasks) |
| AC-10 no indicator, no change | `dropInPlace`, the indicator check, `release()` | unit: `dropInPlace` cases (incl. end of day, parent ""/null, carried groups → false). device: `GesturesTest.ac20`, re-aimed |
| AC-11 card says what moves | `DragCard` | device: `DRAG_FLOAT` text, `DRAG_CARD_MORE` "2 subtasks" |
| AC-12 vibration unchanged | `HapticTrace` at the 4 sites | device: `HapticTrace.events` |
| AC-13 one-tap switch | `ViewSwitch` | device: `CalendarViewsTest.ac1/ac3`; `viewTab()` still matches |
| AC-14 no gesture switches | `Header`, list | device: pinch and header swipe |
| AC-15 TalkBack | `ViewSwitch`, `TodayButton`, `LANDING` live region | device: `CalendarA11yTest.ac22` (same two-node shape) |
| AC-16 reduced motion | glide, Today, switch | device: `GesturesA11yTest.ac29`, `CalendarA11yTest.ac23`, extended |
| AC-17 speed | `DragLayer`, `LandingState` writes on target change only | device perf, re-aimed |

## Security considerations
None: no new input, storage, network or permission. The landing label shows task titles that are
already on screen.

## Alternatives considered
### D-B chip beside the finger with a ring above — rejected (user's pick)
Aiming with a ring 72–96 dp away is unfamiliar, and the last gap meant dragging over the New task bar.
### D-C gap opens — rejected (user's pick; build risk)
LazyColumn anchors its scroll on inserted items, which would pull the gap under the thumb. Reflowing rows
also risks AC-17.
### Keep reading at the finger and only move the card — rejected
The thumb would still sit on the line (settled: the thumb counts as covering).
### Keep `rowTargetAt` beside `snapTargetAt` — rejected (critique ARCH-9)
It would be production code with only test callers, asserting a reading the app no longer uses.
### Pick the ladder form in `DateRow`'s measure pass — rejected (critique ARCH-5)
A form that moves the year onto the context line changes a sibling row. That would mean writing state
from layout, which re-entered measure in android-calendar.
### Header H-A (small text pill) — rejected
It failed AC-1 for the cross-year week at 1.5 / 360 dp. The user moved to H-B with the numeric step.
### Material `SegmentedButton` for the switch — rejected
It has the right semantics but the wrong look (filled segments with labels).

## Risks & open points
- **Every drag test re-aims.** About 15 androidTests and the perf drags release at the finger point.
  `aim()` moves them, and a plan slice must migrate them in one go.
- **Reaching the last gap in Day.** The probe has to pass the last row's bottom, so the finger goes 32 dp
  below the list into the New task bar. The detector keeps the pointer after it leaves the list. If the
  device trial says otherwise, the Day list gets a 48 dp bottom content padding while dragging.
- **The ladder costs at most 9 short text measurements**, made only when the label, the width or the
  font scale changes (`remember` keys).
- **Context line at 1.5.** The context text, the 96 dp switch and the 48 dp sync share 320 dp. That fits
  "Next week · 2026–27" at 1.5 (prototype). A longer context wraps within its text, as now.
- **The prototype predates two rule refinements**: the halves after an expanded parent, and 32 dp
  instead of 28 dp. The combined prototype adopts them, and the build follows this section.

## Design critique (round 1) — resolved
| ID | Finding | Resolution |
|---|---|---|
| ARCH-1 | can't nest under the row directly above the lifted block | lifted space counts as part of the next item, so the probe there reads CHILD of the row above (snap table, unit case) |
| ARCH-2 | the top-level gap after an expanded parent was unreachable; pinned tasks got no target | upper/lower halves of N give BOTTOM of E or TOP of N, with TOP of N as the fallback when `dragDrop` refuses |
| ARCH-3 | Week's end of day could sit under the thumb or off screen | agenda items join the snap rule; end of day is read only from a heading or add row wholly above the probe; a target with its indicator off screen isn't taken |
| ARCH-4 | the header couldn't see the drag | screen-level `LandingState`, written by the lists, read by the header's counts slot |
| ARCH-5 | ladder context override from measure | the form is picked in composition (`BoxWithConstraints` + `TextMeasurer`) |
| ARCH-6 | diagrams and contracts disagreed | one set of signatures, diagrams updated |
| ARCH-7 | `landingText(Resources)` isn't JVM-testable | pure `landingTarget` (unit-tested) plus a composable `landingText` |
| ARCH-8 | `cellAbove` was unbounded | bounded to the grid (+24 dp); unit case "probe in the list → null" |
| ARCH-9 | `rowTargetAt` left as dead code | replaced; its tests move |
| ARCH-10 | zero clearance for the dot | `READ_GAP` = 32 dp; the indicator's full extent ends at or above the probe |
| ARCH-11 | `dayAt` claim was wrong | `cellAbove` replaces `dayAt` |
| ARCH-12 | references, `locale`, card over the grid | corrected |

## Design critique (round 2) — resolved
| ID | Finding | Resolution |
|---|---|---|
| ARCH-1 | no "no E" / "no N" rows: Day's first gap, the last gap and B (last) nesting under A were undefined | table rows added for both; unit cases "D to first", "last gap", "B (last) nests under A" |
| ARCH-2 | BOTTOM of an expanded parent returns `AFTER` Sn below the probe for a pinned task | candidates are accepted only when the returned `DropLine` is visible and at or above the probe; unit case "pinned over S1 → no target" |
| ARCH-3 | Week's end of day still drew the add row's line | no line or dot while `endOfDay`; `indicatorTop` = the heading's top |
| ARCH-4 | the in-place check had no contract | `dropInPlace` in Drops.kt, a named mirror of `planMove`'s no-op, false when unsure |
| ARCH-5 | `SnapItem` keys and add-row facts in Week | list keys documented, `hasRows`, off-screen lines rejected by the indicator check |
| ARCH-6 | the grid slack overlaps the list | a non-null `cellAbove` clears the list target |
| ARCH-7 | `numericWeek` without `locale` | `locale` added |
| ARCH-8 | wording and diagrams | refused CHILD falls back to the half rule; "higher on screen"; diagram 2 and `gridBounds` fixed |

## Proposed ADRs
None. The rules ADR 0043 and ADR 0044 set still hold. The drag presentation change is recorded in
`docs/design.md` (Android gestures), which already describes the floating block.
