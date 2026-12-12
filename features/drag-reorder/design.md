# Design: Drag-and-drop ordering within a day
Spec: ./spec.md · Exemplar feature: today-list — `CompleteTask` end to end (`04bd229`), `AddTask(after_task_id)` for neighbour/rank resolution, notes `edit_session` for undo coalescing, optimistic store (`1e653d3`), e2e (`440514c`).

## Overview
A move is one intent, `MoveTask`, flowing the canonical command path:
proto → connectapi handler → `core.Planner.MoveTask` → one `change(id, before, after)` step through
`Service.apply` → store upsert → `publish`. Undo/redo, persistence and the change stream come for free.

The **landing rule** (carried-over adoption, hidden rows, the group-boundary keyboard step) is UI
policy and lives in one pure TS module, `ui/src/lib/order.ts`. It turns a drop point (the visible
rows above/below) into an explicit target: `{ day, before, after }`, where `before`/`after` are the
task's **adjacent neighbours in the full (unfiltered) order of that day**. The core stays simple and
strict: it checks that the neighbours are live top-level tasks on the target day and adjacent
(excluding the moved task), and computes `RankBetween(before.rank, after.rank)`. The UI predicts the
identical rank with `rankBetween`, so a confirmed move never jitters.

Drag and drop uses `@atlaskit/pragmatic-drag-and-drop` (+ hitbox) behind two Svelte attachments in
`ui/src/lib/dnd.ts` (ADR 0007), with typed source/target data that #8 (make-child zone) and #11
(day-cell targets) extend. A small FLIP helper (`ui/src/lib/flip.ts`, WAAPI on `transform`) animates
any change in row order: local, undo, redo or remote.

## Diagrams

Placement of the change across layers. Legend: **green solid = new**, **orange dashed = changed**, grey = existing.

```mermaid
flowchart LR
  classDef new fill:#e6f4ea,stroke:#1e8e3e,stroke-width:2px
  classDef changed fill:#fff4e5,stroke:#e8710a,stroke-width:2px,stroke-dasharray:4 3
  classDef existing fill:#f1f3f4,stroke:#9aa0a6

  subgraph UI["ui/ (Svelte)"]
    TL["TaskList.svelte<br/>Alt+Up/Down, drop indicator, monitor"]:::changed
    TR["TaskRow.svelte<br/>draggable + drop target, carried glyph"]:::changed
    DND["lib/dnd.ts<br/>draggableTask / taskDropTarget"]:::new
    ORD["lib/order.ts<br/>planMove, keyboardDrop"]:::new
    FLIP["lib/flip.ts + lib/motion.ts"]:::new
    TS["stores/tasks.svelte.ts<br/>move op, dayOrder"]:::changed
    RANK["lib/rank.ts rankBetween"]:::existing
    CL["api/client.ts"]:::existing
  end
  subgraph API["api/ (contract)"]
    P["planner.proto<br/>MoveTask RPC"]:::changed
  end
  subgraph AD["internal/adapter/connectapi"]
    H["server.go MoveTask<br/>toConnectError + FailedPrecondition"]:::changed
  end
  subgraph CORE["internal/core"]
    PL["Planner.MoveTask / Service.MoveTask<br/>siblings()"]:::changed
    AP["Service.apply / undo.go"]:::existing
  end
  subgraph DOM["internal/domain"]
    RB["RankBetween"]:::existing
    MV["Task.MoveTo"]:::new
  end
  ST["internal/store/sqlite (no change)"]:::existing

  TL --> ORD
  TL --> DND
  TL --> FLIP
  TR --> DND
  TL --> TS
  TS -.type.-> ORD
  ORD --> RANK
  TS --> CL
  CL -->|Connect| H
  H --> PL
  PL --> AP
  PL --> RB
  PL --> MV
  AP --> ST
  P -.generates.-> CL
  P -.generates.-> H
```

Interfaces and types this feature adds or changes, and who uses them.

