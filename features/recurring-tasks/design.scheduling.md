# Design: Schedule, postpone and recurring tasks
Spec: ./spec.md · Exemplar features: drag-reorder/`MoveTask` (ADR 0017) for a day-changing intent;
dependencies (ADR 0018) for a second persisted entity beside tasks (`task_links` → `series`), its
undo maps, read-time derived state and event widening; subtasks (#8, ADR 0019) for multi-task steps
and `upserted[]` responses.

Base: main 0253546. **Builds on the subtasks branch** (settled: build starts after #8 is merged):
the subtask day carry, complete/delete cascades and `upserted[]` responses come from `Service.tree`
(SUB `internal/core/tree.go`), never repeated here.

## Overview
- **Schedule / postpone** are two intent RPCs (`ScheduleTask`, `PostponeTask`) over one domain rule,
  `Task.Reschedule`: an unfinished task moved later than its *visible day* (its day, or today when
  carried over) gets `postpone_count + 1`. `MoveTask`'s cross-day branch uses the same rule
  (settled: drag counts too). The moved task goes last in its new day; `tree` carries its subtasks.
- **Recurrence** adds a `series` entity: `{id, rule, anchor, open}` in a new `series` table and a
  `series_id` column on tasks. The series row holds the rule and points at its **open occurrence**,
  so "only the open occurrence generates" is a pointer check, and changing or stopping a rule writes
  one row instead of every occurrence. It follows the links pattern end to end: `Store.LoadSeries`,
  `Mutation.SeriesUpsert/SeriesRemove`, `step.seriesBefore/seriesAfter`, read-time derivation.
- **Generation** happens inside `CompleteTask`/`DeleteTask`, before `apply`: when the task is the
  open occurrence of an active series, the step also inserts the next occurrence (and copies of its
  subtasks) and moves the series' `open` pointer. One `apply`, one undo step, one event; undo
  soft-deletes the occurrence, redo resurrects it with the same id. Undo/redo never generate.
- **Snooze** goes: proto field 9 reserved, `domain.Task.SnoozedUntil` removed, migration 0004 drops
  `snoozed_until_day` and adds `series_id` and the `series` table.
- **UI:** a `DatePopover` inside the shared `Popover`, opened by `d` (or the row's date affordance)
  and `r` (cadence section), in both the list and the calendar grid; a repeat glyph + cadence label
  on rows; optimistic `schedule`/`postpone`/`setRecurrence`/`stopRecurrence` ops. There's **no
  postpone key** (settled: `p`/Shift+P stay priority): Tomorrow in the popover postpones.
  The generated occurrence isn't predicted (settled); the undo mirror adopts it from the answer.

## Diagrams

Placement: what changes in each layer. Legend: **new** solid accent, *changed* dashed, existing grey.
```mermaid
flowchart LR
  classDef new fill:#fde3d7,stroke:#f2541b,stroke-width:2px,color:#18181b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#f4f4f5,stroke:#a1a1aa,color:#52525b
  subgraph UI["ui/"]
    DP["DatePopover.svelte"]:::new
    REC["recurrence.ts"]:::new
    POP["Popover.svelte"]:::existing
    ROW["TaskRow.svelte"]:::changed
    VIEWS["TaskList / CalendarGrid"]:::changed
    STORE["TaskStore + UndoMirror"]:::changed
  end
  subgraph API["api/ (contract)"]
    PROTO["planner.proto: 4 RPCs, Recurrence, reserved 9"]:::changed
  end
  subgraph ADP["adapter/connectapi"]
    SRV["server.go + convert.go"]:::changed
  end
  subgraph CORE["internal/core"]
    SCHED["schedule.go: Schedule/Postpone"]:::new
    SER["series.go: SetRecurrence/Stop, generate, seriesIndex"]:::new
    PLN["planner.go: Complete/Delete/MoveTask, apply"]:::changed
    UNDO["undo.go: step series maps"]:::changed
    TREE["tree.go (SUB)"]:::existing
  end
  subgraph DOM["internal/domain"]
    RULE["recurrence.go: Rule, Series, Next"]:::new
    TASK["task.go: Reschedule, Occurrence, -SnoozedUntil"]:::changed
    DAY["day.go: Weekday, DaysUntil, MonthEnd"]:::changed
  end
  subgraph ST["store/sqlite"]
    MIG["0004_scheduling.sql"]:::new
    SQL["store.go: LoadSeries, series rows"]:::changed
  end
  DP --> POP
  DP --> REC
  VIEWS --> DP
  VIEWS --> ROW
  DP --> STORE
  STORE -->|"Connect client"| PROTO
  PROTO --> SRV
  SRV --> SCHED
  SRV --> SER
  SCHED --> PLN
  SER --> PLN
  PLN --> TREE
  PLN --> UNDO
  SCHED --> TASK
  SER --> RULE
  RULE --> DAY
  SQL -.->|"implements core.Store"| PLN
  SQL --> MIG
```

Interfaces and types the design adds or changes (Go core and domain).
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +ScheduleTask(ctx, ScheduleTask) Result
    +PostponeTask(ctx, PostponeTask) Result
    +SetRecurrence(ctx, SetRecurrence) Result
    +StopRecurrence(ctx, StopRecurrence) Result
  }
  class Store {
    <<interface>>
    +Load(ctx) []Task
    +LoadLinks(ctx) []Link
    +LoadSeries(ctx) []Series
    +Apply(ctx, Mutation) error
  }
  class Mutation {
    +Insert []Task
    +Upsert []Task
    +Remove []ID
    +SeriesUpsert []Series
    +SeriesRemove []ID
  }
  class Service {
    -series seriesIndex
    -generate(st step, t Task, today Day) step
    -reschedule(old Task, day Day, rank string) Task
  }
  class seriesIndex {
    -byID map~ID~Series
    -members map~ID~set
    +active(id) (Series, bool)
    +live(id) []ID
  }
  class Series {
    +ID ID
    +Rule Rule
    +Anchor Day
    +Open ID
    +Next(occurrence, today Day) Day
  }
  class Relations {
    +Links []LinkRef
    +Blocked bool
    +Series *Series
  }
  class Rule {
    +Cadence Cadence
    +Weekdays WeekdaySet
    +N int
    +DayOfMonth int
    +Valid() bool
  }
  class SqliteStore["sqlite.Store"]
  class memStore["memStore (test)"]
  Service ..|> Planner
  SqliteStore ..|> Store
  memStore ..|> Store
  Service --> Store
  Service --> seriesIndex
  Store --> Mutation
  seriesIndex --> Series
  Series --> Rule
  Relations --> Series
```

Main flow: completing the open occurrence of a daily series (AC-11), with the failure path of a
rejected schedule (AC-7).
```mermaid
sequenceDiagram
  participant UI as TaskStore (UI)
  participant API as connectapi.Server
  participant S as core.Service
  participant D as domain
  participant DB as sqlite.Store
  UI->>UI: complete(id): predict done (no occurrence predicted)
  UI->>API: CompleteTask{client_id, task_id}
  API->>S: CompleteTask(cmd)
  S->>S: get(id), old.Complete(now) → step
  S->>S: series.active(old.SeriesID), open == old.ID?
  alt open occurrence of an active series
    S->>D: Series.Next(old.Day, today)
    S->>D: old.Occurrence(newID, "", next, RankBetween(lastRank(next, ""), ""), now)
    S->>D: c.Occurrence(newID_c, newID, next, c.Rank, now) per child
    S->>S: step.after[newID…]=occurrence, seriesAfter.open=newID
  end
  S->>S: apply(step): tree (cascade), checkTree, checkSeries
  S->>DB: Apply(Insert occurrence, Upsert old, SeriesUpsert)
  DB-->>S: ok
  S->>S: put tasks and series, history.push, publish (widened to series members)
  S-->>API: Result{Task, Change{Upserted: old, subtasks, occurrence}}
  API-->>UI: CompleteTaskResponse{task, upserted[], revision}
  UI->>UI: confirm: mirror adopts the occurrence into the step
  Note over UI,S: Failure path (AC-7)
  UI->>API: ScheduleTask{task_id: completed task, day}
  API->>S: ScheduleTask(cmd)
  S-->>API: ErrPrecondition (task is done)
  API-->>UI: FAILED_PRECONDITION
  UI->>UI: drop op, roll back, quiet notice
```

Data model after migration 0004.
```mermaid
erDiagram
  SERIES ||--o{ TASKS : "series_id"
  SERIES ||--|| TASKS : "open_id (open occurrence)"
  TASKS ||--o{ TASKS : "parent_id"
  SERIES {
    text id PK
    int cadence
    int weekdays
    int n
    int day_of_month
    text anchor_day
    text open_id
  }
  TASKS {
    text id PK
    text series_id "nullable, new"
    text day
    int postpone_count
    text deleted_at
  }
```

Series lifecycle.
```mermaid
stateDiagram-v2
  [*] --> Active: SetRecurrence on a task without an active series
  Active --> Active: SetRecurrence (rule changes, anchor = open's day)
  Active --> Active: Complete/Delete open occurrence (generate next, open = next)
  Active --> Stopped: StopRecurrence (series row removed)
  Stopped --> Active: Undo of the stop (row upserted back)
  Active --> [*]: Undo of the first SetRecurrence (row removed)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `api/buf.yaml` | Contract | changed | breaking: reserved deletions allowed (see Compatibility) |
| `api/dayplan/v1/planner.proto` | Contract | changed | 4 RPCs, `Recurrence` message, `Task.recurrence`/`series_id`, `DeleteTaskResponse.upserted`, `reserved 9` |
| `domain/recurrence.go` | Domain | new | `Cadence`, `WeekdaySet`, `Rule` (+`Valid`), `Series` (+`Next`) |
| `domain/task.go` | Domain | changed | `Reschedule`, `Occurrence`, `SeriesID`; `SnoozedUntil` removed |
| `domain/day.go` | Domain | changed | `Weekday`, `DaysUntil`, `MonthEnd` |
| `core/core.go` | Core | changed | command structs, 4 `Planner` methods, `Store.LoadSeries`, `Mutation.SeriesUpsert/SeriesRemove`, `Relations.Series` |
| `core/schedule.go` | Core | new | `ScheduleTask`, `PostponeTask`, `Service.reschedule` (shared with `MoveTask`) |
| `core/series.go` | Core | new | `seriesIndex`, `SetRecurrence`, `StopRecurrence`, `Service.generate`, `checkSeries` |
| `core/planner.go` | Core | changed | `New` loads series; `CompleteTask`/`DeleteTask` call `generate`; `MoveTask` uses `reschedule`; `apply` writes series and widens the event to series members |
| `core/undo.go` | Core | changed | `step.seriesBefore/seriesAfter`, `inverse`, `mutation`, `overlay` |
| `store/sqlite/migrations/0004_scheduling.sql` | Store | new | drop `snoozed_until_day`, add `tasks.series_id`, `series` table |
| `store/sqlite/store.go` | Store | changed | columns, `LoadSeries`, series upsert/delete in `Apply` |
| `core/planner_test.go` `memStore`, `connectapi/bench_test.go` `nopStore` | tests | changed | implement `LoadSeries` and the series mutation (e2e `faultStore` embeds `*sqlite.Store`: no change) |
| `core/links.go` | Core | changed | `sortByDistance` uses `Day.DaysUntil`; `dayNumber` removed |
| `adapter/connectapi/server.go`, `convert.go` | Adapter | changed | 4 handlers, `ruleFromProto`/`recurrenceToProto`, `DeleteTask` upserted |
| `ui/src/lib/recurrence.ts` | UI | new | `cadenceLabel`, `ruleToProto`/`ruleFromProto` helpers |
| `ui/src/lib/day.ts` | UI | changed | `nextWeek(day)` = `addDays(startOfWeek(day), 7)` |
| `ui/src/lib/components/DatePopover.svelte` | UI | new | option A: quick days, unfolding month grid, cadence radiogroup + inline editor, stop |
| `ui/src/lib/components/TaskRow.svelte` | UI | changed | repeat glyph + label (always visible, compact too), date affordance (`ondate`) |
| `TaskList.svelte`, `CalendarGrid.svelte` | UI | changed | `d`/`r` keys, popover mount (new in the grid), hints |
| `ui/src/lib/stores/tasks.svelte.ts` | UI | changed | ops `schedule`, `postpone`, `setRecurrence`, `stopRecurrence`; mirror adopts unpredicted upserts |
| `docs/architecture.md`, `docs/design.md`, `docs/adr/0022-recurring-series.md` | Docs | changed/new | rules, snooze removed, ADR |

## Interfaces & contracts

### Domain (`internal/domain`)
```go
// day.go
func (d Day) Weekday() time.Weekday            // weekday of the calendar day
func (d Day) DaysUntil(o Day) int               // o − d in days (negative when o is earlier)
func MonthEnd(year int, month time.Month) Day   // last day of the month

// recurrence.go
type Cadence int8
const (
	CadenceDaily Cadence = iota + 1
	CadenceWeekdays    // Mon–Fri
	CadenceWeekly      // on Rule.Weekdays
	CadenceEveryNDays  // N 1..365, counted from Series.Anchor
	CadenceEveryNWeeks // N 1..52, on the anchor's weekday
	CadenceMonthly     // DayOfMonth 1..31, clamped to the month's last day
)
type WeekdaySet uint8 // bit (1 << time.Weekday)
func (w WeekdaySet) Has(d time.Weekday) bool

// Rule is a cadence. Only the fields its Cadence names are set; the others are zero.
type Rule struct {
	Cadence    Cadence
	Weekdays   WeekdaySet
	N          int
	DayOfMonth int
}
func (r Rule) Valid() bool // the ranges above, Weekly needs ≥1 day, unused fields zero

// Series is a recurrence: its rule, the anchor every-N rules count from, and its open occurrence.
type Series struct {
	ID     ID
	Rule   Rule
	Anchor Day
	Open   ID
}
// Next is the first cadence day strictly after both occurrence and today.
func (s Series) Next(occurrence, today Day) Day

// task.go
// SeriesID: the series the task is an occurrence of; "" for none. Kept after a stop (the series
// row is gone, so the task reads as plain).
SeriesID ID
// Reschedule returns t on day at rank, updated at now. An unfinished task moved later than its
// visible day (its day, or today when earlier) gets PostponeCount+1. Phase, creation and
// completion times never change (ADR 0015).
func (t Task) Reschedule(day Day, rank string, today Day, now time.Time) Task
// Occurrence returns the next occurrence from template t: new id, day, rank; title, notes,
// priority, parent and series copied; phase todo, postpone count 0, created/updated at now, no
// completion. Used for the top-level occurrence and for each copied subtask.
func (t Task) Occurrence(id ID, parent ID, day Day, rank string, now time.Time) Task
```
`Task.MoveTo` stays for same-day moves (`MoveTask` without a day change).

### Core (`internal/core`)
```go
type ScheduleTask struct{ Client ClientID; ID domain.ID; Day domain.Day }
type PostponeTask struct{ Client ClientID; ID domain.ID }
type SetRecurrence struct{ Client ClientID; ID domain.ID; Rule domain.Rule }
type StopRecurrence struct{ Client ClientID; ID domain.ID }

// Planner additions. Each returns Result (SUB shape: Task, Revision, Relations, Change).
ScheduleTask(ctx context.Context, cmd ScheduleTask) (Result, error)
PostponeTask(ctx context.Context, cmd PostponeTask) (Result, error)
SetRecurrence(ctx context.Context, cmd SetRecurrence) (Result, error)
StopRecurrence(ctx context.Context, cmd StopRecurrence) (Result, error)

// Store addition and Mutation fields.
LoadSeries(ctx context.Context) ([]domain.Series, error) // every stored series
SeriesUpsert []domain.Series // replaces the row with the same ID
SeriesRemove []domain.ID     // deletes the row; an absent row is not an error

// Relations (derived read state of a task) gains:
Series *domain.Series // the task's active series, nil when none (no series_id or stopped)

// DeleteTask returns Result's ChangeEvent today (ChangeEvent on main/SUB); unchanged, its
// Upserted now carries a generated occurrence.
```

Rules (all in the core, with `mu` held):
- **ScheduleTask:** `validClient`; zero day → `ErrInvalid`; `get` → `ErrNotFound`; subtask or done →
  `ErrPrecondition`. `day == t.Day` → no-op (no step, unchanged revision). Otherwise
  `reschedule(old, day, RankBetween(lastRank(day, ""), ""))`, one `change` step of kind
  `stepOther` (never coalesces); `tree` carries the subtasks.
- **PostponeTask:** the same, with `day = max(t.Day, today) + 1`. Never a no-op.
- **MoveTask:** calls `reschedule` (bump rule) only when the task stays top-level and its day
  changes; nesting under a parent on another day (SUB `moveTarget`), `NestTask`/`UnnestTask` and the
  `tree` carry never bump. Its done rule is unchanged here: "a completed task never changes day by a
  move" stays UI-enforced (ADR 0020 `canDrop`); `reschedule` never bumps a done task anyway.
- **SetRecurrence:** `Rule.Valid` else `ErrInvalid`; `get` → `ErrNotFound`; subtask →
  `ErrPrecondition`. If the task's series is active: replace the rule, `Anchor = day of
  series.Open` (no task changes). Else (no or stopped series): done task → `ErrPrecondition`;
  create `Series{newID, rule, t.Day, t.ID}` and set `t.SeriesID`. The same rule as the current one
  is a no-op. Kind `stepOther`.
- **StopRecurrence:** `get` → `ErrNotFound`; no active series → no-op; else remove the series row
  (tasks keep `SeriesID`, so undo is one row upsert).
- **keepOpen:** undo/redo of a step without a generated task (SetRecurrence, StopRecurrence) keep
  the series' current `Open` when the series is in memory, like SUB's `keepView` keeps `Collapsed`,
  so a rule-change undo after another client's generation can't restore a stale open pointer.
  Generation steps restore `Open` as recorded (they also remove/restore the occurrence).
- **generate** (called by `CompleteTask` and `DeleteTask` on a top-level task, before `apply`): if
  `series.active(t.SeriesID)` and `Open == t.ID`: `next = Series.Next(t.Day, today)`; occurrence
  `t.Occurrence(newID, "", next, RankBetween(lastRank(next,""),""), now)`; for each of `t`'s
  children (read **before** the step, in rank order) `c.Occurrence(newID_c, newID, next, c.Rank,
  now)`; add each with `before = nil`; `seriesAfter[s.ID] = s` with `Open = newID`. Not run by
  `Undo`/`Redo`, which replay steps.
- **apply** additions: write `SeriesUpsert/SeriesRemove` in the same `Store.Apply`; update
  `seriesIndex` after the store succeeds; `touched` also includes the live members of every series
  in `seriesBefore/seriesAfter`, so the event re-sends their derived `recurrence` (AC-20: both tasks
  lose the glyph). `checkSeries`: the open occurrence of an active series must be a live top-level
  task (a step that nests it → `ErrPrecondition`); it covers SUB's `NestTask` and undo/redo alike.

### Visible-day helper
`today` is `domain.DayOf(s.clock.Now())`, as in `pending.go`. `Reschedule` and `PostponeTask` take
it explicitly, so the domain stays clock-free.

## API design
Additions to `api/dayplan/v1/planner.proto`. Doc comments on every element (lint `COMMENTS`), no ADR
numbers in comments, ~100-column wrap. Field numbers continue SUB's (`collapsed=16`,
`completed_with_parent=17`).

```proto
import "google/type/dayofweek.proto";

  // ScheduleTask sets the day of a top-level unfinished task and puts it last on that day; its
  // subtasks move with it. A day later than the task's visible day (its day, or today when it is
  // carried over) is a postpone and adds 1 to postpone_count. Scheduling to the task's own day is
  // a no-op: it records no undo step and returns the unchanged revision.
  // Errors: INVALID_ARGUMENT for a malformed client or task id, or a missing or impossible day;
  // NOT_FOUND for an unknown or deleted
  // task; FAILED_PRECONDITION when the task is completed or is a subtask.
  rpc ScheduleTask(ScheduleTaskRequest) returns (ScheduleTaskResponse) {
    option (google.api.http) = { post: "/v1/tasks/{task_id}:schedule" body: "*" };
  }
  // PostponeTask moves a top-level unfinished task to the day after its visible day, last on that
  // day, with its subtasks, and adds 1 to postpone_count.
  // Errors: INVALID_ARGUMENT for a malformed client or task id; NOT_FOUND for an unknown or deleted
  // task; FAILED_PRECONDITION when the task is completed or is a subtask.
  rpc PostponeTask(PostponeTaskRequest) returns (PostponeTaskResponse) {
    option (google.api.http) = { post: "/v1/tasks/{task_id}:postpone" body: "*" };
  }
  // SetRecurrence makes a top-level task repeat, or changes the rule of the series it belongs to.
  // The task's day never changes. A new series is anchored on the task's day; a changed rule is
  // anchored on the day of the series' open occurrence. Setting the current rule is a no-op.
  // Errors: INVALID_ARGUMENT for a malformed client or task id, or an invalid rule; NOT_FOUND for an unknown or deleted task;
  // FAILED_PRECONDITION for a subtask, or a completed task that is not in a repeating series.
  rpc SetRecurrence(SetRecurrenceRequest) returns (SetRecurrenceResponse) {
    option (google.api.http) = { post: "/v1/tasks/{task_id}:setRecurrence" body: "*" };
  }
  // StopRecurrence ends the series the task belongs to: no more occurrences are generated and
  // every task of the series becomes a plain task. A task that is not in a repeating series is a
  // no-op: it records no undo step and returns the unchanged revision.
  // Errors: INVALID_ARGUMENT for a malformed client or task id; NOT_FOUND for an unknown or
  // deleted task.
  rpc StopRecurrence(StopRecurrenceRequest) returns (StopRecurrenceResponse) {
    option (google.api.http) = { post: "/v1/tasks/{task_id}:stopRecurrence" body: "*" };
  }

// Recurrence is the cadence of a repeating series. Days are calendar days without a time zone.
message Recurrence {
  // Daily repeats every day.
  message Daily {}
  // Weekdays repeats Monday to Friday.
  message Weekdays {}
  // Weekly repeats on the chosen days of the week.
  message Weekly {
    // Days of the week, at least one, without repeats, in any order. Responses list them Monday
    // to Sunday.
    repeated google.type.DayOfWeek days = 1 [(buf.validate.field).repeated = {
      min_items: 1
      max_items: 7
      unique: true
      items: {enum: {defined_only: true, not_in: [0]}}
    }];
  }
  // EveryNDays repeats every n days, counted from the anchor.
  message EveryNDays {
    // Days between occurrences, 1 to 365.
    int32 n = 1 [(buf.validate.field).int32 = {gte: 1, lte: 365}];
  }
  // EveryNWeeks repeats every n weeks on the anchor's day of the week.
  message EveryNWeeks {
    // Weeks between occurrences, 1 to 52.
    int32 n = 1 [(buf.validate.field).int32 = {gte: 1, lte: 52}];
  }
  // Monthly repeats on a day of the month; in a shorter month, on its last day.
  message Monthly {
    // Day of the month, 1 to 31.
    int32 day_of_month = 1 [(buf.validate.field).int32 = {gte: 1, lte: 31}];
  }
  // Cadence of the series. Exactly one is set.
  oneof cadence {
    option (buf.validate.oneof).required = true;
    // Every day.
    Daily daily = 1;
    // Monday to Friday.
    Weekdays weekdays = 2;
    // On chosen days of the week.
    Weekly weekly = 3;
    // Every n days.
    EveryNDays every_n_days = 4;
    // Every n weeks.
    EveryNWeeks every_n_weeks = 5;
    // On a day of the month.
    Monthly monthly = 6;
  }
  // Day every-n rules count from. Output only; ignored in requests.
  google.type.Date anchor = 7;
}

message Task {
  …
  // snoozed_until (9) was removed with snoozing; postponing covers the need.
  reserved 9;
  reserved "snoozed_until";
  …
  // Cadence of the repeating series the task belongs to; unset for a plain task, including the
  // tasks of a stopped series. Output only; ignored in requests.
  Recurrence recurrence = 18;
  // Series the task belongs to while it repeats; empty otherwise. Clients use it to find the
  // other tasks of a series. Output only; ignored in requests.
  string series_id = 19;
}

// ScheduleTaskRequest sets the day of a task.
message ScheduleTaskRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task to schedule.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // Day to schedule the task on.
  google.type.Date day = 3 [
    (buf.validate.field).required = true,
    (buf.validate.field).cel = {
      id: "schedule_task.day.valid"
      message: "day must have year 1..9999, month 1..12 and day 1..31"
      expression: "this.year >= 1 && this.year <= 9999 && this.month >= 1 && this.month <= 12 && this.day >= 1 && this.day <= 31"
    }
  ];
}

// ScheduleTaskResponse is the scheduled task.
message ScheduleTaskResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the day was the task's own (no undo step).
  uint64 revision = 2;
  // The task and every subtask moved with it. Empty on a no-op.
  repeated Task upserted = 3;
}

// PostponeTaskRequest moves a task to the day after its visible day.
message PostponeTaskRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task to postpone.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
}

// PostponeTaskResponse is the postponed task.
message PostponeTaskResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command.
  uint64 revision = 2;
  // The task and every subtask moved with it.
  repeated Task upserted = 3;
}

// SetRecurrenceRequest sets or changes the cadence of a task's series.
message SetRecurrenceRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task to make repeat, or any task of the series to change.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // Cadence to set. Its anchor is ignored.
  Recurrence recurrence = 3 [(buf.validate.field).required = true];
}

