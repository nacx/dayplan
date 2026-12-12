# Design: Today list: add, edit, complete and delete tasks in place, with undo and show-completed
Spec: ./spec.md · Exemplar feature: commit `f4e4163` (AddTask end to end: `planner.proto:41` → `core.go:38` → `planner.go:85` → `server.go:61` → `tasks.svelte.ts:79` → `test/acceptance/planner_test.go:31`)

## Overview
This feature turns the add-only scaffold into the core editing loop. Each layer changes the way the
exemplar already set up:
- **API.** It gains intent RPCs (`UpdateTask` with a FieldMask, `CompleteTask`, `UncompleteTask`,
  `DeleteTask`, `Undo`, `Redo`), and `GetSnapshot` is paginated as ADR 0011 requires.
- **Core.** Every command now goes through one private `Service.apply`: persist, update memory,
  record an undo step, publish. This puts ADR 0005 in place: a bounded per-`ClientID` undo/redo
  history of before/after task states, inside the core. Deletes are already soft in the store, so
  undoing one is an upsert.
- **Domain.** It gains the completion rules (day and creation date never change) and a show-completed
  inclusion rule.
- **UI.** The one `TaskStore` becomes optimistic. Each mutation is applied to a *pending overlay*
  on top of the server-confirmed base, sent in order, then dropped once confirmed or rolled back
  with a quiet notice. `TaskList` grows a `TaskRow` (view/edit/expanded), selection and keyboard
  handling, a grace-period hide, a persisted show-completed preference and day rollover.
- **E2E.** This feature sets e2e up: a small Go test server (real core and SQLite, test clock,
  fault injection) serves the built UI and the API on one origin, driven by Playwright/WebKit.

## Diagrams

Placement: what this feature adds (solid), changes (dashed) and reuses (grey), and the allowed dependency direction.
```mermaid
flowchart LR
  classDef new fill:#3a6ff7,color:#fff,stroke:#3a6ff7
  classDef changed fill:#fff,stroke:#3a6ff7,stroke-dasharray:5 3
  classDef existing fill:#eee,stroke:#999,color:#333
  subgraph UI["ui/"]
    App["App.svelte (header toggle, notice, rollover)"]:::changed
    TL["TaskList.svelte (selection, keys)"]:::changed
    TR["TaskRow.svelte"]:::new
    NT["Notice.svelte"]:::new
    TS["TaskStore (base + pending overlay, undo mirror)"]:::changed
    TD["today.svelte.ts / prefs.ts"]:::new
    CL["client.ts"]:::existing
  end
  subgraph API["api/ (contract)"]
    P["planner.proto: 6 RPCs + paging"]:::changed
  end
  subgraph AD["internal/adapter/connectapi"]
    S["server.go handlers, toConnectError"]:::changed
    CV["convert.go (mask, page)"]:::changed
  end
  subgraph CO["internal/core"]
    PL["Planner + commands"]:::changed
    AP["Service.apply"]:::new
    UH["undo.go history"]:::new
    PG["page.go cursor"]:::new
    CS["core.Store (interface)"]:::existing
  end
  subgraph DO["internal/domain"]
    DT["Task.Complete/Reopen, InRange, MaxNotesLen"]:::changed
  end
  subgraph ST["internal/store/sqlite"]
    SQ["sqlite.Store (soft delete, undelete by upsert, Insert)"]:::changed
  end
  subgraph E2E["test/e2e"]
    ES["server/main.go (test clock, delay, fail)"]:::new
    PW["Playwright specs"]:::new
  end
  App --> TL --> TR
  App --> NT
  TL --> TS --> CL --> P
  App --> TD
  TS --> TD
  P --> S --> PL
  S --> CV
  PL --> AP --> UH
  PL --> PG
  AP --> CS
  SQ -. implements .-> CS
  PL --> DT
  ES --> S
  ES --> SQ
  PW --> ES
```
Legend: solid blue = new, dashed = changed, grey = reused unchanged.

Interfaces and implementations (Go core; signatures match "Interfaces & contracts").
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +Snapshot(ctx, SnapshotQuery) Snapshot
    +AddTask(ctx, AddTask) Result
    +UpdateTask(ctx, UpdateTask) Result
    +CompleteTask(ctx, CompleteTask) Result
    +UncompleteTask(ctx, UncompleteTask) Result
    +DeleteTask(ctx, DeleteTask) ChangeEvent
    +Undo(ctx, ClientID) ChangeEvent
    +Redo(ctx, ClientID) ChangeEvent
    +Subscribe(ctx) chan ChangeEvent
  }
  class Store {
    <<interface>>
    +Load(ctx) []Task
    +Apply(ctx, Mutation) error
  }
  class Clock {
    <<interface>>
    +Now() Time
  }
  class Service {
    -apply(ctx, client, step, record) (ChangeEvent, error)
    -history map~ClientID~*history
  }
  class history {
    -undo []step
    -redo []step
    +push(step)
  }
  class step {
    +before map~ID,*Task~
    +after map~ID,*Task~
    +session string
    +taskID ID
  }
  Service ..|> Planner
  Service --> Store
  Service --> Clock
  Service --> history
  history --> step
  class sqliteStore["sqlite.Store"]
  class memStore["memStore (core tests)"]
  class faultStore["e2e faultStore"]
  class testClock["e2e testClock"]
  sqliteStore ..|> Store
  memStore ..|> Store
  faultStore ..|> Store
  testClock ..|> Clock
  class Server["connectapi.Server"]
  Server --> Planner
