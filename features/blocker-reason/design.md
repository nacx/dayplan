# Design: Blocked status and status notes
Spec: ./spec.md · Exemplar feature: task-statuses (commit f0728f6, waiting phases end to end) · Base: origin/main b37e0e8
Visual option: **1 · Inline note** (chosen by the user from `visual-options.html`, see §UI)

## Overview
This is a phase plus field change that cuts across every layer, following task-statuses' recipe.
- **Domain:** adds `PhaseBlocked` and two `Task` fields. `StatusNote` holds the note; `ReopenPhase` holds
  the phase that a reopen restores.
- **Lifetime rules (pure domain transitions):** the spec's lifetime rules live entirely in the existing
  transitions, so every path inherits them, cascades included. Undo and redo replay before/after task
  snapshots, so they need no new code.
  - `Complete` records the phase it leaves and keeps the note.
  - `Reopen` restores that phase.
  - `WithPhase` (an explicit status) clears both.
- **Core:**
  - `SetPhase` gains an optional note, so a status and its note change in one undo step.
  - A new `SetStatusNote` intent edits the note alone.
  - `relations` reports `Blocked` for the Blocked phase as well as for unfinished blockers.
- **API:** these changes are exposed through the API (field 20 and above, `PHASE_BLOCKED = 7`).
- **Store:** migration 0006 adds the new columns.
- **UI:**
  - `StatusMenu` gets a 7th item and a note line.
  - `TaskRow` shows the note inline after the tag, plus a status/note line at the top of the expanded row.
  - The store predicts the same transitions through one shared TS mirror (`lib/status.ts`).

## Diagrams

Placement: what changes in each layer (legend: green = new, orange dashed = changed, grey = existing).
```mermaid
flowchart LR
  classDef new fill:#dcfce7,stroke:#16a34a,color:#111
  classDef changed fill:#ffedd5,stroke:#ea580c,stroke-dasharray:4 3,color:#111
  classDef existing fill:#f4f4f5,stroke:#a1a1aa,color:#111
  subgraph UI["ui/"]
    SM["StatusMenu<br/>7 items + note line"]:::changed
    TR["TaskRow<br/>inline note, status line"]:::changed
    ST["TaskStore ops<br/>setPhase(note), setStatusNote"]:::changed
    LS["lib/status.ts<br/>Blocked row"]:::changed
    PHT["lib/phase.ts<br/>completed/reopened/withPhase"]:::changed
    AC["actions.ts<br/>setPhase(note), saveStatusNote"]:::changed
    SG["StatusGlyph<br/>Blocked glyph"]:::changed
    SUB["lib/subtasks.ts cascade"]:::changed
    LV["TaskList / CalendarGrid / DayCell"]:::changed
  end
  subgraph API["api/ (contract)"]
    P["planner.proto<br/>PHASE_BLOCKED, Task 20/21,<br/>SetPhase.note, SetStatusNote"]:::changed
  end
  subgraph AD["internal/adapter/connectapi"]
    CV["convert.go / server.go"]:::changed
  end
  subgraph CO["internal/core"]
    PL["Service.SetPhase / SetStatusNote<br/>complete(), validStatusNote"]:::changed
    RL["relations()"]:::changed
    TREE["tree() cascade"]:::existing
  end
  subgraph DO["internal/domain"]
    T["Task.StatusNote / ReopenPhase<br/>Complete/Reopen/WithPhase/WithStatusNote"]:::changed
    PH["PhaseBlocked"]:::new
  end
  subgraph SQ["internal/store/sqlite"]
    MG["0006_status_note.sql"]:::new
    SS["store.go columns"]:::changed
  end
  LV --> SM & TR
  SM & TR --> SG
  SM & TR --> LS
  LV --> AC --> ST --> PHT
  ST --> SUB --> PHT
  ST -->|"Connect client"| P
  P --> CV --> PL
  PL --> T
  PL --> TREE --> T
  PL --> RL --> PH
  SS --> T
  SS --- MG
```

Interfaces and implementations: changes to the `Planner` port and the domain transitions (signatures match §Interfaces).
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +SetPhase(ctx, SetPhase) (Result, error)
    +SetStatusNote(ctx, SetStatusNote) (Result, error)
  }
  class Service {
    +SetPhase(ctx, SetPhase) (Result, error)
    +SetStatusNote(ctx, SetStatusNote) (Result, error)
    -complete(ctx, client, id, note *string) (Result, error)
    -relations(id) Relations
  }
  class Task {
    +Phase Phase
    +StatusNote string
    +ReopenPhase Phase
    +Complete(at) Task
    +Reopen(at) Task
    +WithPhase(p, at) Task
    +Start(at) Task
    +WithStatusNote(note, at) Task
  }
  class plannerServer {
    +SetPhase(ctx, req) resp
    +SetStatusNote(ctx, req) resp
  }
  class TaskStore {
    +setPhase(id, phase, note?) void
    +setStatusNote(id, note) void
  }
  Service ..|> Planner
  plannerServer --> Planner
  Service --> Task
  TaskStore --> plannerServer : Connect
