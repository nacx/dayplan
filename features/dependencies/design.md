# Design: Dependencies: blocked by (hard) and depends on (soft)
Spec: ./spec.md · Exemplar feature: today-list `CompleteTask` end to end (`04bd229` domain → core → adapter, `a11ec3c` undo, `1e653d3` optimistic store, `440514c` e2e); `DeleteTask` for a command that returns a `ChangeEvent`.

## Overview
Links become a second kind of state in the core's in-memory graph (ADR 0009), next to tasks. The
domain gets a pure `Link` type plus the cycle and blocked rules. The core keeps every stored link,
including links that touch soft-deleted tasks, and treats a link as **live** only while both of its
tasks are live. That is how "hidden while deleted, restored by undo" works without touching link
rows on delete.
An undo `step` gains link before/after maps beside its task maps, so `LinkTasks` and `UnlinkTasks`
go through the single write path `Service.apply` and get undo and redo for free (ADR 0013).
`apply` also does two other jobs:
- It rejects any resulting state with a cycle of live `blocks` links, which covers commands,
  undo/redo and an undone delete in one place.
- It widens every change event with the live neighbours whose derived relations changed. A
  completed blocker therefore streams its dependents with their new `blocked` value.

Reads carry the derived relations (`links`, `blocked`) on the proto `Task`, so that every consumer
sees them. Snapshot pages also carry the **related** tasks: the other ends of links that the page
doesn't include. The UI then always holds every linked task, even when it sits outside the loaded
days.
The UI adds:
- a generic anchored `Popover` component (shared with scheduling);
- a `LinkPopover` for `l`;
- blocked and link glyphs on the row;
- a links section in the expanded row;
- `link`/`unlink` optimistic ops, with a prediction mirror for `blocked`.

## Diagrams

Placement of the change across the layers (legend: **green solid = new**, **orange dashed = changed**, grey = existing, untouched).
```mermaid
flowchart LR
  subgraph UI["ui/"]
    TL["TaskList.svelte (l key, popover state)"]:::changed
    TR["TaskRow.svelte (glyphs, links section slot)"]:::changed
    LP["LinkPopover.svelte"]:::new
    PO["Popover.svelte"]:::new
    LL["TaskLinks.svelte"]:::new
    TS["TaskStore (link/unlink ops, related, UndoMirror)"]:::changed
    LK["links.ts (relations, blocked mirror)"]:::new
    CL["api/client.ts"]:::existing
  end
  subgraph API["api/ (contract)"]
    PR["planner.proto: LinkTasks, UnlinkTasks, SearchLinkCandidates, Task.links/blocked, related"]:::changed
  end
  subgraph AD["internal/adapter/connectapi"]
    SV["server.go handlers + toConnectError"]:::changed
    CV["convert.go taskToProto(t, rel)"]:::changed
  end
  subgraph CO["internal/core"]
    PL["Planner + Link/Unlink/Search"]:::changed
    AP["Service.apply (cycle check, widened events)"]:::changed
    LG["links.go (linkGraph, relations)"]:::new
    UN["undo.go step link maps"]:::changed
    ST["Store port (LoadLinks, Mutation links)"]:::changed
  end
  subgraph DO["internal/domain"]
    DL["link.go: Link, Pair, Reaches, Blocked"]:::new
  end
  subgraph SQ["internal/store/sqlite"]
    SS["store.go LoadLinks / Apply links"]:::changed
    MG["0002_task_links_pair.sql"]:::new
  end
  TL --> LP --> PO
  TL --> TR --> LL
  TL --> TS
  LP --> TS
  TS --> LK
  TS --> CL --> PR
  SV --> PR
  SV --> PL
  SV --> CV
  PL --> AP --> LG --> DL
  AP --> UN
  AP --> ST
  SS -. implements .-> ST
  SS --> MG
  classDef new fill:#e6f4ea,stroke:#1e8e3e,stroke-width:2px
  classDef changed fill:#fff4e5,stroke:#e8710a,stroke-dasharray:5 3
  classDef existing fill:#f1f3f4,stroke:#9aa0a6
```

Interfaces and types the design introduces or changes (Go core/domain; names match "Interfaces & contracts").
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +LinkTasks(ctx, LinkTasks) (ChangeEvent, error)
    +UnlinkTasks(ctx, UnlinkTasks) (ChangeEvent, error)
    +SearchLinkCandidates(ctx, CandidateQuery) ([]Candidate, error)
    +Snapshot(ctx, SnapshotQuery) (Snapshot, error)
  }
  class Store {
    <<interface>>
    +Load(ctx) ([]domain.Task, error)
    +LoadLinks(ctx) ([]domain.Link, error)
    +Apply(ctx, Mutation) error
  }
  class Service {
    -tasks map~ID,Task~
    -links linkGraph
    -apply(ctx, client, step, record) (ChangeEvent, error)
    -relations(id) Relations
  }
  class linkGraph {
    -byPair map~Pair,Link~
    -byTask map~ID,map~Pair~~
    +set(Link)
    +remove(Pair)
    +live(id, isLive) []Link
    +neighbours(id) []ID
  }
  class step {
    before, after map~ID,*Task~
    linksBefore, linksAfter map~Pair,*Link~
    +inverse() step
    +mutation() Mutation
  }
  class Mutation {
    Insert, Upsert []Task
    Remove []ID
    LinkUpsert []Link
    LinkRemove []Pair
  }
  class Relations {
    Links []LinkRef
    Blocked bool
  }
  class SqliteStore["sqlite.Store"]
  class memStore["memStore (core tests)"]
  class faultStore["faultStore (e2e server)"]
  Service ..|> Planner
  SqliteStore ..|> Store
  memStore ..|> Store
  faultStore ..|> Store
  Service --> Store
  Service --> linkGraph
  Service --> step
  step --> Mutation
  Service --> Relations