```

Happy path and failure path: completing a task from the keyboard (AC-17, AC-22, AC-23).
```mermaid
sequenceDiagram
  participant U as User
  participant TL as TaskList/TaskRow
  participant TS as TaskStore
  participant API as connectapi.Server
  participant SV as core.Service
  participant DB as sqlite.Store
  U->>TL: press x on selected row
  TL->>TS: complete(id)
  TS->>TS: push pending op, view shows done (same frame)
  TL->>TL: start 600 ms grace timer (row dimmed)
  TS->>API: CompleteTask{client_id, id}
  API->>SV: CompleteTask(cmd)
  SV->>SV: lookup, Task.Complete(clock.Now())
  SV->>DB: Apply(Mutation{Upsert})
  alt store ok
    DB-->>SV: nil
    SV->>SV: tasks[id]=after, history.push(step), publish(rev N)
    SV-->>API: Result{Task, Revision N}
    API-->>TS: CompleteTaskResponse
    TS->>TS: base[id]=task, drop op once base.revision >= N
    TL->>TL: grace over, row hides (show completed off)
  else store fails / NotFound
    DB-->>SV: error
    SV-->>API: wrapped error, state unchanged
    API-->>TS: Connect error
    TS->>TS: drop op (view reverts), notice "Couldn't save — change reverted"
  end
```

Undo from the keyboard (AC-7, AC-9, AC-20): optimistic, with the server as the authority.
```mermaid
sequenceDiagram
  participant U as User
  participant TS as TaskStore
  participant SV as core.Service
  participant DB as sqlite.Store
  U->>TS: Cmd+Z
  TS->>TS: pop local mirror step, pending op = apply "before" states
  TS->>SV: Undo{client_id} (via connectapi)
  SV->>SV: pop history[client].undo
  alt empty
    SV-->>TS: ChangeEvent{Revision: current} (no publish)
  else step
    SV->>DB: Apply(Upsert befores, Remove ids added by step)
    SV->>SV: memory, redo.push(step), publish
    SV-->>TS: ChangeEvent{Upserted, Removed, Revision}
    TS->>TS: base ← change, drop op
  end
```

Startup with a paginated snapshot (AC-12).
```mermaid
sequenceDiagram
  participant TS as TaskStore
  participant API as Server
  TS->>API: WatchChanges (baseline rev R0)
  TS->>API: GetSnapshot(from,to,page_size)
  API-->>TS: page 1, revision R1, next_page_token
  TS->>TS: ready = true (render)
  loop while next_page_token
    TS->>API: GetSnapshot(page_token)
    API-->>TS: page k
  end
  TS->>TS: replay buffered events with rev > R1, in order