// SetRecurrenceResponse is the task with its series' cadence.
message SetRecurrenceResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the cadence was already set (no undo step).
  uint64 revision = 2;
  // Every live task of the series, whose recurrence changed. It has no fixed bound: a long-used
  // daily series lists one task per day of use. Empty on a no-op.
  repeated Task upserted = 3;
}

// StopRecurrenceRequest ends the series a task belongs to.
message StopRecurrenceRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Any task of the series to stop.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
}

// StopRecurrenceResponse is the task after its series stopped.
message StopRecurrenceResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the task was not repeating (no undo step).
  uint64 revision = 2;
  // Every live task of the stopped series, now without recurrence. It has no fixed bound. Empty on
  // a no-op.
  repeated Task upserted = 3;
}

message DeleteTaskResponse {
  …                                  // SUB: revision = 1, removed_ids = 2
  // Tasks created or changed by the delete: the next occurrence when the deleted task was the open
  // occurrence of a repeating series. Empty otherwise.
  repeated Task upserted = 3;
}
```
`CompleteTaskResponse.upserted = 3` (SUB) carries the generated occurrence and its subtasks.

**Existing comments this feature rewrites** (SUB's proto; behaviour changes are documented where
they happen, conventions → Docs):
- Service conventions block: "a command's response carries its own tasks, the subtasks or parent it
  changed with them, a generated next occurrence, and the tasks of a series whose cadence changed".
- `CompleteTask` / `DeleteTask`: "When the task is the open occurrence of a repeating series, the
  command also creates the next occurrence (with copies of its subtasks, reopened) on the first
  cadence day after both today and the task's day; `upserted` carries it. Undo removes it."
- `CompleteTaskResponse.upserted` / `DeleteTaskResponse.upserted`: include the generated occurrence.
- `MoveTask`: "Moving a top-level unfinished task to a day later than its visible day adds 1 to
  postpone_count, as ScheduleTask does."
- `Undo` / `Redo` FAILED_PRECONDITION: also "when the series' open occurrence is no longer a live
  top-level task" (e.g. undoing a stop after another client deleted the open occurrence; the step is
  kept, like an undo across a link cycle).
- `Task.postpone_count`: "Times the task was moved to a day later than its visible day (its day, or
  today when it is carried over)."

| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| ScheduleTask | `POST /v1/tasks/{task_id}:schedule` | INVALID_ARGUMENT (day), NOT_FOUND, FAILED_PRECONDITION (done, subtask) | local single user |
| PostponeTask | `POST /v1/tasks/{task_id}:postpone` | NOT_FOUND, FAILED_PRECONDITION | — |
| SetRecurrence | `POST /v1/tasks/{task_id}:setRecurrence` | INVALID_ARGUMENT (rule), NOT_FOUND, FAILED_PRECONDITION (subtask, done without series) | — |
| StopRecurrence | `POST /v1/tasks/{task_id}:stopRecurrence` | NOT_FOUND | — |

**Compatibility:** `buf breaking`'s `FILE` category includes `FIELD_NO_DELETE`, which rejects the removal
of field 9 **even when its number and name are reserved** (checked with the pinned buf v1.75.0 in a
scratch copy: rc=100). So this feature changes `api/buf.yaml`'s breaking config to
`use: [FILE, FIELD_NO_DELETE_UNLESS_NUMBER_RESERVED, FIELD_NO_DELETE_UNLESS_NAME_RESERVED]`,
`except: [FIELD_NO_DELETE]` (checked clean against main, rc=0): a deleted field must be reserved by
number and name, which is the rule AC-24 states. `make breaking` uses the PR's own `buf.yaml`.
Everything else is additive. `google/type/dayofweek.proto` is in the pinned
googleapis (buf.lock) and its Go package in `genproto` (already in `api/go.mod`); the TS plugin emits
`ui/src/gen/google/type/dayofweek_pb.ts` (`include_imports`). This is the proto's first `oneof`: the
build checks `buf lint` and the pinned protovalidate runtime on `oneof.required` and the repeated
enum rule (presence semantics, conventions → Enum request fields).

## Data model & migrations
`internal/store/sqlite/migrations/0004_scheduling.sql` (re-check the number on main and SUB at the
plan-gate sync; SUB has 0003):
```sql
ALTER TABLE tasks DROP COLUMN snoozed_until_day;
ALTER TABLE tasks ADD COLUMN series_id TEXT;
CREATE TABLE series (
  id           TEXT PRIMARY KEY,
  cadence      INTEGER NOT NULL CHECK (cadence BETWEEN 1 AND 6),
  weekdays     INTEGER NOT NULL DEFAULT 0 CHECK (weekdays BETWEEN 0 AND 127),
  n            INTEGER NOT NULL DEFAULT 0 CHECK (n BETWEEN 0 AND 365),
  day_of_month INTEGER NOT NULL DEFAULT 0 CHECK (day_of_month BETWEEN 0 AND 31),
  anchor_day   TEXT NOT NULL,
  open_id      TEXT NOT NULL
) STRICT;
```
- No foreign key from `series_id`/`open_id`: rows of deleted tasks stay (soft delete), and a removed
  series leaves `series_id` dangling on purpose (reads as plain), as links do (ADR 0018).
- `DROP COLUMN` is supported (SQLite 3.51 via modernc; the column has no index). AC-25 builds a
  0003-level DB (SUB schema), inserts a snoozed task, reopens with 0004 and checks every field.
- `taskColumns` loses `snoozed_until_day`, gains `series_id` (NULL ↔ ""). `LoadSeries` reads every
  row; `Apply` runs `INSERT … ON CONFLICT(id) DO UPDATE` for `SeriesUpsert` and `DELETE` for
  `SeriesRemove` inside the existing transaction. Bounds are checked before the int narrowing
  (conventions → Go `//nolint` rule).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Single write path, undo/redo, events | Reuse | `Service.apply`, `step`, `history` (`planner.go`, `undo.go`) | a generated occurrence is a `before=nil` entry: Insert on the command, soft delete on undo, resurrecting upsert on redo with the same id |