```

Interaction 1: AC-1 happy path, then AC-24's rollback (UI Shift+S → 6 → note → Enter).
```mermaid
sequenceDiagram
  actor U as User
  participant SM as StatusMenu
  participant TS as TaskStore
  participant API as plannerServer
  participant S as Service
  participant DB as sqlite Store
  U->>SM: Shift+S, 6 (Blocked staged, note line focused)
  U->>SM: types "Legal sign-off", Enter
  SM->>TS: onchoose(BLOCKED, "Legal sign-off") → setPhase(id, BLOCKED, note)
  TS->>TS: #expected: withPhase(t, BLOCKED) then note (optimistic render, one UndoMirror step)
  TS->>API: SetPhase{phase: BLOCKED, note: "Legal sign-off"}
  API->>S: SetPhase{Phase: PhaseBlocked, Note: &"Legal sign-off"}
  S->>S: validStatusNote → WithPhase → WithStatusNote
  S->>DB: apply(change(old, new)) → Store.Apply
  alt store ok
    DB-->>S: ok
    S-->>API: Result{task (blocked: true), revision}
    API-->>TS: SetPhaseResponse → reconcile
  else store or validation fails
    S-->>API: ErrInvalid / store error
    API-->>TS: error
    TS->>TS: roll back to before, ROLLBACK_NOTICE
  end
```

Interaction 2: AC-9 and AC-10, completing keeps the note and reopening restores (x, then x).
```mermaid
sequenceDiagram
  actor U as User
  participant TS as TaskStore
  participant S as Service
  participant D as domain.Task
  U->>TS: x on Blocked "Legal sign-off"
  TS->>S: CompleteTask
  S->>D: Complete(at): ReopenPhase=Blocked, Phase=Done, note kept
  S->>S: generate (series) → apply
  U->>TS: x on the done task
  TS->>S: UncompleteTask
  S->>D: Reopen(at): Phase=ReopenPhase (Blocked), ReopenPhase=Todo, note kept
  S->>S: apply → tree(): subtasks CompletedWithParent → Reopen(at) (same restore)
  S-->>TS: task blocked: true, upserted subtasks
```

Status lifecycle: what each transition does to the note and `ReopenPhase` (R).
```mermaid
stateDiagram-v2
  direction LR
  state "Open phase P (Todo, Doing, waiting, Blocked)" as Open
  Open --> Open: WithPhase(Q≠P): note cleared, R=Todo
  Open --> Open: WithStatusNote(n): only the note changes
  Open --> Done: Complete: R=P, note kept
  Done --> Open: Reopen (x, Space, click, cascade): phase=R, R=Todo, note kept
  Done --> Open: WithPhase(Q) / Start (picker, s): note cleared, R=Todo
  Done --> Done: WithStatusNote(n)
```

Data model (only the new columns).
```mermaid
erDiagram
  tasks {
    TEXT id PK
    INTEGER phase "0..6 (6 = Blocked)"
    TEXT status_note "NOT NULL DEFAULT '' (new)"
    INTEGER reopen_phase "NOT NULL DEFAULT 0, never 2 (new)"
  }
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `domain.Phase`, `PhaseBlocked = 6`, `Valid()` | domain `task.go` | changed | 7th phase (domain values differ from proto: Done is 2) |
| `domain.Task.StatusNote`, `.ReopenPhase`, `MaxStatusNoteLen` | domain `task.go` | changed | the note, and the phase a reopen restores (zero = Todo = "none recorded") |
| `Task.Complete/Reopen/WithPhase/Start/WithStatusNote` | domain `task.go` | changed / new | the lifetime rules (pure) |
| `core.SetPhase.Note *string`, `core.SetStatusNote`, `Planner.SetStatusNote` | core `core.go` | changed / new | commands |
| `Service.SetPhase`, `Service.SetStatusNote`, `Service.complete`, `validStatusNote`, `StopTask` | core `planner.go` | changed / new | validation, the single complete path with an optional note, step building |
| `Service.relations` | core `links.go` | changed | `Blocked` = Blocked phase OR an unfinished live blocker |
| `0006_status_note.sql`, `taskColumns`/`taskArgs`/`scanTask` | store | new / changed | persistence and the read bound check |
| `planner.proto` | api | changed | `PHASE_BLOCKED = 7`, `Task.status_note = 20`, `Task.reopen_phase = 21`, `SetPhaseRequest.note`, `SetStatusNote` RPC, rewritten docs |
| `convert.go`, `server.go` | adapter | changed | phase map entry, Task mapping, the SetPhase note, the SetStatusNote handler |
| `lib/status.ts` | ui | changed | Blocked `STATUSES` row and `StatusKey` widening (labels only) |
| `lib/phase.ts` | ui | changed | `isBlockedStatus` and the pure TS mirrors `completed`, `reopened`, `withPhase`, `withStatusNote` (phase rules live here, per abstractions) |
| `StatusGlyph.svelte` | ui | changed | Blocked glyph (circle-slash) |
| `StatusMenu.svelte` | ui | changed | 7 items, note line, staged Blocked, Tab |
| `TaskRow.svelte` | ui | changed | Blocked check look, Blocked tag, inline note, expanded status line |
| `tasks.svelte.ts` (TaskStore) | ui | changed | `setPhase(id, phase, note?)`, `setStatusNote`, `#expected` uses the TS mirrors, `MAX_STATUS_NOTE_LEN` |
| `lib/subtasks.ts` | ui | changed | the cascade's `reopen()` and complete use the TS mirrors (restore) |
| `actions.ts` | ui | changed | `setPhase(t, phase, note?)`, `saveStatusNote`; Blocked is "open" for Space and `s` |
| `TaskList.svelte`, `CalendarGrid.svelte`, `DayCell.svelte` | ui | changed | wire `onchoose(phase, note?)` and `onnote`; hints and header comments |
| `docs/design.md`, `docs/adr/0025-…`, ADR 0018/0019 status lines | docs | new / changed | key table and status section; ADR |