```

## Components & placement

| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `planner.proto`, `buf.yaml` | api | changed | Full doc comments on every element (lint `COMMENTS`); 6 new RPCs, paging fields, `revision` on mutation responses, optional client `id` and `edit_session` |
| `domain.Task.Complete/Reopen`, `Task.InRange` (extended), `MaxNotesLen` | domain | changed (`task.go`) | Pure completion rules; snapshot inclusion incl. tasks completed in range |
| `core.Planner` + command structs | core (`core.go`) | changed | New methods/commands, `SnapshotQuery`, `Result`, `Mutation.Insert`, `ErrNotFound`, `ErrConflict` |
| `Service.apply` | core (`planner.go`) | new | The one persist → memory → record → publish path for every command, undo and redo |
| `history` / `step` | core (`undo.go`) | new | Bounded per-client undo/redo stacks (cap 100), session coalescing |
| `page.go` | core | new | Keyset cursor over (day, rank, id), page-size clamp |
| `Server` handlers, `convert.go` | adapter | changed | New handlers, FieldMask → `UpdateTask`, paging, `ErrNotFound`→NotFound, `ErrConflict`→AlreadyExists |
| `sqlite.Store` | store | changed | Soft delete and undelete-by-upsert already exist (`store.go:133-150`); adds `Mutation.Insert` (plain INSERT, any existing row incl. soft-deleted → wrapped `core.ErrConflict`) |
| `TaskStore` | ui `stores/tasks.svelte.ts` | changed | Base map + ordered pending ops; serial send queue; reconcile; rollback; undo mirror; paged start; `forDay` with show-completed |
| `today.svelte.ts` | ui `lib/` | new | Reactive `today` (timer to next midnight + 30 s check) |
| `prefs.ts` | ui `lib/` | new | try/catch `localStorage` wrapper (`showCompleted`) |
| `TaskRow.svelte` | ui components | new | One row: check glyph, title view/edit, notes glyph, disclosure, notes textarea |
| `TaskList.svelte` | ui components | changed | Listbox, selection, key table, grace set, new-task line |
| `Notice.svelte` | ui components | new | Quiet self-dismissing inline notice (`role="status"`) |
| `App.svelte` | ui | changed | Reactive heading, header show-completed control, `h`/Cmd+Z/Cmd+Shift+Z global keys, notice |
| `tokens.css` | ui styles | changed | `--surface-selected`, `--dim` opacity, `--focus`, `--notice`, `--grace` (600ms) |
| e2e server | `test/e2e/server/main.go` | new | Real SQLite + core + handler + `ui/dist` on one mux; `/__e2e/*` test control endpoints |
| Playwright | `test/e2e/` (`package.json`, `playwright.config.ts`, `*.spec.ts`) | new | AC-13..AC-24 on WebKit |
| `Makefile`, `ci.yml` | build | changed | Real `test-e2e`; CI step installing WebKit and running it |
| `docs/architecture.md`, new ADRs 0013–0015 | docs | changed/new | Completion keeps day; undo built; optimistic reconciliation |

## Interfaces & contracts

### Go: `internal/domain/task.go` (additions)
```go
// MaxNotesLen is the maximum length of a task's notes, in bytes.
const MaxNotesLen = 100_000

// Complete returns t marked done at the given instant. Day and CreatedAt never change.
func (t Task) Complete(at time.Time) Task // Phase=Done, CompletedAt=at, UpdatedAt=at

// Reopen returns t marked not done (PhaseTodo, CompletedAt zero), updated at the given instant.
func (t Task) Reopen(at time.Time) Task

// InRange (changed): also true for a done task whose completion day is within [from, to],
// so tasks completed today (carried-over ones included) are part of today's snapshot.
func (t Task) InRange(from, to Day) bool
```

### Go: `internal/core/core.go` (additions/changes)
```go
type Planner interface {
	Snapshot(ctx context.Context, q SnapshotQuery) (Snapshot, error)        // changed signature
	AddTask(ctx context.Context, cmd AddTask) (Result, error)               // returns Result now
	UpdateTask(ctx context.Context, cmd UpdateTask) (Result, error)
	CompleteTask(ctx context.Context, cmd CompleteTask) (Result, error)
	UncompleteTask(ctx context.Context, cmd UncompleteTask) (Result, error)
	DeleteTask(ctx context.Context, cmd DeleteTask) (ChangeEvent, error)
	Undo(ctx context.Context, client ClientID) (ChangeEvent, error)
	Redo(ctx context.Context, client ClientID) (ChangeEvent, error)
	Subscribe(ctx context.Context) <-chan ChangeEvent
}

// SnapshotQuery selects a page of the tasks in [From, To] (see domain.Task.InRange).
type SnapshotQuery struct {
	From, To  domain.Day
	PageSize  int    // 0 = DefaultPageSize; values above MaxPageSize are clamped
	PageToken string // opaque, from a previous Snapshot; "" = first page
}

const (
	DefaultPageSize = 500
	MaxPageSize     = 1000
)

type Snapshot struct {
	Tasks         []domain.Task
	Revision      uint64
	NextPageToken string // "" on the last page
}

// Result is the outcome of a command on one task.
type Result struct {
	Task     domain.Task
	Revision uint64
}

// DeleteTask, Undo and Redo return the existing ChangeEvent (the event they published).
// When nothing happened (empty history) it is ChangeEvent{Revision: <current>} with no tasks.

// Mutation (extended): Insert creates tasks that must not exist yet, live or soft-deleted.
// The store rejects a conflict with an error wrapping ErrConflict, inside the same transaction.
type Mutation struct {
	Insert []domain.Task
	Upsert []domain.Task
	Remove []domain.ID
}

type AddTask struct {
	Client ClientID
	ID     domain.ID  // optional client-chosen UUID; empty = generated. Any existing row with this ID, even deleted → ErrConflict
	Title  string
	Day    domain.Day // zero = today
}

type UpdateTask struct {
	Client  ClientID
	ID      domain.ID
	Title   *string // nil = unchanged; trimmed, must not be blank
	Notes   *string // nil = unchanged
	// Session, when non-empty, coalesces consecutive updates of the same task by the same
	// client with the same session into one undo step (a notes-editing session).
	Session string
}

type CompleteTask struct{ Client ClientID; ID domain.ID }
type UncompleteTask struct{ Client ClientID; ID domain.ID }
type DeleteTask struct{ Client ClientID; ID domain.ID }

var (
	ErrNotFound = errors.New("not found")       // unknown or deleted task
	ErrConflict = errors.New("already exists")  // client-chosen id already used (live or soft-deleted); returned by Store.Apply on Insert
)
```
Every command validates `Client` (1..64 bytes, `ErrInvalid`): the core doesn't rely on the adapter.

### Go: `internal/core/undo.go` (private)
```go
const (
	historyLimit = 100 // steps per client
	clientLimit  = 64  // client histories kept; the least recently used is evicted beyond it
)

// step is one undoable intent: the state of every touched task before and after it.
// A nil *Task means the task is absent in that state (not yet created, or deleted).
type step struct {
	before, after map[domain.ID]*domain.Task // nil value = task absent (not created / deleted)
	session       string
	taskID        domain.ID // for session coalescing
}

type history struct{ undo, redo []step }

func (h *history) push(s step)            // coalesce if same non-empty session+task as top; clear redo; cap
func (s step) inverse() step              // swap before/after
func (s step) mutation() Mutation         // Upsert non-nil afters, Remove nil afters
```
`Service` gains `history map[ClientID]*history` (plus a last-used stamp per client for LRU
eviction beyond `clientLimit`), guarded by `mu`. Memory is therefore bounded at
64 × 100 steps whatever client_ids are sent.

AddTask builds its mutation with `Insert` (the step's `mutation()` uses Upsert, so undo/redo of an add delete and restore that same row). The in-memory check catches live duplicates fast; `Store.Apply` is the authority for soft-deleted ones, so memory and disk never disagree.

`Service.apply(ctx, client, st step, record bool) (ChangeEvent, error)` (mu held):
`store.Apply(st.mutation())` → on error return it, nothing changed → update `s.tasks` → if `record`,
`history[client].push(st)` → `publish`. `Undo` pops `undo`, applies `inverse()` with
`record=false`, pushes onto `redo`. `Redo` does the reverse. If the store fails, the step stays
where it was. An empty stack returns `ChangeEvent{Revision: s.revision}` and publishes nothing.

### Go: `internal/core/page.go` (private)
The cursor is a keyset on the existing total order `sortTasks` (day, rank, id). Its token is
`base64url("v1|<day>|<rank>|<id>|<from>|<to>")`. A token whose from/to don't match, or that
doesn't parse, returns `ErrInvalid`. Every page reports the current revision. Clients replay events
newer than page 1's revision after the last page.

### TypeScript: `ui/src/lib/stores/tasks.svelte.ts`
```ts
type Op =
  | { kind: "add"; task: Task }                                  // client-chosen id: crypto.randomUUID()
  | { kind: "update"; id: string; title?: string; notes?: string; session?: string }
  | { kind: "complete" | "uncomplete" | "delete"; id: string }
  | { kind: "undo" | "redo"; changes: Task[]; removed: string[] }; // predicted from the mirror

export class TaskStore {
  readonly ready: boolean;                       // $state
  readonly notice: string | null;                // $state, cleared after ~4 s
  showCompleted: boolean;                        // $state, persisted via prefs.ts
  forDay(day: Date): Task[];                     // view = base + pending overlay
  add(title: string, day?: Date): string;        // returns the new id synchronously
  update(id: string, patch: { title?: string; notes?: string }, session?: string): void;
  complete(id: string): void;
  uncomplete(id: string): void;
  remove(id: string): void;
  undo(): void;
  redo(): void;
  start(): Promise<void>;
  stop(): void;
}
```
Mutations return immediately (`void`/id) and never reject. Failures roll back and set `notice`.
- **Pending overlay.** `#base` is the server-confirmed `Map`. `#pending` is an ordered array of ops.
  `tasks` (the exposed `$state`) is recomputed as `base` with the ops applied, which keeps a server
  event from overwriting an edit that is still in flight.
- **Send queue.** Ops go to the server one at a time, in order. That keeps rapid
  complete-then-delete on one task correct, and the screen still updates at once.
- **Reconcile.** When an op's response arrives, its result goes into `base` and the op is removed
  (it was applied by revision gating). A `WatchChanges` event with an `origin_client_id` from
  another client updates `base` as before.
- **Rollback.** If an op fails, it is removed from `#pending` and the view is recomputed, so later
  ops are reapplied. The notice is set and the mirror step is dropped.
- **Undo mirror.** The store keeps a local list of the before/after state of each of its own
  steps, mirroring the core's history, so undo and redo can be predicted optimistically. The
  server's `Change` is still the authority.

### TypeScript: other UI contracts
```ts
// ui/src/lib/today.svelte.ts
export class Today { readonly date: Date; start(): void; stop(): void } // $state date; rolls at local midnight
// ui/src/lib/prefs.ts
export function loadPref(key: string, fallback: boolean): boolean;   // try/catch localStorage
export function savePref(key: string, value: boolean): void;
// ui/src/lib/day.ts (additions)
export function isSameDay(a: Date, b: Date): boolean;
export function msUntilNextDay(now: Date): number;
```
`TaskRow.svelte` props: `{ task: Task; selected: boolean; editing: boolean; expanded: boolean; leaving: boolean; onselect; oncommit(title); oncancel; ontoggle(); onnotes(text, session); onexpand() }`.

### E2E control contract (`test/e2e/server`, test-only HTTP endpoints)
| Endpoint | Effect |
|----------|--------|
| `POST /__e2e/reset?now=<RFC3339>` | Fresh temp SQLite + new core, test clock set to `now` |
| `POST /__e2e/clock?now=<RFC3339>` | Move the core's test clock |
| `POST /__e2e/delay?ms=<n>` | Delay every API call by n ms (AC-22) |
| `POST /__e2e/fail?n=<k>` | The next k `Store.Apply` calls fail (AC-23) |

The server mounts `connectapi.NewHandler` behind an atomically swapped handler, plus
`http.FileServerFS(os.DirFS(<ui/dist>))` at `/`. It is plain HTTP/1.1 on `127.0.0.1:<port>`.
Playwright's `webServer` starts it with `go run ./test/e2e/server -ui ui/dist -addr ...`, and
`page.clock` drives the browser clock in step with `/__e2e/clock`.

## API design

Additions to `api/dayplan/v1/planner.proto` (+ `import "google/protobuf/field_mask.proto";`):
```proto
// Shared rules, written out in full on every field:
//   client_id: (buf.validate.field).string = {min_len: 1, max_len: 64}
//   task_id  : (buf.validate.field).string.uuid = true
// The existing AddTaskRequest.client_id is tightened to the same rule (non-breaking; the UI
// sends crypto.randomUUID()).

service PlannerService {
  // GetSnapshot returns one page of the tasks in [from, to]: tasks whose day is in the range,
  // unfinished tasks from earlier days (carried over), and tasks completed within the range
  // whatever their day. Pages follow the order (day, rank, id). Every page carries the current
  // revision; a client watches first, pages to the end, then applies the events newer than the
  // first page's revision.
  rpc GetSnapshot(GetSnapshotRequest) returns (GetSnapshotResponse) { /* unchanged binding */ }

  // UpdateTask changes free-text fields of a task. Only the paths in update_mask are read from
  // task; every other field of task is ignored.
  rpc UpdateTask(UpdateTaskRequest) returns (UpdateTaskResponse) {
    option (google.api.http) = { patch: "/v1/tasks/{task.id}" body: "task" };
  }
  // CompleteTask marks a task done now. Its day and creation time never change. Completing a
  // done task is a no-op: it keeps its completed_at, records no undo step and returns the
  // unchanged revision.
  rpc CompleteTask(CompleteTaskRequest) returns (CompleteTaskResponse) {
    option (google.api.http) = { post: "/v1/tasks/{task_id}:complete" body: "*" };
  }
  // UncompleteTask marks a done task as not done. On a task that isn't done it is a no-op.
  rpc UncompleteTask(UncompleteTaskRequest) returns (UncompleteTaskResponse) {
    option (google.api.http) = { post: "/v1/tasks/{task_id}:uncomplete" body: "*" };
  }
  // DeleteTask removes a task. Deletes are soft, so Undo restores the task unchanged.
  rpc DeleteTask(DeleteTaskRequest) returns (DeleteTaskResponse) {
    option (google.api.http) = { delete: "/v1/tasks/{task_id}" };
  }
  // Undo reverts the most recent undoable command of client_id. With nothing to undo it
  // succeeds, changes nothing and returns the unchanged revision.
  rpc Undo(UndoRequest) returns (UndoResponse) {
    option (google.api.http) = { post: "/v1/history:undo" body: "*" };
  }
  // Redo re-applies the most recently undone command of client_id. Any new command of that
  // client clears what can be redone.
  rpc Redo(RedoRequest) returns (RedoResponse) {
    option (google.api.http) = { post: "/v1/history:redo" body: "*" };
  }
}

