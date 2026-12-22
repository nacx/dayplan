# Design: Android calendar (week agenda, month grid, move to another day)
Spec: ./spec.md · Exemplar feature: android-gestures (8447d61): a core view stream + a core port of a Mac rule, a Kotlin screen that only reads rows, predicts and formats (ADRs 0039, 0043)

## Overview
The phone gets two new core **view streams** and one widened command. Kotlin still copies no product rule.

- **`WatchDays(from, count ≤ 7)`** is the week agenda's view. It returns one `DayView` per day, each exactly
  what `WatchDay` gives for that date (`ShownOn`, carried only into today). It also carries the period's
  counts, with each task counted once. All of it is built in one pass over the tasks and sent as one
  message, so a cross-day move never shows half-applied.
- **`WatchDayCounts(from, count ≤ 42)`** is the month grid's view: only the per-day `DayCounts`, from the same
  kind of pass.
- **`DropTask`** (ADR 0043) gains the two cases the Mac already has in `order.ts`. Both are **literal ports**,
  like `planMove`:
  - `planCellDrop` covers a task that isn't in the view's day (dragged from another day). An open task takes
    that day, at the drop point or at the near end of the day's own tasks. A completed task is refused.
  - `planAppend` covers a drop that names **no row and no parent**. The task lands **at the end of the day**:
    a heading, an empty day, a month cell, or "Move to day…". The Mac keeps its done guard in the drag
    layer (`dnd.ts`, ADR 0020), so the port adds it: a completed task can't be appended to a day other than
    its own.

  `resolveDrop` dispatches **in this order** (the first match wins):

  1. A parent → `underParent`, unchanged. A completed task that isn't shown in the view is refused.
  2. No row and no parent → `appendDrop` (`planAppend` + the done guard).
  3. The task is shown in the view of `day` → `planMove`, unchanged.
  4. Otherwise → `cellDrop` (`planCellDrop`).

  Step 3 keeps android-gestures' rule for every task the view shows, in Week as in Day. A carried task
  dropped among today's carried rows keeps its own day, and a task completed on the viewed day only
  reorders within its own day. The Mac's `planCellDrop` routes by the source's own day instead, so its
  calendar cells make a carried task take today there. The phone keeps one rule per view, its Day rule,
  because the same today section is shown in both Day and Week. ADR 0044 records this, and the shared
  fixtures pin it: `planCellDrop` cases are limited to sources not shown on the cell day.

The three watcher kinds (day, days, counts) share one generic latest-value watcher. It is extracted from
`WatchDay`'s own body.

On Android, `TodayViewModel` gains:
- a **view mode** (Day/Week), persisted in `LocalPrefs`;
- a **week stream** that replaces the day stream while in Week;
- a **counts stream**, open only while a month grid is visible (the header grid or the "Move to day…" sheet);
- **month state**.

The screen changes in these ways:
- It gains a `WeekAgenda`: sections in the same lazy list, with the same rows and gestures.
- It gains a `MonthGrid`.
- `DragLayer` learns sections and month cells.
- The header day swipe is deleted.
- The header and the nest hint are fixed.

The visual layout follows the option the user picks from the prototype (see "Visual design").

## Diagrams

Placement. Legend: solid accent = new, dashed = changed, grey = existing.
```mermaid
flowchart LR
  subgraph Android["android/ (Kotlin, platform only)"]
    TS["TodayScreen + Header"]:::changed
    WA["WeekAgenda"]:::new
    MG["MonthGrid"]:::new
    TSH["TaskSheet (Move to day…)"]:::changed
    DL["DragLayer / DropTarget / Drops"]:::changed
    VM["TodayViewModel"]:::changed
    PR["Predict / Pending"]:::changed
    CAL["Calendar.kt (date math, labels)"]:::new
    LP["LocalPrefs (view)"]:::changed
    EW["core/EditWriter + Transport"]:::existing
  end
  subgraph Bridge["mobile/bridge"]
    BR["Call / StartStream"]:::existing
  end
  subgraph Adapter["internal/adapter/connectapi"]
    H["WatchDays / WatchDayCounts / DropTask handlers"]:::changed
  end
  subgraph Core["internal/core"]
    PL["Planner"]:::changed
    DV["dayview.go: WatchDays, WatchDayCounts, daysView"]:::changed
    W["watch.go: watchView (extracted)"]:::new
    DR["drop.go: cellDrop, appendDrop"]:::changed
  end
  subgraph Domain["internal/domain"]
    SO["Task.ShownOn"]:::existing
  end
  TS --> VM
  WA --> VM
  MG --> VM
  TSH --> VM
  DL --> VM
  VM --> PR
  VM --> CAL
  VM --> LP
  VM --> EW --> BR --> H --> PL
  PL -. implemented by .-> DV
  PL -. implemented by .-> DR
  DV --> W
  DV --> SO
  DR --> SO
  classDef new fill:#f2541b,color:#fff,stroke:#f2541b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3
  classDef existing fill:#e4e4e7,stroke:#a1a1aa
```

