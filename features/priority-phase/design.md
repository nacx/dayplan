# Design: Priority
Spec: ./spec.md · Exemplar feature: today-list `StartTask`/`StopTask` (`internal/core/planner.go:265-299`, `server.go:119-129`) for the command, and drag-reorder's `stepKind` coalescing (branch `drag-reorder`, `f173687`) for the merged undo run.

## Overview
Priority already exists as data in every layer: `Task.priority` field 7, `domain.Priority`, the
SQLite `priority` column, and the store's encode and decode. Only a command and a view are missing.
This design adds one **intent RPC `SetPriority`** that goes through the usual chain: proto →
connectapi handler → `core.Planner.SetPriority` → `Service.apply`. It also adds a pure domain
transform `Task.WithPriority`.

A run of priority changes becomes one undo step. The core marks each priority step with a new
**step kind** (`stepPriority`) and merges a step into the newest one when both have that kind and
the same task, and nothing else came between them. The client sends no session token. The UI
`UndoMirror` mirrors the same rule, and Undo/Redo **seal** the history so that a later change
starts a new step.

The UI adds:
- an optimistic `setPriority` op in `TaskStore`;
- a `PriorityGlyph`-style dot button in `TaskRow`;
- `p` / Shift+P in `TaskList`'s key table;
- three palette tokens for the dot colors.

Phase is untouched (settled).

## Diagrams

Placement. Legend: solid accent = new, dashed accent = changed, grey = existing, unchanged.
```mermaid
flowchart LR
  classDef new fill:#fde3d6,stroke:#f2541b,stroke-width:2px
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999,color:#555
  subgraph UI["ui/"]
    TL["TaskList.svelte<br/>p / Shift+P, footer"]:::changed
    TR["TaskRow.svelte<br/>priority dot button"]:::changed
    PR["lib/priority.ts<br/>nextPriority, priorityLabel"]:::new
    TS["TaskStore<br/>setPriority op, UndoMirror kind+seal"]:::changed
    TK["tokens.css<br/>--priority-*"]:::changed
  end
  subgraph Contract["api/"]
    P["planner.proto<br/>SetPriority RPC + messages"]:::changed
  end
  subgraph Adapter["internal/adapter/connectapi"]
    H["Server.SetPriority"]:::new
    C["convert.go priorityFromProto"]:::changed
  end
  subgraph Core["internal/core"]
    PL["Planner.SetPriority / Service.SetPriority"]:::new
    U["undo.go stepKind, sealed"]:::changed
    A["Service.apply"]:::existing
    CS["core.Store (seam)"]:::existing
  end
  subgraph Domain["internal/domain"]
    D["Task.WithPriority, Priority.Valid"]:::new
  end
  subgraph Store["internal/store/sqlite"]
    S["sqlite.Store"]:::existing
  end
  TL --> TS
  TL -->|onpriority callback| TR
  TL --> PR
  TR --> PR
  TS -->|generated client| P
  P --> H
  H --> C
  H --> PL
  PL --> D
  PL --> A
  A --> U
  A --> CS
  S -.->|implements| CS
  S --> D
```

Interfaces and implementations.
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +SetPriority(ctx, SetPriority) (Result, error)
  }
  class Service {
    +SetPriority(ctx, SetPriority) (Result, error)
    -apply(ctx, ClientID, step, bool) (ChangeEvent, error)
  }
  class SetPriority {
    +Client ClientID
    +ID domain.ID
    +Priority domain.Priority
  }
  class step {
    before, after
    session string
    kind stepKind
    taskID domain.ID
  }
  class history {
    undo, redo []step
    sealed bool
    +push(step)
    +seal()
  }
  class Server {
    +SetPriority(ctx, *connect.Request) (*connect.Response, error)
  }
  Service ..|> Planner
  Server --> Planner : uses
  Service --> SetPriority
  Service --> history : apply pushes
  history --> step