## Interfaces & contracts

### Domain (`internal/domain/task.go`)
```go
const (
	PhaseTodo Phase = iota
	PhaseDoing
	PhaseDone
	PhaseWaitingFeedback
	PhaseWaitingReview
	PhaseFollowUp
	PhaseBlocked // Blocked by something outside the app; open (not done).
)

// Valid reports whether p is a defined phase.
func (p Phase) Valid() bool { return p <= PhaseBlocked }

// MaxStatusNoteLen is the maximum length of a status note, in characters (Unicode code points).
const MaxStatusNoteLen = 200

type Task struct {
	// ... existing fields ...
	// StatusNote is a one-line note on the task's status (at most MaxStatusNoteLen characters,
	// trimmed, no line breaks); empty when there is none. An explicit status change clears it;
	// completing and reopening keep it.
	StatusNote string
	// ReopenPhase is the phase a reopen restores: the phase the task had when it was completed.
	// It is PhaseTodo (the zero value, "none recorded") whenever the task isn't done.
	ReopenPhase Phase
}

// Complete returns t marked done at the given instant, CompletedWithParent cleared,
// ReopenPhase = the phase it leaves (unless t is already done), StatusNote kept.
func (t Task) Complete(at time.Time) Task

// Reopen returns t reopened at the given instant: Phase = ReopenPhase (PhaseTodo when none was
// recorded), ReopenPhase = PhaseTodo, no CompletedAt, CompletedWithParent cleared, StatusNote kept.
// Used by UncompleteTask and by tree's reopen cascades.
func (t Task) Reopen(at time.Time) Task

// WithPhase returns t set to phase p (an explicit status). PhaseDone is Complete(at). Any other
// phase clears CompletedAt, CompletedWithParent and StatusNote, and resets ReopenPhase. The caller
// rejects !p.Valid() and handles p == t.Phase (a no-op, which keeps the note).
func (t Task) WithPhase(p Phase, at time.Time) Task

// Start is WithPhase(PhaseDoing, at): an explicit status, so a done task's note is cleared.
func (t Task) Start(at time.Time) Task

// WithStatusNote returns t with the status note set to note (already validated and trimmed),
// updated at the given instant. Nothing else changes.
func (t Task) WithStatusNote(note string, at time.Time) Task
```
`Occurrence` (recurring) builds a fresh literal, so the note and `ReopenPhase` are not copied, as the spec's
non-goal requires. A unit test guards this.

### Core (`internal/core/core.go`, `planner.go`)
```go
// SetPhase is the command to set a task's phase (status) to any defined value, optionally with
// the note for that status.
type SetPhase struct {
	Client ClientID
	ID     domain.ID
	Phase  domain.Phase
	// Note, when set, becomes the task's status note after the phase change (trimmed; "" clears
	// it). Nil applies the default rule: a phase change clears the note; completing keeps it.
	Note *string
}

// SetStatusNote is the command to set or clear (empty Note) a task's status note without
// changing its status.
type SetStatusNote struct {
	Client ClientID
	ID     domain.ID
	Note   string
}

type Planner interface {
	// ... existing ...
	// SetStatusNote sets or clears the task's status note. Setting the note it already has is a
	// no-op (no undo step, unchanged revision). Errors: ErrInvalid, ErrNotFound.
	SetStatusNote(ctx context.Context, cmd SetStatusNote) (Result, error)
}

// validStatusNote checks note as sent (at most domain.MaxStatusNoteLen code points,
// utf8.RuneCountInString; no line break: \r \n \v \f U+0085 U+2028 U+2029) → ErrInvalid, then
// returns it trimmed.
func validStatusNote(note string) (string, error)
```
`Service.SetPhase` works as follows:
1. `validClient`, `Phase.Valid()`, then `validStatusNote(*Note)` when `Note != nil`.
2. **Done** goes to `s.complete(ctx, client, id, note)`, the body of today's `CompleteTask` extracted
   with an optional note. `CompleteTask` calls it with `nil`, so completion stays one rule (series
   generation, architecture "One completion rule").
   - When the task is already done, a note that differs is applied through `WithStatusNote` as one
     step. Otherwise it is a no-op.