Interfaces and implementations.
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +WatchDay(ctx, day) chan DayView
    +WatchDays(ctx, from, n) chan DaysView, error
    +WatchDayCounts(ctx, from, n) chan DayCountsView, error
    +DropTask(ctx, DropTask) Result, error
  }
  class Service
  Service ..|> Planner
  class viewWatcher {
    <<interface>>
    +markDirty()
  }
  class watcher~V~ {
    dirty chan
    out chan V
  }
  watcher ..|> viewWatcher
  Service --> viewWatcher : viewSubs
  class server["connectapi.server"]
  server --> Planner
  class LocalPrefs {
    <<interface>>
    +view Flow~ViewMode~
    +setView(ViewMode)
  }
  class SharedLocalPrefs
  class FakePrefs["FakePrefs (tests)"]
  SharedLocalPrefs ..|> LocalPrefs
  FakePrefs ..|> LocalPrefs
  class TodayViewModel
  TodayViewModel --> LocalPrefs
```

Interaction: dragging a task across days in Week (AC-6), and the refused path (AC-12).
```mermaid
sequenceDiagram
  participant U as Finger
  participant DL as DragLayer
  participant VM as TodayViewModel
  participant P as Pending/Predict
  participant C as core (DropTask)
  participant WS as WatchDays stream
  U->>DL: release over Wed between C and D
  DL->>VM: dropIn(A, Wed, Drop(above=C, below=D))
  VM->>P: add(Edit.Move(A, drop, Wed))
  P-->>VM: predictWeek: A removed from Mon, inserted in Wed
  VM->>C: dropTask(task=A, day=Wed, above=C, below=D)
  Note over C: A not shown on Wed → cellDrop (planCellDrop)
  alt lands
    C-->>VM: revision r
    WS-->>VM: WatchDaysResponse at r (Mon: B · Wed: C, A, D)
    VM->>P: settle(r) → edit dropped
  else FAILED_PRECONDITION (list changed)
    C-->>VM: error
    VM->>P: fail(token) → overlay removed
    VM-->>U: notice "Couldn't move the task — the list changed"
  end
```

Interaction: picking a day in "Move to day…" (AC-18), with live counts (AC-14).
```mermaid
sequenceDiagram
  participant S as TaskSheet grid
  participant VM as TodayViewModel
  participant C as core
  participant CS as WatchDayCounts stream
  S->>VM: pickerMonth(Dec 2026) (sheet opens)
  VM->>CS: watchDayCounts(from=Nov 30, count=42)
  CS-->>VM: counts (primed)
  alt picked the task's own day
    S->>VM: moveToDay(T, own day) → nothing sent
  else another day
    S->>VM: moveToDay(T, Dec 24)
    VM->>C: dropTask(task=T, day=Dec 24) (no rows: appendDrop)
    C-->>VM: revision r
    CS-->>VM: counts at r (24th +1, today −1)
  end
```

Watcher lifecycle, shared by the three streams.
```mermaid
stateDiagram-v2
  [*] --> Primed: Watch* (build under mu, send)
  Primed --> Idle
  Idle --> Building: commit / rollover marks dirty
  Building --> Idle: same as last (no send)
  Building --> Sent: changed (replace unread)
  Sent --> Idle
  Idle --> [*]: ctx done (unregister, stop idle rollover watcher)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `watchView[V]` (`internal/core/watch.go`) | Core | **New (extracted)** | The latest-value watcher, taken from `WatchDay`'s body: primed under `mu`, then dirty → build → send if changed, replacing an unread value. `viewSubs` replaces `daySubs`. `WatchDay` is migrated in the same slice |
| `WatchDays`, `daysView` (`dayview.go`) | Core | New | One pass over `s.tasks` puts each top-level task into the days it is `ShownOn`: its own day, its completion day, and today when carried. Then each day gets `sortTasks`, the cap and series, as in `dayView`. The period's `Counts` counts each top-level task once. Every inner `DayView.Revision` equals the outer one |
| `WatchDayCounts`, `daysCounts` (`dayview.go`) | Core | New | The same bucketing, counts only (`DayCounts.add`) |
| `WatchDay`, `notifyDay`, `stopIdleDayWatcher` | Core | Changed | Same behaviour, built on `watchView` and `viewSubs` |
| `DropTask` / `validDrop` / `resolveDrop` (`drop.go`) | Core | Changed | `validDrop` now accepts no row and no parent. `resolveDrop` dispatches as in the Overview table. **`cellDrop`** is a literal port of `order.ts planCellDrop`: a completed task gives ErrPrecondition; rows around the point in the day's own section land it between them; otherwise it lands at the near end of the day's own tasks, first or last by the point's group. **`appendDrop`** is a port of `planAppend`: last of the day's full top-level order, at the top level, and a no-op when the task is already last. It adds the Mac drag layer's done guard: a completed task with `day != old.Day` is ErrPrecondition, which covers a drop on a heading of its completion day and a "Move to day…" that races a sync completing the task. With a parent, a task that isn't shown and is completed gives ErrPrecondition |
| `planner.proto` | Contract | Changed | `WatchDays` and `WatchDayCounts` with their messages; the `drop_task.point` rule removed; the DropTask doc rewritten (see API design) |
| `connectapi` `server.go`/`convert.go` | Adapter | Changed | Two stream handlers, copies of `WatchDay`'s, parsing `from` with `dayFromProtoStrict`; `daysViewToProto`, `dayCountsViewToProto`; `validate_test.go` cases for the new CEL rules |
| `ui/src/lib/order.test.ts` + `test/fixtures/drops.json` | Tests | Changed | Changes to the fixtures:
- The schema gains a **view day** (`"day": n` on a case, default 0 = today). `about` and both readers are updated: Go passes `Day: today.AddDays(c.Day)`, and TS builds `cellOrder` with the same shown-on filter.
- New `planCellDrop` and `planAppend` sections are read by **both** `order.test.ts` and `drop_test.go`.
- A `planCellDrop` case's source must not be shown on the cell day, and the TS reader asserts it.
- The done-guard `planAppend` cases (completed task onto another day, including onto its completion day) are `coreOnly`, because on the Mac `dnd.ts` blocks them before `planAppend`. Cross-day nesting is phone-only, so those cases are `coreOnly` too.
- Phone-only section cases go in a new **`sectionDrop`** section, read only by `DropsTest.kt`, since the Mac's `dragDrop` has no sections: heading or empty area = end of day; a completed row has no target in another day.
- Existing `dragDrop` cases are unchanged.