```

Happy path, AC-1 / AC-16: the user links B as blocked by A from the popover.
```mermaid
sequenceDiagram
  actor U as User
  participant LP as LinkPopover
  participant TS as TaskStore
  participant H as connectapi.LinkTasks
  participant S as core.Service
  participant DB as sqlite.Store
  U->>LP: presses l, types rep
  LP->>TS: searchCandidates(B, "rep", viewDay)
  TS->>H: SearchLinkCandidates
  H->>S: SearchLinkCandidates(CandidateQuery)
  S-->>H: []Candidate
  H-->>TS: SearchLinkCandidatesResponse
  TS-->>LP: candidates (title, day, cycle flag, relations)
  U->>LP: Enter on A
  LP->>TS: link(B, A, BLOCKED_BY)
  TS->>TS: push link op, predict B.links/A.links, blocked(B)=true, record mirror step
  Note over TS: glyph shows within one frame
  TS->>H: LinkTasks{client, task_id:B, prerequisite_task_id:A, kind:BLOCKED_BY}
  H->>S: LinkTasks(cmd)
  S->>S: validate, get(A), get(B), build step (linksBefore/After)
  S->>S: apply: wouldCycle? no
  S->>DB: Apply(Mutation{LinkUpsert:[A→B blocks]})
  S->>S: links.set, history.push, widen event (A, B + changed neighbours), publish
  S-->>H: ChangeEvent{Upserted:[A,B], Relations}
  H-->>TS: LinkTasksResponse{upserted, revision}
  TS->>TS: confirm op, settle
```

Failure path, AC-5 / spec › Undo: a hard link, or an undo, that would close a cycle.
```mermaid
sequenceDiagram
  participant TS as TaskStore
  participant H as connectapi
  participant S as core.Service
  participant DB as sqlite.Store
  alt LinkTasks A blocked by C, with A→B→C blocks
    TS->>H: LinkTasks{task_id:A, prerequisite_task_id:C, kind:BLOCKED_BY}
    H->>S: LinkTasks
    S->>S: apply → checkCycles: Reaches(A, C) over live blocks links
    S-->>H: ErrPrecondition (nothing persisted, no step, no event)
    H-->>TS: FAILED_PRECONDITION
    TS->>TS: drop op, mirror.failed(), notice "Couldn't save — change reverted"
  else Undo of a delete that resurrects a cycle
    TS->>H: Undo{client}
    H->>S: Undo
    S->>S: apply(inverse) → checkCycles fails
    S-->>H: ErrPrecondition (step stays on the undo stack)
    H-->>TS: FAILED_PRECONDITION → rollback + notice
  end
```

Propagation, AC-2 / AC-13 / AC-22: completing a blocker streams its dependents.
```mermaid
sequenceDiagram
  participant W as Other client (WatchChanges)
  participant S as core.Service
  participant DB as sqlite.Store
  S->>S: CompleteTask(A): step{before:A, after:A done}
  S->>S: apply: rel0 = relations of live neighbours of A (B)
  S->>DB: Apply(Mutation{Upsert:[A]})
  S->>S: tasks[A] done, rel1 = relations(B), B.Blocked true→false so B is added to Upserted
  S-->>W: ChangeEvent{Upserted:[A,B], Relations{A:…, B:{Blocked:false}}}