```mermaid
classDiagram
  class Planner {
    <<interface>>
    +MoveTask(ctx, MoveTask) (Result, error)
  }
  class Service {
    +MoveTask(ctx, MoveTask) (Result, error)
    -siblings(day, parent, exclude) []domain.Task
  }
  class MoveTask {
    Client ClientID
    ID domain.ID
    Day domain.Day
    After domain.ID
    Before domain.ID
    Session string
  }
  class Server {
    +MoveTask(ctx, Request[MoveTaskRequest]) (Response[MoveTaskResponse], error)
  }
  class TaskStore {
    +dayOrder(day, today) Task[]
    +dayTasks(day) Task[]
    +move(id, target MoveTarget, session?) void
  }
  class order_ts {
    <<module>>
    +planMove(order, id, drop, viewDay, dayTasks) MoveTarget|null
    +keyboardDrop(visible, id, dir, viewDay) Drop|null
  }
  class dnd_ts {
    <<module>>
    +draggableTask(opts) Attachment
    +taskDropTarget(opts) Attachment
    +monitorTasks(opts) cleanup
  }
  Service ..|> Planner
  Server --> Planner : uses
  Service --> MoveTask
  TaskStore ..> order_ts : MoveTarget type
  class rank_ts {
    <<module>>
    +rankBetween(a, b) string
  }
  order_ts --> rank_ts : rankBetween
  TaskList --> order_ts
  TaskList --> dnd_ts
  TaskList --> TaskStore
```

Main flow (AC-12, AC-17): drag and drop of C between A and B, optimistic, with the failure path.

```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList (monitorTasks)
  participant O as order.ts planMove
  participant S as TaskStore
  participant H as connectapi.MoveTask
  participant C as core.Service.MoveTask
  participant DB as sqlite Store
  U->>TL: drop C on row B (edge top)
  TL->>O: planMove(dayOrder, C, {above:A, below:B}, viewDay, store.dayTasks)
  O-->>TL: {day, after:A, before:B, rank}
  TL->>S: move(C, target)
  S->>S: #intent → #push (view re-renders, FLIP plays)
  S->>H: MoveTask(client_id, task_id=C, day, after_task_id=A, before_task_id=B)
  H->>C: MoveTask{...}
  C->>C: get(C), siblings(day,"",C), check adjacency, RankBetween
  alt valid
    C->>DB: Apply(upsert C)
    C->>C: history.push(step), publish(ChangeEvent{C})
    C-->>H: Result{Task C, Revision}
    H-->>S: MoveTaskResponse
    S->>S: confirm op (settles on WatchChanges)
  else stale neighbours / deleted
    C-->>H: ErrInvalid / ErrPrecondition / ErrNotFound
    H-->>S: INVALID_ARGUMENT / FAILED_PRECONDITION / NOT_FOUND
    S->>S: drop op, mirror.failed(), notice = ROLLBACK_NOTICE (row FLIPs back)
  end
```

Keyboard run (AC-14, AC-16): consecutive Alt+Down presses share a session, so they form one undo step.