message GetSnapshotRequest {
  // First day of the range (inclusive).
  google.type.Date from = 1 [(buf.validate.field).required = true];
  // Last day of the range (inclusive).
  google.type.Date to = 2 [(buf.validate.field).required = true];
  // Maximum tasks per page; 0 means the server default (500). Larger values are clamped to 1000.
  int32 page_size = 3 [(buf.validate.field).int32.gte = 0];
  // next_page_token of the previous page; empty for the first page. A token from another range
  // is INVALID_ARGUMENT.
  string page_token = 4 [(buf.validate.field).string.max_len = 2048];
}
message GetSnapshotResponse {
  // Tasks of this page, in (day, rank, id) order.
  repeated Task tasks = 1;
  // Revision at the time this page was read.
  uint64 revision = 2;
  // Token for the next page; empty on the last page.
  string next_page_token = 3;
}

message AddTaskRequest {
  // Client issuing the command; scopes its undo history.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
  // Title of the task (1..1000 characters after trimming).
  string title = 2 [(buf.validate.field).string = {min_len: 1, max_len: 1000}];
  // Day to plan the task for; defaults to today.
  google.type.Date day = 3;
  // Optional client-chosen ID (UUID), so the client can refer to the task before the response
  // arrives. Empty means the server generates one. An ID that was ever used, including by a
  // deleted task, is ALREADY_EXISTS; a retry with a used ID is not idempotent.
  // Optional task to insert after: the new task is placed right after it in its day's order.
  // If that task's day is earlier than the new task's day (carried over), the new task goes first
  // in its own day. Empty means at the end. An unknown task is NOT_FOUND.
  string after_task_id = 5 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
  // (field 4 below)
  string task_id = 4 [
    (buf.validate.field).string.uuid = true,
    (buf.validate.field).ignore = IGNORE_IF_ZERO_VALUE
  ];
}
message AddTaskResponse {
  // The created task.
  Task task = 1;
  // Revision after the change.
  uint64 revision = 2;
}