```

Happy path (AC-1, AC-5, AC-10): a `p` press, then a second press merging into the same undo step.
```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList
  participant TS as TaskStore
  participant API as connectapi.Server
  participant SV as core.Service
  participant H as history
  participant DB as sqlite.Store
  U->>TL: keydown "p" (row selected, no text field)
  TL->>TS: setPriority(id, nextPriority(p, +1))
  TS->>TS: #intent → #push (view shows new dot this frame), UndoMirror.record(kind priority)
  TS->>API: SetPriority{client_id, task_id, priority}
  API->>SV: SetPriority{Client, ID, Priority}
  SV->>SV: validClient, Priority.Valid, get(id)
  alt old.Priority == priority
    SV-->>API: Result{old, revision unchanged}
    API-->>TS: unchanged revision → mirror.unchanged()
  else changed
    SV->>SV: t = old.WithPriority(p, now), st = change(...), st.kind = stepPriority
    SV->>DB: Apply(Upsert t)
    SV->>H: push(st): merges into top if top.kind==stepPriority && same task && !sealed && redo empty
    SV-->>API: Result{t, revision+1} (publish → WatchChanges)
    API-->>TS: SetPriorityResponse → mirror.confirmed
  end
```

Failure path (AC-14).
```mermaid
sequenceDiagram
  participant TS as TaskStore
  participant API as connectapi.Server
  participant SV as core.Service
  participant DB as sqlite.Store
  TS->>API: SetPriority
  API->>SV: SetPriority
  SV->>DB: Apply
  DB-->>SV: error
  SV-->>API: error (state and history unchanged)
  API-->>TS: CodeInternal
  TS->>TS: drop op, mirror.failed(), notice ROLLBACK_NOTICE, #settle (old dot back)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `SetPriority` RPC, `SetPriorityRequest/Response` | `api/dayplan/v1/planner.proto` | new | The intent contract, validated by protovalidate |
| `UpdateTaskRequest.edit_session` doc | `api/dayplan/v1/planner.proto` | changed | Says that Undo/Redo end a session's step |
| `Priority.Valid`, `Task.WithPriority` | `internal/domain/task.go` | new | Range rule; pure transform (Priority + UpdatedAt only) |
| `SetPriority` command, `Planner.SetPriority` | `internal/core/core.go` | new | Core API |
| `Service.SetPriority` | `internal/core/planner.go` | new | Validate, lock, get, no-op check, build step, `apply` |
| `stepKind`, `step.kind`, `history.sealed`/`seal` | `internal/core/undo.go` | changed | Merge a run of priority steps; Undo/Redo end any run |
| `Service.Undo/Redo` | `internal/core/planner.go` | changed | Call `h.seal()` after a successful undo/redo |
| `Server.SetPriority`, `priorityFromProto` | `internal/adapter/connectapi` | new | Handler and mapping (unknown value → `ErrInvalid`) |
| `nextPriority`, `priorityLabel` | `ui/src/lib/priority.ts` | new | Cycle math (`(p + dir + 4) % 4`) and the "none/low/medium/high" names |
| `TaskStore.setPriority`, `UndoMirror` kind + seal | `ui/src/lib/stores/tasks.svelte.ts` | changed | Optimistic op; prediction mirror of the core's new merge rule |
| Priority dot | `ui/src/lib/components/TaskRow.svelte` | changed | Dot button after the title; `onpriority` prop |
| `p` / `P` keys, footer hint, wiring | `ui/src/lib/components/TaskList.svelte` | changed | Key table and `onpriority` wiring |
| `--priority-low/med/high` | `ui/src/styles/tokens.css` | changed | Colors, light and dark |
| shared acceptance helpers | `test/acceptance/harness` | changed (extract) | `Add`, `Complete`, `Uncomplete`, `Undo`, `Redo`, `Watch` moved from the per-feature copies |
| `harness.Stack` / `NewStack` / `Restart` | `test/acceptance/harness` | new | Reopen the same SQLite file under a new store + core + handler (AC-3) |
| ADR 0013 amendment | `docs/adr/0013-undo-steps.md` | changed | The kind-based coalescing rule and sealing |
| docs | `docs/architecture.md`, `docs/design.md` | changed | The SetPriority command and the undo run rule; the dot glyph |

## Interfaces & contracts

### Domain (`internal/domain/task.go`)
```go
// Valid reports whether p is one of the defined priorities.
func (p Priority) Valid() bool { return p >= PriorityNone && p <= PriorityHigh }

// WithPriority returns t with priority p, updated at the given instant. Nothing else changes.
func (t Task) WithPriority(p Priority, at time.Time) Task {
	t.Priority = p
	t.UpdatedAt = at
	return t
}
```