```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList keydown
  participant O as order.ts
  participant S as TaskStore / UndoMirror
  participant C as core (history.push)
  U->>TL: Alt+Down (A selected)
  TL->>TL: run = {id:A, session:uuid} (new run)
  TL->>O: keyboardDrop(visible, A, down, viewDay) → planMove
  TL->>S: move(A, target, run.session)
  S->>C: MoveTask(move_session=run.session)
  U->>TL: Alt+Down ×2 (same run)
  TL->>S: move(A, target, run.session)
  S->>C: MoveTask (coalesced: top.after replaced)
  U->>TL: Cmd+Z
  TL->>S: undo() → one step → A back to start
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `MoveTask` RPC + messages | `api/dayplan/v1/planner.proto` | changed | Contract (below); regenerated Go/TS/OpenAPI |
| `Task.MoveTo` | `internal/domain/task.go` | new | Pure: set `Day`, `Rank`, `UpdatedAt`; keep `CreatedAt`, `CompletedAt`, `Phase` |
| `core.MoveTask`, `Planner.MoveTask`, `ErrPrecondition` | `internal/core/core.go` | changed | Command struct, interface method, new sentinel |
| `Service.MoveTask`, `Service.siblings` | `internal/core/planner.go` | changed | Validate, resolve neighbours, adjacency, no-op, rank, `apply` with `session` |
| `Server.MoveTask`, `toConnectError` | `internal/adapter/connectapi/server.go` | changed | Map request → command; `ErrPrecondition` → `FailedPrecondition` |
| store | `internal/store/sqlite` | none | Upsert already writes `day`, `rank` |
| `order.ts` | `ui/src/lib/order.ts` | new | Pure landing rule: `planMove`, `keyboardDrop`, `groupOf` |
| `TaskStore.dayOrder`, `move`, `Op` `move` | `ui/src/lib/stores/tasks.svelte.ts` | changed | Full day order; optimistic move op (`#predict`, `#call`) |
| `dnd.ts` | `ui/src/lib/dnd.ts` | new | pdnd wrapped as Svelte attachments + monitor; typed data |
| `flip.ts`, `motion.ts` | `ui/src/lib/` | new (motion: extracted) | FLIP over keyed rows; `cssMs` / `cssVar` token readers |
| `TaskList.svelte` | `ui/src/lib/components` | changed | Alt+Up/Down + run session, drop indicator state, monitor → `store.move`, FLIP, hint |
| `TaskRow.svelte` | `ui/src/lib/components` | changed | Attach draggable/drop target (off while editing), indicator + dragging styles, carried-over glyph |
| Comments for move sessions | `internal/core/undo.go:35`, `planner.go:38`, `tasks.svelte.ts` UndoMirror doc | changed | Describe edit **or move** sessions and the kind key |
| ADR 0007 note | `docs/adr/0007-pragmatic-dnd.md` | changed | "Svelte actions" → Svelte 5 attachments (the codebase's form) |
| Tests | `internal/...`, `ui/src/lib/*.test.ts`, `test/acceptance/drag-reorder/`, `test/e2e/` | new | See AC map |

## Interfaces & contracts

### Go — domain
```go
// MoveTo returns t placed at rank on day, updated at now. Creation and completion times and the
// phase never change (ADR 0015): a carried-over task adopted into a later day keeps its history.
func (t Task) MoveTo(day Day, rank string, now time.Time) Task
```

### Go — core (`core.go`)
```go
// Planner gains:
// MoveTask places a top-level task between two adjacent tasks of Day (see MoveTask).
MoveTask(ctx context.Context, cmd MoveTask) (Result, error)

// MoveTask is the command to place a top-level task at a position in a day's order.
type MoveTask struct {
	Client ClientID
	ID     domain.ID
	// Day is the target day; the zero Day means the task's current day.
	Day domain.Day
	// The moved task is placed right after After (empty: it becomes first) and right before
	// Before (empty: it becomes last). Stateless checks are ErrInvalid: a non-canonical UUID, a
	// neighbour equal to ID, or After == Before (both set). Checks against stored state are
	// ErrPrecondition: a neighbour that is unknown, deleted, a subtask or not on Day, neighbours
	// that are not adjacent in Day's order ignoring ID, or equal neighbour ranks.
	After  domain.ID
	Before domain.ID
	// Session, when non-empty, coalesces consecutive moves of the same task by the same client
	// with the same session into one undo step (a keyboard run). At most 64 characters.
	Session string
}

// ErrPrecondition reports a command that is valid but doesn't apply to the current state, such
// as neighbours that are no longer adjacent.
var ErrPrecondition = errors.New("failed precondition")
```

`Service.MoveTask` (mirrors `CompleteTask` + `AddTask`):
1. `validClient`; session ≤ `maxSessionLen` runes; `After`/`Before`, when set, canonical UUIDs, ≠ `ID`, and `After != Before` → `ErrInvalid` (stateless; mirrors the proto CEL so core unit tests hold without protovalidate).
2. `mu`; `t := get(ID)` → `ErrNotFound`; `t.ParentID != ""` → `ErrInvalid` (subtask moves are #8).
3. `day := cmd.Day` or `t.Day` when zero.
4. `sib := s.siblings(day, "", t.ID)`: live top-level tasks of `day` except `t`, sorted by (rank, id).
5. Resolve `a := After`, `b := Before` against `sib` (not found in `sib` → `ErrPrecondition`: unknown, deleted, subtask or other day — all depend on stored state, so a concurrent change reads as "stale", not "malformed"). Adjacency: `a` is `sib[i]` and `b` is `sib[i+1]` (or end), or `a` empty and `b` is `sib[0]` (or `sib` empty) → else `ErrPrecondition`. Both empty is therefore valid only on a day with no other top-level task.
6. No-op: `day == t.Day` and `(a, b)` are `t`'s current neighbours in `siblings(day, "", t.ID)` order relative to `t.Rank` → return `Result{t, s.revision}` (no step, no publish), like `CompleteTask` on a done task.
7. `rank, err := domain.RankBetween(aRank, bRank)` (an `ErrInvalidRank` from equal ranks is wrapped as `ErrPrecondition`).
8. `nt := t.MoveTo(day, rank, s.clock.Now())`; `st := change(t.ID, &t, &nt)`; `st.session = cmd.Session`; `st.kind = stepMove`; `s.apply(ctx, cmd.Client, st, true)`.

`siblings` is O(N) filter + sort of one day's tasks; `lastRank`/`nextRank`/`newRank` are untouched.
Coalescing reuses `history.push`, whose key gains the step kind: `step` gets a `kind` field
(`stepUpdate` set by UpdateTask, `stepMove` by MoveTask; zero for others) and `push` merges only when
`top.kind == s.kind` as well as session, task ID and an empty redo stack. So a reused session string
never merges an edit with a move, whatever the client. `UndoMirror.record` mirrors the same key
(conventions: prediction mirrors change together).

### Go — adapter
```go
func (s *Server) MoveTask(ctx context.Context, req *connect.Request[dayplanv1.MoveTaskRequest]) (*connect.Response[dayplanv1.MoveTaskResponse], error)
// toConnectError gains: case errors.Is(err, core.ErrPrecondition): connect.CodeFailedPrecondition
```
`day` is optional on the wire: an unset `day` maps to the zero `domain.Day`. A set `day` goes through a
new `dayFromProtoStrict(d *date.Date) (domain.Day, error)` in `convert.go`, which round-trips the
value and returns `ErrInvalid` for an impossible date (2026-02-30), per the Dates convention. Existing
callers of `dayFromProto` are unchanged (their follow-up stays open).

### TypeScript
```ts
// ui/src/lib/order.ts — pure, no Svelte, unit-tested.
/** The visible rows around a drop point, by ID (the moved task excluded); undefined = list end. */
export interface Drop { above?: string; below?: string }
/** Where a move lands: the target day and the adjacent neighbours in that day's full order. */
export interface MoveTarget { day: PbDate; after?: Task; before?: Task; rank: string }
/** Every top-level task planned for a day, done or not, in the core's order (TaskStore.dayTasks). */
export type DayTasks = (day: PbDate) => readonly Task[];
/**
 * Applies the landing rule (spec "Where the task lands") to a drop in the view of `viewDay`.
 * `order` is the view's full top-level order, hidden rows included (TaskStore.dayOrder); it holds
 * only part of an earlier day, so the neighbours, the no-op check and the rank come from the
 * target day's full order, `dayTasks(target day)`, as the core checks them (round 1, FX-1).
 * Returns null for a no-op, a task with no day, or a drop it can't place.
 */
export function planMove(order: readonly Task[], id: string, drop: Drop, viewDay: PbDate, dayTasks: DayTasks): MoveTarget | null;
/** The drop point one visible row up or down, with the group-boundary step; null at a list end. */
export function keyboardDrop(visible: readonly Task[], id: string, dir: "up" | "down", viewDay: PbDate): Drop | null;

// ui/src/lib/stores/tasks.svelte.ts
type Op = /* existing */ | { kind: "move"; id: string; day: PbDate; rank: string; after?: string; before?: string; session?: string };
class TaskStore {
  /** Top-level tasks of `day` in display order, completed ones included (forDay filters this). */
  dayOrder(day: Date, today?: Date): Task[];
  /** Every loaded top-level task planned for `day`, done or not, in order (planMove's DayTasks). */
  dayTasks(day: PbDate): Task[];
  /** Optimistically moves a task to `target` (from planMove). `session` groups a keyboard run. */
  move(id: string, target: MoveTarget, session?: string): void;
}

// ui/src/lib/dnd.ts — the one drag mechanism (ADR 0007).
export type DragData = { type: "task"; id: string };
export type DropData = { type: "row"; id: string };          // #8 adds a make-child edge, #11 { type: "day"; day }
/** Resolved drop target passed to the monitor; #8 adds edge "child", #11 adds { type: "day"; day }. */
export type DropTarget = { type: "row"; id: string; edge: "top" | "bottom" };
export function draggableTask(o: { id: string; canDrag: () => boolean; ondrag?: (dragging: boolean) => void }): Attachment<HTMLElement>; // ondrag: slice 4
export function taskDropTarget(o: { id: string }): Attachment<HTMLElement>; // closest edge: top | bottom
export function monitorTasks(o: {
  onHover(target: DropTarget | null): void;
  onDrop(source: DragData, target: DropTarget | null): void;
}): () => void;

// ui/src/lib/motion.ts (extracted from TaskList.graceMs)
export function cssMs(name: string, fallback: number): number;  // ms or s token values
export function cssVar(name: string, fallback: string): string;
// ui/src/lib/flip.ts
/**
 * Records row rects (by [data-id]) before a DOM update and animates rows whose order changed.
 * `play(still)` leaves the row with ID `still` where it lands (the just-dropped row, so it doesn't
 * fight the drag preview); every other moved row slides.
 */
export function createFlip(list: () => HTMLElement | undefined): { before(): void; play(still?: string | null): void };
/** Whether the IDs kept from `prev` to `next` change order (rows only coming or going is not a reorder). */
export function reordered(prev: readonly string[], next: readonly string[]): boolean;
```

**Landing rule in `planMove`** (rows grouped by `dayKey(day)`; the *own* group is `viewDay`):
- Drop is in the own group if `above` or `below` is in it (the carried/own boundary counts as own).
  Target day = `viewDay` (adoption when the task is from another day). Neighbours are taken
  **within the own group only**, the moved task excluded: `after` = `above` if `above` is in the own
  group, else the predecessor of `below` within the own group (none if `below` is the first own
  task); `before` = the successor of `after` within the own group (the first own task when `after`
  is none). The group is the target day's **full** order (`dayTasks`), not the view's: a view
  holds only part of an earlier day (its unfinished tasks and those completed on the viewed day),
  while the core checks adjacency against every top-level task of the day. So for a move within a
  carried-over block, `after` stays the visible row dropped below and `before` is the next task in
  that day's full order (possibly one the view doesn't show). So hidden rows stay together and the task sits right after the visible row it was
  dropped below. Table test: carried X1, X2 above own A, B; X1 dropped at the boundary
  (above X2, below A) → day = viewDay, after none, before A.
- Otherwise the drop is inside a foreign block (carried-over, or done-today from another day):
  - a task of the own group → the nearest end of the own group: first if the block sorts before it
    (carried-over), last if after it (later-day tasks done on the viewed day, ADR 0015);
  - a foreign task → keeps its day: between `above`/`below` if they are on its day (same
    successor/predecessor rule), else the nearest end of its own day's group (end if the drop point
    sorts after its group, else start).