| Subtask day carry, complete/delete cascade | Reuse | `Service.tree`/`checkTree` (SUB `tree.go`) | ADR 0019: commands describe their direct change only |
| Second persisted entity + undo maps | Extend (imitate) | links: `Store.LoadLinks`, `Mutation.LinkUpsert/Remove`, `step.linksBefore/After`, `linkGraph` | same shape for series, so readers know it |
| Derived per-task read state + event widening | Extend | `core.Relations`, `Service.affected`/`touched` | `Relations.Series`; members widen `touched` |
| Append at end of a day | Reuse | `Service.lastRank` + `domain.RankBetween` (Go); `planAppend` + `store.dayTasks` (TS) | exactly "last on that day" |
| Postpone rule | New (shared) | `domain.Task.Reschedule` | one rule for Schedule, Postpone, MoveTask (settled) |
| Day difference | **Extract** | `domain.Day.DaysUntil` (from core's private `dayNumber`, `links.go:269-272`) | `Series.Next` needs it too; `sortByDistance` moves to `DaysUntil` and `dayNumber` is deleted, in its own plan slice |
| Cadence math | New | `domain.Series.Next`, `Day.Weekday`, `MonthEnd` | nothing similar; pure, table-tested |
| Day validation | Reuse | `dayFromProtoStrict`, MoveTask's CEL range rule | conventions → Dates |
| Error codes | Reuse | `ErrInvalid/ErrNotFound/ErrPrecondition`, `toConnectError` | code split rule |
| Anchored popover | Reuse | `Popover.svelte` (+ `placePopover`) | its header already names the date popover |
| Popover open state in a view | Imitate | TaskList `linking` state, close-on-selection-change effect, `getElementById` anchor | grid gets the same wiring (canonical row id, not an echo's `-<day>` id) |
| Month grid for the picker | Reuse | `monthGrid`, `startOfWeek`, `addDays`, `monthLabel`, `toPbDate`, `dayKey` (`day.ts`) | Next week = `addDays(startOfWeek(d), 7)` |
| Optimistic ops | Extend | `TaskStore.#intent`/`#record` (SUB), `#expected` + `cascade` (SUB `subtasks.ts`) for the subtask carry | schedule/postpone predict day + last rank; cascade carries subtasks |
| Unpredicted tasks in an answer | Extend | `UndoMirror` confirm (SUB `confirm(states, predicted, c)`) | adopt ids in `c.upserted` missing from the step as `{before: undefined, after}` |
| Row glyph | Reuse | row glyph button idiom (`TaskRow`), `.tag` text style | date affordance and label |
| Key hints | Reuse | `Hints` | `d date`, `r repeat` |
| Acceptance helpers | Extend | `harness/helpers.go` | append `Schedule`, `Postpone`, `SetRecurrence`, `StopRecurrence`, `Daily()`/`Weekly(...)` rule builders; reuse `Add`, `AddSub` (SUB), `Complete`, `Uncomplete`, `Remove`, `Undo`, `Redo`, `SnapshotRange`, `Snapshot.Find`, `Watch`, `PendingCount`, `Move`, `Stack.Restart`, `DayOffset`. Feature folder keeps no generic helper |
| Test clocks | Reuse | `fixedClock`, `harness.Now`, `harness.SettableClock` | no new clock is needed (carried-over setup is AddTask on a past day). If a slice needs one, it does the pending `internal/testutil` extraction (conventions → Do NOT imitate) instead of adding a seventh |
| e2e drag/seed helpers | Reuse | `fixtures.ts` (`rpc`, `seedTask`, `setNow`, `answers`, `settled`) | API seeding of series via `rpc("SetRecurrence")` |

One **Extract**: `Day.DaysUntil` replaces core's `dayNumber` (small, own slice).

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| `domain` imports nothing from dayplan | `recurrence.go` uses stdlib `time` only |
| Core declares its seams, imports no adapters/store/api | `Store.LoadSeries` and `Mutation` fields declared in `core.go`; proto types stay in `connectapi` |
| Single write path | every new command and generation goes through `apply`; undo/redo replay series maps there |
| Plain types at boundaries | `domain.Rule`/`Series` cross core ↔ adapter; `DayOfWeek` ↔ `time.Weekday` mapped in `convert.go` |
| Intent RPCs (ADR 0011) | four intent RPCs, no generic update |
| Reads never touch disk (ADR 0009) | `seriesIndex` loaded at `New`; `Relations.Series` derived on read |
| Optimistic UI is canonical (ADR 0014) | four optimistic ops; only the generated occurrence waits for the answer (settled) |
| Prediction mirrors stay in sync | no new Go↔TS rule mirror: `postpone_count` isn't shown in the UI, so `Reschedule` isn't mirrored; `Series.Next` isn't mirrored (option A shows no occurrence preview) |
| Tenets: in place, no modal, keyboard parity, no confirmations | anchored `Popover`, `d`/`r` + in-popover keys, every action one undo step |
| Migrations never edited | new `0004` |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1–4 | `Task.Reschedule`, `ScheduleTask`/`PostponeTask` | unit (domain table), acceptance |
| AC-5 | `tree` carry (SUB) via ScheduleTask | acceptance (needs SUB `AddSub`) |
| AC-6 | `lastRank` | acceptance |
| AC-7 | core checks, protovalidate CEL, `dayFromProtoStrict`, `toConnectError` | acceptance |
| AC-8 | `Task.Pending`, `notifyPending` (existing) | acceptance |
| AC-9 | step + tree carry, Undo/Redo | acceptance |
| AC-10 | `SetRecurrence`, `Relations.Series`, event | acceptance |
| AC-11–13, AC-16 | `generate`, `Series.Next` | acceptance + unit |
| AC-14 | `Series.Next`, `Day` helpers | unit (domain table: every cadence, Feb/30/31 months) + one acceptance case per cadence kind |
| AC-15 | `Task.Occurrence`, children copy | acceptance (SUB subtasks) |
| AC-17, AC-18 | `Open` pointer, independence | acceptance |
| AC-19 | anchor reset | acceptance |
| AC-20 | series row removal, member widening | acceptance |
| AC-21 | protovalidate rules + `Rule.Valid` + core checks | acceptance |
| AC-22 | series maps in `step`, same id on redo | acceptance |
| AC-23 | `LoadSeries`, `Stack.Restart` | acceptance |
| AC-24 | proto reserved, `make breaking` | CI check + acceptance (descriptor has no field 9) |
| AC-25 | migration 0004 | store unit test (`store_test.go`) |
| AC-26, AC-27 | `DatePopover`, views' `d`, `TaskStore.schedule/postpone` | e2e |
| AC-28 (amended: `d` then Tomorrow's key) | popover Tomorrow → `postpone` | e2e |
| AC-29, AC-31 | `r`, `setRecurrence`/`stopRecurrence`, TaskRow label | e2e |
| AC-30 | complete → answer upserts occurrence; mirror adopts it for Cmd+Z | e2e + vitest (mirror) |
| AC-32 (amended: `d`, `r`) | views ignore keys on a subtask | e2e |

## Visual design
**Chosen: A · Menu** (user, 2026-12-05; prototype `design-options.html`, published privately). Why: the
smallest overlay (covers 2–3 rows, tenets 1–2), Daily/Weekdays in one key, and no new row shapes; no
TS copy of the cadence math is needed. Rejected: B (two-pane, 420px, occurrence dots → TS mirror of
`Series.Next`, busier rows), C (tabs are a mode, more field hops for custom rules).

- **Popover** (`DatePopover` inside `Popover`, ~240px, label `Schedule <title>`): a single column.
  Quick rows **Tomorrow** (visible day + 1 → `postpone`, sub-label "Wed Dec 2") and **Next week**
  (Monday after the visible day → `schedule`), then **Pick date…** (`aria-expanded`), which unfolds a
  month grid inline (`role=grid`, arrows move by day/week, PgUp/PgDn by month, ‹ › buttons, Enter
  picks; today in the accent colour, the current day outlined, past days faint but pickable). A
  separator, then **Repeat**: a header with the current cadence ("↻ daily" or "Not repeating"), a
  `radiogroup` of six kinds (Daily, Weekdays, Weekly on…, Every N days, Every N weeks, Monthly on
  day). Daily and Weekdays apply at once; the others open a one-line editor under the kind
  (weekday toggles M T W T F S S, an N stepper with −/+, a day-of-month field) with a **Set ↵**
  button. **Stop repeating** shows only for a repeating task.
- **Keys inside the popover:** `t` Tomorrow · `n` Next week · `g` unfold the grid and focus it ·
  `1` Daily, `2` Weekdays (apply) · `3`–`6` open the kind's editor · `↵` Set · `s` Stop repeating ·
  ↑/↓ move through the kinds · arrows/PgUp/PgDn in the grid · `Esc` closes (focus back on the row) ·
  Tab cycles inside the popover. Keys typed in the number fields are text. `r` opens the popover with
  focus on the current kind (or Daily).
- **Row:** the cadence reads like the "In progress" `.tag`: a 12px ↻ stroke glyph + label
  (`↻ Mon Thu`) right after the title (and after the tag), in `--text-muted`, 11.5px, weight 550,
  `flex: none`, always visible, including compact rows in grid cells (the title ellipsizes first).
  Only tasks of an active series show it (done rows too). The date affordance is a quiet calendar
  glyph button (`aria-label="Schedule"`, `title="Schedule (d)"`) among the hover/selection controls,
  following the row glyph button idiom; not rendered in unselected compact rows.
- **Motion:** a moved row fades/slides out over `--motion-fast` (transform + opacity), then leaves;
  skipped under reduced motion. The generated occurrence arrives without animation work beyond the
  existing list rendering.
- **Hints:** `d date`, `r repeat` added to the list's and the grid's `Hints`.
- **ARIA names to check against e2e locators:** dialog `Schedule <title>`; buttons "Tomorrow", "Next
  week", "Pick date…", "Set", "Stop repeating", "Previous month", "Next month" (located inside the
  dialog: "Next week" collides with week view's header button by substring); radios by kind name;
  grid cells by `longDay`-style label (day cells in the calendar already use `longDay`: scope to the
  dialog); row button "Schedule" (no existing "Schedule" name).

## Security considerations
Local only; no new trust boundary. New inputs are bounded by protovalidate (day range, N ranges,
weekday set size/uniqueness, day of month, UUIDs) and re-checked in the core (`Rule.Valid`,
`validClient`, `canonicalUUID`). Series rows are written only through parameterised SQL. Generation is
bounded: one occurrence (+ its subtasks) per command, never a loop over days.

## Alternatives considered
### Rule as columns on every task — rejected
No new table or undo maps, but changing or stopping a series rewrites every occurrence (hundreds
of rows per year for a daily series, all in the step and the event), and the open occurrence would
be derived ("latest live occurrence"), which an uncomplete of an old occurrence makes ambiguous
(AC-18).
### Generate on day arrival (day watcher) — rejected in the spec
Settled at the spec: generation on completion/delete only, no pile-up.
### Generation inside `apply` (like `tree`) — rejected
`apply` also runs undo and redo, which must replay the recorded step, not generate again. Generation
is an intent's direct change, so it belongs to the commands (as ADR 0019 says for cascades).
### Reuse `MoveTask` for Schedule — rejected
MoveTask needs explicit neighbours (ADR 0017) and has no "visible day + 1" or done/subtask
precondition semantics; intent RPCs keep undo kinds and errors precise. The two share
`Task.Reschedule` and `lastRank` instead.
### Predict the next occurrence in the UI — rejected (settled)
Would need a TS mirror of `Series.Next` and the template copy.

## Risks & open points
- **Depends on SUB (#8) landing first.** `Result.Change`, `upserted` in responses, `tree`, the
  `#record`/`#expected` store and migration 0003 are SUB's. If SUB changes before merge, the plan-gate
  sync re-checks these names. Rebase conflicts expected in `planner.go`, `undo.go`, `TaskRow`,
  `tasks.svelte.ts`.
- **`Relations` now also carries `Series`.** Its doc changes from "derived link state" to "derived
  read state". Kept in one struct so `taskToProto(t, rel)` and every event path stay unchanged.
- **MoveTask behavior change (settled):** a drag to a later day now bumps `postpone_count`.
  Existing drag-reorder/calendar-views acceptance tests assert days and ranks, not the count; the plan
  lists any that read `postpone_count`.
- **Event size:** changing/stopping a series re-sends all its live members (a daily series: one task
  per day of use). Acceptable for a local app; `BenchmarkStopRecurrenceRPC` (connectapi
  `bench_test.go`) covers `StopRecurrence` on a 730-member series within the command budget.
- **Done task + SetRecurrence:** a completed task outside an active series can't start one
  (FAILED_PRECONDITION; there would be no open occurrence). Not in the spec's ACs; covered by a core
  unit test. The UI doesn't open the popover on done rows.
- **Nesting the open occurrence** (SUB `NestTask`) is rejected by `checkSeries`
  (FAILED_PRECONDITION), keeping "only top-level tasks repeat". Not in the spec; unit-tested.
- **e2e names:** the dialog is labelled `Schedule <title>`; links.spec's unscoped `getByRole("dialog")`
  switches to `{ name: /^Link / }`. "Next week" already names a week-view header button: in-popover
  controls are located inside the dialog.

## Proposed ADRs
- `docs/adr/0022-recurring-series.md` (number checked on main, SUB 0019, swipe-navigation 0021;
  re-check before writing): the series entity (rule + anchor + open pointer, rows kept/removed like
  links), generation as part of the complete/delete intent (never in `apply`, never on day arrival),
  the `buf breaking` config that allows reserved deletions, the visible-day postpone rule shared by every command that moves a top-level task to another day, and snooze's removal.
  Notes in ADR 0017/0020's context that a cross-day `MoveTask` now counts as a postpone.