### Core (`internal/core/core.go`)
```go
// In Planner:
// SetPriority sets a task's priority. Setting the priority it already has is a no-op: it
// records no undo step and returns the current revision. Consecutive priority changes to the
// same task by the same client, with no other step, undo or redo in between, are one undo step.
SetPriority(ctx context.Context, cmd SetPriority) (Result, error)

// SetPriority is the command to set a task's priority.
type SetPriority struct {
	Client   ClientID
	ID       domain.ID
	Priority domain.Priority
}
```

### Core service (`internal/core/planner.go`)
```go
func (s *Service) SetPriority(ctx context.Context, cmd SetPriority) (Result, error) {
	// validClient(cmd.Client); !cmd.Priority.Valid() → fmt.Errorf("%w: unknown priority %d", ErrInvalid, …)
	// mu.Lock; old, err := s.get(cmd.ID) (ErrNotFound)
	// old.Priority == cmd.Priority → Result{old, s.revision}, nil (no apply)
	// t := old.WithPriority(cmd.Priority, s.clock.Now())
	// st := change(t.ID, &old, &t); st.kind = stepPriority
	// ev, err := s.apply(ctx, cmd.Client, st, true) → "persist task: %w"
}
```
`setPhase` is not reused: it can't set a step kind, and widening it for one caller isn't worth it.

### Undo (`internal/core/undo.go`)
The names match drag-reorder's, so the two branches merge trivially:
```go
// stepKind is the intent a step records, as far as coalescing needs to tell them apart.
type stepKind int

const (
	stepOther    stepKind = iota // any intent that never coalesces on its own
	stepUpdate                   // UpdateTask: coalesces by edit session
	stepPriority                 // SetPriority: consecutive changes to one task coalesce
)

type step struct {
	before, after map[domain.ID]*domain.Task
	session       string
	kind          stepKind
	taskID        domain.ID
}

type history struct {
	undo, redo []step
	sealed     bool   // set by Undo/Redo: the next push never merges
	used       uint64
}

// push merges s into the newest step when merges(top, s) holds; otherwise it appends (clearing
// redo, capped at historyLimit). It always clears sealed.
func (h *history) push(s step)

// merges reports whether s coalesces into top. This is the single merge predicate; it is written
// to absorb drag-reorder's stepMove unchanged:
func (h *history) merges(top, s step) bool {
	if h.sealed || len(h.redo) > 0 || top.kind != s.kind || top.taskID != s.taskID {
		return false
	}
	switch s.kind {
	case stepUpdate /*, stepMove */ :
		return s.session != "" && top.session == s.session
	case stepPriority:
		return true
	default:
		return false
	}
}

// seal makes the next push start a new step.
func (h *history) seal()
```
`inverse()` carries `kind`. `UpdateTask` sets `st.kind = stepUpdate`.

Sealing applies to every kind. A notes edit session (and, once drag-reorder lands, a keyboard move
run) stops merging after an undo or redo. Today it already stops after an undo (because redo is
non-empty), but not after a redo. This is a stricter and safer rule, and it is recorded as an
amendment to ADR 0013 (see Proposed ADRs).

### Adapter (`internal/adapter/connectapi`)
```go
// convert.go: the inverse of priorityToProto. An unmapped value is ErrInvalid (the core never
// trusts the validator alone).
func priorityFromProto(p dayplanv1.Priority) (domain.Priority, error)

// server.go, modelled on StartTask (:119-129):
func (s *Server) SetPriority(ctx context.Context,
	req *connect.Request[dayplanv1.SetPriorityRequest]) (*connect.Response[dayplanv1.SetPriorityResponse], error)
```

### Acceptance harness (`test/acceptance/harness`)
```go
// Stack is the real stack on one SQLite file; Restart closes the store and core and reopens them
// on the same file, as a relaunch of the app would.
type Stack struct{ /* path, clock, opts, client */ }
func NewStack(t testing.TB, clock core.Clock, opts ...core.Option) *Stack
func (s *Stack) Client() dayplanv1connect.PlannerServiceClient
func (s *Stack) Restart(t testing.TB) dayplanv1connect.PlannerServiceClient
```
`NewClientWith` becomes a thin wrapper over `NewStack(...).Client()`, so existing tests are unchanged.

