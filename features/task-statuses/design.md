# Design: More status values for tasks
Spec: ./spec.md · Exemplar feature: priority-phase `SetPriority` end to end (squash `4a1676e`, #26; sub-commits `4e6f1ed` acceptance, `7aacf72` optimistic store + undo mirror, `fc24da0` dot and keys). Popover hosting copies `LinkPopover` in `TaskList.svelte:185,425-433,785-793`.

## Overview
The three waiting statuses are new values of the existing `Phase`, in every layer: proto `Phase` 4–6, domain `Phase` 3–5, and the same integer column in SQLite. Every rule that decides "open or not" already goes through `Done()`: carry-over (`InRange`), `Pending`, `Blocked`, the subtask cascade in `Service.tree`, and the UI's `isDone`. Waiting tasks therefore behave as open with no change to those rules (AC-8, AC-9, AC-10).

One new intent RPC, `SetPhase`, sets any phase (ADR 0011). It mirrors `SetPriority`'s validation and no-op rule. Its step is `stepOther`, which never merges, and it returns `upserted` like `StartTask`, because a change into or out of Done cascades. The existing Start, Stop, Complete and Uncomplete RPCs are unchanged. Their predicates already give AC-7.

On the UI side:
- A pure status table (`lib/status.ts`) names the six statuses: order, labels, tag and glyph.
- `TaskRow` draws the waiting glyph and tag from the table.
- A new `StatusMenu` (on an extended `Popover`) is the picker. `TaskList` and `CalendarGrid` host it, the way `TaskList` hosts `LinkPopover`.
- `TaskStore` gains an optimistic `setPhase` op, so rollback and the undo mirror come for free.

There are no schema changes and no migration. The only store change is the read range check.

## Diagrams

Placement. Legend: green solid = new, amber dashed = changed, grey = existing (unchanged).
```mermaid
flowchart LR
  classDef new fill:#e6f4ea,stroke:#1e8e3e,stroke-width:2px
  classDef changed fill:#fff4e5,stroke:#e8710a,stroke-dasharray:4 3
  classDef existing fill:#f1f3f4,stroke:#9aa0a6
  subgraph UI["ui/"]
    status["lib/status.ts (STATUSES)"]:::new
    menu["StatusMenu.svelte"]:::new
    pop["Popover.svelte (+role, +restore)"]:::changed
    row["TaskRow.svelte (glyph, tag, contextmenu)"]:::changed
    hosts["TaskList / CalendarGrid / DayCell (⇧S, host)"]:::changed
    actions["actions.ts rowActions.setPhase"]:::changed
    store["stores/tasks.svelte.ts op setPhase"]:::changed
  end
  subgraph API["api/ (contract)"]
    proto["Phase 4-6 · SetPhase RPC"]:::changed
  end
  subgraph Adapter["internal/adapter/connectapi"]
    conv["convert.go phaseFromProto/ToProto"]:::changed
    srv["server.go SetPhase"]:::changed
  end
  subgraph Core["internal/core"]
    planner["Planner.SetPhase"]:::changed
    tree["Service.tree cascade"]:::existing
  end
  subgraph Domain["internal/domain"]
    phase["Phase.Valid · Task.WithPhase"]:::changed
  end
  subgraph Store["internal/store/sqlite"]
    sq["store.go read check (wide int bound)"]:::changed
  end
  corestore["core.Store (port)"]:::existing
  hosts --> menu --> pop
  hosts --> row --> status
  menu --> status
  hosts --> actions --> store -->|client.ts| proto
  proto --> srv --> conv
  srv --> planner --> phase
  planner --> tree
  planner --> corestore
  sq -. implements .-> corestore
```

Interfaces and implementations touched (Go side, then UI side).
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +SetPhase(ctx, SetPhase) (Result, error)
  }
  class Service {
    +SetPhase(ctx, SetPhase) (Result, error)
    -setPhase(ctx, client, id, applies, to) (Result, error)
  }
  class SetPhase {
    +Client ClientID
    +ID domain.ID
    +Phase domain.Phase
  }
  class Task {
    +WithPhase(p Phase, at time.Time) Task
    +Done() bool
  }
  class Phase {
    +Valid() bool
  }
  class PlannerServiceHandler {
    <<interface>>
    +SetPhase(ctx, Request~SetPhaseRequest~) (Response~SetPhaseResponse~, error)
  }
  class Server
  Service ..|> Planner
  Server ..|> PlannerServiceHandler
  Server --> Planner : SetPhase
  Service --> SetPhase
  Service --> Task : WithPhase
  Task --> Phase
  class TaskStore {
    +setPhase(id string, phase Phase) void
  }
  class RowActions {
    +setPhase(t Task, phase Phase) void
    +cycle(t Task) void
  }
  class StatusMenu {
    +task Task
    +anchor HTMLElement
    +restore HTMLElement
    +onchoose(phase Phase) void
    +onclose() void
  }
  RowActions --> TaskStore : setPhase
  StatusMenu --> Popover