message UpdateTaskRequest {
  option (buf.validate.message).cel = {
    id: "update_task.title"
    message: "title must be 1..1000 characters when masked"
    expression: "!('title' in this.update_mask.paths) || (size(this.task.title) >= 1 && size(this.task.title) <= 1000)"
  };
  option (buf.validate.message).cel = {
    id: "update_task.notes"
    message: "notes must be at most 100000 characters"
    expression: "size(this.task.notes) <= 100000"
  };
  option (buf.validate.message).cel = {
    id: "update_task.id"
    message: "task.id must be a UUID"
    expression: "this.task.id.isUuid()"
  };
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
  // The task: id plus the new values of the masked fields.
  Task task = 2 [(buf.validate.field).required = true];
  // Paths to change: "title" and/or "notes". An empty mask is INVALID_ARGUMENT (never "all").
  google.protobuf.FieldMask update_mask = 3 [
    (buf.validate.field).required = true,
    (buf.validate.field).field_mask.in = "title",
    (buf.validate.field).field_mask.in = "notes",
    (buf.validate.field).cel = {id: "update_mask.non_empty", message: "update_mask must not be empty", expression: "size(this.paths) > 0"}
  ];
  // Optional editing session: consecutive updates of the same task by the same client with the
  // same session form one undo step.
  string edit_session = 4 [(buf.validate.field).string.max_len = 64];
}
message UpdateTaskResponse {
  // The task after the change.
  Task task = 1;
  // Revision after the change.
  uint64 revision = 2;
}

message CompleteTaskRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
  // Task to complete.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
}
message CompleteTaskResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the task was already done (no undo step).
  uint64 revision = 2;
}
message UncompleteTaskRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
  // Task to mark as not done.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
}
message UncompleteTaskResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the task wasn't done (no undo step).
  uint64 revision = 2;
}
message DeleteTaskRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
  // Task to delete.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
}
message DeleteTaskResponse {
  // Revision after the change.
  uint64 revision = 1;
}

