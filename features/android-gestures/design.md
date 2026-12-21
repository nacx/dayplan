# Design: Android gestures (drag to reorder, swipe actions, day navigation)
Spec: ./spec.md · Exemplars: android-editing (ADR 0041: `Pending`/`Predict`/`EditWriter`, intent RPCs through the generic bridge) and drag-reorder (ADR 0017: `MoveTask` by neighbours) · Visual: mix chosen from the 3-option prototype (https://claude.ai/artifact/XngkdBqnewDLY4Qzb4jpkE): **day control and swipe from option A, drag from option B**

## Overview
Three things change:

1. **The day view takes a day.** `WatchDayRequest` gets an optional `day`. Unset means the local today and follows midnight, as now. The core selects the view's tasks with a new domain rule, `Task.ShownOn(day, today)`. On today it is `InRange`, with carry-over. On any other day it is the day's own tasks plus the tasks completed that day, which is the Mac's `#topOf` rule (`ui/src/lib/stores/tasks.svelte.ts:270`). ADR 0039 planned this field.
2. **The core reads a drop.** A new intent RPC, `DropTask(task, day, above, below, parent)`, takes the Mac's own `Drop` (the visible rows around the drop point and the subtask list it is in) for the view of `day`. The core runs a literal Go port of the Mac's landing rule (`planMove`/`land`/`underParent`) against its full order: hidden completed tasks, carried-over days, nesting and day adoption. It then runs the existing move path in one undo step.
   - Kotlin reads only *where* the finger is: which visible rows the drop point sits between. That is the Mac's `dragDrop`/`keyboardDrop` row reading, which ADR 0017 calls UI policy. Kotlin has no copy of the landing rule (ADR 0028), and it needs no data the view lacks; the view can't give Kotlin the neighbours inside the carried-over block, because tasks completed earlier on those days are missing.
   - The TalkBack actions Move up/down, Make subtask and Move out of parent are drops too.
3. **Android gestures, all in `today/`.**
   - A row gesture detector handles tap, long-press, drag and horizontal swipe.
   - Pure `DropTarget`/`Drops` modules turn the pointer into a row edge, and a row edge into a `Drop` (the `dragDrop` port). They also give the TalkBack moves (the `keyboardDrop` port).
   - A drag layer draws option B's insertion line, chip and floating row over a list that stays still.
   - Option A's full-colour swipe layers and option A's header: ‹ ›, a Today pill, the sync glyph, and a swipe on the date row.
   - `TodayViewModel` gains the shown day, `drop`, `toggleDone`, and an add that targets the shown day.
   - `Pending` gains `Edit.Move`, and `Predict` reorders rows for the next frame (a prediction mirror, named in ADR 0043).

## Diagrams

Placement: what this feature adds or changes, by layer.
```mermaid
flowchart LR
  classDef new fill:#f2541b,color:#fff,stroke:#f2541b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:5 3,color:#18181b
  classDef existing fill:#e4e4e7,stroke:#a1a1aa,color:#18181b
  subgraph Android["android/ (Kotlin, platform only)"]
    TS["TodayScreen + Header"]:::changed
    RG["RowGestures"]:::new
    DL["DragLayer"]:::new
    DT["DropTarget / Drops (pure)"]:::new
    VM["TodayViewModel"]:::changed
    PE["Pending / Predict"]:::changed
    EW["core/EditWriter"]:::existing
  end
  subgraph Bridge["mobile/bridge"]
    BR["Core.Call / StartStream"]:::existing
  end
  subgraph Adapter["internal/adapter/connectapi"]
    SV["Server.DropTask / WatchDay"]:::changed
  end
  subgraph Core["internal/core"]
    DR["Service.DropTask (drop.go)"]:::new
    MV["move path (MoveTask)"]:::changed
    DV["WatchDay(day) / dayView"]:::changed
  end
  subgraph Domain["internal/domain"]
    SO["Task.ShownOn"]:::new
  end
  subgraph Contract["api/"]
    PR["DropTask RPC, WatchDayRequest.day"]:::changed
  end
  TS --> RG & DL & VM
  RG --> VM
  DL --> DT
  TS --> DT
  VM --> PE & EW
  EW --> BR
  VM --> BR
  BR --> SV --> DR --> MV
  SV --> DV --> SO
  DR --> SO
  SV -.-> PR
```
Legend: solid orange = new, dashed orange = changed, grey = existing.

Interfaces and implementations.
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +DropTask(ctx, DropTask) Result, error
    +WatchDay(ctx, day Day) chan DayView
  }
  class Service
  Service ..|> Planner
  class DropTask {
    Client ClientID
    ID domain.ID
    Day domain.Day
    Above domain.ID
    Below domain.ID
    Parent domain.ID
  }
  Planner --> DropTask
  class Edit {
    <<sealed>>
  }
  class Move {
    id String
    drop Drop
    day LocalDate
  }
  Move --|> Edit
  class Drop {
    above String?
    below String?
    parent String?
  }
  Move --> Drop
  class DropsKt {
    +dragDrop(visible, id, rowId, edge, nestable) Pair~Drop, DropLine~?
    +keyboardDrop(visible, id, up, viewDay) Drop?
    +mayNest(task, parent) Boolean
    +rowMoves(visible, id, viewDay) RowMoves
  }
  class DropTargetKt {
    +rowTargetAt(items, lifted, y, x, width) Pair~String, Edge~?
  }
  DropTargetKt --> DropsKt
  class TodayViewModel {
    +go(delta Int)
    +goToday()
    +onForeground()
    +drop(id, Drop)
    +toggleDone(id)
    +add(title)
    +delete(id)
    +undoDelete()
  }
  TodayViewModel --> Move
  TodayViewModel --> EditWriter : DropTask / NestTask / UnnestTask
  EditWriter --> Planner : via bridge and connectapi
  class EditWriter