```

Happy path, AC-12: Shift+S, then 4.
```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList
  participant SM as StatusMenu
  participant RA as rowActions
  participant TS as TaskStore
  participant API as PlannerService (Connect)
  participant P as core.Service
  U->>TL: Shift+S (row selected, no text field)
  TL->>SM: mount {task, anchor=.check, restore=row li}
  SM->>SM: focus the current status item (roving focus)
  U->>SM: "4"
  SM->>TL: onchoose(PHASE_WAITING_FOR_REVIEW), unmount (focus → row)
  TL->>RA: setPhase(task, WAITING_FOR_REVIEW)
  RA->>TS: setPhase(id, phase)
  TS->>TS: overlay op {kind:"setPhase"} → row repaints (≤1 frame)
  TS->>API: SetPhase(client_id, task_id, phase)
  API->>P: SetPhase(cmd)
  P->>P: validClient, Valid, get, no-op?, WithPhase, apply(change, record) → tree cascade
  P-->>API: Result{task, revision, upserted}
  API-->>TS: SetPhaseResponse
  TS->>TS: reconcile, record UndoMirror step
```

Failure path, AC-19 (and AC-4 at the API).
```mermaid
sequenceDiagram
  participant SM as StatusMenu
  participant TS as TaskStore
  participant API as PlannerService
  participant P as core.Service
  SM->>TS: setPhase(id, NEEDS_FOLLOW_UP) (via rowActions)
  TS->>TS: optimistic overlay
  TS->>API: SetPhase
  alt protovalidate: phase UNSPECIFIED / undefined
    API-->>TS: INVALID_ARGUMENT
  else store write fails / unknown task
    API->>P: SetPhase
    P-->>API: error (ErrNotFound → NOT_FOUND, store error → INTERNAL)
    API-->>TS: error
  end
  TS->>TS: drop overlay op → row reverts, ROLLBACK_NOTICE "Couldn't save — change reverted"
```

Status transitions. Each arrow is a user action; a status can also be set directly from any other status with the picker.
```mermaid
stateDiagram-v2
  direction LR
  Todo --> Doing: Space / s
  Doing --> Done: Space / x
  Doing --> Todo: s
  Done --> Todo: Space / x
  Done --> Doing: s
  Todo --> Done: x
  Waiting --> Doing: Space / s
  Waiting --> Done: x
  state Waiting {
    Feedback
    Review
    FollowUp
  }
  note right of Waiting: entered only via the picker (⇧S, right-click on the check, a click on the tag)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `enum Phase`, `rpc SetPhase`, `SetPhaseRequest/Response` | `api/dayplan/v1/planner.proto` | changed | three values; the intent RPC; regenerated Go, TS, OpenAPI |