This keeps ADR 0043's three-reader invariant, with each section's readers listed in `about` |
| `test/acceptance/android-gestures/errors_test.go` | Tests | Changed | Three cases are **inverted** by this feature: "no row and no parent" (:45, was INVALID_ARGUMENT), "a task not in the view of the day" (:70) and "today's task dropped in tomorrow's view" (:74, both were FAILED_PRECONDITION). They become positive cases in `test/acceptance/android-calendar`. Their replacement is "a completed task dropped in another day's view", which is still FAILED_PRECONDITION. android-gestures' acceptance README rows are updated |
| `Calendar.kt` (`today/`) | Android | New | Presentation date math ported from `ui/src/lib/day.ts`: `weekStart`, `weekDays`, `monthGrid` (Monday-first, 28–42 days), `weekLabel`, `monthLabel`, `longDay`, using java.time and locale formatters. No wire types |
| `LocalDate.toProtoDate()` (`today/TodayRows.kt`) | Android | **Extracted** | Sits beside the existing `Date.toLocalDate()` (abstractions.md). The 3 inline conversions in `TodayViewModel` migrate to it |
| `ViewMode` + `LocalPrefs.view/setView` | Android prefs | Changed | Persists Day/Week under the key `view` |
| `TodayViewModel` | Android | Changed | See "TodayViewModel changes" below |
| `TodayUiState` / `TodayRows.kt` | Android | Changed | `mode`. `week: List<DaySection>`: day, heading label, open count, and rows from the existing `rows()`. In Week, the counts row comes from `WatchDaysResponse.counts`, never a Kotlin sum, because carry-over would count twice. `month: MonthUi?`: cells with date, inMonth, today, selected and open |
| `Predict.kt` / `Pending.kt` | Android | Changed | An `Edit.Move` whose drop names no row means the end of the day. `predictWeek(days, edits)` applies each edit to its target day's section, as `predict` does. It removes a moved open task from the sections it no longer shows in: its old day, and today's carried copy unless the target is before today. That removal is a **prediction mirror of `ShownOn`**: change both together |
| `Drops.kt` / `DropTarget.kt` | Android | Changed | `dragDrop` runs over one section's `DropRow`s. Heading and empty-area items are "end of day" targets (a `Drop` with no row). A completed row gets no target outside its own day |
| `DragLayer.kt` | Android | Changed | Hit-tests section items (`h:<date>`, `e:<date>`) and month cells (bounds registered by `MonthGrid`). The target day sits on `Lifted`. The nest hint is drawn **after** the float, at the place the chosen option names |
| `WeekAgenda` (`today/WeekAgenda.kt`) | Android | New | Sections in the list's `LazyColumn`: a heading item, rows, then an empty/add item. The same `TaskRow`, swipes, sheet and TalkBack actions as Day. Scrolls to the shown day's section |
| `MonthGrid` (`today/MonthGrid.kt`) | Android | New | A grid of cells with a pager swipe (one month per gesture) and cell semantics. Used both in the header panel and in the sheet |
| `Header` (`TodayScreen.kt`) | Android | Changed | The day swipe is removed (`DAY_SWIPE_DP`, `DAY_FOLLOW`). The date label becomes a button that toggles the grid. The layout follows the chosen option, so the label never ellipsizes and nothing overlaps it (no `offset` drawing over neighbours). Adds the Day/Week switch; ‹ › labels follow the mode |
| `TaskSheet` | Android | Changed | Adds a "Move to day…" row, hidden for Done tasks, that swaps the sheet body for a `MonthGrid` picker |
| `strings.xml` | Android | Changed | New labels and TalkBack strings |
| `docs/adr/0044-android-calendar-period-views.md` | Docs | New | See Proposed ADRs |

**TodayViewModel changes**
- **Mode and stepping.** A mode, with `shownDay` shared by Day and Week, and `step(±1)` that moves by the mode.
- **One stream at a time.** The view stream is `flatMapLatest` on (mode, day). Day opens only `WatchDay`, and
  Week opens only `WatchDays(weekStart, 7)`; the other stream is closed.
- **Month state.** `month: MonthState?` holds whether the grid is open and the shown `YearMonth`. The counts
  stream stays open while any grid is visible.
- **Edits.** `moveToDay`, `dropIn(…, day)`, and `add(title, day)` (Day passes the shown day; a Week section
  passes its own).
- **Own-day guards.** These are UI policy, like `dragDrop` returning null. The shown day's cell gets no cell
  target. Picking the task's own day in the picker sends nothing.
- **Foreground.** `onForeground` keeps the mode, resets the day to today, and folds the grid.
- **Notification tap.** `revealTask` works in Week.