message UndoRequest {
  // Client whose most recent command is undone.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
}
message UndoResponse {
  // Tasks restored or changed by the undo, in their new state.
  repeated Task upserted = 1;
  // Tasks removed by the undo (e.g. undoing an add).
  repeated string removed_ids = 2;
  // Revision after the undo; unchanged when there was nothing to undo.
  uint64 revision = 3;
}
message RedoRequest {
  // Client whose most recently undone command is re-applied.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
}
message RedoResponse {
  // Tasks created or changed by the redo, in their new state.
  repeated Task upserted = 1;
  // Tasks removed by the redo.
  repeated string removed_ids = 2;
  // Revision after the redo; unchanged when there was nothing to redo.
  uint64 revision = 3;
}
```
(The shorthand `[min_len 1]` above is written out in full as `(buf.validate.field).string...` in the
real file. Every message and field gets a doc comment.) `UpdateTaskRequest` carries message-level CEL
rules: every mask path is `title` or `notes`, the mask is non-empty, and when `title` is masked,
`task.title` has 1..1000 characters and `task.notes` ≤ 100 000 when `notes` is. The adapter only
translates the mask into `*string` fields; the core (`validTitle`, `domain.MaxNotesLen`) is the
second layer, per the two-layer convention. No limits are copied into the adapter. The adapter
rejects sub-paths such as `title.x` (which `field_mask.in` would accept). `field_mask.in` and
`isUuid()` exist in the pinned protovalidate (`buf.lock` commit 511051f7).

A mutation whose response `revision` equals the client's previous one recorded no undo step
(an idempotent complete/uncomplete); the UI drops its mirror step in that case.

**Date range bound (ADR 0011).** Paging bounds every response, which is what the ADR's range bound
protects; ADR 0014 records that paging satisfies it, so no separate max range is added.

| RPC | HTTP | Errors | Permission |
|-----|------|--------|-----------|
| GetSnapshot | GET /v1/snapshot | InvalidArgument (range, bad token) | local, none |
| AddTask | POST /v1/tasks | InvalidArgument, AlreadyExists | none |
| UpdateTask | PATCH /v1/tasks/{task.id} | InvalidArgument (mask, title, notes), NotFound | none |
| CompleteTask / UncompleteTask | POST /v1/tasks/{task_id}:complete / :uncomplete | InvalidArgument, NotFound | none |
| DeleteTask | DELETE /v1/tasks/{task_id} | InvalidArgument, NotFound | none |
| Undo / Redo | POST /v1/history:undo / :redo | InvalidArgument (client_id), NotFound/AlreadyExists never; Internal (store) | none |

**Full API documentation (user requirement at the design gate).** Every service, RPC, message,
field, enum and enum value in `planner.proto` gets a doc comment, so the generated OpenAPI spec and
the Go and TS clients are fully documented. This includes backfilling what exists today and is
undocumented: the `Task` fields `id`, `title`, `notes`, `priority`, `phase`, `postpone_count`,
`created_at`, `updated_at`; the `GetSnapshotRequest`/`Response`, `AddTaskRequest`/`Response` and
`WatchChangesRequest` messages; and `PRIORITY_*`/`PHASE_*` values that lack one. `api/buf.yaml`
adds the `COMMENTS` lint category next to `STANDARD`, so `make lint` enforces it from now on.
Comments only change descriptions in generated code and OpenAPI: no wire or `buf breaking` impact.

**Compatibility:** everything is additive: new RPCs, messages and fields with new numbers. `buf
breaking` (FILE) is expected to pass. The only change in behaviour is that `GetSnapshot` now pages
at a server default of 500. The only consumer, the in-repo UI, is updated in the same feature.
Complete and uncomplete are idempotent: completing a done task keeps its original `completed_at`
and records no undo step.

## Data model & migrations
No schema change. `tasks.deleted_at` exists and `Apply`'s upsert clears it (`store.go:133-150`,
`TestUndeleteByUpsert`). `completed_at` and `created_at` already exist. The store tests are extended:
a full-field round trip after delete → upsert (`equalTask`), so undo of delete is verified at the
store level. The undo history is in memory (ADR 0005).

## Reuse analysis

| Capability | Choice | Abstraction & location | Justification |
|------------|--------|------------------------|---------------|
| Persist → memory → publish | **Extract** | `Service.apply` (`planner.go`), migrating `AddTask` (`planner.go:110-114`) | Six commands plus undo and redo would each copy it, and undo needs one path to record steps |
| Title validation | **Extract** | `validTitle(string) (string, error)` in core, from `planner.go:86-88` | AddTask and UpdateTask both need it |
| Lookup by id | New | `Service.get(id) (domain.Task, error)` → `ErrNotFound` | Nothing exists |
| Completion rules | New | `domain.Task.Complete/Reopen` | Pure rule, belongs in domain |
| Carry-over/inclusion | **Extend** | `domain.Task.InRange` | Add the "completed in range" clause. The TS `forDay` is aligned to it (no third copy) |
| Rank at end / sort | Reuse | `lastRank`, `sortTasks`, `RankBetween` | As-is |
| Store mutation, soft delete | Reuse | `core.Store`, `Mutation`, `sqlite.Store` | Undelete by upsert already works |
| Change fan-out / command outcome | Reuse | `publish`, `ChangeEvent`, `changeToProto` | DeleteTask/Undo/Redo return `ChangeEvent`; responses reuse `tasksToProto` (no second change type) |
| ID uniqueness | **Extend** | `core.Mutation.Insert` + `sqlite.Store.Apply` | Only live tasks are in memory (ADR 0009), so the store, which sees soft-deleted rows, enforces it |
| Error mapping | **Extend** | `toConnectError` (`server.go:94`) | Add NotFound and AlreadyExists |
| Conversions | **Extend** | `convert.go`: `updateFromProto(mask)`, `pageFromProto` | Single conversion place |
| Undo history | New | `internal/core/undo.go` | ADR 0005, not built yet |
| Pagination | New | `internal/core/page.go` | ADR 0011, first use |
| UI Map upsert/remove | **Extract** | private `#applyChange(base, upserted, removed)` in `TaskStore`, used by `#consume`, responses and the overlay | Current copies at `tasks.svelte.ts:73,85`; this feature adds several more |
| UI date helpers | **Extend** | `day.ts` (+`isSameDay`, `msUntilNextDay`) | Existing helper module |
| Client/transport | Reuse | `createPlannerClient`, `clientId` | As-is |
| Notice, prefs, today, TaskRow | New | `Notice.svelte`, `prefs.ts`, `today.svelte.ts`, `TaskRow.svelte` | Nothing exists. `TaskRow` was planned in `abstractions.md` |
| Acceptance harness | Reuse | `newClient(t)`, fixed `now` | AC-4 seeds a past-day task via `AddTask{day}` |
| Core fakes | Reuse | `memStore` (with `err`), `newService` | Store-failure test per command |
| Benchmarks | **Extend** | `bench_test.go`: `BenchmarkCompleteTaskRPC`, `BenchmarkUndoRPC`, paged `BenchmarkSnapshotRPC` | Tenet 9 budgets |
| `fixedClock` copies | Reuse (no extract) | — | The e2e server needs a *mutable* clock (a different type); the conventions say to extract only at a fourth identical copy |