| `Phase` consts, `Phase.Valid`, `Task.WithPhase` | `internal/domain/task.go` | changed | pure rules for setting any phase (completion time, clearing CWP) |
| `core.SetPhase` command, `Planner.SetPhase`, `Service.SetPhase` | `internal/core/core.go`, `planner.go` | changed | validate, no-op, one `stepOther` step through `apply` (cascade from `tree`) |
| read check | `internal/store/sqlite/store.go:275-277` | changed | raise the bound on the scanned `int` to `PhaseFollowUp` |
| `phaseToProto` / new `phaseFromProto`, `Server.SetPhase` | `internal/adapter/connectapi/convert.go`, `server.go` | changed | mapping + handler, `upserted` like StartTask |
| `STATUSES`, `statusInfo`, `isWaiting` | `ui/src/lib/status.ts` | new | the six statuses: phase, number, name, tag, glyph key |
| `setPhase` op + method | `ui/src/lib/stores/tasks.svelte.ts` | changed | Op `{kind:"setPhase"}`; a `#expected` case (`:820-899`) mirroring `domain.Task.WithPhase` (completedAt, completedWithParent; `NONE` when unchanged), after which the existing `cascade` mirror covers subtasks; `#call` case; `UndoMirror.#merges` unchanged (new kind never merges) |
| `rowActions.setPhase` | `ui/src/lib/actions.ts` | changed | `setStatus` and `setPhase` share one inner helper `transition(task, send, nextIsDone)` holding the grace and parent-grace handling (`actions.ts:72-80`); the private `statusOf` already maps waiting → "open", so `cycle`/`s`/`x` need no change |
| `Popover` | `ui/src/lib/components/Popover.svelte` | changed | optional `role` (default `"dialog"`) and `restore` (focus target on close, default `anchor`) |
| `StatusMenu` | `ui/src/lib/components/StatusMenu.svelte` | new | the picker inside `<Popover role="menu" label="Status of {title}">`: six `menuitemradio` items with roving focus, 1–6 / ↑↓ / Enter / click; Esc via Popover |
| `TaskRow` | `ui/src/lib/components/TaskRow.svelte` | changed | status from the table → `data-status`, glyph, tag (button for waiting), `aria-description`, tooltip; `oncontextmenu` on the check; ignore Ctrl+click in `onclick` |
| `TaskList`, `CalendarGrid`, `DayCell` | `ui/src/lib/components/` | changed | `case "S"`, `statusing` state + close effects, mount outside `PageTrack`, `onstatus` callback, hints |
| tokens | `ui/src/styles/tokens.css` | unchanged | option A needs no new token |
| docs | `docs/design.md` keys table (:117-155), proto doc comments | changed | ⇧S, right-click, statuses |

## Interfaces & contracts

**Go: domain** (`internal/domain/task.go`; iota order kept, new values appended):
```go
const (
	PhaseTodo Phase = iota
	PhaseDoing
	PhaseDone
	PhaseWaitingFeedback // waiting for feedback
	PhaseWaitingReview   // waiting for review
	PhaseFollowUp        // needs follow-up
)

// Valid reports whether p is one of the defined phases.
func (p Phase) Valid() bool { return p >= PhaseTodo && p <= PhaseFollowUp }

// WithPhase returns t set to phase p at the given instant. PhaseDone is Complete(at). Any other
// phase clears CompletedAt (reopening a done task) and CompletedWithParent. Day and CreatedAt
// never change. The caller rejects !p.Valid() and handles p == t.Phase (a no-op).
func (t Task) WithPhase(p Phase, at time.Time) Task
```