3. **Other phases** go through the existing `setPhase(ctx, client, id, applies, to)`.
   - `applies`: `t.Phase != p || (note != nil && *note != t.StatusNote)`.
   - `to`: `WithPhase(p)` when the phase differs, then `WithStatusNote(*note)` when a note is set.
   - One `change` step, so one undo step (`stepOther`).

`Service.SetStatusNote` follows the SetPriority shape: validate, `get`, a no-op when equal, then
`change(...WithStatusNote...)` and `apply(record=true)`. It uses `stepOther`, so it never coalesces
(spec AC-20).

`StopTask` switches from `domain.Task.Reopen` to `func(t, at) { return t.WithPhase(PhaseTodo, at) }`.
That is a trap the core investigation found: once `Reopen` restores, StopTask must not use it.
`StartTask` keeps `domain.Task.Start`, which now delegates to `WithPhase`.

`tree()` needs no change. Its cascades call `t.Complete(now)` and `t.Reopen(now)`, which now record
and restore.

`Service.relations(id)` computes the phase part before the links early return:
```go
rel := Relations{Reminder: s.reminderOf(id), Blocked: s.tasks[id].Phase == domain.PhaseBlocked}
...
rel.Blocked = rel.Blocked || domain.Blocked(id, links, ...)
```
The task's own change event already re-reads `relations` (`affected` covers touched tasks). No
neighbour widening is needed, because the Blocked phase doesn't block other tasks.

### UI contracts (TypeScript)
```ts
// lib/status.ts (labels)
export type StatusKey = "todo" | "doing" | "feedback" | "review" | "followup" | "blocked" | "done";
// STATUSES gains { phase: Phase.BLOCKED, key: "blocked", name: "Blocked", tag: "Blocked" } before Done.
// lib/phase.ts (pure phase rules, shared by the store and the pure helpers)
export const isBlockedStatus = (p: Phase): boolean => p === Phase.BLOCKED;
/** Pure mirrors of domain.Task's transitions; the store's #expected and subtasks.ts use only these. */
export function completed(t: Task, at: Timestamp): Task;   // reopenPhase = phase (unless done), note kept
export function reopened(t: Task): Task;                   // phase = reopenPhase || TODO, reopenPhase = UNSPECIFIED
export function withPhase(t: Task, p: Phase, at: Timestamp): Task; // DONE → completed; else clears note
export function withStatusNote(t: Task, note: string): Task;       // note already trimmed

// stores/tasks.svelte.ts
export const MAX_STATUS_NOTE_LEN = 200; // (domain.MaxStatusNoteLen) code points; inputs cap at 200 UTF-16 units (stricter)
type Op = ... | { kind: "setPhase"; id: string; phase: Phase; note?: string }
              | { kind: "setStatusNote"; id: string; note: string };
setPhase(id: string, phase: Phase, note?: string): void;
setStatusNote(id: string, note: string): void;

// StatusMenu props
onchoose: (phase: Phase, note?: string) => void; // note set only from the note line
onnote: (note: string) => void;                   // the note line on the current status (Tab path)

// TaskRow props
onnote?: (note: string) => void;                  // expanded-row status line
```
`reopenPhase` on the wire is `PHASE_UNSPECIFIED` while the task is open (see the API), so
`reopened` maps UNSPECIFIED to TODO.