### UI
```ts
// ui/src/lib/priority.ts
export type Direction = 1 | -1;
/** The next priority in the cycle none → low → medium → high → none (dir 1), or backwards. */
export function nextPriority(p: Priority, dir: Direction): Priority;
/** "none" | "low" | "medium" | "high", for accessible names and tooltips. */
export function priorityLabel(p: Priority): string;

// tasks.svelte.ts
type Op = … | { kind: "setPriority"; id: string; priority: Priority };
type Step = { id; kind: Op["kind"]; before?; after?; session? };   // UndoMirror; kind set from op.kind in #intent (drag-reorder's shape)
class TaskStore { setPriority(id: string, priority: Priority): void }
// #call: case "setPriority" → client.setPriority({ clientId, taskId: op.id, priority: op.priority })
// #predict: case "setPriority" → same priority ? view : { ...t, priority }
// UndoMirror.record: the TS twin of history.merges: !sealed && !redo.length && same id && same
//   kind && (kind "update" with the same non-empty session, or kind "setPriority").
//   undo()/redo() set sealed. record() clears it, saving the previous value; back() (unchanged /
//   failed) restores it, because the core clears sealed only when it actually pushes a step.

// TaskRow.svelte: new prop
onpriority: () => void;
```

TaskRow markup: a `<button type="button" class="glyph priority" class:quiet={none} tabindex="-1"
aria-label="Priority: {label}" title="Priority: {label}" data-priority={label}>` placed right after
the title, before the "In progress" tag and the notes glyph. Its onclick does `e.stopPropagation();
onpriority()`, like the check button, so the title is not edited and the selection doesn't change.
Inside is a 14×14 SVG circle:
- with a priority, a filled `r=4` circle in `var(--priority-<level>)`;
- with no priority, a stroked `r=4` ring in `--text-faint`. The existing `.quiet` rules reveal it on
  `.row:hover` and `.row.selected` (opacity 0 otherwise, still occupying its slot, so the title
  never shifts).

Completed rows dim the dot with the rest of the row.

TaskList:
- `case "p"`: `cyclePriority(selectedId, 1)`.
- `case "P"`: when `e.shiftKey`, `cyclePriority(selectedId, -1)`.
- Both need a selected task.
- The footer adds `<span><kbd>p</kbd> priority</span>` after `s start`.
- `cyclePriority(id, dir)` reads the store's task and calls `store.setPriority(id, nextPriority(t.priority, dir))`.

Tokens (light / dark):
- `--priority-low` is `#a1a1aa` / `#6b6b73`, grey.
- `--priority-med` is `#d99a0b` / `#f2b33d`, amber, distinct from the orange accent.
- `--priority-high` is `#d33a2c` / `#ff6b5e`, red.

`--error` is not reused, so its "only on failure" meaning stays intact.

## API design
In `api/dayplan/v1/planner.proto`, the RPC goes after `StopTask` and the messages after `StopTaskResponse`:
```proto
  // SetPriority sets the priority of a task; PRIORITY_UNSPECIFIED clears it (no priority).
  // Setting the priority a task already has is a no-op: it records no undo step and returns the
  // unchanged revision. Consecutive changes to the same task by the same client, with no other
  // command, Undo or Redo by that client in between (changes by other clients and no-op calls
  // don't break the run), are undone as one step.
  // Errors: INVALID_ARGUMENT, NOT_FOUND for an unknown or deleted task.
  rpc SetPriority(SetPriorityRequest) returns (SetPriorityResponse) {
    option (google.api.http) = {
      post: "/v1/tasks/{task_id}:setPriority"
      body: "*"
    };
  }

// SetPriorityRequest sets or clears the priority of a task.
message SetPriorityRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task whose priority changes.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // New priority, required; PRIORITY_UNSPECIFIED clears it (no priority). Omitting the field is
  // INVALID_ARGUMENT.
  optional Priority priority = 3 [
    (buf.validate.field).required = true,
    (buf.validate.field).enum.defined_only = true
  ];
}

// SetPriorityResponse is the outcome of SetPriority.
message SetPriorityResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the task already had that priority (no undo step).
  uint64 revision = 2;
}
```
| RPC | HTTP | Errors | AuthZ |
|---|---|---|---|
| SetPriority | `POST /v1/tasks/{task_id}:setPriority`, body `*` | INVALID_ARGUMENT (client_id, task_id not a UUID, priority omitted or undefined); NOT_FOUND (unknown or deleted task); INTERNAL (store failure) | none (local app, no auth model) |