## Interfaces & contracts
Go (`internal/core/core.go`, on `Planner`):
```go
// MaxDaysViewDays bounds WatchDays; MaxDayCountsDays bounds WatchDayCounts (a 6-week month grid).
const (
	MaxDaysViewDays  = 7
	MaxDayCountsDays = 42
)

// DaysView is the view of consecutive days from From, as of Revision: Days[i] is exactly the
// DayView WatchDay gives for From+i (carry-over only into today), each with its own cap.
type DaysView struct {
	From     domain.Day
	Revision uint64
	// Days[i].Revision equals Revision; the watcher's same() zeroes all of them before comparing.
	Days []DayView
	// Counts counts every top-level task shown on any of the days once (carry-over doesn't double it).
	Counts DayCounts
}

// DayCountsView is the per-day counts of consecutive days from From, as of Revision:
// Counts[i] equals the Counts of WatchDay(From+i).
type DayCountsView struct {
	From     domain.Day
	Revision uint64
	Counts   []DayCounts
}

// WatchDays streams the views of n consecutive days from from (1 ≤ n ≤ MaxDaysViewDays) with
// WatchDay's latest-value semantics, rebuilt at the rollover. ErrInvalid for a zero from, n out
// of range, or a last day after 9999-12-31.
WatchDays(ctx context.Context, from domain.Day, n int) (<-chan DaysView, error)
// WatchDayCounts streams the per-day counts of n consecutive days from from
// (1 ≤ n ≤ MaxDayCountsDays), with the same semantics and errors.
WatchDayCounts(ctx context.Context, from domain.Day, n int) (<-chan DayCountsView, error)
```
`DropTask` keeps its signature. Its doc (`core.go:385`) is rewritten to match the proto comment below:
- No row and no parent is no longer ErrInvalid. It means the end of `Day`'s own top-level tasks, and a
  subtask leaves its parent.
- A task not shown in the view of `Day` is no longer ErrPrecondition when it is open. It takes `Day` through
  `cellDrop`.
- A completed task not shown in the view of `Day` is still ErrPrecondition.

The extracted watcher (`internal/core/watch.go`):
```go
// viewWatcher is a registered view subscriber; markDirty must not block. Called with mu held.
type viewWatcher interface{ markDirty() }

// watchView primes build() under mu, registers the watcher in s.viewSubs, starts the rollover
// watcher, and runs one goroutine that rebuilds on dirty and sends when !same(v, last), replacing
// an unread value. It unregisters (and stops an idle rollover watcher) when ctx is done.
func watchView[V any](ctx context.Context, s *Service, build func() V, same func(a, b V) bool) <-chan V
```
The drop ports (`drop.go`), with the same names as their TS originals in the doc comments:
```go
// cellDrop is order.ts planCellDrop for a task old that isn't in the view of cmd.Day.
func (s *Service) cellDrop(old domain.Task, cmd DropTask, today domain.Day) (MoveTask, bool, error)
// appendDrop is order.ts planAppend: old last among day's top-level tasks, at the top level.
func (s *Service) appendDrop(old domain.Task, day domain.Day) (MoveTask, bool, error)
```

Kotlin:
```kotlin
enum class ViewMode { DAY, WEEK }                      // prefs/LocalPrefs.kt
interface LocalPrefs { /* … */ val view: Flow<ViewMode>; suspend fun setView(mode: ViewMode) }

// today/Calendar.kt (presentation only; locale formatting)
fun LocalDate.weekStart(): LocalDate                    // Monday on or before
fun weekDays(start: LocalDate): List<LocalDate>        // 7 days
fun monthGrid(month: YearMonth): List<LocalDate>       // Monday-first whole weeks, 28–42 days
fun weekLabel(start: LocalDate, locale: Locale): String // "21 – 27 Dec", "28 Dec 2026 – 3 Jan 2027"
fun monthLabel(month: YearMonth, locale: Locale): String
fun longDay(day: LocalDate, locale: Locale): String     // "Wednesday 23 December"

// today/TodayRows.kt
fun LocalDate.toProtoDate(): com.google.type.Date       // beside Date.toLocalDate()

// today/TodayUiState.kt
data class DaySection(val day: LocalDate, val label: String, val today: Boolean, val open: Int, val rows: List<RowUi>)
data class MonthCell(val day: LocalDate, val inMonth: Boolean, val today: Boolean, val selected: Boolean, val open: Int)
data class MonthUi(val month: YearMonth, val label: String, val cells: List<MonthCell>)
// TodayUiState gains: mode: ViewMode, week: List<DaySection>?, weekLabel: String?, month: MonthUi? (header grid open)

// TodayViewModel / EditActions gain:
fun showMode(mode: ViewMode); fun step(delta: Int)      // day or week by mode
fun toggleMonth(); fun pageMonth(delta: Int); fun pick(day: LocalDate)
fun add(title: String, day: LocalDate)                  // was add(title); Day passes shownDay
fun moveToDay(id: String, day: LocalDate)               // sheet + month-cell drop: DropTask with no rows; nothing for the task's own day
fun dropIn(id: String, day: LocalDate, drop: Drop)      // a section drop (a Drop with no row = end of day)
fun pickerMonth(month: YearMonth?)                      // the sheet's grid (null closes its counts stream)
```
`Edit.Move(id, drop, day)` keeps its shape. A `Drop` that names no row and no parent means the end of `day`.

## API design
These are the full changes. They were checked in a scratch copy of `api/` with buf 1.75.0 (`tools/go.mod`),
and the whole diff is in `proto.diff` in this folder:
- `buf lint`: OK
- `buf format -d --exit-code`: OK
- `buf breaking --against ".git#branch=origin/mobile,subdir=api"`: OK (the build runs
  `make breaking BREAKING_BASE=origin/mobile`)