## API design
```proto
// Phase gains (appended):
  // Blocked by something outside the app (status_note says what). Open (not done); counts as
  // blocked (Task.blocked) but doesn't block other tasks.
  PHASE_BLOCKED = 7;

// Task gains (next free numbers at build time; 20/21 on b37e0e8):
  // One-line note on the task's status (at most 200 characters); empty when there is none. A
  // phase change clears it; completing and reopening keep it. Output only; ignored in requests.
  // Set it with SetPhase or SetStatusNote.
  string status_note = 20;
  // While the task is done, the phase UncompleteTask restores (PHASE_TODO when none was
  // recorded; never PHASE_DONE); PHASE_UNSPECIFIED while it is open. Output only; ignored in
  // requests.
  Phase reopen_phase = 21;

// Task.blocked doc becomes: "Whether the task's phase is PHASE_BLOCKED or any task that blocks
// this one is unfinished. Derived by the server. Output only; ignored in requests."

message SetPhaseRequest {
  ... existing 1..3 ...
  // Note for the new status: unset applies the default (a phase change clears the note,
  // completing keeps it); empty clears it; otherwise it becomes the note, trimmed. At most 200
  // characters as sent (before trimming), one line.
  optional string note = 4 [
    (buf.validate.field).string.max_len = 200,
    (buf.validate.field).cel = {
      id: "set_phase.note.one_line"
      message: "note must be a single line"
      expression: "!this.matches('[\\r\\n\\v\\f\\u0085\\u2028\\u2029]')"
    }
  ];
}

  // SetStatusNote sets the one-line note on a task's status without changing the status; an empty
  // note clears it. The note is trimmed. Setting the note a task already has is a no-op: it
  // records no undo step and returns the unchanged revision. Each change is its own undo step.
  // Errors: INVALID_ARGUMENT, NOT_FOUND for an unknown or deleted task.
  rpc SetStatusNote(SetStatusNoteRequest) returns (SetStatusNoteResponse) {
    option (google.api.http) = {
      post: "/v1/tasks/{task_id}:setStatusNote"
      body: "*"
    };
  }

// SetStatusNoteRequest sets or clears the status note of a task.
message SetStatusNoteRequest {
  // Client issuing the command.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Task whose status note changes.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // New note, required; empty clears it. At most 200 characters as sent (before trimming), one
  // line; the server trims it. Omitting the field is INVALID_ARGUMENT.
  optional string note = 3 [
    (buf.validate.field).required = true,
    (buf.validate.field).string.max_len = 200,
    (buf.validate.field).cel = {
      id: "set_status_note.note.one_line"
      message: "note must be a single line"
      expression: "!this.matches('[\\r\\n\\v\\f\\u0085\\u2028\\u2029]')"
    }
  ];
}

// SetStatusNoteResponse is the outcome of SetStatusNote.
message SetStatusNoteResponse {
  // The task after the command.
  Task task = 1;
  // Revision after the command; unchanged when the task already had that note (no undo step).
  uint64 revision = 2;
  // Repeating series of the tasks in this message (and the series the command created or
  // changed), each once.
  repeated Series series = 3;
}
```
Rewritten docs:
- **SetPhase** gains the note sentence, and its no-op rule becomes "the phase and note it already has".
  PHASE_DONE still completes the task as CompleteTask does.
- **UncompleteTask:** "restores the phase it had when completed (reopen_phase; PHASE_TODO when none) and
  keeps the note".
- **StartTask:** "an explicit status: clears the note".
- **StopTask:** "clears the note"; "On a task that isn't in progress (any other status) it is a no-op".
- **SetPhaseResponse.revision:** "unchanged when the task already had that phase and note (no undo step)".
- **PHASE_UNSPECIFIED:** "Unknown phase; never sent in Task.phase. Task.reopen_phase uses it while the
  task is open".
- **Phase header:** "keeps blocking its dependents" is clarified to links only.
- **The service conventions block:** gains a note on reopen restoring.

| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| `SetPhase` (changed) | `POST /v1/tasks/{task_id}:setPhase` | INVALID_ARGUMENT (bad phase, note > 200 code points, a line break, malformed IDs), NOT_FOUND (unknown or deleted task) | none (local single user) |
| `SetStatusNote` (new) | `POST /v1/tasks/{task_id}:setStatusNote` | INVALID_ARGUMENT (note omitted, > 200 code points, a line break, malformed IDs), NOT_FOUND | none |
| `UncompleteTask`, `StartTask`, `StopTask` (behaviour) | unchanged | unchanged | none |

`max_len` checks the raw value before trimming, as `AddTaskRequest.title` does, and both field docs say
so. "Line break" means `\r`, `\n`, `\v`, `\f`, U+0085, U+2028 and U+2029, in both layers. `SetStatusNoteRequest.note`
has presence and `required` (conventions: a field whose zero value means something), so an omitted note
can't silently clear it. `SetPhaseRequest.note` stays plain `optional`, because there unset means
"apply the default". The CEL `matches` escaping and the `optional` + `max_len` semantics are confirmed
against the pinned protovalidate runtime in slice 0. The critique ran `buf lint` and `buf breaking`
on a scratch copy of this proto: both clean. The core trims, then
counts again. Compatibility: under buf's FILE category, appending an enum value, two Task fields, an
`optional` request field and a new RPC are all additive. `buf breaking` is expected to be clean; the build
runs `make breaking` and quotes the result. The CEL rules are run through `buf lint` in slice 0, since the
pinned protovalidate CEL has `contains`.

## Data model & migrations
`internal/store/sqlite/migrations/0006_status_note.sql` (next free on b37e0e8; nothing in flight claims 0006):
```sql
ALTER TABLE tasks ADD COLUMN status_note TEXT NOT NULL DEFAULT '';
ALTER TABLE tasks ADD COLUMN reopen_phase INTEGER NOT NULL DEFAULT 0;
```
- **Columns:** `NOT NULL DEFAULT` instead of the issue's "nullable". Empty and 0 already mean "none" (To do),
  so existing rows need no backfill (AC-11). The STRICT table accepts both columns.
- **Store code:**
  - `taskColumns`, the INSERT and upsert lists, and `taskArgs`/`scanTask` gain both columns.
  - The read check keeps the scanned-int pattern. `phase` and `reopen_phase` both stay within
    `[PhaseTodo, PhaseBlocked]`, and `reopen_phase != PhaseDone`.
  - The bound moves from `PhaseFollowUp` to `PhaseBlocked`.