The custom verb is lowerCamelCase (AIP-136), consistent with the project's lowerCamelCase multi-word path segments (`/v1/pendingCount`).
`priority` uses explicit presence (`optional`) with `required` plus `defined_only`. An explicit
UNSPECIFIED is accepted as "none", while an omitted field (a TS init object without `priority`, or a
REST body without it) is INVALID_ARGUMENT instead of a silent clear. Presence can't be added later
without failing `buf breaking`. This is the first enum-typed request field, and it sets the pattern.
The API reviewer checked it with the pinned buf 1.75.0 (lint, format, breaking) and protovalidate
v1.4.0 at runtime: omitted → rejected, UNSPECIFIED/HIGH → accepted, 7 → rejected. The handler
still reads `req.Msg.GetPriority()`.

The same change amends the `UpdateTaskRequest.edit_session` comment to say "…form one undo step;
an Undo or Redo by that client ends the session's step", so the documented contract matches the
seal rule. The change is additive: `buf breaking`
should be clean. Run `make gen` and commit Go, OpenAPI and TS.

## Data model & migrations
None. The `priority INTEGER NOT NULL DEFAULT 0` column, the upsert and the decode already exist
(`store.go:109,149,182,215`), and `store_test.go` already round-trips it. No store change.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Command write path (persist, memory, undo, publish) | reuse | `Service.apply` | The single write path; undo/redo and the change event come for free |
| Lookup and NotFound, client check | reuse | `Service.get`, `validClient` | As every intent |
| No-op contract | reuse | early `Result{old, s.revision}` (`planner.go:231`) | Same contract as Complete/Start |
| Priority range rule | new | `domain.Priority.Valid` | Used by the core. The store keeps its own check on the scanned `int` before the int8 conversion (`store.go:215-218`): a typed `Valid()` can't replace it, because the conversion wraps first |
| Undo coalescing | extend | `step`/`history.push` gains `kind` + `sealed` | Same shape as drag-reorder's `stepKind`; no client-side session |
| Proto ↔ domain priority | extend | `convert.go` gains `priorityFromProto` next to `priorityToProto` | Mappers live there |
| Optimistic op, rollback, notice | reuse | `TaskStore.#intent/#push/#send` | ADR 0014 |
| UndoMirror | extend | kind + seal, mirroring the core rule | A prediction mirror must change with its Go rule (conventions) |
| Enum cycling in UI | new | `ui/src/lib/priority.ts` | `NEXT` in TaskList (`:156`) is a private phase map; nothing to share |
| Quiet glyph reveal | reuse | `.glyph`, `.quiet` CSS in TaskRow | Same hover/selected reveal as disclosure and delete |
| Acceptance helpers (add, complete, uncomplete, undo, redo, watch) | **extract** | `test/acceptance/harness` exported funcs | Conventions: "the next feature that needs one moves them into the harness and migrates both" (today-list, dock-badge). This feature needs them. drag-reorder's `test/acceptance/drag-reorder/helpers_test.go` is migrated by whichever branch merges second |
| Restart on the same DB | new | `harness.Stack.Restart` | Nothing reopens a database today; AC-3 needs it |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Domain imports nothing | `Valid`/`WithPriority` are pure |
| Core never imports api/adapters | The command uses domain types; proto mapping is in connectapi |
| Single write path | `SetPriority` → `apply` |
| Two-layer validation | `defined_only` in the proto, `Priority.Valid` in the core, plus `priorityFromProto` errors |
| Core depends only on its seams | `apply` writes through `core.Store`; sqlite implements it (diagram) |
| Accepted ADRs describe the code | ADR 0013 amended in the same change as `push` |
| Intent RPCs, 1:1 with undo (ADR 0011/0013) | One RPC, one command; a merged run is still one undo entry by the documented rule |
| Optimistic UI canonical (ADR 0014) | `setPriority` op through `#intent` |
| Prediction mirrors move together | `UndoMirror` and `history.push` change in the same slice, with cross-checked tests (`fakeCore` gets the same rule) |
| Tokens only, motion rules | New tokens; no animation beyond the existing 120 ms opacity on `.quiet` |
| Docs on every proto element | All three elements documented; `buf lint` COMMENTS |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 set via API, nothing else changes | proto, handler, Service.SetPriority, WithPriority | acceptance; domain unit |
| AC-2 every level | priorityFromProto, Valid | acceptance |
| AC-3 survives restart | store (existing), `harness.Stack.Restart` | acceptance |
| AC-4 undo/redo | apply, history | acceptance; core unit (`TestUndoRedoEachIntent` row) |
| AC-5 run is one step; interleaving splits | `stepPriority`, `push`, `seal` | acceptance; undo/core unit |
| AC-6 same priority no-op | Service.SetPriority early return | acceptance; core unit |
| AC-7 invalid requests (incl. priority omitted) | protovalidate, Valid, get | acceptance (errors table) |
| AC-8 other clients see it | publish/WatchChanges | acceptance |
| AC-9 completion keeps priority | Complete/Reopen (unchanged) | acceptance |
| AC-10 p / Shift+P | TaskList, priority.ts, TaskStore | e2e; priority.ts unit |
| AC-11 click ring/dot | TaskRow | e2e |
| AC-12 accessible names, distinct colors | TaskRow, tokens | e2e |
| AC-13 UI undo of a run | TaskStore, UndoMirror, core | e2e; store unit (mirror merge + seal) |
| AC-14 optimistic + rollback | TaskStore | store unit (vitest); e2e optional via `failNextWrites` |
| AC-15 footer hint | TaskList | e2e |