The RPCs are added after `WatchDay`:
```proto
  // WatchDays streams the views of count consecutive days from from (a week agenda): each day
  // exactly as WatchDay gives it for that date (carry-over only into the local today), all in one
  // message, so a move between two of the days is never seen half applied. The current views come
  // first, then the latest whenever any client's change (or a sync merge) or the local day
  // rollover changes one of them; a change that alters none sends nothing. A slow reader gets the
  // latest views: the stream is never aborted for falling behind. It ends when the client cancels
  // or the connection closes.
  // Errors: INVALID_ARGUMENT for an impossible from, a count outside 1..7, or a last day after
  // 9999-12-31; INTERNAL on an unexpected core failure.
  rpc WatchDays(WatchDaysRequest) returns (stream WatchDaysResponse);

  // WatchDayCounts streams the counts of count consecutive days from from (a month grid's
  // badges): each equal to the counts WatchDay gives for that day. Same stream semantics as
  // WatchDays.
  // Errors: INVALID_ARGUMENT for an impossible from, a count outside 1..42, or a last day after
  // 9999-12-31; INTERNAL on an unexpected core failure.
  rpc WatchDayCounts(WatchDayCountsRequest) returns (stream WatchDayCountsResponse);
```
The messages are added before `WatchDayRequest`:
```proto
// WatchDaysRequest opens a stream of the views of consecutive days.
message WatchDaysRequest {
  // First day (required). An impossible date (e.g. February 30) is INVALID_ARGUMENT.
  google.type.Date from = 1 [
    (buf.validate.field).required = true,
    (buf.validate.field).cel = {
      id: "watch_days.from.valid"
      message: "from must have year 1..9999, month 1..12 and day 1..31"
      expression: "this.year >= 1 && this.year <= 9999 && this.month >= 1 && this.month <= 12 && this.day >= 1 && this.day <= 31"
    }
  ];
  // Number of days, 1..7.
  int32 count = 2 [(buf.validate.field).int32 = {
    gte: 1
    lte: 7
  }];
}

// WatchDaysResponse is the latest view of the requested days.
message WatchDaysResponse {
  // First day: the request's from.
  google.type.Date from = 1;
  // Revision of the latest change the views include; every day's revision equals it.
  uint64 revision = 2;
  // Exactly count views (at most 7), in day order: days[i] is the view of from+i, as WatchDay's
  // response for that day (its own day, tasks, counts, series and omitted; its revision equals
  // revision).
  repeated WatchDayResponse days = 3;
  // The period's counts: every top-level task shown on any of the days counted once (a task
  // carried into today is not counted again for its own day).
  DayCounts counts = 4;
}

// WatchDayCountsRequest opens a stream of the counts of consecutive days.
message WatchDayCountsRequest {
  // First day (required). An impossible date (e.g. February 30) is INVALID_ARGUMENT.
  google.type.Date from = 1 [
    (buf.validate.field).required = true,
    (buf.validate.field).cel = {
      id: "watch_day_counts.from.valid"
      message: "from must have year 1..9999, month 1..12 and day 1..31"
      expression: "this.year >= 1 && this.year <= 9999 && this.month >= 1 && this.month <= 12 && this.day >= 1 && this.day <= 31"
    }
  ];
  // Number of days, 1..42 (a six-week month grid).
  int32 count = 2 [(buf.validate.field).int32 = {
    gte: 1
    lte: 42
  }];
}

// WatchDayCountsResponse is the latest counts of the requested days.
message WatchDayCountsResponse {
  // First day: the request's from.
  google.type.Date from = 1;
  // Revision of the latest change the counts include.
  uint64 revision = 2;
  // Exactly count entries (at most 42), in day order: counts[i] is the counts of the day from+i,
  // equal to WatchDay's counts for it.
  repeated DayCounts counts = 3;
}
```
`DropTask`:
- The `drop_task.point` CEL rule is removed.
- The RPC comment is replaced by the text below. Only the end-of-day sentence, the cell-rule sentence and the
  FAILED_PRECONDITION list change.