- **Tests:** `store_test.go` round-trips both fields, and `openAtVersion(t, path, 5)` seeds a row and opens
  it to check the defaults.

## UI (visual option 1 · Inline note)
- **Blocked check** (TaskRow, and StatusMenu's copied check CSS, both changed together):
  - A dashed outline in `--link-blocked` (no new token), drawn around the circle-slash glyph from
    `StatusGlyph` (`status === "blocked"`).
  - Hover turns it accent, like the waiting statuses.
  - `aria-checked="mixed"`, `aria-description="Blocked"`.
  - The tip reads "Blocked · click to start · right-click for status", following AC-17 of #35.
- **Row tag and note:** after the title.
  - Status tag: In progress is the accent span (unchanged). A waiting status is a muted button (unchanged).
    **Blocked** is a button `.tag.blocked` in `--link-blocked` that opens the picker. To do and Done have
    no tag.
  - Note: a `<button class="note">` with the note text, `--text-xs` muted. It is preceded by "· " when a
    tag precedes it, and truncates at `max-width: 34ch` with `min-width: 2em` and an ellipsis.
  - Clicking the note opens the picker with the note line focused.
  - **AC-17:** the tag's `title` and the note's `title` are "<Status name>: <note> · click to change".
    The tag's `aria-description` is the note. The note button's accessible name is "Note: <note>".
  - Compact rows (week/month) show the tag and note only when selected (`full`).
  - Done rows: the note is dimmed with `.row.done .note { opacity: 0.6 }`, like the dot and the link glyph.
- **StatusMenu:**
  - Seven `menuitemradio` items, keys 1–7, End is Done.
  - Below a separator, a **note line** (`<input aria-label="Status note" maxlength={MAX_STATUS_NOTE_LEN}>`)
    sits outside `.items`, so the items' key handler and the mousedown guard don't eat typing. A footer
    lists the key caps.
  - Every key on the menu, except Esc, still stops at the popover.
  - The note line's own keydown:
    - Enter commits.
    - Esc: when Blocked is staged, commits Blocked with no note (AC-2); otherwise closes with no
      change.
    - Tab returns to the list.
    - Every other key is stopped from propagating. Esc is stopped there, so Popover's root handler doesn't
      close the menu first.
  - Flow:
    - Picking **Blocked** stages it (marks it, focuses the note line, prefilled with the current note
      when the task is already Blocked). Enter calls `onchoose(BLOCKED, note)`: one SetPhase, one undo
      step.
    - An **outside press** while Blocked is staged commits Blocked with no note, as Esc does: the pick
      was made.
    - Picking any other status calls `onchoose(phase)` and closes, as today. Picking the current status
      closes, except Blocked, which focuses the note.
    - **Tab** from the list focuses the note line for the current status. Enter there calls
      `onnote(note)` (SetStatusNote).
  - Placeholders: "What is it blocked on?" on Blocked; otherwise "Note for <status>".
- **Expanded row:** a `.stline` at the top, above `.notes`, styled like `.remline`.
  - It holds the status glyph, the status name and an `<input aria-label="Status note">`.
  - It is edited in place with the title pattern: draft on focus, Enter or blur commits through `onnote`,
    Esc sets `ended` and reverts.
  - It never takes focus by itself: the notes keep their auto-focus effect.
- **Hints and docs:**
  - The `⇧S` hint stays "status". Shift+S is unchanged; the note is inside the picker.
  - `docs/design.md`: the status bullet (seven statuses, 1–7, the Blocked tag, notes), the Notes section
    (the status line) and the `Shift+S` row ("a click on a waiting or Blocked tag, or a note").

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Status set, names, tags, glyph | **Extend** | `lib/status.ts` `STATUSES`, `StatusGlyph` | task-statuses built them to grow; menu keys follow `STATUSES.length` |
| Status picker | **Extend** | `StatusMenu` + its row-anchored host recipe (TaskList, CalendarGrid) | the same host; new `onchoose(phase, note?)`, `onnote` props |
| Phase transitions (complete, reopen, explicit) | **Extend** | `domain.Task.Complete/Reopen/WithPhase/Start` | one choke point per transition; `tree` and undo inherit them |
| Completing with a note | **Extract** (inside core) | `Service.complete(ctx, client, id, note *string)` from `CompleteTask` | SetPhase(Done, note) and CompleteTask share the one completion path (series generation) |
| Note-only intent | **New**, SetPriority's shape | `Service.SetStatusNote` | no existing free-text intent with no-op and trim semantics; UpdateTask has no no-op path and merges by session (rejected, §Alternatives) |
| Note validation | **New**, `validTitle`'s pattern | `validStatusNote` in core | trims, counts runes, rejects line breaks |
| TS prediction of transitions | **Extract** | `completed/reopened/withPhase/withStatusNote` in `lib/phase.ts` | today `#expected` (complete/uncomplete/start/stop/setPhase) and `subtasks.ts` (`reopen()`, the complete branch) each hard-code DONE/TODO. The restore rule would be a third copy, so both migrate to the mirrors **in this feature**. This is the TS twin of the Go domain rules (learning: "twin mechanism"). |
| Derived blocked (server) | **Extend** | `Service.relations` | one extra term before the early return |
| Derived blocked (UI glyph) | **Reuse** | `isBlocked` (links.ts) stays link-only | the link glyph "behaves as today"; the store/core parity test compares `blocked(id) \|\| phase===BLOCKED` with `Task.blocked` |
| In-place one-line edit | **Reuse** pattern | TaskRow title draft/ended pattern | same Enter, blur and Esc semantics |
| Row-anchored popover toggle | **Reuse** | StatusMenu's `pressedOn` guard (existing) | no new host; the two-mechanism note in abstractions stays as is |
| Code-point cap | **Reuse** convention | `maxlength` = stricter UTF-16 cap, noted next to `MAX_STATUS_NOTE_LEN` | conventions "Text limits" |

The TS mirrors gate structure, so every mirror is listed (learning "core gate lists every TS mirror"):
- `#expected` cases `complete`, `uncomplete`, `start`, `stop`, `setPhase` and `setStatusNote`.
- `subtasks.ts` `cascade` (the complete branch, `reopen()`).
- `actions.ts` `statusOf`/`setStatus` (Blocked counts as "open").
- The fakeCore in `tasks.test.ts` (`uncompleteTask`, `setPhase`, `setStatusNote`, `blocked`).

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Domain imports nothing | the new fields and transitions are pure; validation that returns `ErrInvalid` lives in core |
| Core declares its ports; adapters talk to `core.Planner` only | `SetStatusNote` is added to `Planner`; the adapter maps it |
| Single write path `apply` | both intents build one `change` step and call `apply(record=true)` |
| One completion rule | `SetPhase(Done, note)` goes through the shared `complete()`, which `CompleteTask` uses too |
| Multi-task invariants in `apply`/`tree` | the restore lives in `Reopen`, which `tree` already calls for cascades; no new multi-task rule |
| Plain types at boundaries | `*string` note in the core command; proto `optional string` is mapped in `convert.go` |
| Intent RPCs (ADR 0011) | `SetStatusNote` is an intent; SetPhase's optional note keeps one intent per user action (a status with its note) |
| Two validation layers | protovalidate `max_len` plus the one-line CEL; core `validStatusNote` repeats them with rune counting |
| Error code split | all new failures are stateless (`INVALID_ARGUMENT`) or the acted-on task (`NOT_FOUND`) |
| Undo (ADR 0005/0013) | before/after snapshots carry the new fields; `stepOther` never merges |
| Schema changes | a new migration with STRICT-compatible columns, never editing shipped migrations; tested with `openAtVersion` |
| UI reaches the core only through the Connect client | new store ops call the generated client |
| Popover keys | StatusMenu still stops every key but Esc; the note input stops its own keys |
| Tokens only | `--link-blocked`, `--text-xs`, `--text-muted`, `--space-*`; no new token, no raw font sizes |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 | StatusMenu, store `setPhase(note)`, SetPhase note, store | acceptance (SetPhase with note, then a restart read) + e2e (⇧S, 6, type, ↩, reload) |
| AC-2 | StatusMenu Esc on staged Blocked | e2e + StatusMenu unit |
| AC-3 | StatusMenu choose | e2e + unit |
| AC-4 | StatusMenu Tab → note line, SetStatusNote | acceptance (SetStatusNote on each phase incl. Done) + e2e |
| AC-5 | TaskRow `.stline` | e2e + TaskRow unit |
| AC-6 | `validStatusNote` (empty clears) | acceptance (both RPCs) + e2e |
| AC-7 | protovalidate, `validStatusNote`, `maxlength` | acceptance (201 code points, astral characters, trim, line break) + core unit |
| AC-8 | `WithPhase` clears, TS `withPhase` | domain unit + acceptance (SetPhase/StartTask/StopTask + Undo) + e2e (Space) |
| AC-9 | `Complete` keeps the note | domain unit + acceptance + e2e |
| AC-10 | `Reopen` restores, TS `reopened` | acceptance (UncompleteTask from Blocked and from Doing) + e2e (x, x) |
| AC-11 | zero `ReopenPhase`, migration defaults | store migration test (a row from schema 5 reopens To do) + acceptance (a task completed from To do reopens To do) |
| AC-12 | `WithPhase`/`Start` on done | acceptance + e2e (picker on a done task) |
| AC-13 | `tree` → `Reopen` | core unit + acceptance (parent complete/uncomplete) |
| AC-14 | actions `setStatus`, `StopTask` change | e2e + actions unit |
| AC-15 | `relations` | acceptance (blocked true/false, plus with a link) |
| AC-16 | StatusMenu items, StatusGlyph | e2e + unit |
| AC-17 | TaskRow tag/note title, aria-description | TaskRow unit + e2e |
| AC-18 | none new (not locked) | e2e (edit, move, complete a Blocked task) |
| AC-19 | CalendarGrid/DayCell wiring | e2e week + month (one trigger per view call site) |
| AC-20 | snapshots, `stepOther` | acceptance (Undo/Redo of both RPCs) + store unit (UndoMirror) |
| AC-21 | change stream | acceptance (two clients, WatchChanges) |
| AC-22 | protovalidate, core | acceptance (NOT_FOUND, INVALID_ARGUMENT incl. an omitted SetStatusNote note, no-op revision) |
| AC-23 | `tree.ts` `matches` unchanged | e2e (filter) |
| AC-24 | store rollback | e2e (`failNextWrites`) |

Existing tests that change on purpose, in the same slice as the behaviour:
- `test/e2e/task-statuses.spec.ts` AC-15 of #35: reopening now restores Needs follow-up.
- The "six statuses" picker assertions.
- `StatusMenu.test.ts`: six names, key 6 = Done, the "keeps Tab" test.
- `tasks.test.ts` "S1's waiting status is not restored", and the `reopen` helpers in `tasks.test.ts` and
  `subtasks.test.ts`.
- `status.test.ts`.
- Locators that match the link glyph by the substring "Blocked" now collide with the Blocked tag button.
  They move to `/^Blocked by/`: `fixtures.ts` `glyphs()`, `priority-marker.spec.ts:255` and
  `task-statuses.spec.ts:113`.

## Security considerations
- The note is user text of at most 200 code points from a local single-user client. It is rendered as
  text: Svelte escapes it, and it is never passed to `{@html}` or the notes markdown renderer.
- Line breaks are rejected, so the notification and standup consumers can treat it as one line.
- No new trust boundary or permission.

## Alternatives considered
### Note-only edits through `UpdateTask` with a `status_note` mask path: rejected
ADR 0011 allows it for plain edits. But UpdateTask has no no-op path (AC-22 wants one), and its
`edit_session` merging would fold note saves into notes edits. The note also trims and empties to clear,
which is not how notes behave.

### A new `SetStatus(phase, note)` RPC beside `SetPhase`: rejected
Two RPCs that change the phase would invite drift from the one completion path, and "Status" vocabulary
would sit next to the API's `Phase`. SetPhase must clear the note anyway.

### Picking Blocked sends SetPhase at once, and Enter sends SetStatusNote: rejected
Simpler menu state, but two undo steps for one action (AC-1 plus AC-20). The staged pick uses the atomic
intent the API now has.

### Keep the earlier phase and note server-only: rejected
The optimistic UI could not predict a reopen (tenet 3), and the row would flash To do. `reopen_phase` is
exposed as output only. The note doesn't need a copy, because completing keeps it on the task.

### Store the note as a separate entity, like reminders and links: rejected
The note has a one-to-one lifetime with the task's status and changes in the same step as the phase. A
column keeps both in one `change` step, with no extra maps or loads.

## Risks & open points
- **Subtask reopening a done parent** (`tree.go:191`): the parent goes through `Reopen`, so it also
  restores its earlier status and note. The spec covers only parent → subtask (AC-13). The design treats
  every implicit reopen the same; to confirm at the gate.
- **AC-7 refinement:** the one-line rule (reject line breaks, INVALID_ARGUMENT) is a stateless adapter
  and core rule. It needs an AC-7 line, per the learning on adapter-only rules. Proposed amendment: "…or a
  note containing a line break, fails with INVALID_ARGUMENT".
- **Outside press while Blocked is staged** applies Blocked with no note (like Esc). The spec names only
  Esc; to confirm at the gate.
- **`maxlength` is UTF-16:** a note full of emoji stops before 200 code points in the UI. Conventions
  accept the stricter cap; the API enforces exactly 200.
- **Perf:** `relations` gains one map lookup; benchmarks (`BenchmarkSnapshot`, `CompleteWithDependents`)
  are run in the build.
- **e2e perf specs** may flake under load; re-run alone (learning).

## Proposed ADRs
**`docs/adr/0025-status-notes-and-reopen-restore.md`.** It claims ADR 0025, the next free number on
b37e0e8 and unclaimed by any in-flight design. It records:
- Blocked is a phase that counts toward the derived `blocked` state but never blocks other tasks.
- The status note is a `Task` field, not a separate entity (contrast ADR 0024's reminders).
- The note lifetime: an explicit status clears it, completing keeps it.
- Reopen restores the phase recorded at completion (`reopen_phase`), cascades included.
- SetPhase carries an optional note, so a status and its note change atomically.

It amends:
- **0018**: the derived `blocked` now includes the phase.
- **0019**: a cascade reopen restores the earlier phase instead of To do.
- **0022**: "`SetPhase` to Done delegates to `CompleteTask`" becomes "shares `Service.complete` with
  `CompleteTask`". Blocked, like the waiting statuses, never generates.

Each gets an "amended by 0025" status line in the same change, and `docs/architecture.md`'s matching
sentences on the completion rule are updated.