**Go: core** (`internal/core/core.go`):
```go
// SetPhase is the command to set a task's phase (status) to any defined value.
type SetPhase struct {
	Client ClientID
	ID     domain.ID
	Phase  domain.Phase
}

// in Planner:
// SetPhase sets the task's phase. Setting the phase it already has is a no-op (no undo step,
// no event, unchanged revision). Errors: ErrInvalid (client, undefined phase), ErrNotFound.
SetPhase(ctx context.Context, cmd SetPhase) (Result, error)
```
`Service.SetPhase` = `validClient` → `!cmd.Phase.Valid()` ⇒ `ErrInvalid` → then reuse the existing `setPhase(ctx, client, id, applies, to)` helper (`planner.go:356`) with `applies = old.Phase != cmd.Phase` and `to = func(t, at) { return t.WithPhase(cmd.Phase, at) }`. It records one `stepOther` step, which never merges, and `apply` runs `tree`. No new undo kind. The result carries `upserted` the same way StartTask's does.

**Store:** the check at `store.go:275-277` stays on the scanned `int` (the conversion to `int8` at :279 wraps, so a typed `Valid()` can't replace it; conventions.md, Go): `if phase < int(domain.PhaseTodo) || phase > int(domain.PhaseFollowUp) { … }`. The write is unchanged.

**Adapter** (`convert.go`): add the three entries to `phaseToProto`, plus
```go
// phaseFromProto maps a proto phase to the domain; UNSPECIFIED or unknown → core.ErrInvalid.
func phaseFromProto(p dayplanv1.Phase) (domain.Phase, error)
```
`Server.SetPhase` follows `Server.SetPriority` (`server.go:163-182`): `phaseFromProto`, then `planner.SetPhase`, then a response with `task`, `revision` and `upserted` (as `StartTask`, `server.go:131-145`).

**UI** (TypeScript):
```ts
// ui/src/lib/status.ts (pure; imports only generated types)
export type StatusInfo = {
  phase: Phase;          // generated enum
  key: "todo" | "doing" | "feedback" | "review" | "followup" | "done";
  name: string;          // "Waiting for review": aria-description, tooltip, menu label
  tag: string;           // "" | "In progress" | "Feedback" | "Review" | "Follow-up"
};
export const STATUSES: readonly StatusInfo[]; // picker order; index + 1 is the number key
export function statusInfo(phase: Phase): StatusInfo;
export function isWaiting(phase: Phase): boolean;

// TaskStore (tasks.svelte.ts)
setPhase(id: string, phase: Phase): void; // Op {kind: "setPhase"; id; phase}; #expected mirrors WithPhase; no-op when equal

// rowActions (actions.ts)
setPhase(t: Task, phase: Phase): void;    // shares transition() with setStatus (grace on Done, parent grace)

// Popover.svelte props (additive)
{ anchor: HTMLElement; onclose: () => void; label: string; role?: "dialog" | "menu"; restore?: HTMLElement; children: Snippet }

// StatusMenu.svelte props
{ task: Task; anchor: HTMLElement; restore: HTMLElement; onchoose: (phase: Phase) => void; onclose: () => void }

// TaskRow.svelte: new optional prop
onstatus?: (anchor: HTMLElement) => void; // right-click / Ctrl+click on the check, click on a waiting tag
```

**Hosting.** `TaskList` and `CalendarGrid` each hold `statusing: { id: string; anchor: HTMLElement; restore: HTMLElement } | null`.
- **Opening:** `Shift+S` (`case "S"`) on the selected task resolves the anchor to `#task-{id}{suffix} .check` (in the calendar, `suffix` is `-{dayKey}` for echo rows) and `restore` to the row `li`. `onstatus` selects the task first.
- **Closing:** the menu closes when the selection changes, the task disappears, the page moves, or `onclose` runs (copied from `TaskList.svelte:420-427`). Clicking the same task's tag while the menu is open closes it. The Popover's outside-press close runs first, and the click handler ignores the click that caused the close.
- **Mounting:** after `PageTrack`, never inside it.

**Roles and focus.** Popover's root is the menu: `role="menu"` and `aria-label="Status of {title}"`. StatusMenu renders a wrapper `div` with no role, holding six `div role="menuitemradio" aria-checked tabindex="-1"` items, so the items are owned by the menu. Focus is roving: on mount StatusMenu focuses the current status's item, and the highlight is always the focused item.

**Keys inside the menu.** The wrapper handles `1`–`6`, `↑`/`↓` (clamped, no wrap), `Enter`, `Home`/`End` and `Tab` (swallowed), which bubble up from the focused item. Each handled key calls `preventDefault()` + `stopPropagation()`, so the window handlers, which bail on `defaultPrevented`, and priority-filter's planned digit keys never see them. `Esc` comes from Popover. Mouse: `mousedown` calls `preventDefault` to keep focus; `mousemove` sets the highlight.

**Check markup** (`TaskRow`):
- Keep `role="checkbox"` and `aria-checked`: `true` = done, `mixed` = in progress or waiting, `false` = to do.
- Keep `aria-label="Done"`.
- Add `aria-description={statusInfo.name}`, and use the full status name in the tooltip (see Risks: AC-17 wording).
- `data-status={key}` drives the CSS.

## API design
```proto
// Phase is the status of a task. Every value except PHASE_DONE is open (unfinished): it carries
// over to later days, counts as pending and keeps blocking its dependents.
enum Phase {
  PHASE_UNSPECIFIED = 0;
  PHASE_TODO = 1;
  PHASE_DOING = 2;
  PHASE_DONE = 3;
  // Waiting for someone's feedback. Open (not done).
  PHASE_WAITING_FOR_FEEDBACK = 4;
  // Waiting for a review. Open (not done).
  PHASE_WAITING_FOR_REVIEW = 5;
  // Needs a follow-up by the user. Open (not done).
  PHASE_NEEDS_FOLLOW_UP = 6;
}

// SetPhase sets the phase (status) of a task to any defined value. PHASE_DONE completes it
// (completed_at set) and leaving PHASE_DONE reopens it (completed_at cleared), with the same
// subtask rules as CompleteTask and UncompleteTask. Setting the phase a task already has is a
// no-op: it records no undo step and returns the unchanged revision. Each change is its own undo
// step.
// Errors: INVALID_ARGUMENT, NOT_FOUND for an unknown or deleted task.
rpc SetPhase(SetPhaseRequest) returns (SetPhaseResponse) {
  option (google.api.http) = {
    post: "/v1/tasks/{task_id}:setPhase"
    body: "*"
  };
}

// SetPhaseRequest sets the phase of a task.
message SetPhaseRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task whose phase changes.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // New phase; PHASE_UNSPECIFIED and undefined values are INVALID_ARGUMENT.
  Phase phase = 3 [(buf.validate.field).enum = {
    defined_only: true
    not_in: [0]
  }];
}

// SetPhaseResponse is the outcome of SetPhase.
message SetPhaseResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the phase was already the requested one.
  uint64 revision = 2;
  // Tasks the command changed: the task and every subtask or parent it changed with it, in
  // their new state, with their links and blocked state. It may also include tasks whose links
  // or blocked state changed as a consequence (e.g. the dependents of a completed blocker),
  // which WatchChanges delivers too. Empty when nothing changed.
  repeated Task upserted = 3;
}
```
Doc edits to existing comments: `Task.phase` ("Status of the task; see Phase."), `UncompleteTask` ("marks a done task as not done (PHASE_TODO)"), and `StopTask` (a task in a waiting status is left unchanged). The `completed_with_parent` comment ("Cleared by any other phase change") stays true.

| RPC | HTTP | Errors | Permission |
|-----|------|--------|------------|
| SetPhase | `POST /v1/tasks/{task_id}:setPhase` | INVALID_ARGUMENT (client id, task id format, phase 0/undefined), NOT_FOUND (unknown or deleted task) | none (single-user local app) |

Compatibility: the enum values and the RPC are additions, and nothing is renumbered, so `make breaking` should pass. Older readers of the enum don't exist: the UI ships in the same bundle. The protovalidate rule copies `LinkKind`'s (`planner.proto:840`).

## Data model & migrations
No schema change. `tasks.phase INTEGER NOT NULL DEFAULT 0` (`0001_init.sql:24`) stores domain values 3–5 as is, and there is no CHECK constraint to change. `store_test.go` round-trips each new phase (AC-11 at the unit level). The acceptance test restarts through `harness.Stack.Restart` (`harness.go:110`).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|------------|--------|------------------------|---------------|
| Set phase as one undo step + cascade | **Reuse** | `Service.setPhase` (`planner.go:356`), `apply`, `tree` | already the generic phase writer; cascade and events for free |
| Pure phase transition | **Extend** | `domain.Task.WithPhase` next to `Complete/Start/Reopen` | one rule for any target; the existing three stay (their callers keep their exact semantics) |
| Enum validation | **Extend** | `Phase.Valid()` like `Priority.Valid()` (`task.go:34`) | used by the core and `phaseFromProto`; the store keeps its wide-`int` bound check |
| Proto mapping | **Extend** | `phaseFromProto` like `priorityFromProto` (`convert.go:73`) | same pattern |
| Optimistic op + rollback + undo mirror | **Extend** | `TaskStore` op union / `#predict` / `#call` | the existing pipeline (`tasks.svelte.ts:655-674`); new kind only |
| Anchored popover | **Extend** | `Popover.svelte` + `role`, `restore` | placement, Esc and outside press are already right; the menu must hang from the check but give focus back to the row |
| Picker menu | **New** | `StatusMenu.svelte` | no menu component exists; LinkPopover is a combobox + listbox and not reusable as is |
| List index stepping | none | inline in `StatusMenu` (clamp) | one more inline copy (LinkPopover `move`, TaskList `select`); too small to extract |
| Status labels / order | **New** | `lib/status.ts` | pure table shared by TaskRow, StatusMenu and tests; if priority-marker's `lib/phase.ts` lands first, the table goes there instead (see Risks) |
| Popover host state per view | **Reuse pattern** | `linking` in TaskList (`:185,420-433`) | same shape; link-ui is adding the calendar host concurrently (see Risks) |
| Acceptance helpers | **Reuse + promote** | reuse `harness.Add/AddSub/Nest/Start/Stop/Complete/Uncomplete/Undo/Redo/Watch/Upserted/SnapshotRange/PendingCount`, `Stack.Restart` (`harness/helpers.go`, `harness.go:110`); **promote** `link`, `wantCode`, `wantBlocked` from `test/acceptance/dependencies/helpers_test.go:54,165,193` to `harness/helpers.go` (dependencies switches to them); **add** `harness.SetPhase` next to `Start`/`Complete` (not a copy of priority's private `setPriority`) | AC-4/8/9 need them; a third private copy is a blocking review finding (learnings) |
| e2e locators | **Extend** | `test/e2e/fixtures.ts`: `statusMenu(page)`, `statusItem(page, name)` | shared helpers per conventions; check locators by name "Done" keep working |

## Architecture compliance
| Rule | How this design honors it |
|------|---------------------------|
| `domain` imports nothing | `Valid` and `WithPhase` are pure methods |
| core declares what it needs, never imports adapters or `api` | `SetPhase` takes domain types; the adapter maps proto ↔ domain |
| Intent RPCs (ADR 0011) | `SetPhase` is named for its intent (set status), like `SetPriority`; not a generic update |
| Single write path, undo (ADRs 0005, 0013) | through `setPhase` → `apply(change, record=true)`; `stepOther` never merges |
| Subtasks (ADR 0019) | the cascade stays in `Service.tree`, keyed on `Done()` transitions; `checkTree` unchanged |
| Completion keeps the day (ADR 0015) | `WithPhase(PhaseDone)` is `Complete` |
| Optimistic overlay (ADR 0014) | new op kind in the same overlay; ids and reconcile unchanged |
| UI reaches the core only through `client.ts` | the store calls the generated `setPhase` |
| Popovers outside `PageTrack` | both hosts mount after it |
| Generated code is never hand-edited | `make gen` |
| Every source file has the Apache 2.0 header | new `status.ts`, `StatusMenu.svelte` and test files |

## AC → component map
| AC | Components | Test level |
|----|------------|------------|
| AC-1, AC-2 | proto, `Server.SetPhase`, `Service.SetPhase`, `WithPhase` | acceptance; `WithPhase` table test |
| AC-3 | `setPhase` `applies` | acceptance (no event, Undo unaffected) |
| AC-4 | protovalidate, `phaseFromProto`, `Phase.Valid`, `get` | acceptance |
| AC-5 | `apply` / undo | acceptance |
| AC-6 | `apply` → `publish` | acceptance (WatchChanges) |
| AC-7 | existing StartTask/StopTask/Complete/Uncomplete predicates | acceptance |
| AC-8, AC-9 | `InRange`, `Pending`, `Blocked` via `Done()` | acceptance (fixed NOW), `pending_test` row |
| AC-10 | `tree` | acceptance |
| AC-11 | store read check | acceptance (Restart) + `store_test` round trip |
| AC-12, AC-13 | TaskList `S`, StatusMenu, store op | e2e |
| AC-14 | TaskRow `oncontextmenu` / tag button / click guard | e2e |
| AC-15 | `rowActions` cycle / toggleDoing / toggleDone (no code change expected) | e2e + `actions.test.ts` rows for waiting |
| AC-16 | store op + UndoMirror | e2e |
| AC-17 | TaskRow `aria-description`, tooltip, tags, `status.ts` | e2e + `TaskRow`/`status` unit |
| AC-18 | CalendarGrid `S`, DayCell `onstatus`, host | e2e |
| AC-19 | `#send` rollback | e2e (`failNextWrites`) |
| AC-20 | `HINTS` (TaskList :53), `hints` (CalendarGrid :142) | e2e |
| AC-21 | `isTextField` guard + selected guard | e2e |

## Visual design (chosen option)
**Option A: a glyph in the check** (chosen by the user from `design-options.html`, 2026-12-06). Options B (a colored pill with a strip picker) and C (a clock check with an edge label and a grouped menu) were rejected.
Why A: it adds no new color, so waiting reads as quiet and In progress stays the one accent (tenet 7). The three statuses can be told apart by glyph alone, even in compact week and month cells.

- **Check** (`TaskRow`, `data-status`):
  - **Waiting look:** for any waiting status the 17×17 check keeps its radius 5px, and its border is `var(--glyph-stroke) dashed var(--text-muted)`.
  - **Glyph:** inside sits an 11 px stroke glyph in `--text-muted` (`currentColor`, stroke 1.6, round caps and joins, 14×14 viewBox):
    - Waiting for feedback: a speech bubble, `M2.5 3.5h9v6h-5l-2.5 2v-2h-1.5z`.
    - Waiting for review: an eye, `M1.5 7s2-3.5 5.5-3.5S12.5 7 12.5 7 10.5 10.5 7 10.5 1.5 7 1.5 7z` plus a circle at (7,7) with r 1.4.
    - Needs follow-up: a return arrow, `M5 3.5 2.5 6 5 8.5` and `M2.5 6H9a2.5 2.5 0 0 1 0 5H7`.
  - **Hover and done rows:** hover turns the border `--accent`, as for every check. Done rows are unchanged.
  - **Other states:** To do, In progress and Done look exactly as they do today.
- **Tag:**
  - Short muted text in the place and style of "In progress" (11.5 px, weight 550), colored `--text-muted` instead of `--accent`: "Feedback", "Review", "Follow-up".
  - It is a `button.tag` with `tabindex="-1"`, the title "{full name} · click to change", and an underline on hover. Clicking it calls `onstatus`.
  - It shows when `full`, so on compact rows only when selected, as "In progress" does today.
- **Tooltip** on the check: "{full name} · click to start · right-click for status" for waiting tasks, and "Click to start · right-click for status" for To do. The Done and In progress texts are unchanged.
- **Picker** (`StatusMenu`): a plain vertical menu with six items. Each item shows the number in muted mono, a non-interactive check showing that status's glyph, the full name, and a trailing ✓ in `--accent` on the current status. The highlighted item uses `--surface-selected`. The menu has `--popover-shadow` and a 10px radius, and appears with a `--motion-fast` scale-in, which is none at reduced motion. Popover places it below the check, or above when there is no room.
- **No new tokens**, so `tokens.css` is unchanged.

## Security considerations
There is no new trust boundary. The input is an enum, checked three times: protovalidate, `phaseFromProto`, and `Phase.Valid` in the core. The store rejects out-of-range values on read. The menu renders task titles only through Svelte text interpolation (no `{@html}`).

## Alternatives considered
### A separate `waiting` field next to phase: rejected
A task would hold two status values (e.g. in progress *and* waiting for review), so it needs two glyphs, two setters and a migration. The user chose one status at a time (settled).

### `SetWaiting` RPC for the three waiting values only: rejected
Two ways to reach Done and To do from the picker (SetWaiting plus Complete/Uncomplete/Start/Stop), with the UI choosing between them. One `SetPhase` that accepts any value gives the picker a single call. The existing RPCs keep their documented meaning (AC-7).

### Map picker choices onto the existing RPCs plus SetWaiting on the client: rejected
It spreads the transition rules across the UI. The core owns the rule (tenet 13).

### Waiting values in the Space cycle: rejected
This is settled in the spec: the cycle stays three-step, and the waiting statuses come only from the picker.

## Risks & open points
- **AC-17 wording: resolved, spec amended at the design step (user, 2026-12-06).** AC-17 asks that each check's *accessible name* names its status. The check is `role="checkbox"` with the fixed name "Done", and about 31 e2e locators in 13 specs depend on that name. The design keeps the name "Done" (checkbox semantics: checked = done, mixed = in progress or waiting) and puts the full status in `aria-description` and the tooltip. The proposed amendment changes AC-17 from "accessible name" to "accessible description". The alternative is to rename the check and migrate every locator to a shared `check(row)` helper in this feature. The user chose the amendment, and spec AC-17 now says "accessible description".
- **priority-marker (#41, open, not in this base).** It moves the priority dot next to the check, and it extracts `lib/phase.ts` (`isDone`/`isDoing`) out of the store. If it merges first, put `STATUSES`/`isWaiting` in `phase.ts` rather than a new `status.ts`, and rebase TaskRow's check and tag area onto its layout. Rebasing is expected, and the build re-checks the base at the plan→build sync.
- **priority-filter (in build).** It adds App-global digit keys `3 2 1 0` and edits the same `HINTS` arrays and the `rowActions` signature. StatusMenu stops propagation of digits while it is open. Expect hint-array merge conflicts.
- **link-ui (in design).** It adds a popover host to CalendarGrid and a `--link-*` palette. Whichever lands second reuses the other's calendar host and anchor lookup. A waiting color (options B and C) must stay apart from the link hues (blue, teal, violet, rose).
- **Ctrl+click on macOS WebKit** may fire both `contextmenu` and `click`. The check's `onclick` returns early on `ctrlKey`. This needs a human check in the real app (agents can't drive the mouse there).
- **Header count**: "N open · M in progress" counts waiting tasks as open. That is unchanged and consistent with the spec, which adds no "waiting" count.

## Proposed ADRs
None. This feature adds enum values and an intent RPC that follows ADR 0011's recipe, without changing an architectural rule. (If one were needed, 0025 is the next free number: 0022 is claimed by recurring-tasks and 0024 by reminders.)