```

Data model: one row per unordered pair; deleted tasks keep their rows.
```mermaid
erDiagram
  tasks ||--o{ task_links : "from_id (prerequisite)"
  tasks ||--o{ task_links : "to_id (dependent)"
  task_links {
    TEXT from_id "prerequisite: blocks / is depended on"
    TEXT to_id "dependent: is blocked / depends on"
    TEXT kind "blocks | depends_on"
  }
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `domain/link.go` | domain | new | `LinkKind`, `Link`, `Pair`/`PairOf`, `Reaches`, `Blocked`, `LinkRole`/`Role`. Pure rules, table tests |
| `core/links.go` | core | new | `linkGraph` (pair map plus per-task index), `Service.relations`, `checkCycles`, `affected` widening, candidate search |
| `core/core.go` | core | changed | `Planner` gets 3 methods, plus the `LinkTasks`/`UnlinkTasks`/`CandidateQuery`/`Candidate`/`Relations`/`LinkRef` types. `Store.LoadLinks`, `Mutation.LinkUpsert/LinkRemove`, `Snapshot.Related`/`Relations`, `ChangeEvent.Relations`, `Result.Relations`. `ErrPrecondition` (taken from drag-reorder if it has merged, else added with the same name and text) |
| `core/undo.go` | core | changed | `step.linksBefore/linksAfter`, `linkChange`, `inverse` and `mutation` cover links |
| `core/planner.go` | core | changed | `New` loads links. `apply` gains the cycle check, the link writes in memory and the event widening. `Snapshot` fills `Related`/`Relations`. Commands build `Result` via `s.result(t)` |
| `store/sqlite` | store | changed | `LoadLinks`, link writes in `Apply`'s transaction, migration `0002_task_links_pair.sql` (unordered pair unique index, self-link guard) |
| `adapter/connectapi` | adapter | changed | `LinkTasks`, `UnlinkTasks`, `SearchLinkCandidates` handlers. `taskToProto(t, rel)`, `linkKindFromProto`, `ErrPrecondition` → `FailedPrecondition`. Snapshot `related` |
| `api/dayplan/v1/planner.proto` | contract | changed | See API design |
| `ui/src/lib/links.ts` | UI | new | `relationsOf`, `isBlocked(task, view)` (prediction mirror of `domain.Blocked`), `predictLink`/`predictUnlink` |
| `TaskStore` | UI | changed | Ops `link`/`unlink`, `searchCandidates`, `blocked(id)`/`linksOf(id)` getters. Keeps related tasks in `#base`. `UndoMirror.Step.also` for multi-task steps |
| `Popover.svelte` | UI | new | Generic anchored popover: anchor rect, below/flip-above, Esc and click-outside close, focus restored to the anchor, tokens. Shared with scheduling |
| `LinkPopover.svelte` | UI | new | Kind switch (Tab), filter input, candidate list (↑/↓/Enter, disabled cycle rows, linked state), stays open |
| `TaskLinks.svelte` | UI | new | Expanded-row groups (Blocked by / Blocks / Depends on / Needed by) with unlink glyphs |
| `TaskRow.svelte` / `TaskList.svelte` | UI | changed | Glyphs (`blocked`/`linked` props), links section under notes, `l` key, popover open/close, footer hint `l link` |
| `styles/tokens.css` | UI | changed | `--popover-shadow` (light/dark), `--z-popover: 4` |
| `test/acceptance/dependencies/` | test | new | One test per AC 1–15 and a README listing every AC (AC 16–23 point to e2e) |
| `test/acceptance/harness` | test | changed | **Extract**: shared helpers (`AddTask`, `Complete`, `Delete`, `Undo`, `Redo`, `Snapshot` reader, `Watch` reader skipping the baseline) moved from today-list and dock-badge, with both migrated |
| `test/e2e/links.spec.ts` | test | new | AC-16 … AC-23 |

## Interfaces & contracts

### Domain (`internal/domain/link.go`)
```go
// LinkKind is the kind of a link: a hard Blocks link or a soft DependsOn link.
type LinkKind int8

const (
	LinkBlocks    LinkKind = iota + 1 // the dependent is blocked while the prerequisite is unfinished
	LinkDependsOn                     // informational only
)

// Link joins two different tasks. Prereq blocks (or is depended on by) Dependent.
type Link struct {
	Prereq, Dependent ID
	Kind              LinkKind
}

// Pair is the unordered pair of task IDs a link joins; at most one link exists per Pair.
type Pair struct{ Lo, Hi ID }

func PairOf(a, b ID) Pair            // orders the IDs; a == b is the caller's error
func (l Link) Pair() Pair

// LinkRole is how a link reads from one of its tasks.
type LinkRole int8

const (
	RoleBlockedBy LinkRole = iota + 1 // this task is the dependent of a Blocks link
	RoleBlocks                        // this task is the prereq of a Blocks link
	RoleDependsOn                     // this task is the dependent of a DependsOn link
	RoleNeededBy                      // this task is the prereq of a DependsOn link
)

// Role returns how l reads from task id, and the other task. ok is false if id isn't an end of l.
func (l Link) Role(id ID) (role LinkRole, other ID, ok bool)

// Reaches reports whether to is reachable from from by following next (prereq → dependents).
// Iterative DFS, visits each node once.
func Reaches(from, to ID, next func(ID) []ID) bool

// Blocked reports whether a task is blocked given its live incoming links and whether each
// prerequisite is done: true if any Blocks link has an unfinished prereq.
func Blocked(id ID, links []Link, done func(ID) bool) bool
```

### Core (`internal/core`)
```go
// LinkTasks links Dependent to Prereq with Kind, replacing any link between the two.
type LinkTasks struct {
	Client            ClientID
	Dependent, Prereq domain.ID
	Kind              domain.LinkKind
}

// UnlinkTasks removes the link between two tasks, whatever its kind or direction.
type UnlinkTasks struct {
	Client ClientID
	A, B   domain.ID
}

// CandidateQuery asks which tasks For can be linked to.
type CandidateQuery struct {
	For   domain.ID
	Query string     // title fragment; "" = the tasks of Near (with carry-over)
	Near  domain.Day // the viewed day: empty query lists it, matches sort by distance to it
	Limit int        // 0 or > MaxCandidates = MaxCandidates (clamped, never rejected)
}

const MaxCandidates = 20

// Candidate is a task For may link to.
type Candidate struct {
	Task      domain.Task
	Relations Relations // the candidate's own links and blocked state
	Cycle     bool      // linking For as blocked by Task would create a cycle
}

// LinkRef is one live link as seen from a task.
type LinkRef struct {
	Other domain.ID
	Role  domain.LinkRole
}

// Relations are a task's derived link state.
type Relations struct {
	Links   []LinkRef // sorted by role, then Other
	Blocked bool
}

type Planner interface {
	// … existing methods unchanged …
	LinkTasks(ctx context.Context, cmd LinkTasks) (ChangeEvent, error)
	UnlinkTasks(ctx context.Context, cmd UnlinkTasks) (ChangeEvent, error)
	SearchLinkCandidates(ctx context.Context, q CandidateQuery) ([]Candidate, error)
}

type Store interface {
	Load(ctx context.Context) ([]domain.Task, error)       // unchanged: live tasks
	LoadLinks(ctx context.Context) ([]domain.Link, error)  // every stored link, any task state
	Apply(ctx context.Context, m Mutation) error
}

type Mutation struct {
	Insert, Upsert []domain.Task
	Remove         []domain.ID
	LinkUpsert     []domain.Link // replaces any link on the same Pair
	LinkRemove     []domain.Pair // no-op if absent
}

// Additions to existing read types (all additive):
//   Snapshot.Related   []domain.Task            // live other ends of the page's links, not in Tasks
//   Snapshot.Relations map[domain.ID]Relations  // for every task in Tasks and Related
//   ChangeEvent.Relations map[domain.ID]Relations // for every task in Upserted
//   Result.Relations   Relations                // for Result.Task

var ErrPrecondition = errors.New("failed precondition") // the same as drag-reorder's
```

**Command semantics (core is authoritative):**
- `LinkTasks`
  - Validation:
    - `validClient`;
    - both IDs canonical UUIDs (`canonicalUUID`, from drag-reorder or added here);
    - `Dependent != Prereq` → `ErrInvalid`;
    - `Kind` ∈ {Blocks, DependsOn} → `ErrInvalid`;
    - both tasks live (`get`) → `ErrNotFound`.
  - Building the step:
    - The existing link on the pair (live or not: both ends are live here, so it's live) goes in
      `linksBefore`.
    - The new link goes in `linksAfter`.
    - The step holds no task states.
  - An identical existing link is a no-op: it returns the current revision, applies nothing and
    records nothing (like `CompleteTask` on a done task).
- `UnlinkTasks`
  - Validation: the same, with `A != B`.
  - If no link exists, it is a no-op. Otherwise the step removes the existing link.
- `SearchLinkCandidates`
  - Validation: `For` must be live (`ErrNotFound`). `Limit` is clamped; a negative one is `ErrInvalid`.
  - Candidates are live, top-level, unfinished tasks other than `For`.
  - With an empty `Query`, it returns `InRange(Near, Near)` tasks, ordered by `sortTasks`.
  - Otherwise it returns tasks whose title contains `Query`. The match is case-insensitive
    (`strings.Contains(strings.ToLower(title), strings.ToLower(q))`, trimmed query). They are
    ordered by `|Day − Near|`, then day, then rank, then ID.
  - The result is truncated to `Limit`. The adapter blanks `notes` on candidate tasks; the UI
    never stores candidates in `#base`.
  - `Relations` are filled under `mu`, like every read.
  - `Cycle` is `Reaches(For, c.ID)` over live Blocks links, ignoring the existing For–c link (a
    replace removes it first).
  - Linear scan under `mu`, like `lastRank`. Benchmarked at 10k tasks.

**`apply` (still the single write path):**
1. `m := st.mutation()`, which includes the link writes. Insert/Upsert splitting is unchanged.
2. Collect the **touched** tasks (the step's task keys and both ends of each link key) and their
   neighbours from `links.neighbours(id)`. It reads **every stored link**, live or not, so a task
   coming back to life (undo of a delete) still finds its links. Compute the **after** link graph
   and live-task set virtually, without mutating. Then `checkCycles`: for every Blocks link that is live after the step and wasn't live before (added,
   or both ends just became live), it fails if `Reaches(link.Dependent, link.Prereq)` holds.
   A failure returns `fmt.Errorf("%w: link would create a cycle", ErrPrecondition)` before
   `Store.Apply`, so nothing changes.
3. Record `rel0 := relations` of every neighbour (from `neighbours`, live before the change) of a
   touched task.
4. `Store.Apply`, then update memory: `tasks` as today, then `links.set`/`links.remove`.
5. `affected` = the live touched tasks, plus each neighbour (from `neighbours`, live after the
   change) whose `relations` differ from `rel0`, or that has no `rel0` because it wasn't live
   before. A core unit test checks that undoing `DeleteTask(A)` streams A's dependent B blocked
   again.
   - `Upserted` lists `affected` in sorted ID order. `Removed` is unchanged.
   - `ChangeEvent.Relations` is filled for every upserted task.
6. Record and publish as today.

Neighbours of a renamed or edited task don't change relations, so notes edits don't widen events.

**Relations:**
- `relations(id)` is derived on read from `links.live(id, isLive)` and `domain.Blocked`.
- It is never stored.
- `Snapshot` computes it per returned task after paging.
- `Related` = the live other ends that aren't in the page.

**Undo (`undo.go`):**
- `linkChange(p domain.Pair, before, after *domain.Link) step` builds a link step.
- `inverse` swaps both pairs of maps.
- `mutation` emits link upserts and removes sorted by pair.
- `push` is unchanged: link steps have an empty session, so they never coalesce.
- A failed undo or redo (cycle) keeps the step, as today.

### Store (`internal/store/sqlite`)
- `0002_task_links_pair.sql` (re-check the number before writing; scheduling also plans a 0002):
  ```sql
  -- A link joins two different tasks, and at most one link exists per unordered pair.
  -- from_id is the prerequisite (it blocks, or is depended on by, to_id).
  CREATE UNIQUE INDEX task_links_pair ON task_links (min(from_id, to_id), max(from_id, to_id));
  CREATE TRIGGER task_links_no_self BEFORE INSERT ON task_links
    WHEN NEW.from_id = NEW.to_id BEGIN SELECT RAISE(ABORT, 'self link'); END;
  ```
  (`task_links` is empty in every shipped database, so the index can't fail.)
- `LoadLinks`: `SELECT from_id, to_id, kind FROM task_links`. Unknown kinds are an error.
- `Apply`, in the same transaction, runs `LinkRemove` and then `LinkUpsert`:
  - remove: `DELETE … WHERE min(from_id,to_id)=? AND max(from_id,to_id)=?`;
  - upsert: the same delete, then `INSERT`.
  - Links are hard-deleted rows. "Hidden while deleted" is a core read rule, not a row state.

### UI (TypeScript)
```ts
// ui/src/lib/links.ts — prediction mirror of domain.Link rules (core is authoritative)
export type Role = LinkRole; // generated enum
export function isBlocked(t: Task, view: Map<string, Task>): boolean; // derive from t.links: a BLOCKED_BY prereq blocks iff it is in the view and not done. Related tasks keep every live other end in #base, so a prereq missing from the view is deleted (or pending delete) and doesn't block — vitest covers optimistic delete of a blocker
export function predictLink(view: Map<string, Task>, dependent: string, prereq: string, kind: LinkKind): Map<string, Task>; // replaces any pair link on both tasks
export function predictUnlink(view: Map<string, Task>, a: string, b: string): Map<string, Task>;

// TaskStore additions
type Op = /* existing */ | { kind: "link"; dependent: string; prereq: string; linkKind: LinkKind } | { kind: "unlink"; a: string; b: string };
link(dependent: string, prereq: string, kind: LinkKind): void;   // optimistic, one mirror step (dependent + prereq)
unlink(a: string, b: string): void;
searchCandidates(forId: string, query: string, near: Date): Promise<Candidate[]>; // latest-wins; never sets loading state
blocked(id: string): boolean;   // isBlocked over the current view
linksOf(id: string): TaskLink[];
// UndoMirror.Step gains `also?: { id: string; before?: Task; after?: Task }[]` (additive);
// restore()/stateIn() handle every id in the step. #intentMany(ids, op) records it.
```
- **Extract** `#loadRange(range)`: one `TaskStore` helper that pages `GetSnapshot` and folds both
  `tasks` and `related` into `#base`. `start`, `cover` and `#resync` all use it (today they copy
  the paging; the convention's deferred extraction is due now, because the page shape changes). A
  vitest case checks that a resync keeps related tasks.
- `GetSnapshot` pages put `related` tasks into `#base` (forDay filters by day, so they never show
  in the wrong day). A related task may be completed, which is why it is shown dimmed in the links
  section.
- Responses of `LinkTasks`/`UnlinkTasks`/`Undo`/`Redo` and stream events upsert every affected
  task, so `#base` stays consistent with no special casing.

Components:
- `Popover.svelte` props: `{ anchor: HTMLElement; onclose: () => void; label: string; children: Snippet }`.
  - Positioning: `position: fixed`, placed below the anchor's rect and flipped above it when there
    isn't room.
  - Repositions on scroll and resize.
  - Esc and pointerdown outside call `onclose`. Focus returns to the anchor on destroy.
  - Opacity-only appear animation at `--motion-fast`.
  - `role="dialog"`, `aria-label`.
- `LinkPopover.svelte` props: `{ task: Task; anchor: HTMLElement; day: Date; onclose }`.
  - The kind switch is two `role="radio"` items, and Tab toggles them.
  - The input has `role="combobox"`; the list is a `role="listbox"` of `role="option"` items, with
    `aria-disabled` on cycle rows.
  - Keys are handled on the input with `stopPropagation`, so the global handlers stay out.
    `isTextField` already guards them.
- `TaskLinks.svelte` props: `{ links: TaskLink[]; resolve: (id) => Task | undefined; day: Date; onunlink(otherId) }`.
- `TaskRow` gains props `blocked: boolean`, `linked: boolean` and `links` (forwarded to `TaskLinks`
  when expanded), plus `onunlink`.
  - Glyphs follow drag-reorder's carried-over glyph markup
    (`<span class="glyph" role="img" aria-label="Blocked" title="Blocked by 2 tasks">`, 14×14 SVG,
    stroke `currentColor`).
  - They are placed after the in-progress tag and before the notes glyph.
  - Blocked uses `--text-muted`; the link glyph uses `--text-faint`.
- `TaskList`:
  - `l` (no modifiers, a row selected, not editing) opens `LinkPopover` anchored to the row.
  - Closing the popover refocuses `#task-<id>`.
  - Changing the day offset or the selection closes it.
  - The footer hint gains `<kbd>l</kbd> link`.

## API design
Additions to `api/dayplan/v1/planner.proto` (all additive; `buf breaking` expected clean). Field
numbers for `Task` are 14/15: **scheduling plans new Task fields too, and whichever feature merges
second renumbers before merging** (numbers are free until they reach `main`).

```proto
// LinkTasks links a task to another task it waits on: hard (BLOCKED_BY, the task is blocked while
// the other is unfinished) or soft (DEPENDS_ON, informational). At most one link exists between
// two tasks: linking a linked pair again with another kind or direction replaces the link, and
// the same link again changes nothing (unchanged revision, no undo step). Undoable.
// Errors: INVALID_ARGUMENT (same task twice, unspecified kind), NOT_FOUND for an unknown or
// deleted task, FAILED_PRECONDITION when a BLOCKED_BY link would create a cycle.
rpc LinkTasks(LinkTasksRequest) returns (LinkTasksResponse) {
  option (google.api.http) = {
    post: "/v1/tasks/{task_id}:link"
    body: "*"
  };
}

// UnlinkTasks removes the link between two tasks, whatever its kind or direction. Removing a
// link that doesn't exist changes nothing (unchanged revision, no undo step). Undoable.
// Errors: INVALID_ARGUMENT (same task twice), NOT_FOUND for an unknown or deleted task.
rpc UnlinkTasks(UnlinkTasksRequest) returns (UnlinkTasksResponse) {
  option (google.api.http) = {
    post: "/v1/tasks/{task_id}:unlink"
    body: "*"
  };
}

// SearchLinkCandidates returns the tasks a task can be linked to: unfinished, top-level tasks
// from any day, other than the task itself, whose title contains the query (case-insensitive),
// closest to the given day first. An empty query returns the given day's tasks, carried-over
// ones included, in list order. Returns at most 20 tasks; it is a bounded type-ahead, not a list.
// Errors: INVALID_ARGUMENT, NOT_FOUND for an unknown or deleted task.
rpc SearchLinkCandidates(SearchLinkCandidatesRequest) returns (SearchLinkCandidatesResponse) {
  option idempotency_level = NO_SIDE_EFFECTS;
  option (google.api.http) = {get: "/v1/tasks/{task_id}/linkCandidates"};
}

// LinkKind is the kind of a link, read from the dependent task (task_id): "task_id <kind>
// prerequisite_task_id", the same reading as LinkRole on Task.links.
enum LinkKind {
  // Unknown kind; rejected in requests.
  LINK_KIND_UNSPECIFIED = 0;
  // Hard: task_id is blocked by prerequisite_task_id while that task is unfinished.
  LINK_KIND_BLOCKED_BY = 1;
  // Soft: task_id depends on prerequisite_task_id (informational only).
  LINK_KIND_DEPENDS_ON = 2;
}

// LinkRole is how a link reads from the task that carries it.
enum LinkRole {
  // Unknown role; never sent by the server.
  LINK_ROLE_UNSPECIFIED = 0;
  // This task is blocked by the other task while that one is unfinished.
  LINK_ROLE_BLOCKED_BY = 1;
  // This task blocks the other task.
  LINK_ROLE_BLOCKS = 2;
  // This task depends on the other task (soft).
  LINK_ROLE_DEPENDS_ON = 3;
  // The other task depends on this task (soft).
  LINK_ROLE_NEEDED_BY = 4;
}

// TaskLink is one live link as seen from a task.
message TaskLink {
  // ID of the task at the other end.
  string task_id = 1;
  // How the link reads from this task.
  LinkRole role = 2;
}

// Task (additions, inside message Task)
  // Live links of the task (links to deleted tasks are hidden), sorted by role then task ID.
  // The other task may be outside the requested range, and links of related tasks may name
  // tasks not in the snapshot. No fixed bound per task. Output only; ignored in requests.
  repeated TaskLink links = 14;
  // Whether any task that blocks this one is unfinished. Derived by the server. Output only;
  // ignored in requests.
  bool blocked = 15;

// LinkTasksRequest links task_id (the dependent) to prerequisite_task_id.
message LinkTasksRequest {
  option (buf.validate.message).cel = {
    id: "link_tasks.distinct"
    message: "task_id and prerequisite_task_id must differ"
    expression: "this.task_id != this.prerequisite_task_id"
  };
  // Client issuing the command; scopes undo history (1..64 characters).
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // ID of the dependent task: the one that is blocked by, or depends on, the prerequisite.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // ID of the prerequisite task the dependent waits on.
  string prerequisite_task_id = 3 [(buf.validate.field).string.uuid = true];
  // Kind of link, read as "task_id <kind> prerequisite_task_id".
  LinkKind kind = 4 [(buf.validate.field).enum = {
    defined_only: true
    not_in: [0]
  }];
}

// LinkTasksResponse is the outcome of LinkTasks.
message LinkTasksResponse {
  // Tasks whose links or blocked state changed (both ends of the link, and the other end of a
  // replaced link), with their new state. Empty when nothing changed.
  repeated Task upserted = 1;
  // Revision after the command; unchanged when the link already existed (no undo step).
  uint64 revision = 2;
}

// UnlinkTasksRequest removes the link between task_id and other_task_id, in either direction.
message UnlinkTasksRequest {
  option (buf.validate.message).cel = {
    id: "unlink_tasks.distinct"
    message: "task_id and other_task_id must differ"
    expression: "this.task_id != this.other_task_id"
  };
  // Client issuing the command; scopes undo history (1..64 characters).
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // ID of one of the two linked tasks.
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // ID of the other linked task.
  string other_task_id = 3 [(buf.validate.field).string.uuid = true];
}

// UnlinkTasksResponse is the outcome of UnlinkTasks.
message UnlinkTasksResponse {
  // Both tasks with their new links and blocked state. Empty when nothing changed.
  repeated Task upserted = 1;
  // Revision after the command; unchanged when there was no link (no undo step).
  uint64 revision = 2;
}

// SearchLinkCandidatesRequest asks which tasks task_id can be linked to.
message SearchLinkCandidatesRequest {
  // ID of the task to link from.
  string task_id = 1 [(buf.validate.field).string.uuid = true];
  // Title fragment to match (at most 1000 characters); empty lists the tasks of day.
  string query = 2 [(buf.validate.field).string.max_len = 1000];
  // Day the user is viewing: an empty query lists it, and matches sort by distance to it.
  google.type.Date day = 3 [
    (buf.validate.field).required = true,
    (buf.validate.field).cel = {
      id: "search_link_candidates.day.valid"
      message: "day must have year 1..9999, month 1..12 and day 1..31"
      expression: "this.year >= 1 && this.year <= 9999 && this.month >= 1 && this.month <= 12 && this.day >= 1 && this.day <= 31"
    }
  ];
  // Maximum number of candidates; 0 means 20, and larger values are clamped to 20. Results
  // beyond 20 are not reachable: this is a bounded type-ahead with no page token (ADR 0017).
  int32 page_size = 4 [(buf.validate.field).int32.gte = 0];
}

// LinkCandidate is a task that can be linked to.
message LinkCandidate {
  // The candidate task, with its links and blocked state. Its notes are always empty here, to
  // keep each keystroke's response small; read the task itself for its notes.
  Task task = 1;
  // Whether linking the requesting task as blocked by this one would create a cycle, computed
  // as if any existing link between the two tasks were replaced first. Such a BLOCKED_BY link is
  // rejected; a DEPENDS_ON link is not.
  bool creates_cycle = 2;
}

// SearchLinkCandidatesResponse is the outcome of SearchLinkCandidates.
message SearchLinkCandidatesResponse {
  // Matching candidates, closest to the requested day first.
  repeated LinkCandidate candidates = 1;
}

// GetSnapshotResponse (addition, inside message GetSnapshotResponse)
  // At most one entry per distinct task linked from this page. Live tasks at the other end of a link of a task in this page and not in it (any day),
  // so a client can show every link without extra reads. A task may appear in several pages.
  // Bounded by the links of the page's tasks (not by page_size); BenchmarkSnapshot with links
  // guards the budget.
  repeated Task related = 4;
```
`UndoResponse`/`RedoResponse`/`WatchChangesResponse` need no new fields: their `upserted` now
also carries the affected neighbours, with `links`/`blocked`. Their docs are updated to say so.
The service header gains one sentence: "Tasks whose links or blocked state change as a
consequence of a command (e.g. dependents of a completed, uncompleted or deleted task) are
delivered through WatchChanges; a command's response carries only its own tasks." The docs of
`CompleteTask`, `UncompleteTask` and `DeleteTask` point to it.

| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| LinkTasks | `POST /v1/tasks/{task_id}:link` (`task_id` = dependent) | INVALID_ARGUMENT, NOT_FOUND, FAILED_PRECONDITION (cycle) | local, same as every RPC (none) |
| UnlinkTasks | `POST /v1/tasks/{task_id}:unlink` | INVALID_ARGUMENT, NOT_FOUND | — |
| SearchLinkCandidates | `GET /v1/tasks/{task_id}/linkCandidates` | INVALID_ARGUMENT, NOT_FOUND | — |
| Undo / Redo (changed behaviour) | unchanged | adds FAILED_PRECONDITION when the step would recreate a cycle | — |

## Data model & migrations
- One new migration, `0002_task_links_pair.sql`. Its number is re-checked at build time: if
  scheduling has merged a 0002 first, this one becomes the next free number.
- It adds a unique pair index and a self-link trigger. No data changes, because the table is empty
  in every shipped database.
- The row direction is fixed by this feature: `from_id` = prerequisite, `to_id` = dependent, for
  both kinds. A comment documents it in the migration, and `docs/architecture.md:73` is updated.
- FKs to `tasks(id)` stay valid on soft delete (rows remain), so a deleted task's links survive
  for undo. There is no hard delete of tasks anywhere.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Undoable link/unlink | **Extend** | `step` (`core/undo.go`), `Service.apply` | Adds link maps beside task maps. Undo/redo, history limits and the failure semantics come for free (ADR 0013) |
| Persistence | **Extend** | `core.Store` + `Mutation`, `sqlite.Store.Apply` | Same atomic transaction, so a link and its tasks never diverge |
| Precondition error | **Reuse** | `core.ErrPrecondition` + `toConnectError` (drag-reorder) | Never add a second sentinel. If this lands first, it adds the identical definition |
| UUID check | **Reuse** | `canonicalUUID` (drag-reorder) / the existing `uuid.Parse` check (`planner.go:133`) | The same rule as AddTask's `task_id` |
| Date validation | **Reuse** | drag-reorder's date CEL rule and `dayFromProtoStrict` | Conventions › Dates |
| No-op command semantics | **Reuse** | the `CompleteTask` early return | Unchanged revision, no step (AC-7) |
| Change fan-out | **Extend** | `ChangeEvent` (+`Relations`), `publish` unchanged | Additive field; existing consumers ignore it |
| Proto mapping | **Extend** | `taskToProto(t, rel)` in `convert.go` | A signature change makes every call site (incl. siblings' new RPCs at merge) pass relations: a compile-time guard |
| Graph reachability / blocked | **New** | `domain.Reaches`, `domain.Blocked` | Nothing similar exists (no traversal anywhere). Pure, so they go in domain |
| Link index in memory | **New** | `core.linkGraph` (unexported struct, not an interface) | One implementation, no seam |
| Title search | **New** | `Service.SearchLinkCandidates` | No search exists in Go. The `/` UI filter is client-side over one day. A linear scan matches `lastRank` practice |
| Anchored popover | **New** (shared) | `ui/src/lib/components/Popover.svelte` | No floating UI exists. Scheduling's date popover must reuse it (the spec's "one shared popover look") |
| UI prediction of blocked | **New** mirror | `ui/src/lib/links.ts` ↔ `domain.Blocked` | Follows the "prediction mirrors" convention. Cross-checked tests |
| Multi-task undo mirror step | **Extend** | `UndoMirror.Step.also` | Additive, so it doesn't collide with siblings' `kind`/`sealed` fields |
| Snapshot paging in the UI store | **Extract** | `TaskStore.#loadRange` used by `start`, `cover`, `#resync` | Three copies today (`tasks.svelte.ts:162,187,259`). The page now carries `related`, and `#resync` would drop it (conventions › Change stream) |
| Acceptance helpers | **Extract** | `test/acceptance/harness` (add, complete, delete, undo, redo, snapshot pager, watch reader) | Conventions require the next feature that needs them to move them and migrate today-list and dock-badge. This feature needs all of them |
| Test clock | Reuse as is | `harness.Now`/fixed clock | No new clock needed, so the `internal/testutil` extraction stays deferred |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| `domain` imports nothing from dayplan | `link.go` uses only stdlib |
| `core` declares its own seams and never imports store/api | `Store.LoadLinks` and `Mutation` links are core types. Relations are plain core types |
| Stores never import adapters/api | sqlite maps `domain.Link` ↔ rows only |
| Adapters talk to `core.Planner` only | The new handlers call the three new Planner methods. All proto mapping stays in `convert.go` |
| Plain types at every boundary | `domain.Link`, `core.Relations`, `core.Candidate` |
| Single write path, `apply` | Link commands, undo and redo all go through `apply`. The cycle check lives there |
| Reads never touch disk (ADR 0009) | Links are loaded at `New`. Search and relations are in memory |
| Intent RPCs, `client_id` on mutations (ADR 0011) | `LinkTasks`, `UnlinkTasks` |
| Paginated reads | `GetSnapshot` is still paged (related tasks ride on each page). The search is a bounded type-ahead (≤ 20) with no token: see Risks |
| Optimistic UI (ADR 0011/0014) | `link`/`unlink` ops in the overlay, rollback with the existing notice |
| UI reaches the core only via `client.ts` | New calls go through the generated client |
| Tenets 1/2/7/9 | In-place links section, one small anchored popover closed by Esc, quiet glyphs, no spinner (search keeps the previous list) |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 hard link blocks | domain.Blocked, core LinkTasks/relations, adapter | acceptance (+ core unit) |
| AC-2 completing blocker unblocks | apply widening, relations | acceptance |
| AC-3 soft link informational | relations | acceptance |
| AC-4 self-link | protovalidate CEL + core ErrInvalid | acceptance + core unit (core path) |
| AC-5 cycle rejected | domain.Reaches, apply checkCycles, toConnectError | acceptance + domain/core unit |
| AC-6 one per pair, replace | step pair keys, store pair index | acceptance + store round-trip |
| AC-7 idempotent | LinkTasks/UnlinkTasks no-op path | acceptance |
| AC-8 unlink | UnlinkTasks | acceptance |
| AC-9 undo/redo | undo.go link maps | acceptance + core unit |
| AC-10 deleted hidden / undo restores | live rule, apply widening | acceptance |
| AC-11 unknown/deleted rejected | `get` → ErrNotFound | acceptance |
| AC-12 cross-day + related | Snapshot.Related, relations | acceptance |
| AC-13 streamed | apply widening, ChangeEvent.Relations, WatchChanges | acceptance |
| AC-14 candidate search | SearchLinkCandidates | acceptance + core unit (ordering, limit) |
| AC-15 still pending, actionable | pending.go untouched | acceptance |
| AC-16 … AC-23 | Popover, LinkPopover, TaskLinks, TaskRow glyphs, TaskList `l`, TaskStore ops, links.ts | e2e (+ vitest for TaskStore ops/mirror, links.ts) |
| Undo recreating a cycle (edge case) | apply checkCycles in Undo | core unit |

## Security considerations
- Local only, with no authn. New inputs are validated in both layers: protovalidate (UUIDs, distinct
  IDs, enum defined/non-zero, query ≤ 1000, page_size ≤ 20, date range) and the core (canonical
  UUIDs, lengths in runes, kind range, distinct).
- The search query is matched with `strings.Contains`, never interpreted (no regex, no SQL: it runs
  in memory), so it carries no injection or ReDoS risk.
- Cycle search is iterative with a visited set, so it never recurses unboundedly, even on corrupted
  data. Relations computing never loops, because it reads one hop only.

## Alternatives considered
### Links as their own collection in the API and UI store (side map, not on Task): rejected
`ChangeEvent`, `#base`, `#render`, `restore`/`stateIn` and every consumer would gain a second
entity type with its own revision handling. Putting derived relations on `Task` makes the existing
task-only pipeline (overlay, mirror, stream) carry links unchanged. The cost is that a link change
upserts two tasks.

### Remove links when a task is deleted (cascade into the same step): rejected
It contradicts the settled "hidden while deleted". It would also make `DeleteTask` steps
multi-entity, and complicate a delete undone after other link changes. Keeping the rows and
deriving liveness is simpler and exactly reversible.

### `core.TaskView{domain.Task; Relations}` replacing `domain.Task` in Snapshot/Result/ChangeEvent: rejected
It is type-safer, but it changes every read type and test, and collides textually with every sibling
branch. Side fields plus the changed `taskToProto(t, rel)` signature get most of the safety at a
fraction of the churn.

### Blocked computed only in the UI: rejected
The spec and architecture require the core to own the rule, and other clients (CLI, phone) need it.
The UI only mirrors it for prediction.

### Paginated `ListLinkCandidates` with page tokens: rejected
The spec caps the type-ahead at 20 closest results, and nobody pages through it. Tokens add API
surface with no consumer. See Risks for the convention exception.

## Risks & open points
- **Pagination convention exception:** `SearchLinkCandidates` has no `page_token`. This is now
  recorded as a decision in ADR 0017 (bounded type-ahead), not left as a risk.
- **Sibling collisions** (all textual, resolved at merge by whichever lands second):
  - Task field numbers 14/15 vs scheduling;
  - migration `0002_` vs scheduling;
  - `ErrPrecondition`/`canonicalUUID`/date CEL vs drag-reorder (identical definitions);
  - `undo.go` `inverse()` vs drag-reorder/priority-phase `kind`/`sealed`, and the ADR 0013 text,
    which priority-phase also amends;
  - `UndoMirror.Step` vs siblings' `kind`;
  - TaskRow glyph slot order vs drag-reorder's carried glyph and priority-phase's dot. The order
    is: priority dot, title, in-progress tag, carried, blocked/link, notes.
- **Shared popover ownership:** this feature builds `Popover.svelte` first (scheduling has no design
  yet). Scheduling's design must reuse it. I'll add a learnings-inbox note so their design sees it.
- **Event widening cost:** `apply` computes relations before and after for the neighbours of
  touched tasks. That is O(degree), with degrees small in practice. Covered by a bench with 10k
  tasks and 5k links (`BenchmarkLinkTasks`, `BenchmarkCompleteWithDependents`, `BenchmarkSnapshot`
  with links).
- **`Result.Relations` relies on commands using `s.result(t)`:** sibling commands written before
  merge would return zero relations (the UI would briefly drop a task's links until the stream
  event). Mitigated by `taskToProto(t, rel)` failing to compile on their call sites at merge.
- **Completed-task edge:** completing a task that is itself blocked is allowed (settled). Its
  dependents' relations aren't affected by its own blocked state, only by its done state.

## Proposed ADRs
- **ADR 0017 (number re-checked at write time) — Task links: live-derived relations on reads.**
  Refines 0011 and 0013.
  - **Undo steps (refines 0013):** a step records the before/after state of every task **and every
    link pair** it touched. Links are keyed by unordered pair, and a link-only step holds no task
    states. `docs/architecture.md:63` is updated to match.
  - **Bounded type-ahead (refines 0011):** a query capped at a small fixed number of results (≤ 20)
    that nobody pages through is not list-like. It takes a bounded `page_size` and no token. One
    line goes into conventions › Pagination at learn.
  - **`related`** on snapshot pages is bounded by the page's links, not by `page_size`.
  - Links are stored once per unordered pair, with the direction prerequisite → dependent.
  - A link is live while both tasks are live (deleted tasks keep their rows, so undo restores
    them).
  - Blocked and per-task relations are derived by the core and carried on every `Task` the API
    returns, with snapshot pages adding the related tasks.
  - `apply` rejects cycles of live blocks links for commands and undo/redo alike, and widens events
    with neighbours whose relations changed.

Per repo convention, ADRs are committed in `docs/adr/` (the contracts slice writes it), not in
`BRAIN/decisions/`.