```

Main flow: a drop (AC-11) and a refused drop (AC-21).
```mermaid
sequenceDiagram
  participant U as Finger
  participant RG as RowGestures
  participant DL as DragLayer/DropTarget
  participant VM as TodayViewModel
  participant P as Pending/Predict
  participant EW as EditWriter
  participant C as core DropTask
  participant W as WatchDay(day)
  U->>RG: long-press (400 ms)
  RG->>DL: lift(id) + haptic LongPress
  U->>RG: move
  RG->>DL: pointer(y, x) -> rowTargetAt -> dragDrop -> line / chip
  U->>RG: release
  RG->>VM: drop(id, Drop(above, below, parent))
  VM->>P: add(Edit.Move) -> predictDrop (next frame)
  VM->>EW: submit DropTaskRequest
  EW->>C: DropTask(day, above, below, parent)
  alt landed
    C-->>EW: revision r
    EW-->>VM: settle(token, r)
    W-->>VM: view at r (core order) -> Pending.received drops the edit
  else FAILED_PRECONDITION (list changed, tie, nest refused)
    C-->>EW: error
    EW-->>VM: drop(token) -> view shows core order
    VM->>VM: say(Notice.MoveRefused) (NOT_FOUND: silent)
  end
```

Row gesture states (one detector per row, `RowGestures.kt`).
```mermaid
stateDiagram-v2
  [*] --> Down
  Down --> Tap: up before 400 ms, no slop
  Down --> Swiping: horizontal slop first
  Down --> Released: vertical slop (the list scrolls)
  Down --> Lifted: 400 ms, no slop
  Lifted --> Dragging: move past slop
  Lifted --> Sheet: up without moving
  Dragging --> Dropped: up over a target
  Dragging --> Cancelled: up outside / cancel
  Swiping --> Committed: up past threshold
  Swiping --> SnapBack: up before threshold
  Tap --> [*]
  Sheet --> [*]
  Dropped --> [*]
  Cancelled --> [*]
  Committed --> [*]
  SnapBack --> [*]
  Released --> [*]
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `Task.ShownOn(day, today Day) bool` | `internal/domain/task.go` | new | Which tasks a day view lists: `InRange(day, day)` when `day == today`; otherwise planned on `day` or completed on `day` (Mac `#topOf`) |
| `Service.WatchDay(ctx, day)`, `dayView(day)` | `internal/core/dayview.go`, `core.go` | changed | Zero day = local today, following midnight (today's behaviour). A fixed day stays fixed but is rebuilt at midnight, because "today" decides carry-over. Selects with `ShownOn`; `CarriedOver` only when the view is today |
| `Service.DropTask`, `resolveDrop` | `internal/core/drop.go` (new file) | new | Validate, then resolve the `Drop` into a `MoveTask` under `mu` (literal port of `planMove`/`land`/`underParent`) and run the shared move path; no-op → no step |
| move path | `internal/core/planner.go` | changed (refactor) | `MoveTask` split into validation + `moveLocked(old, cmd)` so `DropTask` reuses the same placement, rank, `apply` and undo step (kind `move`) |
| `DropTaskRequest/Response`, `WatchDayRequest.day` | `api/dayplan/v1/planner.proto` | new / changed | Contract (see API design) |
| `Server.DropTask`, `Server.WatchDay` | `internal/adapter/connectapi/server.go`, `convert.go` | new / changed | Strict date parse (`dayFromProtoStrict`), drop mapping, errors via `toConnectError` |
| Generated code | `api/gen`, `ui/src/gen`, `android/app/gen` | regenerated | `make gen` |
| `TodayViewModel` | `android/.../today/` | changed | `shown: MutableStateFlow<LocalDate?>` (null = today) → `flatMapLatest { dayViews(it) }`; `go`, `goToday`, `onForeground` (ON_START → today); `add` on the shown day; `drop`; `toggleDone` (Done with the 2 s grace / back to To do); `Notice.MoveRefused` on FAILED_PRECONDITION from DropTask, NOT_FOUND silent; replays `lastView` only for the same day; reveal waits for today's view |
| `Edit.Move`, `predictDrop` | `today/Pending.kt`, `today/Predict.kt` | changed | Pending drop; next-frame order prediction (move the block between the named rows or under the parent; clear `carried_over` and set the day when it adopts the view's day). A prediction mirror of `resolveDrop`: the view's order wins. `predict` applies Add, Restore and Move only to the view of the edit's day |
| `Drops.kt`, `DropTarget.kt` | `today/` | new (pure Kotlin) | `Drops.kt`: ports of `order.ts` `dragDrop`, `keyboardDrop`/`siblingDrop` and `tree.ts` `mayNest` (UI row reading and the presentation nest gate, ADR 0017), `rowMoves` (TalkBack). `DropTarget.kt`: `rowTargetAt` (pointer → row edge over the still list, option B's hit zones) |
| `RowGestures.kt` | `today/` | new | `Modifier.rowGestures(...)`: one `awaitEachGesture` detector: tap, long-press lift, drag, release-without-move → sheet, horizontal swipe with `Animatable` offset and a threshold (⅓ row width); vertical slop releases to the LazyColumn |
| `DragLayer.kt` | `today/` | new | Overlay in the list's `Box`: floating copy of the lifted block (elevation, follows the pointer), the 2 dp accent insertion line with a dot (indented 32 dp for a subtask), the "Subtask of …" chip and target tint; autoscroll near the edges (`listState.scrollBy` loop) |
| `SwipeBackground` | `today/TodayScreen.kt` | new composable | Option A: full-width `sync-ok` (Done / Not done, ✓ / ↺) or `error` (Delete, trash) layer with icon + label; icon scales 1.25× at the threshold |
| `Header` | `today/TodayScreen.kt` | changed | Option A: date label (`dayLabel`), "Today" pill when away, ‹ › 48 dp buttons ("Previous day"/"Next day"), sync glyph kept at the end; horizontal swipe on the date row = one day per gesture (56 dp threshold); polite live region announces the new day |
| `TaskRow` | `today/TodayScreen.kt` | changed | `rowGestures` replaces `combinedClickable`; `customActions` (Move up, Move down, Make subtask of …, Move out of …, Mark done / Mark not done, Delete), shown only when they apply; the source row dims while lifted |
| `dayLabel(day, today, locale)` | `today/Labels.kt` | new function | "Today"/"Yesterday"/"Tomorrow", else the locale's skeleton `EEEdMMM` ("Mon 22 Dec") |
| `TodayUiState.Ready` | `today/TodayUiState.kt` | changed | Adds `today` (the local date) and `away`; `Notice.MoveRefused` |
| reveal | `TodayScreen` `LaunchedEffect(reveal)` | changed | Calls `goToday()` before scrolling (AC-9) |

## Interfaces & contracts
**Drop shape.** The request carries the Mac's `Drop` (`ui/src/lib/order.ts:31`) as is: the visible rows **above** and **below** the drop point, and the **parent** whose subtask list the drop lands in (`""` = top level). The Mac's own cases then hold verbatim: the carried/own boundary step, the gap before a parent's first subtask, and nesting by `parent` with no rows around it. This settles ARCH-1 and ARCH-2 of the design critique.

Go (core):
```go
// core.go: Planner
// DropTask places a task where a person dropped it in the view of Day (see DropTask).
// Dropping a task where it already is changes nothing: no undo step, and the revision is unchanged.
DropTask(ctx context.Context, cmd DropTask) (Result, error)
// WatchDay streams the view of day (the zero Day: the local today, following midnight) ...
WatchDay(ctx context.Context, day domain.Day) <-chan DayView

// DropTask is the command to place a task at a drop point of the view of Day: between the
// visible rows Above and Below (either empty at a list end), in the subtask list of Parent
// ("" = the top level), as order.ts's Drop.
type DropTask struct {
	Client ClientID
	ID     domain.ID
	Day    domain.Day // the view's day; required
	Above  domain.ID
	Below  domain.ID
	Parent domain.ID
}

// domain/task.go
// ShownOn reports whether a top-level task belongs in the view of day when the local date is
// today: on today it is InRange(day, day) (carry-over included); on any other day it is the
// day's own tasks plus the tasks completed that day (nothing carries into another day).
func (t Task) ShownOn(day, today Day) bool
```
**`resolveDrop`** (`internal/core/drop.go`) is a literal port of `planMove`, `land` and `underParent` (`ui/src/lib/order.ts:66-194`). The view's `order` is the top-level tasks `ShownOn(Day, today)` in (day, rank, id) order, and `dayTasks`/`childrenOf` are the core's full orders. Hidden rows therefore keep their place, and tasks the view lacks never become neighbours by mistake. The resolved `MoveTask` runs through the shared move path.

1. **Validation** before the port runs:
   - The task must exist (NOT_FOUND).
   - The task must be in the view of `Day`: the task, or its parent, must be `ShownOn(Day, today)`.
   - The named rows must be in the drop's list, exactly as the port looks them up. With `Parent` empty, `Above` and `Below` must be top-level rows of `order`. With `Parent` set, `Parent` must be a top-level row of `order`, and `Above` and `Below` must be its live subtasks.
   - At least one of `Above`, `Below` or `Parent` must be set.
   - The task can't be its own parent or neighbour, a row can't be the parent (INVALID_ARGUMENT, `drop_task.row_not_parent`), and the task can't go under one of its own subtasks.
   - Every null that `planMove`/`underParent` can return is therefore either caught here (unknown task, unknown row or parent, no point) or is "already there" (rule 4). One acceptance case per refused shape.
   
   Every failure here is FAILED_PRECONDITION, except a request that is malformed outright, which is INVALID_ARGUMENT. This keeps a stale or scripted drop from becoming a silent move across days, which the spec leaves out of scope (API-3).
2. **Under a parent** (`underParent`): the task lands right after `Above`, else right before `Below`, else last, among all of the parent's subtasks (hidden ones included), on the parent's day. `checkParent`/`checkSeries` in `apply` refuse a nest the Mac refuses (FAILED_PRECONDITION).
3. **Top level** (`planMove`): the target is a group (a day) and a place in it, between the rows or at one end.
   - The task adopts the view's day when it is open, or belongs to that day, **and** `Above` **or** `Below` is in the view day's own group. This is the boundary case: a carried-over task dropped just above today's first own row takes today.
   - Otherwise, a task of the view day dropped among another day's rows goes to the nearest end of its own section.
   - A task among rows of its own other day keeps that day and lands between them.
   - A task among rows of yet other days goes to the nearest end of its own day's group.
   - A completed task never changes day.
   - `land` then takes the neighbours from the target day's **full** order, so hidden rows stay together (AC-19).
4. **No-op.** When `planMove`/`underParent` return null because the task is already there, the call returns OK, with no step and an unchanged revision. A null for any other reason is caught by rule 1 first.
5. **Ties.** Tied neighbour ranks are FAILED_PRECONDITION, as with MoveTask (ADR 0017).

The Go unit table for `resolveDrop` is the case list of `ui/src/lib/order.test.ts`'s `planMove` tests (`Drop` → `MoveTarget`/null), written once as a shared fixture list in the plan and checked in both languages.

Kotlin (presentation and prediction mirrors, ADR 0043):
```kotlin
// today/Drops.kt: ports of order.ts's row reading (UI policy per ADR 0017; no landing rule)
/** The row facts the ports read, built by rows() next to RowUi (ARCH-3). Groups are by `day`
 *  (the task's own day, as order.ts groupOf): carried rows of different earlier days are
 *  different groups. `pinned` = has subtasks (hidden ones count) or repeats. */
data class DropRow(val id: String, val depth: Int, val parentId: String?, val day: LocalDate, val done: Boolean, val pinned: Boolean)
data class Drop(val above: String? = null, val below: String? = null, val parent: String? = null)
enum class Edge { TOP, BOTTOM, CHILD }
/** Where the insertion line or chip is drawn (DropLine): on a row's edge, as its child, or after a block. */
data class DropLine(val rowId: String, val edge: LineEdge)
enum class LineEdge { TOP, BOTTOM, CHILD, AFTER }
/** order.ts dragDrop: a row target → Drop + line; null for a nest it doesn't allow (no line, nothing sent). */
fun dragDrop(visible: List<DropRow>, id: String, rowId: String, edge: Edge, nestable: (parentId: String) -> Boolean): Pair<Drop, DropLine>?
/** order.ts keyboardDrop / siblingDrop: Move up/down for TalkBack; null where nothing moves. */
fun keyboardDrop(visible: List<DropRow>, id: String, up: Boolean, viewDay: LocalDate): Drop?
/** tree.ts mayNest (presentation mirror of checkParent/checkSeries): target top-level, not done, not itself;
 *  the task has no subtasks and doesn't repeat, or is already its subtask. */
fun mayNest(task: DropRow, parent: DropRow?): Boolean
/** The TalkBack actions that apply to row id (null = not offered): */
data class RowMoves(val up: Drop?, val down: Drop?, val nestUnder: String?, val unnest: Boolean)
fun rowMoves(visible: List<DropRow>, id: String, viewDay: LocalDate): RowMoves
// up/down = keyboardDrop (sent with DropTask). Presentation heuristic over the visible rows (a
// named ADR 0043 mirror, in the shared fixtures): a top-level row of the view day whose previous
// top-level row is another group gets no Move up (planMove lands it at the near end of its own
// section, where it already is). It can be wrong only when hidden completed tasks sort before it;
// the core then answers with a no-op.
// nestUnder = the previous top-level row's ID when mayNest → NestTask (expands the parent, as
// the Mac's Tab); unnest = the row is a subtask → UnnestTask (right after its parent, on the
// parent's day, as the Mac's Shift+Tab). Both reuse existing RPCs (ARCH-2 r2).

// today/DropTarget.kt: pointer → row target over the still list (option B)
data class ItemSpan(val id: String, val top: Int, val size: Int)
/** CHILD when over the middle 60 % of a top-level row's height and its right 45 %; otherwise the
 *  nearer edge (TOP/BOTTOM) of the row under the pointer; then dragDrop() reads it. Null when the
 *  pointer is outside the list. */
fun rowTargetAt(items: List<ItemSpan>, lifted: Set<String>, y: Float, x: Float, width: Float): Pair<String, Edge>?

// today/Pending.kt
data class Move(override val id: String, val drop: Drop, val day: LocalDate) : Edit  // Edit.Move
// Edit.Delete and Edit.Restore gain `day: LocalDate` (the view day the row was deleted from), so the
// per-day guard can apply them (ARCH-5 r2).
// today/Predict.kt
/** Next-frame prediction mirror of resolveDrop over the visible view: moves the block between the
 *  named rows or under the parent, sets carried_over = false and the day when it adopts the view's
 *  day. Pending Add, Restore and Move apply only when the edit's day equals view.day (ARCH-4). */
fun predictDrop(view: WatchDayResponse, e: Edit.Move): WatchDayResponse

// today/TodayViewModel.kt (EditActions grows accordingly)
fun go(delta: Int); fun goToday(); fun onForeground()
fun drop(id: String, drop: Drop)
fun nest(id: String, parentId: String); fun unnest(id: String)   // TalkBack; NestTask / UnnestTask, predicted as Edit.Move
fun toggleDone(id: String)          // swipe right; reuses startGrace
// reused as is: delete(id) / undoDelete() (swipe left), setStatus, tapCheck
// today/Labels.kt
fun dayLabel(day: LocalDate, today: LocalDate, locale: Locale): String
// today/TodayUiState.kt
data object MoveRefused : Notice // "Couldn't move the task — the list changed", FAILED_MS
```
**Day switching in the VM.**
- `shown: MutableStateFlow<LocalDate?>` (null means today) is fed into `flatMapLatest { dayViews(it) }`.
- The `onStart { emit(lastView) }` replay is kept only when `lastView.day` is the day requested, so a day change never shows the previous day's rows.
- `Ready.day` is always the view's day.
- **Reveal (ARCH-5):** `goToday()` first, then wait for `state.first { it is Ready && it.day == today }` before `revealIndex` and the scroll.

## API design
The block below is the full commented contract (new and rewritten comments). It was pasted into a scratch copy of `api/` and checked with the pinned buf (see Checks).
```proto
service PlannerService {
  // DropTask places a task where a person dropped it in the view of day: at the drop point
  // between the visible rows above_task_id and below_task_id (either empty at a list end), in the
  // subtask list of parent_task_id (empty: the top level). The core reads the drop with the
  // landing rules of that view, as the Mac's list does: an open task (or a task of day) dropped
  // next to a row of day's own tasks takes day (a carried-over task stops being carried over); a
  // task of day dropped among carried-over tasks lands at the near end of day's own tasks; a task
  // among rows of its own other day keeps that day; a completed task never changes day; hidden
  // tasks (e.g. completed ones a client doesn't show) keep their relative order. Under a parent
  // it lands right after above_task_id, else right before below_task_id, else last (no row named:
  // the parent's last subtask). It then moves the task as MoveTask does, its subtasks with it, in
  // one undo step; like MoveTask it doesn't change the parent's collapsed flag. Dropping a task
  // where it already is changes nothing: no undo step, unchanged revision.
  // Errors: INVALID_ARGUMENT for a malformed request (bad UUID, client id or date, a row or
  // parent equal to the task, a row equal to the parent, equal above and below rows, no row and
  // no parent); NOT_FOUND for an unknown or deleted task; FAILED_PRECONDITION when the drop no
  // longer fits the stored state: the task is not in the view of day; a named row or the parent
  // is unknown, deleted or not in the view of day; a named row isn't in the drop's list (a
  // top-level row of the view at the top level, a subtask of the parent under a parent); the
  // parent is a subtask, done (unless the task is already its subtask) or the task's own
  // subtask; the task has subtasks or repeats and would go under a parent; or the neighbour
  // ranks are equal (a tie, which a refresh does not fix until ranks are rebalanced). Otherwise a
  // client seeing FAILED_PRECONDITION should show the latest view.
  rpc DropTask(DropTaskRequest) returns (DropTaskResponse) {
    option (google.api.http) = {
      post: "/v1/tasks/{task_id}:drop"
      body: "*"
    };
  }

  // WatchDay streams the view of a day, the content of the Today screen: the view of day, or of
  // the local today when day is unset (following the local day rollover). The current view comes
  // first, then the latest whenever any client's change (or a sync merge) or the local day
  // rollover changes it (the rollover decides what carries over, so a fixed day's view is
  // rebuilt too); a change that doesn't alter the view sends nothing. A slow reader gets the
  // latest view: the stream is never aborted for falling behind. "Today" is the local day of
  // the device running the core. It ends when the client cancels or the connection closes; a
  // client that still wants updates resubscribes.
  // Errors: INVALID_ARGUMENT for an impossible day (e.g. February 30); INTERNAL on an
  // unexpected core failure.
  rpc WatchDay(WatchDayRequest) returns (stream WatchDayResponse);
}

// DropTaskRequest places a task at a drop point of a day view.
message DropTaskRequest {
  option (buf.validate.message).cel = {
    id: "drop_task.rows_not_self"
    message: "above_task_id, below_task_id and parent_task_id must differ from task_id"
    expression: "this.above_task_id != this.task_id && this.below_task_id != this.task_id && this.parent_task_id != this.task_id"
  };
  option (buf.validate.message).cel = {
    id: "drop_task.rows_distinct"
    message: "above_task_id and below_task_id must differ"
    expression: "this.above_task_id == '' || this.above_task_id != this.below_task_id"
  };
  option (buf.validate.message).cel = {
    id: "drop_task.row_not_parent"
    message: "above_task_id and below_task_id must differ from parent_task_id"
    expression: "this.parent_task_id == '' || (this.above_task_id != this.parent_task_id && this.below_task_id != this.parent_task_id)"
  };
  option (buf.validate.message).cel = {
    id: "drop_task.point"
    message: "a drop names a row above or below it, or a parent"
    expression: "this.above_task_id != '' || this.below_task_id != '' || this.parent_task_id != ''"
  };
  // Client issuing the command; scopes its undo history.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task to place (UUID): a top-level task or a subtask shown in the view of day.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // Day of the view the drop happened in; decides carry-over and the day an open task takes.
  // An impossible date (e.g. February 30) is INVALID_ARGUMENT.
  google.type.Date day = 3 [
    (buf.validate.field).required = true,
    (buf.validate.field).cel = {
      id: "drop_task.day.valid"
      message: "day must have year 1..9999, month 1..12 and day 1..31"
      expression: "this.year >= 1 && this.year <= 9999 && this.month >= 1 && this.month <= 12 && this.day >= 1 && this.day <= 31"
    }
  ];
  // Optional visible row (UUID) right above the drop point; empty at the start of the list (or
  // of the parent's subtasks).
  string above_task_id = 4 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
  // Optional visible row (UUID) right below the drop point; empty at the end of the list (or of
  // the parent's subtasks).
  string below_task_id = 5 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
  // Parent (UUID) whose subtask list the drop point is in; empty: the top level.
  string parent_task_id = 6 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
}

// DropTaskResponse is the result of DropTask.
message DropTaskResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the task was already there (no undo step).
  uint64 revision = 2;
  // Tasks the command changed: the task and every subtask or parent it changed with it, in
  // their new state, with their links and blocked state. It may also include tasks whose links
  // or blocked state changed as a consequence, which WatchChanges delivers too. Empty when
  // nothing changed.
  repeated Task upserted = 3;
  // Repeating series of the tasks in this message (and the series the command created or
  // changed), each once.
  repeated Series series = 4;
}

// WatchDayRequest opens a day-view stream.
message WatchDayRequest {
  // Day to view. Unset: the local today, following the local day rollover. Set: that day, even
  // when it becomes today or yesterday. An impossible date (e.g. February 30) is
  // INVALID_ARGUMENT.
  google.type.Date day = 1 [(buf.validate.field).cel = {
    id: "watch_day.day.valid"
    message: "day must have year 1..9999, month 1..12 and day 1..31"
    expression: "this.year >= 1 && this.year <= 9999 && this.month >= 1 && this.month <= 12 && this.day >= 1 && this.day <= 31"
  }];
}

// WatchDayResponse (changed comments only)
message WatchDayResponse {
  // The day the view is for: the requested day, or the local today when none was requested.
  google.type.Date day = 1;
  // The day's top-level tasks: those planned for day and those completed on day; when day is the
  // local today, also unfinished ones from earlier days (carried over). In (day, rank, id)
  // order. Empty when nothing is planned.
  repeated DayTask tasks = 3;
}

// DayTask (changed comment only)
message DayTask {
  // Planned for a day before the view's day, in today's view (always false in the view of any
  // other day); the same as its parent's on a subtask.
  bool carried_over = 2;
}
```
| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| `DropTask` | `POST /v1/tasks/{task_id}:drop` | INVALID_ARGUMENT, NOT_FOUND (task), FAILED_PRECONDITION (task, rows or parent outside the view, nesting, tie) | none (local core, like every RPC) |
| `WatchDay` | none (server stream, as today) | INVALID_ARGUMENT (impossible date via `dayFromProtoStrict`), INTERNAL | none |

**Checks** (scratch copy of `api/` with the block above, pinned buf via `go tool -modfile=tools/go.mod buf`, API reviewer and conductor):
- `buf lint` failed in round 1 on 5 COMMENTS issues (the unspecified enum value and the four `DropTaskResponse` fields). The block above adds those comments. The contracts slice re-runs lint on the real file.
- `buf format`: diffs only for inline option literals, fixed by using the multi-line form above. Slice 0 runs `buf format -w`.
- `buf breaking --against '.git#ref=origin/mobile,subdir=api'` (72283e5): **clean**. The change is additive (a new RPC and messages; a new field on an empty message), and old clients send no day and keep getting today.

**Client error handling.** `Notice.MoveRefused` is shown on FAILED_PRECONDITION. NOT_FOUND (the lifted task was deleted by a sync) clears the pending drop silently, because the view no longer has the row (spec edge case). INVALID_ARGUMENT, which a correct client never sends, goes through the generic failed notice.

## Data model & migrations
None. Ranks, days and parents are written by the existing move path.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Placing a task with ranks, day carry of subtasks, undo step | **Reuse** (refactor) | `Service.MoveTask` → `moveLocked` (`planner.go:553`) | DropTask resolves neighbours, then runs the same path; no second rank or undo code |
| Nest guards | **Reuse** | `checkParent` (`tree.go:95`), `checkSeries` (`series.go:387`) in `apply` | The core already refuses what the Mac refuses |
| Landing rule (carry-over, adoption, hidden order) | **New (Go)**, literal port of TS | `internal/core/drop.go` `resolveDrop` | ADR 0028: Kotlin holds no product rule, and the phone's view lacks the carried days' full order. Desktop keeps `order.ts`. The request keeps `order.ts`'s `Drop` shape, so one fixture list drives `order.test.ts` and the Go table; listed as a known TS↔Go mirror |
| Row reading of a drag / keyboard move | **New (Kotlin)**, port of TS | `today/Drops.kt` (`dragDrop`, `keyboardDrop`, `mayNest`) | UI policy per ADR 0017 (each UI reads its own rows); same fixture cases as `order.test.ts`/`tree.test.ts` |
| Day selection | **New** | `domain.Task.ShownOn` | The core's `InRange` carries into any day; the Mac's rule exists only in TS (`#topOf`). Pure, table-tested |
| Day view stream | **Extend** | `WatchDay(ctx, day)`, `dayView(day)` (already takes a day), `startDayWatcher` | One field, as ADR 0039 planned |
| Pending writes / overlay | **Extend** | `Pending`, `Edit`, `predict` (`today/`) | One new edit kind, as android-editing added its kinds |
| Delete + Undo on swipe left | **Reuse** | `TodayViewModel.delete` / `undoDelete`, `NoticeBar` | Same 8 s snackbar |
| Done with grace | **Extend** | `startGrace`/`endGrace` (VM), used by `toggleDone` | Shares the 2 s grace with `tapCheck` |
| Serial send | **Reuse** | `core/EditWriter` | Drops go in tap order with other edits |
| Stream per day | **Reuse** | `keptStream` (`core/Streams.kt`) under `flatMapLatest` | Never copy the loop |
| Day labels | **Extend** | `today/Labels.kt` `dayLabel` | Next to `reminderLabel`; replaces `headingFormat` |
| Gesture detection, drag layer, swipe layer | **New** | `today/RowGestures.kt`, `DragLayer.kt` | No gesture code exists; no library: block drags (parent + subtasks), the nest zone and the still list with a line don't fit `sh.calvin.reorderable`'s swap model, and Material's `SwipeToDismissBox` can't share a pointer stream with the long-press drag |
| Accessibility actions | **Extend** | `semantics { customActions }` (pattern from `NoticeBar`) | Same API, row-level |
| Make subtask / Move out of parent (TalkBack) | **Reuse** | `NestTask` / `UnnestTask` RPCs | The Mac's Tab/Shift+Tab: NestTask expands a collapsed parent (the focused row stays visible) and UnnestTask keeps the parent's day; a DropTask would differ on both |

## Architecture compliance
| Rule (architecture.md / ADRs) | How this design honors it |
|---|---|
| Kotlin owns only the platform (ADR 0028); screens read core views (ADR 0039) | The landing rule and day selection are in Go. Kotlin reads the rows around the finger (UI policy, as `order.ts` on the Mac) and keeps prediction and presentation mirrors only: `predictDrop` (order and day adoption) and `mayNest` (nest zone), both named in ADR 0043 with shared cases (conventions: mirrors for prediction or presentation) |
| Dependency direction domain ← core ← adapter; bridge generic | `ShownOn` in domain, `DropTask` in core, mapping in connectapi; the bridge is untouched (ADR 0028: new RPCs need no bridge change) |
| Intent RPCs (recipe "Add a user command") | `DropTask` is a command with its own request/response, validation in proto + core, errors via `toConnectError` |
| Strict date round-trip for new date inputs (conventions) | Both new `day` fields have the CEL range rule and go through `dayFromProtoStrict` |
| Error split | NOT_FOUND only for the task acted on; a missing target is FAILED_PRECONDITION |
| Multi-task invariants in `apply` | Nesting, cascades and day carry stay in `apply`/`tree`; `resolveDrop` only picks neighbours |
| Package rule (`today/` doesn't import `sync/`, `remind/`) | All new Kotlin is in `today/`; reveal stays on `core/EXTRA_REVEAL` |
| Never call the core on the main thread | Drops go through `EditWriter`; streams `flowOn(Default)` as now |
| Perf budgets are guarded (tenet 9) | Core benchmark for `dayView(day)` on another day; @Perf device tests (AC-30) |
| Tenets: no modal, never wait, in place | No dialog; the result shows the next frame (prediction); refused drops show a quiet notice |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1–3 | `Header`, `dayLabel`, VM `go`/`goToday`, `WatchDay(day)` | JVM (`dayLabel`, VM), device (`GesturesTest`) |
| AC-4, AC-5 | `Header` swipe, list without paging | device |
| AC-6 | `ShownOn`, `dayView` | Go unit + acceptance (`WatchDay` with day) |
| AC-7 | `WatchDay(day)` dirty marks | acceptance (another client's add streams) |
| AC-8 | VM `add` (shown day) | JVM + acceptance (`AddTask.day` already) + device |
| AC-9 | VM `onForeground`, reveal → `goToday` | JVM + device |
| AC-10 | `RowGestures` (lift → release) | device |
| AC-11–19 | `resolveDrop` + `Drops`/`DropTarget` + `DragLayer` | Go unit (shared fixture table), acceptance (`DropTask`), JVM (`dragDrop`, `rowTargetAt`, `predictDrop`), device (AC-11, 12, 14 by drag) |
| AC-20 | `RowGestures` cancel / no-op | device + acceptance (no-op = same revision) |
| AC-21 | `DropTask` FAILED_PRECONDITION, `Notice.MoveRefused`; NOT_FOUND (task deleted by a sync) is silent | acceptance + JVM (VM) |
| AC-22, 23 | `toggleDone`, `SwipeBackground` | JVM + device |
| AC-24, 25 | swipe → `delete`/`undoDelete`; threshold | device |
| AC-26 | `RowGestures` vertical slop release | device |
| AC-27 | `customActions`, `rowMoves` (`keyboardDrop` port) | JVM (`rowMoves`, incl. the boundary step and no-op cases) + device (semantics actions) |
| AC-28 | `Header` labels, live region | device (`GesturesA11yTest`) |
| AC-29 | Compose animations under animator scale 0 | device (animations off), human check |
| AC-30 | in-app timing, gfxinfo | `@Perf` device tests (`GesturesPerfTest`); Nord 4 human check |

Acceptance tests go in `test/acceptance/android-gestures/` (harness, README with every AC). Device tests go in `android/app/src/androidTest/.../today/` (`GesturesTest`, `GesturesA11yTest`, `GesturesPerfTest`).

## Security considerations
- No new trust boundary. `DropTask` runs on the local core like every RPC, with protovalidate and core validation.
- A drop that names a target from another day, or a hidden or deleted task, is refused (FAILED_PRECONDITION), never applied blindly.
- Logs carry task IDs only.

## Alternatives considered
### Port `order.ts` to Kotlin (ADR 0017's "each UI carries its own landing rule") — rejected
- It puts a product rule (day adoption, carry-over, nesting) in Kotlin, which ADR 0028/0039 forbid.
- The phone's view can't compute valid neighbours inside the carried-over block: tasks completed earlier on those days aren't in today's view, so `MoveTask` would refuse them as non-adjacent.
- Neighbours computed from a *predicted* view while edits are pending go stale more often. A drop relative to a row is resolved against the core's current state.
### `DropTask(target, placement)` (ABOVE / BELOW / CHILD of one row) — rejected at design critique (ARCH-1, ARCH-2)
- A single row plus a side can't express the Mac's boundary case: a carried-over task dropped between the last carried row and today's first own row takes today on the Mac, but would have kept its day.
- It also loses the gap before a parent's first subtask, and it can't share `order.test.ts`'s cases. The `Drop` shape keeps all of them.
### Extend `MoveTask` with a drop-point oneof — rejected
- It mixes two contracts in one request, with validation that depends on the oneof.
- A separate intent RPC is clearer and keeps `MoveTask`'s neighbour contract intact for the Mac.
### Reorder library (`sh.calvin.reorderable`) and `SwipeToDismissBox` — rejected
- The library swaps items while hovering, which is option A's make-room behaviour; the user chose B's still list and line.
- Block drags of a parent with its subtasks and the nest zone are custom anyway.
- Two separate pointer consumers per row fight over long-press vs swipe.
### Days by `GetSnapshot` instead of a day stream — rejected
- Other days would not be live (AC-7), and Kotlin would need the day-selection rule.

## Risks & open points
- **Duplicated landing rule (TS ↔ Go) and row reading (TS ↔ Kotlin).** The Mac keeps `order.ts`, the core gets `resolveDrop`, and the phone gets `Drops.kt`. They can drift. One fixture list of `Drop` cases drives the TS, Go and Kotlin tests (the plan names it). A later feature can move the Mac's list view onto `DropTask`; not in scope.
- **Gesture conflicts.**
  - Vertical slop always wins before 400 ms, so the list scrolls.
  - System back edges aren't excluded, so edge swipes stay with the system (spec).
  - The header swipe is only on the date row, away from the edges.
  - Verified on the AVD and the Nord 4 (human check).
- **Drag perf with ~500 rows.** The list never relayouts during a drag. Only the overlay (line, chip, floating row) recomposes, and hit-testing reads `layoutInfo.visibleItemsInfo`. Autoscroll uses `scrollBy`.
- **A fixed day across midnight.** The label recomputes ("Tomorrow" becomes "Today") and the view rebuilds. Kotlin keeps a fixed `LocalDate`; only `null` follows today.
- **`Predict`'s ordering note.** android-editing's `Predict` says order comes from the view. `predictDrop` is the first order prediction, so ADR 0041's note is amended by the new ADR.
- **Instrumented gesture tests.** Long-press + move in Compose tests (`performTouchInput { longClick(); moveTo(); up() }` with `down`/`advanceEventTime`) are timing-sensitive; tests use the test clock (android-alarms learning) and semantics actions for TalkBack ACs.

## Proposed ADRs
**`docs/adr/0043-android-gestures-drops-and-day-views.md`** (numbering checked: 0042 is the highest on `mobile` and every local or remote branch; no in-flight design claims 0043). Written in the build's contracts slice.
- **Drops are landed by the core for view clients.** `DropTask(task, day, above, below, parent)` takes the Mac's `Drop`, resolves the landing rule in Go (`resolveDrop`, a literal port of `planMove`), and runs the move path.
  - Amends 0017: the Mac still lands drops in `order.ts`. View-stream clients read their rows into a `Drop` (UI policy, `today/Drops.kt`) and let the core land it. TS, Go and Kotlin share one fixture list.
  - Names the Kotlin mirrors: `predictDrop` (order and day adoption, next frame only) and `mayNest` (nest-zone presentation), which change together with `resolveDrop`/`checkParent`/`checkSeries`.
  - Amends 0041: `Predict` may predict order for a pending drop, applies Add, Restore and Move only to their own day's view, and the architecture row "order comes from the view" is updated.
- **Day views take a day.** `WatchDayRequest.day`, where unset means today and follows midnight. `Task.ShownOn` carries tasks over only into today (Mac parity). This amends 0039, whose planned field this is.

## Design critique log
- **Round 1.**
  - Architecture (ARCH-1…7):
    - The drop contract changed from (target, placement) to the Mac's `Drop` shape (ARCH-1, ARCH-2).
    - The Kotlin mirrors are named (ARCH-3).
    - Pending edits are guarded by day, and `lastView` is replayed only for the same day (ARCH-4).
    - Reveal waits for today's view (ARCH-5).
    - The diagrams are aligned with the contracts (ARCH-6).
    - TalkBack moves that would do nothing are hidden (ARCH-7).
  - API (API-1…6):
    - The full commented contract now passes `buf lint`, `buf format` and `buf breaking` (API-1).
    - The WatchDay docs are rewritten (API-2).
    - The task must be in the view of `day` (API-3).
    - The tie and refusal wording follows MoveTask (API-4).
    - The collapsed behaviour is stated (API-5).
    - NOT_FOUND is silent on the phone (API-6).
- **Round 2.**
  - API:
    - Rule 1 now checks the named rows against the drop's list, so the port can't return a silent OK (API-1).
    - `carried_over` keeps its existing meaning (API-2).
    - NOT_FOUND and FAILED_PRECONDITION no longer overlap (API-3).
    - `drop_task.row_not_parent` is added (API-4).
    - `buf lint`, `buf format` and `buf breaking` were re-run: exit 0.
  - Architecture:
    - Stale drops: the same fix as API-1 (ARCH-1).
    - TalkBack nest and unnest use NestTask and UnnestTask (ARCH-2).
    - `DropRow` is defined with `day` grouping (ARCH-3).
    - The no-op heuristic for Move up is named as a presentation mirror (ARCH-4).
    - `Delete` and `Restore` carry the view day (ARCH-5).
    - The class diagram goes through EditWriter (ARCH-6).
