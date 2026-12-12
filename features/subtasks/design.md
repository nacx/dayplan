# Design: Subtasks
Spec: ./spec.md · Exemplar feature: drag-reorder (c7a42d4, `.factory/features/drag-reorder/design.md`);
command shape from priority-phase (`SetPriority`), multi-task response shape from dependencies (#27).

## Overview
Subtasks already exist in the data model (`tasks.parent_id`, `Task.parent_id = 2`, rank scoped to
(day, parent)), but no command sets a parent, `MoveTask` rejects subtasks, and the UI filters them
out. This feature:
- adds intent RPCs `NestTask`, `UnnestTask` and `SetCollapsed`, plus `parent_task_id` on `AddTask`
  and `MoveTask`. Every structural rule (one level, done parent, the same day) is enforced in the
  core. The UI interprets keys and drops (ADR 0017) and sends explicit neighbours and parents;
- adds **one core helper, `Service.tree`**, that turns a change of a top-level task into a multi-task
  step: day moves carry the children, complete cascades, reopen of a subtask reopens its parent, and
  delete removes the subtree. `apply` (the single write path) calls it for every recorded command,
  so no command, including scheduling's (#9) future ones, can forget it;
- adds **`checkTree`** to `apply`, modelled on #27's `checkCycles`: the result of every command, undo
  and redo must satisfy the tree invariants, or it is `ErrPrecondition` and nothing changes (a
  per-client undo can otherwise break them after another client's change);
- stores two new task columns: `collapsed`, a view preference that is not undoable, and
  `completed_with_parent`, which marks children that a parent's completion closed (AC-15);
- adds a `repeated Task upserted` field to the responses of commands that can now change more than
  one task, so the optimistic UI reconciles the whole set. `core.Result` carries the applied
  `ChangeEvent` for this (no second copy of the changed tasks; after #27 it brings their relations);
- renders the tree in the UI from a pure `tree.ts` projection (rows with depth). A pure `subtasks.ts`
  mirrors the core's cascades for prediction. Tab/Shift+Tab/`c`, the drag edge `child` and a
  `nudge` animation complete the UI side.

## Diagrams

Architecture / placement. Legend: **new** = solid accent, **changed** = dashed accent, existing = grey.
Arrows are **dependencies** (A → B: A imports or calls B); the dotted arrow is "implements".
```mermaid
flowchart LR
  classDef new fill:#dbeafe,stroke:#2563eb,stroke-width:2px
  classDef changed fill:#fff,stroke:#2563eb,stroke-dasharray:4 3
  classDef existing fill:#f3f4f6,stroke:#9ca3af
  subgraph UI["ui/"]
    TL["TaskList.svelte<br/>keys Tab/Shift+Tab/c, nudge"]:::changed
    TR["TaskRow.svelte<br/>depth, count, chevron"]:::changed
    TREE["lib/tree.ts<br/>rows, progress"]:::new
    SUB["lib/subtasks.ts<br/>cascade mirror"]:::new
    ORD["lib/order.ts<br/>parent-scoped"]:::changed
    DND["lib/dnd.ts<br/>edge child"]:::changed
    STORE["stores/tasks.svelte.ts<br/>nest/unnest/setCollapsed"]:::changed
  end
  subgraph API["api/ (contract)"]
    PROTO["planner.proto<br/>NestTask, UnnestTask, SetCollapsed"]:::changed
  end
  subgraph ADP["internal/adapter/connectapi"]
    SRV["server.go / convert.go"]:::changed
  end
  subgraph CORE["internal/core"]
    PL["Planner + Service<br/>Nest/Unnest/SetCollapsed"]:::changed
    TREEGO["tree.go<br/>Service.tree cascades"]:::new
    UNDO["undo.go<br/>merge unions maps"]:::changed
  end
  subgraph DOM["internal/domain"]
    TASK["task.go<br/>Collapsed, CompletedWithParent"]:::changed
  end
  subgraph ST["internal/store/sqlite"]
    SQL["store.go + 0003_subtasks.sql"]:::changed
  end
  TL --> TREE
  TL --> ORD
  TL --> DND
  TL --> TR
  TL --> STORE
  STORE --> SUB
  STORE -->|generated Connect client| PROTO
  SRV --> PROTO
  SRV -->|core.Planner| PL
  PL --> TREEGO
  PL --> UNDO
  TREEGO --> TASK
  SQL -.->|implements core.Store| PL
  SQL --> TASK
```

Interfaces and implementations (only what changes).
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +AddTask(ctx, AddTask) Result
    +MoveTask(ctx, MoveTask) Result
    +NestTask(ctx, NestTask) Result
    +UnnestTask(ctx, UnnestTask) Result
    +SetCollapsed(ctx, SetCollapsed) Result
    +CompleteTask / UncompleteTask / StartTask / StopTask / DeleteTask
  }
  class Service {
    -apply(ctx, client, step, record) ChangeEvent
    -tree(st step, now) step
    -checkTree(st step) error
    -checkParent(id, parent) Task
    -children(id) []Task
  }
  class Result {
    +Task Task
    +Revision uint64
    +Change ChangeEvent
  }
  class domainTask {
    +NestUnder(parent, rank, at) Task
    +Unnest(rank, at) Task
  }
  Service --> domainTask
  class Store {
    <<interface>>
    +Load(ctx) []Task
    +Apply(ctx, Mutation) error
  }
  class sqliteStore
  class memStore
  class Server
  Service ..|> Planner
  sqliteStore ..|> Store
  memStore ..|> Store
  Service --> Store
  Server --> Planner
  Planner --> Result
```

Interaction: Tab on a selected row nests it (AC-25, AC-1), with the rejected path (AC-3/AC-5/AC-26).
```mermaid
sequenceDiagram
  participant U as User
  participant TL as TaskList
  participant S as TaskStore
  participant A as connectapi.Server
  participant C as core.Service
  participant DB as sqlite.Store
  U->>TL: Tab on B
  TL->>TL: nestTarget(rows, B) (previous visible top-level, open, B childless)
  alt no valid target
    TL->>TL: nudge(B) (shake, no op)
  else target A
    TL->>S: nest(B, A)
    S->>S: #intent: predict B.parentId=A, rank after A's last child, A.collapsed=false
    S->>A: NestTask{client_id, task_id:B, parent_task_id:A}
    A->>C: NestTask(ctx, core.NestTask)
    C->>C: get, checks (self, subtask parent, B has children, A done)
    alt invalid
      C-->>A: ErrPrecondition
      A-->>S: FAILED_PRECONDITION
      S->>S: drop op, rollback, notice
    else valid
      C->>C: apply: tree(step) (day follows A), checkTree
      C->>DB: Store.Apply(Mutation)
      C->>C: memory, history.push, publish
      C-->>A: Result{Task B, Change{Upserted [A, B]}, Revision}
      A-->>S: NestTaskResponse{task, upserted, revision}
      S->>S: confirmed, settle when the event's revision arrives
    end
  end
```

Interaction: completing a parent cascades, and reopening it reopens what the cascade closed (AC-14/15).
```mermaid
sequenceDiagram
  participant S as TaskStore
  participant C as core.Service
  participant DB as sqlite.Store
  S->>S: predict via subtasks.complete(P, children)
  S->>C: CompleteTask{P}
  C->>C: CompleteTask builds change(P), then apply runs tree(step)
  Note over C: open children: Complete, CompletedWithParent=true<br/>done children: CompletedWithParent=false
  C->>C: checkTree(step)
  C->>DB: Store.Apply(one tx: P, S2, S3, S1 flag)
  C-->>S: Result{P, Change, rev}
  S->>C: UncompleteTask{P}
  C->>C: apply runs tree: children with CompletedWithParent reopen, flag cleared
  C->>DB: Store.Apply(one tx)
```

Data model (changed table).
```mermaid
erDiagram
  tasks ||--o{ tasks : "parent_id (one level)"
  tasks {
    text id PK
    text parent_id FK "null for top-level"
    text day "a subtask's equals its parent's"
    text rank "within (day, parent_id)"
    integer collapsed "NEW, 0/1, default 0"
    integer completed_with_parent "NEW, 0/1, default 0"
  }
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `planner.proto` | Contract | changed | `NestTask`, `UnnestTask`, `SetCollapsed` RPCs; `parent_task_id` on Add/Move; `Task.collapsed`, `Task.completed_with_parent`; `upserted` on multi-task responses; MoveTask docs |
| `domain/task.go` | Domain | changed | `Collapsed`, `CompletedWithParent` fields; `NestUnder(parent, rank, at)`, `Unnest(rank, at)`; `Complete`/`Reopen` clear `CompletedWithParent` |
| `core/core.go` | Core | changed | Command structs `NestTask`, `UnnestTask`, `SetCollapsed`; `Parent` on `AddTask`, `*domain.ID` `Parent` on `MoveTask`; `Result.Change ChangeEvent`; three Planner methods |
| `core/tree.go` | Core | **new** | `Service.children`, `Service.tree(step, now)` (the cascade rules), `Service.checkTree(step)` (invariants of a step's result, for commands, undo and redo), `Service.checkParent` (structural checks shared by Add/Move/Nest) |
| `core/planner.go` | Core | changed | AddTask/MoveTask take a parent; NestTask/UnnestTask/SetCollapsed; `apply` runs `tree` (recorded commands) and `checkTree` (always); `newRank` gets a parent; MoveTask's no-op check also compares the parent; Undo/Redo keep the current `Collapsed` (`keepView`) |
| `core/undo.go` | Core | changed | `push` merge unions `before`/`after` maps (multi-task runs); nest/unnest use the existing `stepOther` (never coalesces) |
| `store/sqlite` | Store | changed | migration `0003_subtasks.sql`; `taskColumns`, `scanTask`, args, upsert `SET` |
| `connectapi` | Adapter | changed | three handlers; `parent_task_id` mapping; `upserted` from `Result.Change` via the existing `tasksToProto` (after #27: `tasksToProto(ev.Upserted, ev.Relations)`) |
| `lib/tree.ts` | UI | **new** | Pure projection: `rows(top, childrenOf, opts) → Row[]` (depth, context, hidden-by-collapse/filter/done), `progress(children) → {done,total}`, `nestTarget`, `unnestTarget` |
| `lib/subtasks.ts` | UI | **new** | Prediction mirror of `Service.tree`: `cascade(op, task, children, parent)` → affected tasks |
| `lib/order.ts` | UI | changed | `planMove`/`keyboardDrop` scoped to a sibling list (`parent`), parent blocks move as one |
| `lib/dnd.ts` | UI | changed | `DropTarget.edge` adds `"child"`; a top-level row's right part (past the indent threshold) is the make-child zone; `canDrop` rules |
| `stores/tasks.svelte.ts` | UI | changed | `childrenOf`, `rows(...)`; ops `nest`, `unnest`, `setCollapsed`, `add(..., parent)`, `move` with parent; multi-task `Step`; confirmed from `upserted` |
| `TaskList.svelte` | UI | changed | Rows from `store.rows`; Tab/Shift+Tab/`c`; nudge; draft-line parent; drops with `child`. Header open/doing counts stay top-level (like the dock badge) |
| `lib/flip.ts` | UI | changed | `reordered` also fires when a row's depth changes (indent keeps the order) |
| `UndoMirror` (in the store) | UI | changed | Multi-task steps; `#merges` twin of the union merge in `history.push` |
| `test/acceptance/harness/helpers.go` | Test | changed | Generic `Nest`, `Unnest`, `AddSub`, `SetCollapsed` appended at the end |
| `test/e2e/fixtures.ts` | Test | changed | `rpc`/`seedTask` moved here from `links.spec.ts` (second user), plus `seedSubtask` |
| `TaskRow.svelte` | UI | changed | `depth`, `progress`, `collapsed`, `context`, `nudge` props; chevron button; title editor Tab/Shift+Tab callbacks |
| `docs/adr/0019-subtasks.md` | docs | **new** | The rules below (number to be re-checked before writing) |

## Interfaces & contracts

### Domain (`internal/domain/task.go`)
```go
type Task struct {
	// ... existing fields ...
	// Collapsed hides the task's subtasks in views. A view preference: commands never change
	// it except SetCollapsed and NestTask (which expands the new parent); undo and redo keep it.
	Collapsed bool
	// CompletedWithParent is set on a subtask that its parent's completion completed, so
	// reopening the parent reopens exactly those. Any other phase change clears it.
	CompletedWithParent bool
}

// NestUnder returns t as a subtask of parent at rank: parent's day, CompletedWithParent cleared.
func (t Task) NestUnder(parent Task, rank string, at time.Time) Task
// Unnest returns t as a top-level task at rank, keeping its day, CompletedWithParent cleared.
func (t Task) Unnest(rank string, at time.Time) Task
```
`Complete`, `Start`, `Reopen` (existing) clear `CompletedWithParent`; the cascade sets it after calling `Complete`.
`MoveTo(day, rank, at)` is unchanged (children keep their rank, take the new day).

### Core (`internal/core/core.go`)
```go
type AddTask struct { /* existing */ Parent domain.ID } // empty: top-level
// Parent: nil keeps the task's current parent (neighbours are its current siblings); a pointer
// to "" moves it to the top level; a pointer to an ID places it under that parent.
type MoveTask struct { /* existing */ Parent *domain.ID }
type NestTask struct { Client ClientID; ID, Parent domain.ID }
type UnnestTask struct { Client ClientID; ID domain.ID }
type SetCollapsed struct { Client ClientID; ID domain.ID; Collapsed bool }

type Result struct {
	Task     domain.Task
	Revision uint64
	// Change is the event the command applied (Upserted = Task plus every subtask or parent the
	// command changed; after #27 also their Relations). Zero on a no-op. Reuses ChangeEvent so the
	// changed tasks are never copied into a second shape.
	Change ChangeEvent
}

// Planner gains:
NestTask(ctx context.Context, cmd NestTask) (Result, error)
UnnestTask(ctx context.Context, cmd UnnestTask) (Result, error)
SetCollapsed(ctx context.Context, cmd SetCollapsed) (Result, error)
```
`DeleteTask` keeps `(ChangeEvent, error)`; its event's `Removed` now lists the whole subtree.

### Core rules (`internal/core/tree.go`)
```go
// children returns the live subtasks of parent p in (rank, id) order: a thin wrapper over the
// existing siblings(p.Day, p.ID, ""), so a child on another day (an invariant break) is never
// silently counted. Must be called with mu held.
func (s *Service) children(p domain.Task) []domain.Task

// checkParent returns the parent task for placing task id (zero ID for a new task) under parent:
// ErrInvalid if parent == id; ErrPrecondition if parent is unknown/deleted, is itself a subtask,
// is done, or id has children. Must be called with mu held.
func (s *Service) checkParent(id, parent domain.ID) (domain.Task, error)

// tree widens a step whose before/after describe the command's direct change so the tree
// invariants hold, adding every affected task to before/after:
//  - a top-level task whose Day changed: each child gets the same Day (rank kept);
//  - a top-level task that became done: open children → Complete(now) + CompletedWithParent,
//    done children → CompletedWithParent=false;
//  - a top-level task that stopped being done: children with CompletedWithParent → Reopen(now);
//  - a top-level task that was removed: every child removed;
//  - a subtask that stopped being done whose parent is done: the parent → Reopen(now).
// It is pure over s.tasks (mu held) and idempotent. apply calls it when record is set (every
// command), so commands only describe their direct change; Undo/Redo apply recorded steps as is.
func (s *Service) tree(st step, now time.Time) step

// checkTree reports ErrPrecondition when the state after st would break a tree invariant, for
// every task in st.after and the parent of each: a subtask's parent is live, top-level and on
// the same day; a subtask has no children; a done parent has no open children; a removed parent
// leaves no live children. apply calls it for commands, undo and redo alike (like #27's
// checkCycles), before Store.Apply; a failed undo keeps its step. Must be called with mu held.
func (s *Service) checkTree(st step) error
```
`apply` becomes: `if record { st = s.tree(st, now) }` → `checkTree(st)` (and #27's `checkCycles`) →
`Store.Apply` → memory → history → publish. Undo of a step whose world changed meanwhile (another
client nested a task under the moved parent, completed the target parent, deleted it…) is then
rejected instead of breaking the tree.
Command rules (each failure changes nothing and records nothing):

| Command | Checks (in order) | Effect (one step) |
|---|---|---|
| `NestTask` | `validClient`; `canonicalUUID(ID, Parent)` → ErrInvalid; ID == Parent → ErrInvalid; `get(ID)` → ErrNotFound; task already a subtask → ErrPrecondition; `checkParent` (unknown/deleted parent → ErrPrecondition, per the code split) | task `NestUnder(parent, RankBetween(lastRank(parent.Day, parent.ID), ""))`; parent `Collapsed=false` if it was set; `stepOther` |
| `UnnestTask` | `validClient`, uuid; `get` → NotFound; top-level → ErrPrecondition | task `Unnest(RankBetween(parent.Rank, nextRank(day, "", parent.Rank)))` (a done subtask of an open parent stays done) |
| `AddTask` + `Parent` | existing checks; `Parent` set: ID == Parent or After == Parent → ErrInvalid; `checkParent("", Parent)`; `Day` set and ≠ parent's day → ErrPrecondition; `After` set and not a child of Parent → ErrPrecondition. `Parent` empty and `After` is a subtask → ErrPrecondition | new task day = parent's; rank after `After`, or last child (`newRank(day, parent, after)`) |
| `MoveTask` + `Parent` | existing stateless checks plus After/Before == *Parent → ErrInvalid; drop the "is a subtask" rejection; target parent `p` = `*Parent` if set, else `old.ParentID`; `p != ""` → `checkParent(ID, p)` and target day = parent's day (`Day` set and different → ErrPrecondition); neighbours checked against `siblings(day, p, ID)`. **No-op** only when `p == old.ParentID && day == old.Day` and the task already sits there | `MoveTo` (+ parent `p`, `CompletedWithParent` cleared when it changes); a day change carries children (via `tree`) |
| `SetCollapsed` | `validClient`, uuid, `get`; allowed on any task (a childless task stores it with no visible effect) | same value → no-op (current revision, zero Change); else `apply(..., record=false)`: persisted and published, **no undo step**, history untouched and **not sealed**, so it doesn't end a move or edit-session run |
| Complete/Uncomplete/Start/Stop/Delete | unchanged (each still builds `change(id, …)`) | `apply` widens the step via `tree` |

Undo and redo keep the view state: `Undo`/`Redo` copy the **current** `Collapsed` of each task still in
memory onto the step's states before `apply` (`keepView(st)`), so AC-20 holds even when the step
restores an old snapshot of the parent.

`history.push` merging becomes a union: `top.after[id] = s.after[id]` for each id in `s`, and
`top.before[id]` is set only when `top` had no entry for id (the oldest before wins). Coalescing
keys stay the same (ADR 0013): a run of Alt+arrow moves of a parent that crosses a day boundary
merges correctly. Nest and unnest use the existing `stepOther`, which never coalesces.

### UI (TypeScript)
```ts
// lib/tree.ts
export type Row = { task: Task; depth: 0 | 1; context: boolean };
export type RowOpts = { showCompleted: boolean; keep: ReadonlySet<string>; query: string };
/** The visible rows of a day in display order: each top-level task followed by its visible
 * subtasks (unless collapsed). With a query, a parent that doesn't match but has a matching
 * subtask is a context row (dimmed); a matching parent shows all its visible subtasks. */
export function rows(top: Task[], childrenOf: (id: string) => Task[], o: RowOpts): Row[];
/** done/total over all direct subtasks (hidden ones included); null when there are none. */
export function progress(children: Task[]): { done: number; total: number } | null;
/** The parent Tab would nest `id` under: the previous depth-0 row; null when there's none,
 * it's done, `id` is a subtask, or `id` has subtasks (→ nudge). */
export function nestTarget(rows: Row[], id: string, hasChildren: (id: string) => boolean): string | null;

// lib/subtasks.ts: the prediction mirror of core Service.tree (cross-checked tests).
export function cascade(before: Task | undefined, after: Task | undefined,
  childrenOf: (id: string) => Task[], get: (id: string) => Task | undefined, now: Timestamp): Task[];

// lib/order.ts: the existing functions take the sibling scope.
export type Drop = { above?: string; below?: string; parent?: string /* "" = top level */ };
export type MoveTarget = { day: PbDate; after?: string; before?: string; rank: string; parent: string };
export function planMove(order: Task[], id: string, drop: Drop, viewDay: PbDate, dayTasks: DayTasks,
  childrenOf: (id: string) => Task[]): MoveTarget | null;
export function keyboardDrop(visible: Row[], id: string, dir: -1 | 1, viewDay: PbDate): Drop | null;
// keyboardDrop on a subtask only crosses its siblings (null at the edges: no-op, AC-29); on a
// top-level task it steps over whole blocks (a parent and its rows count as one).

// lib/dnd.ts
export type DropTarget = { type: "row"; id: string; edge: "top" | "bottom" | "child" };
// taskDropTarget({ id, depth, accepts }) : "child" only on depth-0 rows when accepts(source)
// (source has no children, target not done, source ≠ target); edges of depth-1 rows mean gaps
// between siblings of that parent. A parent being dragged is never offered depth-1 edges.

// stores/tasks.svelte.ts: new public API
childrenOf(id: string): Task[];
rows(day: PbDate, keep: ReadonlySet<string>, today: PbDate, query: string): Row[];
add(title: string, day: PbDate, after?: string, parent?: string): string;
nest(id: string, parent: string): void;
unnest(id: string): void;
setCollapsed(id: string, collapsed: boolean): void; // optimistic; never enters UndoMirror
// Op gains: nest, unnest, setCollapsed; add/move carry parent.
// Step becomes { kind, ids, before: Map<string, Task|undefined>, after: Map<...>, session? }:
// multi-task, built from #predict's affected set (subtasks.cascade); confirmed from `upserted`.
```
`dayOrder`/`dayTasks` keep returning top-level order (unchanged callers). `forDay` is replaced in
TaskList by `rows`. TaskRow gets props `depth`, `progress`, `collapsed`, `context`, `nudging`,
`oncollapse()`, `onindent()`, `onoutdent()`; its focus effect also reads `task.parentId`.
The chevron is `button` `aria-label="Subtasks"` with `aria-expanded`; the count is `aria-label="N of M
subtasks done"`. Neither collides with existing locators ("Notes", "Done", "Delete").

## API design
Additions to `api/dayplan/v1/planner.proto` (comments abbreviated here; the real file documents
every element, wraps at 100 columns, and carries no ADR numbers):

```proto
// NestTask makes a top-level task the last subtask of another top-level task. The task takes
// its parent's day; a collapsed parent is expanded. Errors: INVALID_ARGUMENT (malformed ids,
// task_id == parent_task_id); NOT_FOUND (task_id unknown or deleted); FAILED_PRECONDITION (the
// task is a subtask or has subtasks; the parent is unknown, deleted, a subtask or done).
rpc NestTask(NestTaskRequest) returns (NestTaskResponse) {
  option (google.api.http) = {post: "/v1/tasks/{task_id}:nest" body: "*"};
}
// UnnestTask makes a subtask top-level, directly after its former parent, on the same day.
// Errors: INVALID_ARGUMENT; NOT_FOUND; FAILED_PRECONDITION (the task is top-level).
rpc UnnestTask(UnnestTaskRequest) returns (UnnestTaskResponse) {
  option (google.api.http) = {post: "/v1/tasks/{task_id}:unnest" body: "*"};
}
// SetCollapsed shows or hides a task's subtasks in views. It is a view preference: it is
// stored and streamed but records no undo step, undo never changes it, and it does not end a
// move or edit session run. It is allowed on any task and only affects views of its subtasks.
// Setting the current value is a no-op. Errors: INVALID_ARGUMENT; NOT_FOUND.
rpc SetCollapsed(SetCollapsedRequest) returns (SetCollapsedResponse) {
  option (google.api.http) = {post: "/v1/tasks/{task_id}:setCollapsed" body: "*"};
}

message NestTaskRequest {
  option (buf.validate.message).cel = {
    id: "nest_task.parent_not_self"
    message: "parent_task_id must differ from task_id"
    expression: "this.parent_task_id != this.task_id"
  };
  string client_id = 1 [(buf.validate.field).string = {min_len: 1 max_len: 64}];
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  string parent_task_id = 3 [(buf.validate.field).string.uuid = true];
}
message NestTaskResponse {
  Task task = 1;               // the nested task
  uint64 revision = 2;
  // upserted is the nested task and, when it was collapsed, the parent, in their new state,
  // with their link state. Tasks whose blocked state changed as a consequence arrive through
  // WatchChanges.
  repeated Task upserted = 3;
}
message UnnestTaskRequest {
  string client_id = 1 [(buf.validate.field).string = {min_len: 1 max_len: 64}];
  string task_id = 2 [(buf.validate.field).string.uuid = true];
}
message UnnestTaskResponse { Task task = 1; uint64 revision = 2; repeated Task upserted = 3; }
message SetCollapsedRequest {
  string client_id = 1 [(buf.validate.field).string = {min_len: 1 max_len: 64}];
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // optional + required: an omitted value is INVALID_ARGUMENT, never a silent expand.
  optional bool collapsed = 3 [(buf.validate.field).required = true];
}
message SetCollapsedResponse { Task task = 1; uint64 revision = 2; }

// Task (existing): 14 and 15 are taken by dependencies (#27: links, blocked).
bool collapsed = 16;              // output only
bool completed_with_parent = 17;  // output only

// AddTaskRequest (existing; next free 6)
// parent_task_id creates the task as a subtask: on the parent's day (day must be unset or equal),
// after after_task_id (which must then be a subtask of it) or as its last subtask.
string parent_task_id = 6 [(buf.validate.field).string.uuid = true,
                           (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE];

// AddTaskRequest message rules (the guard keeps top-level requests with empty ids valid):
option (buf.validate.message).cel = { id: "add_task.parent_not_self"
  message: "parent_task_id must differ from task_id"
  expression: "this.parent_task_id == '' || this.parent_task_id != this.task_id" };
option (buf.validate.message).cel = { id: "add_task.after_not_parent"
  message: "after_task_id must differ from parent_task_id"
  expression: "this.parent_task_id == '' || this.after_task_id != this.parent_task_id" };

// MoveTaskRequest (existing; next free 7). Docs change: subtasks can be moved; neighbours are
// siblings under the target parent; a target parent fixes the day.
// parent_task_id has explicit presence: unset keeps the task's current parent (a reorder among
// its siblings); "" moves it to the top level; a UUID places it under that task.
optional string parent_task_id = 7 [(buf.validate.field).cel = {
  id: "move_task.parent_task_id.uuid_or_empty"
  message: "parent_task_id must be empty (top level) or a UUID"
  expression: "this == '' || this.matches('^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$')"
}];
option (buf.validate.message).cel = { id: "move_task.parent_not_self"
  message: "parent_task_id must differ from task_id"
  expression: "this.parent_task_id != this.task_id" };
option (buf.validate.message).cel = { id: "move_task.neighbour_not_parent"
  message: "after_task_id and before_task_id must differ from parent_task_id"
  expression: "this.parent_task_id == '' || (this.after_task_id != this.parent_task_id && this.before_task_id != this.parent_task_id)" };
// All rules above were checked by the API reviewer: buf lint/format clean, buf breaking clean
// against #27's proto, and runtime behaviour under the pinned protovalidate-go v1.4.0.

// Multi-task effects now reported in the responses (additive):
// CompleteTaskResponse, UncompleteTaskResponse, StartTaskResponse, StopTaskResponse,
// MoveTaskResponse: repeated Task upserted = 3; documented as "the task and every subtask or
// parent the command changed, with their link state; tasks whose blocked state changed as a
// consequence arrive through WatchChanges".
// DeleteTaskResponse: repeated string removed_ids = 2; "the task and its subtasks".
// Service doc (#27's "a command's response carries only its own tasks") is amended to "its own
// tasks and the subtasks or parent it changed with them".
```

| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| NestTask | POST /v1/tasks/{task_id}:nest | INVALID_ARGUMENT, NOT_FOUND, FAILED_PRECONDITION | local user (none) |
| UnnestTask | POST /v1/tasks/{task_id}:unnest | INVALID_ARGUMENT, NOT_FOUND, FAILED_PRECONDITION | — |
| SetCollapsed | POST /v1/tasks/{task_id}:setCollapsed | INVALID_ARGUMENT, NOT_FOUND | — |
| AddTask (+parent) | unchanged | + INVALID_ARGUMENT (parent equals task or after); + FAILED_PRECONDITION (bad or unknown parent, day mismatch, after not a sibling, after a subtask without parent) | — |
| MoveTask (+parent) | unchanged | subtask no longer INVALID_ARGUMENT; + INVALID_ARGUMENT (parent equals task or a neighbour, malformed); + FAILED_PRECONDITION (bad or unknown parent, structure, an undo whose tree changed) | — |

Compatibility: every change is additive (new RPCs, fields, message CEL rules that only constrain the
new field). `buf breaking` (FILE) checked clean by the API reviewer. Behaviour change: `MoveTask` on a
subtask is accepted (it reorders among its siblings when `parent_task_id` is unset) instead of
INVALID_ARGUMENT; an omitted parent never changes structure. Field numbers 16/17 assume #27 merges first with 14/15; if subtasks merges first it still
uses 16/17 (leaving 14/15 to #27), so neither PR renumbers.

## Data model & migrations
`internal/store/sqlite/migrations/0003_subtasks.sql` (number re-checked before writing; #27 holds 0002,
scheduling plans one too):
```sql
ALTER TABLE tasks ADD COLUMN collapsed INTEGER NOT NULL DEFAULT 0 CHECK (collapsed IN (0, 1));
ALTER TABLE tasks ADD COLUMN completed_with_parent INTEGER NOT NULL DEFAULT 0
  CHECK (completed_with_parent IN (0, 1));
```
(`tasks` is STRICT; `ALTER TABLE ADD COLUMN` with a constant default is allowed.) Existing rows have
no subtasks, so nothing else migrates. `parent_id` and the `(day, parent_id, rank)` index already
exist. Round-trip both columns in `store_test.go`.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Atomic multi-task write | Reuse | `core.Mutation` / `Store.Apply` | Already a batch in one tx |
| Multi-task undo step | Reuse | `step{before,after map}` | Already multi-task; only `push` merging changes (Extend) |
| Merge of steps touching different sets | Extend | `history.push` (+ TS `UndoMirror`) | Union instead of replace; same predicate |
| Sibling ranks / neighbours | Extend | `lastRank`/`nextRank`/`siblings` (already take parent), `newRank` gains parent | Call sites passed "" |
| Single write path | Reuse | `Service.apply` (record=false for SetCollapsed) | Same as Undo/Redo |
| Cascade rules | New | `Service.tree` in `core/tree.go` | Nothing similar; one place for every command and for scheduling |
| Parent checks | New | `Service.checkParent` | Shared by Add/Move/Nest (no copy per command) |
| Children lookup | Reuse | `Service.children(p)` = `siblings(p.Day, p.ID, "")` | A thin wrapper, no second scan |
| Tree invariant check on every write | New, modelled on #27 | `Service.checkTree` in `apply`, beside `checkCycles` | Same placement and semantics as the link cycle check |
| Changed tasks in a command result | Reuse | `core.ChangeEvent` inside `Result.Change` | No second copy; carries #27's `Relations` |
| Nest/unnest undo kind | Reuse | `stepOther` | Never coalesces already |
| Error mapping | Reuse | `toConnectError` | No new sentinel |
| Multi-task response | Reuse pattern | `repeated Task upserted` (as #27's LinkTasks) | Consistent wire shape |
| Landing rule | Extend | `order.ts` `planMove`/`keyboardDrop` | ADR 0017: UI interprets drops |
| Drag mechanism | Extend | `dnd.ts` `DropTarget.edge "child"` | Anticipated by ADR 0007 and the dnd.ts comment |
| Row projection | New | `lib/tree.ts` | Replaces the flat `forDay` + filter in TaskList (pure, testable) |
| Cascade prediction | New (mirror) | `lib/subtasks.ts` | Prediction-mirror convention; cross-checked tests against the Go table |
| FLIP | Extend | `flip.ts` `reordered` → also fire when a row's depth changes | Indent keeps order |
| Glyph/quiet styles, motion tokens | Reuse | TaskRow `.glyph`, `.quiet`, `.tag`; `--motion-fast` | Count and chevron |
| Nudge | New | TaskRow keyframes `nudge` (translateX, `--motion`, off at reduced motion) | No shake exists; modelled on `leave` |
| Acceptance helpers | Reuse/Extend | `harness/helpers.go` (+ `Nest`, `Unnest`, `AddSub` appended at the end, generic) | Follows the shared-helpers rule |
| E2E seeding | Reuse | `rpc`/`seedTask` pattern from links.spec.ts → move into `fixtures.ts` (second user) | Convention says move on second use |
| Test clocks | — | no new clock double | Not needed; the `internal/testutil` extraction duty doesn't trigger |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Domain imports nothing | `NestUnder`/`Unnest`/fields are pure |
| Core owns behaviour; adapters hold no logic | Every structural rule and cascade is in `core`; the adapter maps fields and errors |
| Single write path | All commands, cascades and SetCollapsed go through `apply` |
| Intent RPCs (ADR 0011) | One RPC per intent: Nest, Unnest, SetCollapsed |
| Explicit neighbours (ADR 0017, refined by 0019) | Drops send `parent_task_id` + neighbours; the core checks them against `siblings(day, parent, id)`. Nest/Unnest are intent commands whose position the core computes (ADR 0011); a parent's day move rewrites its children too. ADR 0019 states both refinements |
| Undo (ADR 0005/0013) | One step per intent; cascades in the same step; SetCollapsed is the documented exception (view state) |
| Optimistic UI (ADR 0014) | Every op predicted (with the cascade mirror), reconciled from `upserted`, rolled back on error |
| Plain types at boundaries | `core.Result.Change` is a `core.ChangeEvent` of `domain.Task`s |
| Invariants hold for undo/redo too (ADR 0018 precedent) | `checkTree` runs in `apply` for every write |
| Migrations append-only | New 0003 file; 0001 untouched |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1, 2 | proto Nest/Unnest, core, domain | acceptance + core unit |
| AC-3, 4, 5 | `checkParent`, CEL | acceptance (table) |
| (invariants under cross-client undo) | `checkTree` | core unit table (the four interleavings in Risks) |
| AC-6, 7 | AddTask + parent, `newRank` | acceptance |
| AC-8 | step per nest/unnest/move | acceptance |
| AC-9 | `tree` day carry, MoveTask | acceptance + core unit (merge union) |
| AC-10 | Nest day, Unnest keeps day | acceptance |
| AC-11, 12, 13 | MoveTask parent | acceptance |
| AC-14, 15, 16, 17 | `tree` complete/reopen, `CompletedWithParent` | acceptance + core unit table |
| AC-18, 19 | `tree` delete | acceptance |
| AC-20 | SetCollapsed, `keepView`, migration | acceptance (`Stack.Restart`) |
| AC-21 | `Task.Pending` (unchanged) | acceptance |
| AC-22..32 | tree.ts, subtasks.ts, order.ts, dnd.ts, store, TaskList, TaskRow | vitest (pure fns, store) + e2e per AC |
| perf (tenet 9) | bench with 10k tasks incl. subtasks; reorder-perf with a parent block | bench + e2e @perf |

## Security considerations
Local only; no new trust boundary. New inputs are UUIDs and a bool, validated by protovalidate and
again in the core (`canonicalUUID`). Structural rules prevent cycles (one level, no self-parent).
The FK on `parent_id` stays satisfied (soft deletes keep rows).

## Alternatives considered
### MoveTask only (no Nest/Unnest RPCs) — rejected
The UI could send `MoveTask{parent, after: lastChild}` for Tab. It works, but ADR 0011 asks for an RPC
per user intent, and "nest under the previous task as its last child" would be computed in every
client from possibly stale order. MoveTask still gains `parent_task_id` for positional drops.
### Infer the reopen set from `completed_at` equality — rejected
Children completed by the cascade share the parent's `completed_at`, but the store keeps ms and
memory keeps ns plus a monotonic reading, so equality breaks after a reload, and a child completed in
the same millisecond would be misread. An explicit flag is clear and cheap.
### Collapsed as a UI-local preference (localStorage) — rejected
The user chose "persisted"; localStorage would make it per-webview and invisible to other clients;
the core already owns all task state.
### Cascades in the UI (client sends several commands) — rejected
Breaks the headless-core tenet and makes undo several steps.

## Risks & open points
- **Merge order with #27 (dependencies):** both touch `undo.go` (`step` gains link maps), `planner.go`,
  the proto, `tasks.svelte.ts`, TaskList/TaskRow and harness helpers. Whichever lands second rebases;
  `tree`'s delete cascade must then also leave links to restore on undo (links rows are kept on soft
  delete per ADR 0018, so this already holds). Re-check before build (plan-gate sync).
- **Scheduling (#9)** needs "children follow the parent's day" and reopened subtasks on postpone: it
  should call `Service.tree` instead of duplicating; noted for its design.
- **Numbers:** ADR 0019 and migration 0003 assume #27 lands with 0018/0002 and scheduling picks later
  numbers. Re-check `git ls-tree` on main and in-flight branches right before writing.
- **Spec amendment at this gate (AC-4 and the API bullet):** an unknown or deleted **parent** is
  FAILED_PRECONDITION, not NOT_FOUND: the confirmed code split keeps NOT_FOUND for the task the
  request is about. Unknown *task* stays NOT_FOUND. The spec's "create as first subtask" becomes
  "as last subtask (or after a given sibling)", which is what Tab and Enter need.
- **Undo can now be refused:** with `checkTree`, a per-client undo whose tree changed since (another
  client nested under the moved parent, completed or deleted the target parent) fails with
  FAILED_PRECONDITION and keeps its step, as an undo across a link cycle does in #27. The UI shows its
  usual rollback notice. Single-user, single-window use never hits it.
- **`keepView`** is the one place undo deviates from "restore the before state"; it is covered by an
  AC-20 acceptance test and a core unit test.
- Response sizes: a parent with many subtasks returns them all in `upserted`; bounded by the user's
  own data, fine.

## Proposed ADRs
- **0019 Subtasks** (`docs/adr/0019-subtasks.md`): one level of nesting; subtasks share the parent's
  day; the cascade rules (`Service.tree`) for move, complete (with `completed_with_parent`), reopen and
  delete as single undo steps; `collapsed` as stored, streamed but non-undoable view state that undo
  preserves; `parent_task_id` on MoveTask as the positional form of ADR 0017; multi-task responses
  carry `upserted`; `checkTree` on every write. It **refines ADR 0017** (neighbours are live siblings
  of `(day, parent)`; a move rewrites the moved task plus the children whose day follows it;
  Nest/Unnest are intent commands placed by the core, positional nesting goes through MoveTask with
  explicit neighbours) and **amends ADR 0013** (step merge is a union of before/after maps;
  SetCollapsed records no step and doesn't seal). ADR 0017 gets a "Refined by 0019" line, and the
  brain's architecture.md "Moves" entry is updated in the learn phase.

## Chosen visual option (2026-12-05)
The user picked **Option 1 · Outline** in `design-options.html`
(https://claude.ai/artifact/CjirrkE1TpFG5FxjRsjHAb). Slices 7–12 follow it, and only it:
- **Indent:** subtasks are indented by one check width (`--indent: 27px` = check 17px + `--space-3`).
  A selected subtask's accent bar moves in with the indent.
- **Guide:** a 1px `--separator` hairline runs down each subtask row, centred under the parent's
  check (`left: calc(var(--space-3) + 8px)`).
- **Count and collapse are one control:** after a parent's title, `d/n` (11.5px, weight 550,
  `--text-muted`, tabular numbers) is followed by the notes-style chevron (rotated 90° when expanded).
  The button is `aria-label="N of M subtasks done"` with `aria-expanded`. When every subtask is
  done the count takes `--done-check`. Hover uses `--surface-hover`. This replaces the separate
  "Subtasks" chevron button from the contracts above: one button, labelled by the count.
- **Drop zones:** dropping on a top-level row's right half (vertically centred) nests the task, and
  the accent line is drawn indented one level at that row's bottom edge. Edges of subtask rows are
  indented gaps between siblings.
- **Nudge:** 220 ms translateX shake (−4/+3/−1.5 px). Under reduced motion it is replaced by a
  one-frame inset `--focus` ring.
- **Unchanged:** subtasks keep the same size as top-level rows. No panels, no rings.