## Security considerations
A local-only app with no auth model. The new input surface is one enum (`defined_only`,
re-checked in the core), one UUID and the client id, which use the existing validation. No new
storage, no new strings stored, and no change to the API's network exposure (`apphttp.Route`).

## Alternatives considered
### Client-sent `priority_session` (like drag-reorder's `move_session`) — rejected
Every press of `p` and every click merges, so the UI would only invent a token the server can
derive. The extra proto field adds API surface, and a stale session could merge across unrelated
actions. A server-side kind gives "nothing in between" exactly.

### Priority via `UpdateTask` field mask — rejected
ADR 0011 keeps UpdateTask for free-text fields. Priority is an intent with its own undo semantics.

### One undo step per press — rejected by the user (settled)
It is the simpler option, but three presses would need three Cmd+Z.

### Reuse `--error` for high — rejected
design.md keeps the error red for failures only.

### Session string `"priority:"+id` without a kind — rejected
It could collide with a client's arbitrary `edit_session` on the same task and merge a notes edit
with a priority change.

## Risks & open points
- **Merge with drag-reorder.** Both branches add `stepKind` and `step.kind` (same names) and a
  kind on the UI `Step` (same shape: `Op["kind"]`, required). The merge predicate differs: theirs
  keeps the outer `s.session != ""` guard, ours moves it into the per-kind `merges` switch. Whichever
  lands second adds the other's case to `merges` and to `UndoMirror.record` (`stepMove` / "move"
  joins the session-based case). **Sealing also changes drag-reorder's move runs** (no merge after a
  redo): the second branch updates drag-reorder's tests and mirror tests for that, and only one ADR
  0013 amendment lands. The harness helper extraction may also touch files drag-reorder edits.
- **Seal changes a notes edge case.** After a redo, the next notes keystroke starts a new step
  instead of merging into the redone one. This is arguably a fix; it is covered by a unit test and
  by a vitest case (including a failed or no-op record after a seal, which must keep it sealed).
- **ADR numbering.** No ADR is proposed. drag-reorder's branch carries an ADR 0016 that collides
  with main's 0016. This is not ours to fix, but noted for the learn phase.
- Dot colors need a visual check in light and dark on the real app.

## Proposed ADRs
**Amend ADR 0013 (undo steps)** in `docs/adr/0013-undo-steps.md`, committed with the core change.
It is an amendment rather than a new number, because the rule it changes lives there, and that
also avoids the parallel ADR numbering clash. The amended Decision says:
- Consecutive steps coalesce only when they have the same kind and the same task, there is nothing
  to redo, and the history is not sealed.
- Updates (and moves) also need the same non-empty session.
- Priority changes need nothing more.
- Undo and Redo seal the history, so the next step never merges.
- Any other step, undo or redo ends a run.

`docs/architecture.md` keeps a one-line summary.