- No-op when day and neighbours (in the day's full order) equal the current ones → `null` (no op, no step).
- `rank = rankBetween(after?.rank ?? "", before?.rank ?? "")`.
- **Rank tie** (`after.rank >= before.rank`, possible after cross-client undo): `planMove` returns
  the tied target with an empty rank (settled at slice 4; null means only no-op) and the store sets the quiet notice instead of predicting a wrong place; the core answers a
  tie with FAILED_PRECONDITION (documented in the RPC comment). A known limit until rebalancing
  (ADR 0006); recorded in ADR 0017.

**`keyboardDrop`**: with `i` the task's visible index, Alt+Down: if `visible[i+1]` is in another group
than the task, drop = `{below: visible[i+1]}`, naming only the row crossed into (crossing the
boundary; settled at slice 3, so a lone carried task doesn't adopt the day on Alt+Up); else
`{above: visible[i+1], below: visible[i+2]}`. Alt+Up is symmetric (`{above: visible[i-1]}` at a
boundary). At a list end → null.
(AC-15: Alt+Down on the last carried task → boundary drop → own group, first; Alt+Up on the first own
task under carried rows → boundary → first own → no-op.)

**Keyboard run**: TaskList keeps `run = { id, session }`; Alt+Up/Down on the same task reuses it, any
other key, pointer action or selection change clears it; a new run mints `crypto.randomUUID()`.

## API design

```proto
  // MoveTask places a top-level task in a day's order: right after after_task_id (empty: it
  // becomes first) and right before before_task_id (empty: it becomes last). The two neighbours
  // must be adjacent in the day's current order, ignoring the moved task; both empty is valid only
  // when the day has no other top-level task. A day other than the task's own moves it to that
  // day, keeping its creation and completion times. Placing a task where it already is is a no-op:
  // no undo step, unchanged revision.
  // Errors: INVALID_ARGUMENT for a malformed request (bad UUID or date, a neighbour equal to the
  // task, equal neighbours, or the task to move is a subtask); NOT_FOUND for an unknown or deleted task; FAILED_PRECONDITION when
  // the request no longer fits the stored order: a neighbour unknown, deleted, a subtask or on
  // another day, neighbours not adjacent, or equal neighbour ranks (a tie, which a refresh does
  // not fix until ranks are rebalanced). Otherwise a client seeing
  // FAILED_PRECONDITION should refresh its view and retry.
  rpc MoveTask(MoveTaskRequest) returns (MoveTaskResponse) {
    option (google.api.http) = {
      post: "/v1/tasks/{task_id}:move"
      body: "*"
    };
  }

// MoveTaskRequest places a task in a day's order.
message MoveTaskRequest {
  option (buf.validate.message).cel = {
    id: "move_task.neighbour_not_self"
    message: "after_task_id and before_task_id must differ from task_id"
    expression: "this.after_task_id != this.task_id && this.before_task_id != this.task_id"
  };
  option (buf.validate.message).cel = {
    id: "move_task.neighbours_distinct"
    message: "after_task_id and before_task_id must differ"
    expression: "this.after_task_id == '' || this.after_task_id != this.before_task_id"
  };
  // Client issuing the command; scopes its undo history.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task to move (UUID). A subtask is INVALID_ARGUMENT.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // Target day; unset means the task's current day. An impossible date is INVALID_ARGUMENT.
  google.type.Date day = 3 [(buf.validate.field).cel = {
    id: "move_task.day.valid"
    message: "day must have year 1..9999, month 1..12 and day 1..31"
    expression: "this.year >= 1 && this.year <= 9999 && this.month >= 1 && this.month <= 12 && this.day >= 1 && this.day <= 31"
  }];
  // Optional task (UUID) that will come right before the moved task; empty means first.
  string after_task_id = 4 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
  // Optional task (UUID) that will come right after the moved task; empty means last.
  string before_task_id = 5 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
  // Optional move session: consecutive moves of the same task by the same client with the same
  // session form one undo step (a keyboard run). Moves never merge with edits, even if the same
  // string was used as an edit_session. At most 64 characters.
  string move_session = 6 [(buf.validate.field).string.max_len = 64];
}

// MoveTaskResponse is the outcome of MoveTask.
message MoveTaskResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the task was already there (no undo step).
  uint64 revision = 2;
}
```

| RPC | HTTP | Errors | Auth |
|-----|------|--------|------|
| `MoveTask` | `POST /v1/tasks/{task_id}:move`, body `*` | INVALID_ARGUMENT (malformed: UUID, date, self/equal neighbours; task to move is a subtask), NOT_FOUND (the task), FAILED_PRECONDITION (neighbour missing/deleted/subtask/other day, not adjacent, equal ranks) | local app, none (as all RPCs) |

Compatibility: additive (new RPC, messages, one new error code in use) → `buf breaking` clean. The
proto above (with the CEL rules) was checked on a scratch copy of `api/`: `buf build`, `buf lint`
(STANDARD + COMMENTS), `buf format` and `buf breaking` pass.
`after_task_id` keeps AddTask's meaning (the task placed right after it). Code split rule:
INVALID_ARGUMENT only for failures independent of stored state; FAILED_PRECONDITION for neighbour
checks against stored state (AddTask's NOT_FOUND for an unknown `after_task_id` predates this rule
and is left as is). `day` carries the Dates convention's CEL rule and a strict round-trip, as a new
date input.

## Data model & migrations
None. `tasks.day` and `tasks.rank` exist; the `(day, parent_id, rank)` index serves the order. A move
rewrites one row (ADR 0006).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|-----------|--------|------------------------|---------------|
| Rank between neighbours | reuse | `domain.RankBetween`, `ui/src/lib/rank.ts` | Exactly fits; TS prediction equals core rank |
| Write path, undo/redo, publish | reuse | `Service.apply`, `change`, `history.push` | One-task step; adopted day restored by `before` |
| Undo coalescing of a keyboard run | extend | `step.session` + new `step.kind` in `history.push`; `UndoMirror.record` mirrors | Same rule as notes `edit_session`; kind in the key so edits and moves never merge |
| Error mapping | extend | `toConnectError` + new `ErrPrecondition` | First FAILED_PRECONDITION; precise code per conventions |
| Day sibling order in core | new (small) | `Service.siblings` | `nextRank`/`lastRank` give ranks, not tasks, and don't exclude; AddTask unchanged |
| Full day order in UI | extend | `TaskStore.dayOrder` (`forDay` = `dayOrder` filtered) | Hidden rows must be neighbours; one sort, not two |
| Another day's full order | extend | `TaskStore.dayTasks` (same `compareTasks` sort as `dayOrder`), passed to `planMove` as `DayTasks`; days before the loaded range that a carried task comes from are loaded once (`#coverEarlierDays`) | The view holds only part of an earlier day; the core checks neighbours against all of it (round 1, FX-1) |
| Landing rule | new | `ui/src/lib/order.ts` | UI policy, pure and table-tested; not mirrored in Go (core receives explicit neighbours) |
| Optimistic op, rollback + notice | extend | `TaskStore` `Op`/`#predict`/`#call` | Canonical path; rollback/notice free |
| Drag mechanism | new | `ui/src/lib/dnd.ts` over pdnd + hitbox | ADR 0007; attachments match `{@attach}` used in TaskRow/TaskList |
| CSS token → ms | **extract** | `ui/src/lib/motion.ts` `cssMs`; migrate `TaskList.graceMs` | Second use (FLIP duration) |
| FLIP | new | `ui/src/lib/flip.ts` | Svelte `animate:` can't sit on the `<TaskRow>` component inside the `{#each}`; must also run for remote/undo reorders |
| Text-field guard | reuse | `isTextField` (`keys.ts`) | Alt+Arrow and drag start ignore text fields |
| Selection across reorder | reuse | `selectedId` by ID | Stays selected for free |
| Carried-over glyph | new (tiny) | `TaskRow` quiet glyph | Listed in `docs/design.md`; needed to observe adoption (AC-15) |

## Architecture compliance
| Rule | How it's honoured |
|------|-------------------|
| domain imports nothing | `MoveTo` uses `time` + domain only |
| core declares its needs, no api/adapter imports | `MoveTask`, `ErrPrecondition` are core types |
| adapter → `core.Planner` only; one error map | Handler + `toConnectError` case |
| plain types across boundaries | proto ↔ `core.MoveTask` in adapter; TS uses generated types |
| single write path `apply` | step built, `apply(..., true)` |
| UI reaches core only via generated client | `client.moveTask` in `#call` |
| Intent RPC, `client_id`, protovalidate, docs on everything | See API design; `buf lint` COMMENTS |
| Tokens only, transform/opacity only, reduced motion | FLIP reads `--motion`/`--ease` (0 ms under reduced motion → skip) |
| No new interface without a seam | none added; `dnd.ts`/`order.ts` are modules, not interfaces |

## AC → component map
| AC | Components | Test level |
|----|------------|------------|
| 1, 2 | proto, adapter, `Service.MoveTask`, `siblings` | core unit + acceptance |
| 3 | one-task step, `apply` | acceptance (A, C `proto.Equal`, revision ↑) |
| 4 | `Task.MoveTo`, day param | domain unit + acceptance |
| 5 | `planMove` (own task into foreign block → first own) + API with `after` empty | order.ts unit + acceptance (API with resulting neighbours) |
| 6 | `planMove` keeps foreign day; API same-day move | order.ts unit + acceptance |
| 7 | siblings include done; `dayOrder` includes done | acceptance + e2e |
| 8 | undo/redo via step | acceptance |
| 9 | no-op early return | core unit + acceptance (revision, undo finds nothing) |
| 10 | protovalidate CEL, `dayFromProtoStrict`, `ErrInvalid`/`ErrNotFound`/`ErrPrecondition`, `toConnectError` | acceptance (codes per case incl. impossible date and stale/deleted neighbour; snapshot unchanged) |
| 11 | `publish` | acceptance (`watch`, one upserted) |
| 12, 13 | `dnd.ts`, TaskRow/TaskList, `store.move` | e2e (`reorder.spec.ts`, mouse drag in WebKit; cancel = release outside list; Esc where emulation allows) |
| 14, 15 | TaskList keydown, `keyboardDrop`, carried glyph | e2e (`reorder-keyboard.spec.ts`) + order.ts unit |
| 16 | run session, `UndoMirror`, `history.push` | store test + core unit + e2e |
| 17 | `Op` move, `#predict`, rollback | store test (fake transport) + e2e `failNextWrites` |
| 18 | `dayOrder` + `planMove` hidden-rows rule | order.ts unit + store test + e2e (`/` filter) |
| 19 | `flip.ts`, `motion.ts` | e2e: `getAnimations()` after a move; none with `emulateMedia({reducedMotion:"reduce"})` |
| 20 | `monitorTasks` O(1) hover; `planMove` O(n) | vitest budget test (planMove over 1000 rows); e2e perf spec on 200 rows sampling rAF gaps during `mouse.move` (spec opts out of the fake clock); Go `BenchmarkMoveTaskRPC` |

## Security considerations
No new trust boundary. All inputs validated twice (protovalidate + core: canonical UUIDs, session
length in runes). The move only touches the caller's local data. New npm dependency
(pdnd 4.0.0 + hitbox 3.0.0, published 2026-09-24, > 7 days; small, no network code) pinned exactly.

## Alternatives considered
### Server resolves the landing rule (anchor + side, AddTask style) — rejected
The carry/hidden-row/boundary rules depend on the *view* (viewed day, filter, show-completed);
putting them in the core couples the core to one UI. Explicit neighbours keep the core generic for
#8/#11 and future consumers, and keep prediction exact.
### Raw rank in the request — rejected
Lets a client corrupt order (ties, invalid ranks) and makes stale views undetectable. Neighbours
give FAILED_PRECONDITION on staleness.
### Svelte `animate:flip` — rejected
Needs the animated element directly inside the keyed `{#each}` (it's a component plus an optional
new-task line) and runs on rAF, which the e2e fake clock freezes; WAAPI is transform-only and testable.
### Mirror the landing rule in Go — rejected
No server consumer needs it; ADR-style "prediction mirror" only applies to rules the core owns.

## Risks & open points
- **WebKit drag emulation in Playwright** (AC-12/13) is unverified: the first UI slice includes a spike.
  Fallback: dispatch native drag events with a shared `DataTransfer`. Esc-cancel may only be testable
  as "release outside the list"; Esc is then covered by pdnd's native behaviour plus a unit check.
- **Wails webview + native HTML5 DnD**: the window drag strip uses `--wails-draggable`; verify in the
  real app launch that row drags don't start a window drag (memory: verify the real app launch).
- **API generality**: `MoveTask` accepts any target day, not only adoption. It is the intent #11 needs
  ("move to another day at a position"); the UI only uses adoption now.
- **AC-20 measurement** in WebKit is in-page rAF sampling (no CDP); it may be noisy on CI. Budget:
  no frame gap > 32 ms attributable to our handlers over a 60-step drag (one dropped frame tolerated);
  if noisy on CI, it runs locally via `make test-e2e` and is tagged.
- **Carried-over glyph** is a small visible addition (design.md lists it); called out at the gate.

## Proposed ADRs
- **New ADR 0017 "Explicit-neighbour moves; the UI interprets drops"** (re-check the highest number
  before writing). The core owns placement invariants: live top-level neighbours adjacent on the
  target day, the rank, a one-row rewrite, and precondition errors for stale or tied neighbours. A UI
  owns the view-dependent reading of a drop (visible rows, filters, carry-over and completed grouping)
  and sends explicit neighbours. #8 and #11 follow this. `AddTask`'s `after_task_id` anchor rule stays
  in the core as the earlier pattern; it converges if a later feature reworks AddTask. It also records
  rank ties as a known limit until rebalancing (ADR 0006).
- **Amend ADR 0013**: consecutive updates (edit session) *and moves (move session)* of the same task
  by the same client coalesce; the coalescing key includes the command kind.
- Amend ADR 0007's wording: "wrapped in Svelte actions" → "wrapped in Svelte 5 attachments
(`{@attach}`), the codebase's form", plus one line on typed drag/drop data extended by #8/#11.

## Critique log
- API review (5 findings) and architecture review (8 findings) applied: date CEL + strict round-trip (API-1/ARCH-1), state-dependent vs stateless error codes (API-2), CEL self/equal-neighbour rules (API-3), RPC doc for empty neighbours (API-4), step kind in the coalescing key (API-5), diagram/contract agreement (ARCH-2), own-group neighbour rule (ARCH-3), ADR 0013 amendment (ARCH-4), new ADR 0017 for UI-owned drop interpretation (ARCH-5), typed `DropTarget` (ARCH-6), nearest-end rule for foreign blocks below (ARCH-7), rank-tie handling (ARCH-8).
- Deliberately not done: the strict date round-trip covers only the new `MoveTaskRequest.day`; `AddTaskRequest.day` keeps the existing open follow-up, to keep this feature's scope.
