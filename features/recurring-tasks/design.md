# Design: Recurring tasks
Spec: ./spec.md · Exemplar features: dependencies (ADR 0018) for a second persisted entity beside
tasks (`task_links` → `series`), its undo maps, read-time derived state and event widening;
subtasks (#8, ADR 0019) for multi-task steps and `upserted[]` responses; priority (#26) / links
popover (#27) for a row-anchored popover opened by a key and a row glyph.

Base: main d0e8f45. **Builds on the subtasks branch** (settled: build starts after #8 is merged):
the subtask complete/delete cascades and `upserted[]` responses come from `Service.tree`
(SUB `internal/core/tree.go`), never repeated here.

Revised from the approved `scheduling` design (copy kept in `design.scheduling.md`): scope narrowed
to recurrence + snooze removal. Removed: `ScheduleTask`, `PostponeTask`, `Task.Reschedule`,
`schedule.go`, the `MoveTask` postpone bump, the date picker and `d`. Added: copying outgoing links
to the next occurrence, the glyph-only compact display, the repeat glyph button.

## Overview
- **Recurrence** adds a `series` entity: `{id, rule, anchor, open}` in a new `series` table and a
  `series_id` column on tasks. The series row holds the rule and points at its **open occurrence**,
  so "only the open occurrence generates" is a pointer check, and changing or stopping a rule writes
  one row instead of every occurrence. It follows the links pattern end to end: `Store.LoadSeries`,
  `Mutation.SeriesUpsert/SeriesRemove`, `step.seriesBefore/seriesAfter`.
- **The API normalizes the series too** (user, design gate): `Task` carries only `series_id`; a
  `Series {id, recurrence}` message travels beside the tasks in the snapshot, every command
  response, undo/redo and change events (`series[]`, `removed_series_ids[]`). A task repeats while
  its series is listed. Setting, changing or stopping a rule sends one row (plus the task on a first
  set), whatever the series' age; no event is ever widened to a series' members.
- **Generation** happens inside `CompleteTask`/`DeleteTask` (and `SetPhase` to Done, which delegates to `CompleteTask` since #43; waiting statuses never generate), before `apply`: when the task is the
  open occurrence of an active series, the step also inserts the next occurrence (copies of its
  subtasks, and copies of its live outgoing links as new `linksAfter` entries) and moves the
  series' `open` pointer. One `apply`, one undo step, one event; undo soft-deletes the occurrence
  and removes the copied links, redo resurrects both with the same ids. Undo/redo never generate.
- **Snooze** goes: proto field 9 reserved, `domain.Task.SnoozedUntil` removed, migration 0004
  drops `snoozed_until_day` and adds `series_id` and the `series` table.
- **UI:** a `RepeatPopover` inside the shared `Popover` (option A's Repeat section only), opened by
  `Shift+R` or the row's repeat glyph button, in both the list and the calendar grid; the store keeps a
  `series` map beside its tasks and joins them to render; `↻ label` on full
  rows, `↻` alone on unselected compact rows; optimistic `setRecurrence`/`stopRecurrence` ops.
  The generated occurrence isn't predicted (settled); the undo mirror adopts it from the answer.
- `MoveTask` (drag) is unchanged, except that it can't nest a task of an active series under a
  parent (FAILED_PRECONDITION, like `NestTask`).

## Diagrams

Placement: what changes in each layer. Legend: **new** solid accent, *changed* dashed, existing grey.
```mermaid
flowchart LR
  classDef new fill:#fde3d7,stroke:#f2541b,stroke-width:2px,color:#18181b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#f4f4f5,stroke:#a1a1aa,color:#52525b
  subgraph UI["ui/"]
    RP["RepeatPopover.svelte"]:::new
    REC["recurrence.ts"]:::new
    POP["Popover.svelte"]:::existing
    ROW["TaskRow.svelte"]:::changed
    VIEWS["TaskList / CalendarGrid"]:::changed
    STORE["TaskStore + UndoMirror"]:::changed
  end
  subgraph API["api/ (contract)"]
    PROTO["planner.proto: 2 RPCs, Series, Recurrence, reserved 9"]:::changed
  end
  subgraph ADP["adapter/connectapi"]
    SRV["server.go + convert.go"]:::changed
  end
  subgraph CORE["internal/core"]
    CG["core.go: Planner, Store, Mutation, ChangeEvent, Snapshot"]:::changed
    SER["series.go: SetRecurrence/Stop, generate, seriesIndex"]:::new
    PLN["planner.go: Complete/DeleteTask, apply"]:::changed
    UNDO["undo.go: step series maps"]:::changed
    LNK["links.go: linkGraph"]:::changed
    TREE["tree.go (SUB)"]:::existing
  end
  subgraph DOM["internal/domain"]
    RULE["recurrence.go: Rule, Series, Next"]:::new
    TASK["task.go: Occurrence, SeriesID, -SnoozedUntil"]:::changed
    DAY["day.go: Weekday, DaysUntil, MonthEnd"]:::changed
  end
  subgraph ST["store/sqlite"]
    MIG["0004_recurrence.sql"]:::new
    SQL["store.go: LoadSeries, series rows"]:::changed
  end
  RP --> POP
  RP --> REC
  VIEWS --> RP
  VIEWS --> ROW
  RP --> STORE
  STORE -->|"Connect client"| PROTO
  PROTO --> SRV
  SRV -->|"Planner"| CG
  SER -.->|"implements Planner"| CG
  PLN -.->|"implements Planner"| CG
  SER --> PLN
  SER --> LNK
  PLN --> TREE
  PLN --> UNDO
  SER --> RULE
  SER --> TASK
  RULE --> DAY
  SQL -.->|"implements Store"| CG
  SQL --> MIG
```

Interfaces and types the design adds or changes (Go core and domain).
```mermaid
classDiagram
  class Planner {
    <<interface>>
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
    +LinkUpsert []Link
    +LinkRemove []Pair
    +SeriesUpsert []Series
    +SeriesRemove []ID
  }
  class Service {
    -series seriesIndex
    -generate(st step, t Task, today Day) step
  }
  class seriesIndex {
    -byID map~ID~Series
    -lastOpen map~ID~ID
    -used set
    +active(id) (Series, bool)
  }
  class Series {
    +ID ID
    +Rule Rule
    +Anchor Day
    +Open ID
    +Next(occurrence, today Day) Day
  }
  class ChangeEvent {
    +Upserted []Task
    +Removed []ID
    +Series []Series
    +RemovedSeries []ID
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
  ChangeEvent --> Series
```

Main flow: completing the open occurrence of a daily series (AC-2, AC-6, AC-7), with the failure
path of an invalid rule (AC-13).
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
    S->>S: links.live(old.ID) where Dependent == old.ID → linksAfter{Prereq, newID, Kind}
    S->>S: step.after[newID…]=occurrence, seriesAfter.open=newID
  end
  S->>S: apply(step): tree (cascade), checkTree, checkCycles, checkSeries
  S->>DB: Apply(Insert occurrence, Upsert old, LinkUpsert, SeriesUpsert)
  DB-->>S: ok
  S->>S: put tasks, links and series, history.push, publish (link ends widened, Series = series of upserted tasks)
  S-->>API: Result{Task, Change{Upserted: old, subtasks, occurrence, prereqs, Series [s]}}
  API-->>UI: CompleteTaskResponse{task, upserted[], series[], revision}
  UI->>UI: confirm: mirror adopts the occurrence into the step
  Note over UI,S: Failure path (AC-13)
  UI->>API: SetRecurrence{task_id, every_n_days{n: 0}}
  API-->>UI: INVALID_ARGUMENT (protovalidate, before the core)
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
| `api/dayplan/v1/planner.proto` | Contract | changed | 2 RPCs, `Series` + `Recurrence` messages, `Task.series_id`, `series[]`/`removed_series_ids[]` on the snapshot, responses and events, `DeleteTaskResponse.upserted`, `reserved 9` |
| `domain/recurrence.go` | Domain | new | `Cadence`, `WeekdaySet`, `Rule` (+`Valid`), `Series` (+`Next`) |
| `domain/task.go` | Domain | changed | `Occurrence`, `SeriesID`; `SnoozedUntil` removed |
| `domain/day.go` | Domain | changed | `Weekday`, `DaysUntil`, `MonthEnd` |
| `core/core.go` | Core | changed | command structs, 2 `Planner` methods, `Store.LoadSeries`, `Mutation.SeriesUpsert/SeriesRemove`, `ChangeEvent.Series/RemovedSeries`, `Snapshot.Series` |
| `core/series.go` | Core | new | `seriesIndex`, `SetRecurrence`, `StopRecurrence`, `Service.generate`, `checkSeries` |
| `core/planner.go` | Core | changed | `New` loads series; `CompleteTask`/`DeleteTask` (and `SetPhase` to Done via `CompleteTask`) call `generate`; `apply` writes series rows and fills `ChangeEvent.Series/RemovedSeries`; `GetSnapshot` fills `Snapshot.Series` |
| `core/undo.go` | Core | changed | `step.seriesBefore/seriesAfter`, `inverse`, `mutation`, `overlay` |
| `core/links.go` | Core | changed | `sortByDistance` uses `Day.DaysUntil`; `dayNumber` removed |
| `store/sqlite/migrations/0004_recurrence.sql` | Store | new | drop `snoozed_until_day`, add `tasks.series_id`, `series` table |
| `store/sqlite/store.go` | Store | changed | columns, `LoadSeries`, series upsert/delete in `Apply` |
| `core/planner_test.go` `memStore`, `connectapi/bench_test.go` `nopStore` | tests | changed | implement `LoadSeries` and the series mutation (e2e `faultStore` embeds `*sqlite.Store`: no change) |
| `adapter/connectapi/server.go`, `convert.go` | Adapter | changed | 2 handlers, `ruleFromProto`/`seriesToProto`, `series[]`/`removed_series_ids[]` on every response and event, `DeleteTask` upserted |
| `ui/src/lib/recurrence.ts` | UI | new | `cadenceLabel`, `ruleToProto`/`ruleFromProto` helpers |
| `ui/src/lib/components/RepeatPopover.svelte` | UI | new | option A's Repeat section: cadence radiogroup + inline editor, Set, Stop |
| `ui/src/lib/components/TaskRow.svelte` | UI | changed | `↻ label` button (full rows), `↻` (unselected compact rows), repeat glyph button among the quiet controls (`onrepeat`) |
| `TaskList.svelte`, `CalendarGrid.svelte` | UI | changed | `Shift+R` key, popover mount (new in the grid; outside the paged/scrolling area, as `LinkPopover` after `ScrollRegion`, since a transformed ancestor breaks `position: fixed`), hints |
| `ui/src/lib/stores/tasks.svelte.ts` | UI | changed | `series` map (by id) beside tasks, fed by snapshot pages, responses, Undo/Redo and events (`series[]` upsert, `removed_series_ids[]` delete); ops `setRecurrence` (client-chosen series id for a new series; when the response's `task.seriesId` differs, the predicted row is replaced by the response's series), `stopRecurrence`; the undo mirror records series rows before/after like tasks and adopts unpredicted upserts; `seriesOf(task)` for rendering |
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
// Occurrence returns the next occurrence from template t: new id, day, rank; title, notes,
// priority, parent and series copied; phase todo, postpone count 0, created/updated at now, no
// completion. Used for the top-level occurrence and for each copied subtask.
func (t Task) Occurrence(id ID, parent ID, day Day, rank string, now time.Time) Task
```

### Core (`internal/core`)
```go
// SeriesID: optional client-chosen id for a series this call creates (as AddTask.ID); "" means
// the core generates one. Ignored when the task's series is already active.
type SetRecurrence struct{ Client ClientID; ID domain.ID; Rule domain.Rule; SeriesID domain.ID }
type StopRecurrence struct{ Client ClientID; ID domain.ID }

// Planner additions. Each returns Result (SUB shape: Task, Revision, Relations, Change).
SetRecurrence(ctx context.Context, cmd SetRecurrence) (Result, error)
StopRecurrence(ctx context.Context, cmd StopRecurrence) (Result, error)

// Store addition and Mutation fields.
LoadSeries(ctx context.Context) ([]domain.Series, error) // every stored series
SeriesUpsert []domain.Series // replaces the row with the same ID
SeriesRemove []domain.ID     // deletes the row; an absent row is not an error

// ChangeEvent gains (Result.Change carries them too):
// Series are the active series of every task in Upserted, plus every series the change created
// or changed, each once, as copies. RemovedSeries are the series the change stopped.
Series        []domain.Series
RemovedSeries []domain.ID

// Result gains (build slice 4): the active series of Result.Task, filled even when the command
// is a no-op (Change is zero then), so every task-carrying response can list its task's series.
Series []domain.Series

// Snapshot gains:
// Series are the active series of every task in Tasks and Related, each once.
Series []domain.Series

// Relations is unchanged (derived link state only). DeleteTask's ChangeEvent (SUB) now carries a
// generated occurrence in Upserted.
```

Rules (all in the core, with `mu` held; `today` is `domain.DayOf(s.clock.Now())`, as in `pending.go`):
- **SetRecurrence:** `validClient`; `Rule.Valid` else `ErrInvalid`; `get` → `ErrNotFound`; subtask →
  `ErrPrecondition`. If the task's series is active: replace the rule, `Anchor = day of
  series.Open` (no task changes). Else (no or stopped series): done task → `ErrPrecondition`;
  create `Series{id, rule, t.Day, t.ID}` and set `t.SeriesID`, where `id` is `cmd.SeriesID`
  (canonical UUID; one ever used, by a live row or any task's `SeriesID`, → `ErrConflict`) or
  a new UUIDv7. The same rule as the current one is a no-op (no step, unchanged revision). Kind
  `stepOther`. A rule change writes only the series row: the event carries the row, no task.
- **StopRecurrence:** `get` → `ErrNotFound`; no active series → no-op; else remove the series row
  (tasks keep `SeriesID`, so undo is one row upsert). The event carries `RemovedSeries: [id]` and
  no task.
- **keepOpen:** undo/redo of a step without a generated task (SetRecurrence, StopRecurrence) keep
  the series' current `Open`, like SUB's `keepView` keeps `Collapsed`, so a rule-change undo after
  another client's generation can't restore a stale open pointer. For a series whose row is removed
  (stopped, or a first set undone), `seriesIndex.lastOpen map[ID]ID` remembers its `Open` at
  removal (no generation happens while it is removed, so the value stays accurate), and keepOpen
  uses it when the row comes back. Acceptance case (AC-14): client A sets → client B completes →
  A undoes → A redoes → completing the new open occurrence generates.
  Generation steps restore `Open` as recorded (they also remove/restore the occurrence).
- **generate** (called by `CompleteTask` (also reached by `SetPhase` to Done) and `DeleteTask` on a top-level task, before `apply`): if
  `series.active(t.SeriesID)` and `Open == t.ID`:
  - `next = Series.Next(t.Day, today)`;
  - occurrence `t.Occurrence(newID, "", next, RankBetween(lastRank(next,""),""), now)`;
  - for each of `t`'s live children (read **before** the step, in rank order)
    `c.Occurrence(newID_c, newID, next, c.Rank, now)`; each added with `before = nil`;
  - for each link in `links.live(t.ID, isLive)` with `Dependent == t.ID` (blocked by / depends on):
    `linksAfter[PairOf(l.Prereq, newID)] = &Link{l.Prereq, newID, l.Kind}`, `linksBefore = nil`.
    Links where `t` is the prerequisite stay on `t`. Children's links are not copied (settled).
    The new task has no incoming links, so no cycle can form; `checkCycles` runs as usual;
  - `seriesAfter[s.ID] = s` with `Open = newID`.
  - This is the first intent that inserts a new parent with new children in one transaction, and
    `parent_id` is a foreign key: `step.mutation()` orders `Insert` parents before children (not
    only by ID), and a store test inserts a child whose id sorts before its parent's.
  Not run by `Undo`/`Redo`, which replay steps (undo removes the copied links via `linksAfter → nil`).
- **apply** additions: write `SeriesUpsert/SeriesRemove` in the same `Store.Apply`; update
  `seriesIndex` (`byID`, `lastOpen` on `SeriesRemove`, and `used`, the set of every series id seen in a row or a task's
  `SeriesID`, for the client-id check) after the store succeeds. The event is never widened to a
  series' members: `ChangeEvent.Series` = the active series of the upserted tasks plus every row in
  `seriesAfter` that is non-nil and whose `Rule`/`Anchor` changed or is new; `RemovedSeries` = rows
  in `seriesAfter` that are nil while `seriesBefore` had them (stop, undo of a first set). A
  change of `Open` alone isn't projected (the API doesn't expose it). So completing an occurrence
  sends exactly the old task, its subtasks, the new occurrence, its subtasks, the copied links'
  prerequisites and the series row (asserted in AC-2's test); set/change/stop send one row (plus
  the task when its `SeriesID` changed). Copied links widen `touched` to their prerequisites
  through the existing `linksAfter` rule (they now list the new occurrence). `checkSeries`: every live task of the step
  whose `SeriesID` is an active series must be top-level, and the open occurrence of every series in
  `seriesAfter` must be a live top-level task (a step that nests a series task → `ErrPrecondition`).
  It is a per-touched-task check (the task carries `SeriesID`), plus a scan of a series' live members when a step makes it active again (undo of a stop, redo of a first set; review round 2) and covers SUB's
  `NestTask`, `MoveTask` with a parent and undo/redo alike (AC-13).
- **Adapter:** `taskToProto` copies `domain.Task.SeriesID` to `series_id` (it stays after a stop:
  the task reads as plain because its series is no longer listed). `seriesToProto` maps
  `Snapshot.Series`/`ChangeEvent.Series` to `series[]` and `RemovedSeries` to
  `removed_series_ids[]` on the snapshot, every command response, Undo/Redo and WatchChanges.
- **Snapshot:** `GetSnapshot` collects the active series of the page's `Tasks` and `Related` (a map
  lookup per task); bounded by the page, never by series age.

## API design
Additions to `api/dayplan/v1/planner.proto`. Doc comments on every element (lint `COMMENTS`), no ADR
numbers in comments, ~100-column wrap. Field numbers continue SUB's (`collapsed=16`,
`completed_with_parent=17`).

```proto
import "google/type/dayofweek.proto";

  // SetRecurrence makes a top-level task repeat, or changes the rule of the series it belongs to.
  // The task's day never changes. A new series is anchored on the task's day; a changed rule is
  // anchored on the day of the series' open occurrence. Setting the current rule is a no-op: it
  // records no undo step and returns the unchanged revision.
  // The response carries the series; on a new series, also the task (its series_id changed).
  // Errors: INVALID_ARGUMENT for a malformed client, task or series id, or an invalid rule;
  // NOT_FOUND for an unknown or deleted task; ALREADY_EXISTS for a series_id that was ever used;
  // FAILED_PRECONDITION for a subtask, or a completed task that is not in a repeating series.
  rpc SetRecurrence(SetRecurrenceRequest) returns (SetRecurrenceResponse) {
    option (google.api.http) = { post: "/v1/tasks/{task_id}:setRecurrence" body: "*" };
  }
  // StopRecurrence ends the series the task belongs to: no more occurrences are generated and
  // every task of the series becomes a plain task: the response and the change event list the
  // series in removed_series_ids, and the tasks keep their series_id. A task that is not in a
  // repeating series is a no-op: it records no undo step and returns the unchanged revision.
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
}

// Series is a repeating series: the tasks whose series_id is its id repeat by its cadence.
message Series {
  // Server- or client-assigned ID (UUID).
  string id = 1;
  // Cadence of the series.
  Recurrence recurrence = 2;
  // Day every-n rules count from: the task's day when the series was created, or the open
  // occurrence's day at the last rule change.
  google.type.Date anchor = 3;
}

message Task {
  …
  // snoozed_until (9) was removed with snoozing.
  reserved 9;
  reserved "snoozed_until";
  …
  // Series the task was created in or added to; empty for a task that never repeated. The task
  // repeats while that series exists: every response (except link candidates), snapshot page and
  // change event that carries the task also carries its series in `series`, and a stopped series
  // is listed in
  // `removed_series_ids` while its tasks keep this id. Output only; ignored in requests.
  string series_id = 18;
}

// Each of these messages gains the series of its tasks (field numbers against SUB's proto,
// checked with buf lint/breaking in a scratch copy):
//   GetSnapshotResponse: repeated Series series = 5;  (series of tasks and related, each once)
//   WatchChangesResponse: repeated Series series = 5; repeated string removed_series_ids = 6;
//   UndoResponse, RedoResponse: repeated Series series = 4; repeated string removed_series_ids = 5;
//   CompleteTask, UncompleteTask, StartTask, StopTask, MoveTask, NestTask, UnnestTask
//     responses: repeated Series series = 4;
//   AddTask, UpdateTask, SetPriority, SetCollapsed, LinkTasks, UnlinkTasks responses:
//     repeated Series series = 3;
//   DeleteTaskResponse: upserted = 3, series = 4 (below).
//   SetRecurrenceResponse, StopRecurrenceResponse: below.
//   SearchLinkCandidatesResponse: no series (the link popover doesn't render the glyph); the
//   service conventions block says so.
// Doc comment for each `series` field: "Repeating series of the tasks in this message (and the
// series the command created or changed), each once."
// Doc comment for each `removed_series_ids`: "Series stopped by this change; their tasks no longer
// repeat." 

// SetRecurrenceRequest sets or changes the cadence of a task's series.
message SetRecurrenceRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task to make repeat, or any task of the series to change.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // Cadence to set.
  Recurrence recurrence = 3 [(buf.validate.field).required = true];
  // Optional client-chosen ID (UUID) for a series this call creates, so the client can refer to
  // it before the response arrives. Empty means the server generates one. Ignored when the task's
  // series already exists: the response's task.series_id names the series in effect, so a retry
  // after success is a no-op. An ID that was ever used by another series is ALREADY_EXISTS.
  string series_id = 4 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
}

// SetRecurrenceResponse is the task with its series' cadence.
message SetRecurrenceResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the cadence was already set (no undo step).
  uint64 revision = 2;
  // Repeating series of the task in this message (and the series the command created or
  // changed), each once. Empty on a no-op.
  repeated Series series = 3;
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
  // Series stopped by this change; their tasks no longer repeat. Empty on a no-op.
  repeated string removed_series_ids = 3;
}

message DeleteTaskResponse {
  …                                  // SUB: revision = 1, removed_ids = 2
  // Tasks created or changed by the delete: the next occurrence when the deleted task was the open
  // occurrence of a repeating series, and the tasks its copied links join. Empty otherwise.
  repeated Task upserted = 3;
  // Repeating series of the tasks in upserted, each once.
  repeated Series series = 4;
}
```
`CompleteTaskResponse.upserted = 3` (SUB) carries the generated occurrence, its subtasks, and the
prerequisites whose links now include it.

**Existing comments this feature rewrites** (SUB's proto; behaviour changes are documented where
they happen, conventions → Docs):
- Service conventions block: "a command's response carries its own tasks, the subtasks or parent it
  changed with them and a generated next occurrence, plus the repeating series of those tasks
  (`series`) and the series it stopped (`removed_series_ids`); a task repeats while its series is
  listed. Clients keep series by id beside tasks"; the snapshot doc says `series` covers `tasks` and
  `related`.
- `CompleteTask` / `DeleteTask`: "When the task is the open occurrence of a repeating series, the
  command also creates the next occurrence (with copies of its subtasks, reopened, and of the
  links it is blocked by or depends on) on the first cadence day after both today and the task's
  day; `upserted` carries it. Undo removes it."
- `CompleteTaskResponse.upserted` / `DeleteTaskResponse.upserted`: include the generated occurrence.
- `Undo` / `Redo` FAILED_PRECONDITION: also "when the series' open occurrence is no longer a live
  top-level task, or it would make a task of a repeating series a subtask" (e.g. undoing a stop after
  another client deleted the open occurrence or nested a former member; the step is kept, like an
  undo across a link cycle).
- `NestTask` (SUB) FAILED_PRECONDITION: also "when the task belongs to a repeating series".
- `MoveTask` (SUB, with `parent_task_id`) FAILED_PRECONDITION: also "when a task of a repeating
  series would be placed under a parent".

| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| SetRecurrence | `POST /v1/tasks/{task_id}:setRecurrence` | INVALID_ARGUMENT (ids, rule), NOT_FOUND, ALREADY_EXISTS (series_id), FAILED_PRECONDITION (subtask, done without series) | local single user |
| StopRecurrence | `POST /v1/tasks/{task_id}:stopRecurrence` | INVALID_ARGUMENT (ids), NOT_FOUND | — |

**Compatibility:** `buf breaking`'s `FILE` category includes `FIELD_NO_DELETE`, which rejects the removal
of field 9 **even when its number and name are reserved** (checked with the pinned buf v1.75.0 in a
scratch copy: rc=100). So this feature changes `api/buf.yaml`'s breaking config to
`use: [FILE, FIELD_NO_DELETE_UNLESS_NUMBER_RESERVED, FIELD_NO_DELETE_UNLESS_NAME_RESERVED]`,
`except: [FIELD_NO_DELETE]` (checked clean against main, rc=0): a deleted field must be reserved by
number and name, which is the rule AC-16 states. `make breaking` uses the PR's own `buf.yaml`.
Everything else is additive. `google/type/dayofweek.proto` is in the pinned
googleapis (buf.lock) and its Go package in `genproto` (already in `api/go.mod`); the TS plugin emits
`ui/src/gen/google/type/dayofweek_pb.ts` (`include_imports`). This is the proto's first `oneof`: the
build checks `buf lint` and the pinned protovalidate runtime on `oneof.required` and the repeated
enum rule (presence semantics, conventions → Enum request fields).

## Data model & migrations
`internal/store/sqlite/migrations/0004_recurrence.sql` (main has 0002, SUB 0003; re-check at the
plan-gate sync):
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
- `DROP COLUMN` is supported (SQLite 3.51 via modernc; the column has no index). AC-17 builds a
  0003-level DB (SUB schema), inserts a snoozed task, reopens with 0004 and checks every field.
- `taskColumns` loses `snoozed_until_day`, gains `series_id` (NULL ↔ ""); it is kept after a
  stop and is what the API's `Task.series_id` reports. `LoadSeries` reads every
  row; `Apply` runs `INSERT … ON CONFLICT(id) DO UPDATE` for `SeriesUpsert` and `DELETE` for
  `SeriesRemove` inside the existing transaction. Bounds are checked before the int narrowing
  (conventions → Go `//nolint` rule). Copied links use the existing `task_links` writes.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Single write path, undo/redo, events | Reuse | `Service.apply`, `step`, `history` (`planner.go`, `undo.go`) | a generated occurrence is a `before=nil` entry: Insert on the command, soft delete on undo, resurrecting upsert on redo with the same id |
| Subtask complete/delete cascade | Reuse | `Service.tree`/`checkTree` (SUB `tree.go`) | ADR 0019: commands describe their direct change only |
| Second persisted entity + undo maps | Extend (imitate) | links: `Store.LoadLinks`, `Mutation.LinkUpsert/Remove`, `step.linksBefore/After`, `linkGraph` | same shape for series, so readers know it |
| Copying links to the occurrence | Reuse | `linkGraph.live`, `step.linksAfter`, `checkCycles`, `touched` (`links.go`) | copied links are ordinary link writes in the step; event widening and undo come for free |
| Side records travelling beside tasks | Imitate | `GetSnapshotResponse.related` (tasks beside the page's tasks, each once, bounded by the page) | `series[]` follows the same "each once, bounded by the tasks carried" rule |
| Client-chosen ids | Reuse | `AddTaskRequest.task_id` semantics (UUID, ignore-if-zero, ever-used → ALREADY_EXISTS) | lets the UI predict a new series row under its final id |
| Append at end of a day | Reuse | `Service.lastRank` + `domain.RankBetween` | exactly "last on that day" |
| Day difference | **Extract** | `domain.Day.DaysUntil` (from core's private `dayNumber`, `links.go:269-272`) | `Series.Next` needs it too; `sortByDistance` moves to `DaysUntil` and `dayNumber` is deleted, in its own plan slice |
| Cadence math | New | `domain.Series.Next`, `Day.Weekday`, `MonthEnd` | nothing similar; pure, table-tested |
| Error codes | Reuse | `ErrInvalid/ErrNotFound/ErrPrecondition`, `toConnectError` | code split rule |
| Anchored popover | Reuse | `Popover.svelte` (+ `placePopover`) | as `LinkPopover` |
| Popover open state in a view | Imitate | TaskList `linking` state, close-on-selection-change effect, `getElementById` anchor | grid gets the same wiring (canonical row id, not an echo's `-<day>` id) |
| Optimistic ops | Extend | `TaskStore.#intent`/`#record` (SUB) | setRecurrence predicts the series row (and the task's `seriesId` on a new series); stop predicts the row's removal |
| Unpredicted tasks in an answer | Extend | `UndoMirror` confirm (SUB `confirm(states, predicted, c)`) | adopt ids in `c.upserted` missing from the step as `{before: undefined, after}` |
| Row glyph button, label | Reuse | row glyph button idiom (`TaskRow`, as the notes glyph #37 and the priority dot #26), `.tag` text style, `full` derivation for compact rows | repeat button and `↻ label` |
| Key hints | Reuse | `Hints` | `R repeat` |
| Acceptance helpers | Extend | `harness/helpers.go` | append `SetRecurrence`, `StopRecurrence`, `Daily()`/`Weekly(...)` rule builders; reuse `Add`, `AddSub` (SUB), `Complete`, `Uncomplete`, `Remove`, `Move`, `Link`, `Undo`, `Redo`, `SnapshotRange`, `Snapshot.Find`, `Watch`, `Stack.Restart`, `DayOffset`. Feature folder keeps no generic helper |
| Test clocks | Reuse | `fixedClock`, `harness.Now`, `harness.SettableClock` | no new clock (carried-over setup is AddTask on a past day). If a slice needs one, it does the pending `internal/testutil` extraction (conventions → Do NOT imitate) instead of adding another |
| e2e seed helpers | Reuse | `fixtures.ts` (`rpc`, `seedTask`, `setNow`, `answers`, `settled`) | API seeding of series via `rpc("SetRecurrence")` |

One **Extract**: `Day.DaysUntil` replaces core's `dayNumber` (small, own slice).

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| `domain` imports nothing from dayplan | `recurrence.go` uses stdlib `time` only |
| Core declares its seams, imports no adapters/store/api | `Store.LoadSeries` and `Mutation` fields declared in `core.go`; proto types stay in `connectapi` |
| Single write path | every new command and generation (tasks, links, series) goes through `apply`; undo/redo replay series maps there |
| Plain types at boundaries | `domain.Rule`/`Series` cross core ↔ adapter; `DayOfWeek` ↔ `time.Weekday` mapped in `convert.go` |
| Intent RPCs (ADR 0011) | two intent RPCs, no generic update |
| Reads never touch disk (ADR 0009) | `seriesIndex` loaded at `New`; `Snapshot.Series`/`ChangeEvent.Series` looked up in memory |
| Optimistic UI is canonical (ADR 0014) | two optimistic ops; only the generated occurrence waits for the answer (settled) |
| Prediction mirrors stay in sync | no new Go↔TS rule mirror: `Series.Next` and the template copy aren't mirrored (option A shows no occurrence preview) |
| Tenets: in place, no modal, keyboard parity, no confirmations | anchored `Popover`, `Shift+R` + in-popover keys, every action one undo step |
| Migrations never edited | new `0004` |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 | `SetRecurrence`, `ChangeEvent.Series`, `series[]` in the response and event | acceptance |
| AC-2–4, AC-8 | `generate`, `Series.Next` | acceptance + unit |
| AC-5 | `Series.Next`, `Day` helpers | unit (domain table: every cadence, Feb/30/31 months) + one acceptance case per cadence kind |
| AC-6 | `Task.Occurrence`, children copy | acceptance (SUB subtasks) |
| AC-7 | `generate` link copy, `linksAfter` | acceptance |
| AC-9 | independence, `MoveTask` unchanged | acceptance |
| AC-10 | `Open` pointer | acceptance |
| AC-11 | anchor reset | acceptance |
| AC-12 | series row removal, `removed_series_ids` (the response's `task` is the requested one; no other task re-sent; the event re-sends none) | acceptance |
| AC-13 | protovalidate rules + `Rule.Valid` + core checks + `checkSeries` (nesting the open occurrence and a past occurrence via SUB `NestTask` and `MoveTask` with a parent) | acceptance |
| AC-14 | series and link maps in `step`, same id on redo | acceptance |
| AC-15 | `LoadSeries`, `Stack.Restart` | acceptance |
| AC-16 | proto reserved, `make breaking` | CI check + acceptance (descriptor has no field 9) |
| AC-17 | migration 0004 | store unit test (`store_test.go`) |
| AC-18, AC-19, AC-22 | `RepeatPopover`, views' `Shift+R`, `setRecurrence`/`stopRecurrence`, TaskRow label | e2e |
| AC-20 | TaskRow `↻` label button and repeat glyph button, popover anchor, Esc focus return | e2e |
| AC-21 | complete → answer upserts occurrence; mirror adopts it for Cmd+Z | e2e + vitest (mirror) |
| AC-23 | views ignore `Shift+R` on a subtask; no button on subtask rows | e2e |
| AC-24 | TaskRow compact rendering | e2e (week view) + vitest (TaskRow) |

## Visual design
**Chosen: A · Menu** (user, 2026-12-05; prototype `design-options.html`, published privately),
narrowed to its Repeat section (settled). Why: the smallest overlay (tenets 1–2), Daily/Weekdays in
one key, no new row shapes, no TS copy of the cadence math.

- **Popover** (`RepeatPopover` inside `Popover`, ~240px, label `Repeat <title>`): a single column.
  A header with the current cadence ("↻ daily" or "Not repeating"), then a `radiogroup` of six
  kinds (Daily, Weekdays, Weekly on…, Every N days, Every N weeks, Monthly on day). Daily and
  Weekdays apply at once; the others open a one-line editor under the kind (weekday toggles
  M T W T F S S, an N stepper with −/+, a day-of-month field) with a **Set ↵** button, prefilled
  with the current values for a repeating task. **Stop repeating** shows only for a repeating task.
- **Keys inside the popover:** `1` Daily, `2` Weekdays (apply) · `3`–`6` open the kind's editor ·
  `↵` Set · `s` Stop repeating · ↑/↓ move through the kinds · `Esc` closes (focus back on the row) ·
  Tab cycles inside the popover. Keys typed in the number fields are text. `Shift+R` opens the popover
  with focus on the current kind (or Daily).
- **Row:** the cadence reads like the "In progress" `.tag`: a 12px ↻ stroke glyph + label
  (`↻ Mon Thu`) right after the title (and after the tag), in `--text-muted`, 11.5px, weight 550,
  `flex: none`, always visible on full rows; it is a button (`aria-label="Repeat: <label>"`) that
  opens the popover. On an unselected compact row, only the ↻ glyph (not a button; the title
  ellipsizes first). Only tasks of an active series show it (done rows too). On a non-repeating
  top-level task, a quiet ↻ glyph button (`aria-label="Repeat"`, `title="Repeat (Shift+R)"`) among the
  hover/selection controls, following the row glyph button idiom; not rendered on subtask rows, done
  rows outside a series, or unselected compact rows.
- **Hints:** `R repeat` added to the list's and the grid's `Hints`.
- **ARIA names to check against e2e locators:** dialog `Repeat <title>`; buttons "Set", "Stop
  repeating"; radios by kind name; row buttons "Repeat" and "Repeat: …" (no existing "Repeat" name;
  locate by exact name).

## Security considerations
Local only; no new trust boundary. New inputs are bounded by protovalidate (N ranges, weekday set
size/uniqueness, day of month, UUIDs) and re-checked in the core (`Rule.Valid`, `validClient`,
`canonicalUUID`). Series rows are written only through parameterised SQL. Generation is bounded:
one occurrence (+ its subtasks and links) per command, never a loop over days.

## Alternatives considered
### Rule as columns on every task — rejected
No new table or undo maps, but changing or stopping a series rewrites every occurrence (hundreds
of rows per year for a daily series, all in the step and the event), and the open occurrence would
be derived ("latest live occurrence"), which an uncomplete of an old occurrence makes ambiguous
(AC-10).
### Generate on day arrival (day watcher) — rejected in the spec
Settled at the spec: generation on completion/delete only, no pile-up.
### Generation inside `apply` (like `tree`) — rejected
`apply` also runs undo and redo, which must replay the recorded step, not generate again. Generation
is an intent's direct change, so it belongs to the commands (as ADR 0019 says for cascades).
### Predict the next occurrence in the UI — rejected (settled)
Would need a TS mirror of `Series.Next`, the template copy and the link copy.
### Keep the date popover with only its Repeat section — superseded
A `DatePopover` with schedule options was the earlier scope; schedule/postpone were dropped
(drag covers moving), so the component is named for what it does.

## Risks & open points
- **Depends on SUB (#8) landing first.** `Result.Change`, `upserted` in responses, `tree`, `NestTask`,
  the `#record` store and migration 0003 are SUB's. If SUB changes before merge, the plan-gate
  sync re-checks these names. Rebase conflicts expected in `planner.go`, `undo.go`, `TaskRow`,
  `tasks.svelte.ts`.
- **Series travel beside tasks** (user, design gate, over keeping a rule on each task): every
  response/event/snapshot message gains `series[]` (and `removed_series_ids[]` where a change can
  stop one). More plumbing (adapter, UI store, undo mirror), in exchange for bounded payloads: a
  rule change or stop sends one row whatever the series' age. A client must treat a task whose
  series isn't in its map as plain; the "each response carries its tasks' series" rule makes that
  case only arise after a stop.
- **Event size:** bounded by the tasks a command touches plus one series row per distinct series
  among them; `BenchmarkStopRecurrenceRPC` (connectapi `bench_test.go`) on a 730-member series
  guards that a stop stays constant-size.
- **Copied link to a completed prerequisite:** copied as is (spec: same kind and target), so the new
  occurrence isn't blocked by it; the user can unlink.
- **e2e names:** the dialog is labelled `Repeat <title>`; links.spec's unscoped `getByRole("dialog")`
  switches to `{ name: /^Link / }`.

## Proposed ADRs
- `docs/adr/0022-recurring-series.md` (number checked on main 0020, SUB 0019, swipe-navigation 0021;
  re-check before writing): the series entity (rule + anchor + open pointer, rows kept/removed like
  links), the API's `Series` message beside tasks (a task repeats while its series is listed;
  stop = `removed_series_ids`, tasks keep `series_id`), generation as part of the complete/delete
  intent (never in `apply`, never on day arrival),
  copying the open occurrence's subtasks and outgoing links, the `buf breaking` config that allows
  reserved deletions, and snooze's removal.