## Architecture compliance

| Rule | How this design honors it |
|------|---------------------------|
| domain imports nothing from dayplan | `Complete`/`Reopen`/`InRange` use only `time` |
| core never imports adapters/stores/api/Wails | Undo, paging and commands use `domain` only; FieldMask is translated to `*string` in the adapter |
| Stores never import adapters/api/Wails | sqlite is unchanged |
| Adapters talk to `core.Planner` only | Handlers call Planner methods; `toConnectError` is the only error-mapping point |
| Generated code only in connectapi, main.go and tests | The e2e server is under `test/` and imports `connectapi`, `core` and `sqlite` for wiring (allowed for tests by ADR 0010; depguard doesn't restrict `test/`) |
| Wails only in main.go; UI data only via the Connect client | UI changes use `client.ts` only; `Window.Show()` stays as is |
| Plain types at every boundary | `core.UpdateTask` uses `*string`, not FieldMask; `Result`/`Change` are core types |
| Reads never touch disk | Each page filters and sorts the in-memory map (as `Snapshot` does today, `planner.go:75-80`) then seeks past the cursor; `BenchmarkSnapshotRPC` guards the cost at 10k tasks |
| Commands serialised by `mu` | `apply`, history and paging all run under `mu` |
| Optimistic UI, no loading states, no modals | Overlay plus serial queue, notice is `role="status"`, nothing blocks |
| Interface only at plausible seams | No new interfaces. The e2e `faultStore`/`testClock` implement the existing `Store`/`Clock` seams |

## AC → component map

| AC | Components | Test level |
|----|------------|-----------|
| AC-1 | core AddTask, `apply`; adapter | acceptance + core unit |
| AC-2, AC-3 | proto UpdateTask; adapter mask mapping; core UpdateTask, `validTitle` | acceptance (incl. mask cases: title, notes, both, unknown path, empty mask) + core unit |
| AC-4, AC-5 | domain `Complete`/`Reopen`; core Complete/Uncomplete | acceptance + domain table tests |
| AC-6 | core DeleteTask; sqlite soft delete | acceptance |
| AC-7, AC-8, AC-9, AC-10 | core `undo.go`, Undo/Redo; adapter; sqlite undelete | acceptance + core unit (coalescing, cap, store failure) |
| AC-11 | core sentinels; `toConnectError`; protovalidate | acceptance |
| AC-12 | `page.go`; proto paging; adapter | acceptance + core unit + bench |
| AC-13 | TaskList new-task line; TaskStore.add (client id) | e2e |
| AC-14, AC-15 | TaskRow edit; TaskStore.update/remove | e2e |
| AC-16 | TaskRow notes (session coalescing) | e2e |
| AC-17 | TaskList grace set (600 ms, `--grace`); TaskStore.complete | e2e + vitest (store) |
| AC-18 | `InRange` extension; `forDay(day)` reading `store.showCompleted`; prefs | e2e + acceptance-covered by AC-4 data |
| AC-19 | TaskList key Cmd+Backspace | e2e |
| AC-20 | TaskStore undo mirror; App keys | e2e |
| AC-21 | TaskList listbox keys | e2e |
| AC-22 | overlay + queue; e2e `/__e2e/delay` | e2e |
| AC-23 | rollback + Notice; e2e `/__e2e/fail` | e2e + vitest (rollback with fake transport) |
| AC-24 | `today.svelte.ts`; App heading; e2e clock + `page.clock` | e2e + vitest (`msUntilNextDay`) |

## Security considerations
- The app is local only. The API is reached in-process through the Wails asset server; no port
  is opened (`main.go:107`). The e2e server listens on `127.0.0.1` only, exists only under `test/`,
  and is never built into the app, so its `/__e2e/*` endpoints can't ship.
- Input bounds: titles ≤ 1000, notes ≤ 100 000, client_id ≤ 64, task ids are UUIDs,
  page_token ≤ 2048, `edit_session` ≤ 64. All are enforced by protovalidate (CEL on
  `UpdateTaskRequest`) and again in the core. Undo histories are capped per client and in number
  of clients (LRU), so random client_ids can't grow memory without bound.
- The page token is base64 data, not trusted: it is fully parsed and checked against the request's
  range, and a bad one gives InvalidArgument, never a panic.
- A client can undo only its own history (keyed by `client_id`). On one local machine
  `client_id` is a scope, not an authentication boundary. That is acceptable, because every consumer is
  the same local user.
- Notes are rendered as text (Svelte escapes); no HTML or markdown rendering.

## Alternatives considered
### Server-assigned ids with client temp ids — rejected
An optimistic add would show a temp id until the response arrives. Every later op on that task
(complete, edit, delete, undo) would then need to queue on, or be rewritten to, the real id. A
client-chosen UUID is optional, validated and conflict-checked, and makes the UI's op log
trivially correct. UUIDv7 remains the server default.

### Undo as command objects with Do/Undo methods — rejected in favour of before/after task states
ADR 0005 says "Do/Undo". Every mutation in this feature (and the planned move, nest and
postpone) is a change to whole `domain.Task` values. So the generic before/after step provides
Do and Undo for every command with one tested code path, and new commands get undo for free.
ADR 0013 records the refinement.

### Undo stack only in the UI — rejected
It contradicts ADR 0005 and tenet 13: other consumers (a CLI or phone app) would get no undo.

### Notes saved on blur only — rejected
The spec says notes save as the user types. Without a session, each debounced save would be a
separate undo step. `edit_session` coalescing keeps one step per session.

### Snapshot paged by date range (cursor of days) instead of keyset — rejected
A single day can hold any number of tasks, so pages wouldn't be bounded. A keyset on the existing
total order gives exactly-once pages cheaply.

### Undo returns FAILED_PRECONDITION when empty — rejected
The spec (AC-10) requires a no-op success. The UI can't know the server's stack after a restart
anyway.

## Risks & open points
- **The architecture doc contradicts the spec.** `docs/architecture.md:72-73` says completing
  carried-over work moves its day; the approved spec (AC-4, settled) says it never does. The doc is
  updated in this feature, and ADR 0015 records the decision. (Learnings inbox entry added.)
- **Overlay complexity** is the riskiest UI piece. It is covered by vitest store tests with a fake
  router transport (`createRouterTransport`): ordering, rollback with later ops, and event
  interleaving.
- **Undo after another client's change.** Undo restores this client's "before" state, so it
  overwrites the other client's change (a write like any other, as the spec says). It undeletes a
  task another client deleted. This is a known, accepted limitation.
- **Undo of delete when ranks collide.** If a task was added at the end after the delete, it may get
  the same rank. Ties are broken by id (`sortTasks`), so the order stays stable; there is no visible
  problem for this feature.
- **Paging consistency.** Later pages are read at a newer state than page 1. The UI buffers watch
  events during paging and replays every event newer than page 1's revision in order. Events
  carry full task states, so the result converges.
- **Two clocks in e2e.** The browser clock (`page.clock`) and the core test clock must be moved
  together. The helper `setNow(page, iso)` in the e2e fixtures does both.
- **E2E in CI** adds a WebKit install (~1 min) to the macOS job. It runs in the same job, after `make test`.

## Proposed ADRs
- **ADR 0013 — Undo history as before/after steps.** It refines ADR 0005: per-client steps of
  before/after task states (Do = apply after, Undo = apply before), edit-session coalescing, a
  100-step cap, and an empty undo as a no-op. ADR 0005's status line becomes "accepted, refined by 0013".
- **ADR 0014 — Optimistic overlay with client-chosen ids.** It refines ADR 0011 (and records that
  paging satisfies its date-range bound): the UI's base plus
  ordered pending-op overlay with a serial send queue, optional client-chosen task ids (uniqueness
  enforced by the store through `Mutation.Insert`, including soft-deleted rows), and mutation
  responses carrying `revision`. ADR 0011's status line points to it.
- **ADR 0015 — Completion keeps the task's day.** Completing records `completed_at` and never moves
  `day` or `created_at`; views place done tasks by completion date where needed. It reverses
  `docs/architecture.md:72-73`, which is updated.

All three are committed in `docs/adr/` (repo convention, not `BRAIN/decisions`); re-check the highest
number right before writing them.

## Critique log
- Architecture review (ARCH-1..8): all accepted. Removed the adapter unit test (ADR 0010); core depends on `core.Store`, not sqlite; diagrams match the contracts; `Change` dropped in favour of `ChangeEvent`; ID uniqueness enforced by the store via `Mutation.Insert`; mask/size rules moved to CEL; ADR split into 0013/0014/0015 with 0005/0011 status lines updated; paging described as filter+sort+seek.
- API review (API-1..7): all accepted. client_id bounded to 64 everywhere and histories LRU-capped at 64 clients; full CEL rules on `UpdateTaskRequest` (empty mask = INVALID_ARGUMENT); deleted IDs give ALREADY_EXISTS; `id` → `task_id`, UUIDs everywhere; messages written out with doc comments and the `GetSnapshot` comment updated; paging recorded as satisfying ADR 0011's range bound; unchanged `revision` signals "no undo step".
- Not taken: the baseline suggestion that an empty Undo return FAILED_PRECONDITION (spec AC-10 requires a no-op success).