```proto
  // DropTask places a task where a person dropped it in the view of day: at the drop point
  // between the visible rows above_task_id and below_task_id (either empty at a list end), in the
  // subtask list of parent_task_id (empty: the top level); with no row and no parent, at the end
  // of day (last among day's own top-level tasks; a subtask leaves its parent). The core reads
  // the drop with the landing rules of that view, as the Mac's list does: an open task (or a
  // task of day) dropped next to a row of day's own tasks takes day (a carried-over task stops
  // being carried over); a task of day dropped among carried-over tasks lands at the near end of
  // day's own tasks; a task among rows of its own other day keeps that day; at the top level a
  // completed task never changes day (under a parent a task takes the parent's day); hidden
  // tasks (e.g. completed ones a client doesn't show) keep their relative order. A task that is
  // not in the view of day (dragged from another day's view, as the Mac's calendar cells do) is
  // read with the cell rule: an open one takes day, between the rows when they are day's own
  // tasks, else at the near end of day's own tasks. Under a parent it lands right after
  // above_task_id, else right before below_task_id, else last (no row named: the parent's last
  // subtask). It then moves the task as MoveTask does, its subtasks with it, in one undo step;
  // like MoveTask it doesn't change the parent's collapsed flag. Dropping a task where it already
  // is changes nothing: no undo step, unchanged revision.
  // Errors: INVALID_ARGUMENT for a malformed request (bad UUID, client id or date, a row or
  // parent equal to the task, a row equal to the parent, equal above and below rows); NOT_FOUND
  // for an unknown or deleted task; FAILED_PRECONDITION when the drop no longer fits the stored
  // state: a completed task that is not in the view of day, or dropped with no row and no
  // parent on a day other than its own; a named row or the parent is
  // unknown, deleted or not in the view of day; a named row isn't in the drop's list (a
  // top-level row of the view at the top level, a subtask of the parent under a parent); the
  // parent is a subtask, done (unless the task is already its subtask) or the task's own
  // subtask; the task has subtasks or repeats and would go under a parent; or the neighbour
  // ranks are equal (a tie, which a refresh does not fix until ranks are rebalanced). Otherwise a
  // client seeing FAILED_PRECONDITION should show the latest view.
```
| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| WatchDays | none (a stream, like every Watch*) | INVALID_ARGUMENT, INTERNAL | local client (the in-process bridge or the webview) |
| WatchDayCounts | none | INVALID_ARGUMENT, INTERNAL | same |
| DropTask (changed) | `POST /v1/tasks/{task_id}:drop` (unchanged) | No new code. No row and no parent is no longer INVALID_ARGUMENT, and an open task outside the view is no longer FAILED_PRECONDITION | same |

**Compatibility.** `buf breaking` is clean. What `DropTask` accepts gets wider: three earlier acceptance cases
are inverted, as listed under components (`errors_test.go`). The Mac doesn't call `DropTask`.
- **Shared schema.** `WatchDayResponse` is nested inside `WatchDaysResponse` on purpose: Kotlin's `rows()`
  then works unchanged on each day. As a result, a field added later to the single-day view also appears in
  the week. ADR 0044 records this.
- **Response bounds.** Bounds on response fields are stated in comments, not as `buf.validate` rules. The
  interceptor validates requests only, as with `WatchDayResponse`'s "at most 2000".
- **Range end.** The core checks that `from+count−1` is no later than 9999-12-31 (ErrInvalid), on the same
  path as the zero `from`.

## Data model & migrations
None. Day, rank and parent already describe the change, as with moves.

## Visual design
Options prototype: `design-options.html` (https://claude.ai/artifact/NPsr86wCbVvvah2i18hgMs). **Chosen: a mix**,
reviewed as a combined prototype, `design-chosen.html` (https://claude.ai/artifact/XMHGfJQhyHry8dNQ4yjLfk), and
approved with two changes (settled.md). The build follows `design-chosen.html` except where this section says
otherwise.

- **Header (option C):**
  - A small context line on top: "Today · Tuesday", "Wednesday", "This week", "Next week", plus the year when a
    week crosses years. The sync glyph sits at its right.
  - Below it, the big date or range ("Today", "22 December", "21 – 27 Dec") with a ▾ caret. This is the button
    that toggles the month grid ("Show month" / "Hide month").
  - The Today pill and ‹ › sit on the same row, right-aligned.
  - When they don't fit (font scale 1.5, long labels), the controls wrap onto their own row below the date,
    right-aligned. The label wraps only at a space and is never ellipsized or covered (AC-20).
  - No `offset` drawing: the sync glyph and the label are laid out, not translated.
  - This replaces the android-gestures header row, which had the date, pill, ‹ › and sync on one line.
- **Day · Week switch (option B):**
  - Text tabs on the line under the date row, the selected one underlined in accent ("Day view" / "Week view",
    selected state).
  - The counts row ("14 open · 1 in progress · 3 done", with "done" toggling completed) shares that line,
    right-aligned. At large text it wraps onto its own line.
- **Week (option B):**
  - A card per day (the Desk-list card style), with its heading above the card: weekday and date, a Today chip,
    and "N open" right-aligned, where N counts open + in progress.
  - Each card ends with a faint "+ Add to Thu" row that turns into an inline New task line for that day.
  - An empty day is just that row, which is also its drop area. A drop on the heading or that row lands at the
    end of the day.
  - The shipped New task bar stays docked and adds to the shown day.
- **Month grid (option B):**
  - Unfolds inline under the header.
  - Header row: month and year.
  - Weekday initials, Mon–Sun.
  - Each cell has:
    - the day number;
    - 1–3 accent dots under it (1 / 2–3 / 4+ unfinished);
    - today in accent;
    - the shown day ringed;
    - neighbouring-month days in faint text.
  - The same grid is used inside the sheet for "Move to day…".
  - While a lifted row is over the grid, the float shrinks to a small chip above the finger, and the hovered cell
    is highlighted.
- **Nesting hint (option A, changed from the combined prototype):** an accent tab, "→ Subtask of X", hangs from
  the lifted row's lower-right edge, outside the row. It moves with the row and flips above it near the bottom of
  the list. It is drawn after the float, so neither the float nor the finger (which is inside the row) covers it
  (AC-21). The target row keeps its tint.
- **Kept from the shipped app:** rows, swipes (option A's full-colour layer), the insertion line with a dot,
  48 dp targets, tokens and glyph style.
- **New glyphs:** caret and grid, in the same 14×14 stroke style.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Latest-value view watcher | **Extract** | `watchView[V]` in `internal/core/watch.go`; `WatchDay` migrated in the same slice | Three stream kinds would otherwise copy `WatchDay`'s 45-line goroutine body three times |
| Day-view semantics per day | Reuse | `domain.Task.ShownOn`, `sortTasks`, `dayTask`, `DayCounts.add`, the cap rule | `daysView` must equal 7 × `dayView` (checked by a property test) |
| Cross-day and end-of-day landing | Extend (literal ports) | `cellDrop` ← `order.ts planCellDrop`, `appendDrop` ← `planAppend`, dispatched in `resolveDrop`; `land` reused | The Mac already has the rule (ADR 0020). The core keeps it (ADR 0043). One fixture file drives each copy (learnings: "a ported UI rule keeps the exemplar's input shape") |
| Shared drop fixtures | Extend | `test/fixtures/drops.json`: new `planCellDrop`/`planAppend` sections read by `order.test.ts` and `drop_test.go`; `dragDrop` sections read by `DropsTest.kt` | The three-reader invariant |
| Rows per day | Reuse | `TodayRows.rows(view, …)` on each `WatchDayResponse` | Each day of `WatchDaysResponse` is a `WatchDayResponse` |
| Optimistic overlay | Extend | `Pending`, and `predict` → `predictWeek` (calls `predict` per section) | Same settle-by-revision path. The cross-section removal is a **prediction mirror of `ShownOn`** (change both together) |
| Drag machinery | Extend | `DragState`, `rowTargetAt`, `dragDrop`, autoscroll | Sections and cells are new target kinds. The line, the lift and autoscroll stay |
| Kept streams | Reuse | `core/Streams.kt keptStream` | — |
| Monday-first grid, labels | New (port) | `today/Calendar.kt` from `ui/src/lib/day.ts` | Presentation math, not a product rule (ADR 0039 allows formatting in Kotlin) |
| `LocalDate` → proto `Date` | **Extract** | `LocalDate.toProtoDate()` beside `Date.toLocalDate()` in `TodayRows.kt`; the 3 inline copies migrate | Flagged in `abstractions.md`; this feature adds 4 more call sites |
| Persisted view | Extend | `LocalPrefs` / `SharedLocalPrefs` (key `view`) | Same as `showCompleted` |
| Refused-move notice | Reuse | `Notice.MoveRefused`, `moveFailure` | — |
| Sheet | Extend | A `TaskSheet` row and a body swap | No second modal (tenet: in place) |
| Reduced motion | Reuse | `ValueAnimator.areAnimatorsEnabled()` | — |
| Month grid look | New | `MonthGrid` composable | No Android equivalent; the desktop's `MiniCalendar.svelte` is the visual reference |

## Architecture compliance
| Rule | How this design honours it |
|---|---|
| Android is platform only; screens read core views (ADR 0039) | Week rows, the week's counts and month counts come from `WatchDays`/`WatchDayCounts`. Kotlin does date math and formatting, the optimistic overlay (a declared mirror) and hit-testing |
| Drops are the core's rule, a literal port of `order.ts` (ADR 0043) | Cross-day and end-of-day landing are `planCellDrop`/`planAppend` ported into `drop.go` and pinned by shared fixtures. Kotlin sends the drop point (rows, or none) and the target day |
| Adapters depend on `core.Planner` only | The handlers call the new `Planner` methods |
| The generated planner API is imported only by connectapi, main and tests (plus the Android gen) | Unchanged |
| A write never waits for views | Builds run in the watcher goroutines: one O(N) pass per watcher per commit, like `WatchDay` |
| The bridge is a generic transport | No bridge change |
| The domain has no I/O | No domain change |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| 1, 3, 4 | VM mode and step, `Calendar.kt` labels, `WeekAgenda`, Header | JVM acceptance (fake transport) + device |
| 2 | `daysView` (carry only into today, completion day) + `rows()`; period `Counts` | Go acceptance (`test/acceptance/android-calendar`) + JVM + device |
| 5 | `LocalPrefs.view`, `onForeground` | JVM + device |
| 6, 7, 8, 9 | `cellDrop`, `appendDrop`, `underParent` across days, `drops.json` (+ `order.test.ts`), `DragLayer` sections, `dragDrop` per section, `predictWeek` (past and future target cases) | Go unit + TS unit + Go acceptance + Kotlin `DropsTest`/`PredictTest` + device |
| 10 | `WeekAgenda` reusing the row actions; `add(title, day)` | device |
| 11, 14 (live) | `notifyDay` → `viewSubs` | Go acceptance (streams) + JVM |
| 12 | `moveFailure` | JVM |
| 13, 15, 16 | `MonthGrid`, VM month state, the Header toggle | JVM + device |
| 14 | `daysCounts` | Go unit + acceptance |
| 17 | `DragLayer` cell targets; the VM own-day guard (no target on the shown day's cell); `moveToDay` → `appendDrop` | JVM (guard) + device + Go acceptance |
| 18 | `TaskSheet` + `MonthGrid` picker; the VM own-day guard; `moveToDay` → `appendDrop` (a subtask un-nests) | JVM (guard) + device + Go acceptance |
| 19 | Header swipe removed; gestures `GesturesTest` AC-4 inverted | device |
| 20 | Header layout | device (360 dp, font scale 1.5, bounds) |
| 21 | `DragLayer` hint placement | device (bounds on every frame while held) |
| 22 | Semantics, strings | device (in the style of `GesturesA11yTest`) |
| 23 | `areAnimatorsEnabled` | device |
| 24 | `BenchmarkDaysView`/`BenchmarkDayCounts` (Go), `@Perf` device tests, `EditTiming` | bench + device @Perf |

## Security considerations
- **Exposure.** Both streams are local: the in-process bridge or the webview mux, behind the same handler as
  `WatchDay`.
- **Bounded inputs.** `count` is capped at 7 and 42, the range end is checked, and each day keeps
  `MaxDayViewTasks`. A week message therefore holds at most 7 × 2000 tasks, without notes. That is the same
  order of size as a `GetSnapshot` page, and the client is trusted.
- **No new authority.** The widened `DropTask` still takes `mu` and runs `checkParent`/`checkSeries` through
  `moveLocked`.

## Alternatives considered
### Seven `WatchDay` streams for the week — rejected
This needs no API change. But a cross-day move updates two streams at different times, so a task can flash in
two places or in none. It also costs 7 goroutines and 7 full scans per commit, and a period count can't be
summed from them.
### A `GetSnapshot` range with Kotlin bucketing (the Mac's way) — rejected
Kotlin would copy carry-over and counts, which ADR 0039 forbids. `InRange` also carries tasks into every day
of a range.
### `MoveTask` from Kotlin for cross-day moves — rejected
Kotlin would compute rank neighbours from each day's full order, hidden rows included. ADR 0043 removed that
from the phone. `MoveTask` also has no guard against moving a completed task.
### Relaxing `resolveDrop`'s "not in the view" guard and reusing `planMove` — rejected (design critique ARCH-1/API-4)
`planMove` keeps an open task of another day on its own day when it is dropped among carried or completed
rows. The Mac's `planCellDrop` is the rule written for drops into another day's cell.
### Month counts from `WatchDays(42)` — rejected
That sends about 42 views of rows to draw 42 numbers.
### A separate `AppendTask`/`MoveToDay` RPC — rejected
`DropTask` with no rows is exactly the Mac's `planAppend`. One RPC keeps one landing rule.

## Risks & open points
- **"Open" count (for the gate).** The spec says a cell shows "the same open count the day's list shows".
  The list's "open" (`DayCounts.Open`) excludes In progress, so a day with only Doing tasks shows no badge.
  The design follows the spec as written. Should cells and Week headings count Open + In progress instead?
- **Inverted earlier contracts.** These change in the slices that change the behaviour:
  - android-gestures `GesturesTest` AC-4 (header swipe) → this feature's AC-19;
  - the three `errors_test.go` cases.
- **Perf.** `daysView` is one O(N) pass per watcher per commit. With Week and the grid both open, two
  watchers rebuild per commit (plus the pending count), about 1 ms for 10k tasks, off the write path. Go
  benchmarks guard it.
- **Carried copies in prediction.** A task moved to a day before today stays carried. `predictWeek` removes
  the carried copy only when the target is today or later. The core's view corrects anything else on the next
  frame.
- **Header fix and nest hint** depend on the chosen visual option. Their ACs (20, 21) are bounds checks that
  don't depend on the option.

## Design critique (round 1) — resolved
- **ARCH-1 / API-4** (the cross-day landing missed carried and completed rows): `planCellDrop`/`planAppend`
  are ported literally, with a dispatcher and fixture sections for TS and Go.
- **ARCH-2** (week counts would double carry-over): period `Counts` added to `DaysView` and
  `WatchDaysResponse`.
- **ARCH-3** (own-day no-op): VM guards with JVM tests, mapped in AC-17/18.
- **ARCH-4** (`predictWeek` mirrors `ShownOn`): declared as a mirror, with tests for past and future
  targets.
- **ARCH-5**: `toProtoDate()` sits beside `toLocalDate()`.
- **Round 2:**
  - ARCH-1: `appendDrop` refuses a completed task onto another day.
  - ARCH-2: the dispatch order is chosen and recorded, and the fixtures gain a view day and a precondition.
  - ARCH-3: the `sectionDrop` fixture section and the ordered dispatch.
- **ARCH-6**: the doc of inner revisions, `add(title, day)` and the one-stream-per-mode rule are stated.
- **ARCH-7**: the diagram arrows go through `Planner` and `EditWriter`.
- **API-1**: the full proto is above and the buf results are quoted.
- **API-2**: the DropTask doc and the error table are rewritten.
- **API-3**: the inverted `errors_test.go` cases are listed.
- **API-5**: response rules are moved to comments.
- **API-6**: `from` is added to `WatchDaysResponse`, and the nested fields are documented.
- **API-7**: the range end is checked.

## Proposed ADRs
**`docs/adr/0044-android-calendar-period-views.md`.** 0044 is free on `origin/mobile` and no in-flight
feature claims it. It amends 0039 and 0043, and records:
- **Period views.** `WatchDays` and `WatchDayCounts` send one message per period, built in one pass; the
  period counts count each task once; `WatchDayResponse` is nested as a shared schema.
- **Shared watcher.** The `watchView` watcher is shared by all three streams.
- **Drop rules.** `DropTask` dispatches in order to `underParent`, `appendDrop` (`planAppend` plus the Mac
  drag layer's done guard), `planMove` (for any task the view shows) or `cellDrop` (`planCellDrop`). Shown
  tasks keep the phone's Day rule in Week too; see the Overview for why. The fixtures gain a view day, a
  phone-only `sectionDrop` section and per-section readers.
- **Header.** The phone's header day swipe is removed.

It is written in build as `docs/adr/0044-…`, and "amended by 0044" is added to the status lines of 0039 and
0043 (the repo convention; `BRAIN/decisions` is not used).
