# Design: Merge remote group writes (ApplyRemote) and normalize invariants on read
Spec: ./spec.md · Exemplars: sync-store (#66, `acc27ee`: store-side recording, migration with a Go seed,
`harness` outbox helpers) and occurrence-ids (#67, `4c4b86b`: two-replica acceptance helpers, revive path)

## Overview
Remote writes enter at the core (`Service.ApplyRemote`), which validates the whole batch against
the domain's group decoders and then hands it to a new store operation, `Store.Merge`. Inside one
transaction under `Store.mu`, the store compares stamps per group, writes the winning values onto
the entity rows, and keeps what it can't materialise in a new `sync_held` table: unknown groups,
newer schema versions, and groups of entities that aren't complete yet. It advances the clock and
returns the merged entities. The core then folds them into the in-memory graph through the same
`commit` and `announce` steps that `apply` uses (both extracted from `apply`), re-normalizes, and
publishes one event.

The **effective state** lives in the in-memory graph itself. `Service.tasks` and `linkGraph` hold
the effective values, so every read and check sees them unchanged. A new `effective` cache keeps
the stored values it overrides (ignored parents, absent links) and the `position` and `link` stamps
that order the greedy rules, and the rules themselves are pure domain functions. Local commands
write whole tasks from memory, so they store the effective value with no extra code (AC-24).
A structural local step whose own writes an override would defeat also writes the current
overrides (in the store mutation only), so its own writes are always effective.

The clock changes in the domain:
- `Receive` caps the clock, never the stamp.
- A new `TickAbove` gives each local write a stamp above that group's stored stamp.

A migration drops the foreign keys that would refuse early writes and adds `sync_held`.

## Diagrams

Placement. Solid accent = new, dashed accent = changed, grey = existing.
```mermaid
flowchart LR
  classDef new fill:#dbeafe,stroke:#2563eb,stroke-width:2px
  classDef changed fill:#fff,stroke:#2563eb,stroke-dasharray:5 3
  classDef existing fill:#f3f4f6,stroke:#9ca3af
  subgraph test["test/acceptance"]
    H["harness: Stack.Planner, NewReplica, Registers"]:::changed
    AR["apply-remote/ ACs + convergence_test"]:::new
  end
  subgraph core["internal/core"]
    SVC["Service.ApplyRemote"]:::new
    APPLY["Service.apply → commit + announce"]:::changed
    EFF["effective cache + normalize"]:::new
    CHK["checkTree / checkSeries / checkCycles (never blame)"]:::changed
    PORT["Store port: Apply→Stamps, LoadStamps, Merge"]:::changed
  end
  subgraph domain["internal/domain"]
    DEC["group decoders V1 + CheckTask"]:::new
    NORM["IgnoredParents / AbsentLinks"]:::new
    HLC["HLC.Receive (cap) / TickAbove"]:::changed
    ENC["TaskGroupsV1 … (frozen)"]:::existing
  end
  subgraph store["internal/store/sqlite"]
    MERGE["merge.go: Store.Merge"]:::new
    REC["recorder: per-group floor"]:::changed
    MIG["0008_sync_merge.sql"]:::new
  end
  AR --> H --> SVC
  SVC --> DEC
  SVC --> PORT
  SVC --> APPLY
  APPLY --> EFF --> NORM
  APPLY --> CHK
  MERGE -. implements .-> PORT
  MERGE --> DEC
  MERGE --> HLC
  REC --> HLC
  DEC --> ENC
```

Interfaces and implementations.
```mermaid
classDiagram
  class Store {
    <<interface>>
    +Apply(ctx, Mutation) (Stamps, error)
    +LoadStamps(ctx, Entity, Group) (map~string~Stamp, error)
    +Merge(ctx, []GroupWrite) (Merged, error)
    +Load / LoadLinks / LoadReminders / LoadSeries / LoadDeleted
    +Outbox(ctx, int) / AckOutbox(ctx, uint64)
  }
  class Service {
    +ApplyRemote(ctx, RemoteBatch) (RemoteResult, error)
    -commit(Mutation, Stamps)
    -announce(origin, touched, rel0, removed, seriesChanged)
    -normalize() []ID
  }
  class effective {
    -position map~ID~Stamp
    -link map~Pair~Stamp
    -parents map~ID~ID
    -absent map~Pair~Link
  }
  class sqliteStore["sqlite.Store"] {
    +Merge(...)
    +Registers(ctx) ([]GroupWrite, error)
  }
  class memStore["memStore (core tests)"]
  class nopStore["nopStore (connectapi bench)"]
  class faultStore["faultStore (e2e server, embeds sqlite.Store)"]
  sqliteStore ..|> Store
  memStore ..|> Store
  nopStore ..|> Store
  faultStore ..|> Store
  Service --> Store
  Service --> effective
```

ApplyRemote, happy path (AC-1, AC-14) and malformed batch (AC-16).
```mermaid
sequenceDiagram
  participant C as caller (harness / future sync worker)
  participant S as core.Service
  participant D as domain decoders
  participant St as sqlite.Store
  C->>S: ApplyRemote(ctx, RemoteBatch{Source, Writes})
  S->>D: decode each write (checkWrite)
  alt any write malformed
    D-->>S: error
    S-->>C: error wrapping ErrInvalid (nothing touched)
  else all valid
    S->>S: lock mu, rel0 := neighbourRelations(candidates)
    S->>St: Merge(ctx, writes)
    Note over St: one tx under Store.mu: per write stampOf → newer? putStamp, write row or sync_held, materialise complete entities, HLC.Receive (capped) → saveClock
    St-->>S: Merged{Mutation, Stamps, Changed}
    S->>S: commit(m, stamps) → normalize() → kickReminders
    alt visible change
      S->>S: announce(SyncClient(Source), …) → revision+1, publish
    else nothing visible
      S->>S: no revision, no event
    end
    S-->>C: RemoteResult{Changed}
  end
```

Local command on a normalized state (AC-24, AC-23).
```mermaid
sequenceDiagram
  participant U as API client
  participant S as core.Service
  participant St as sqlite.Store
  U->>S: UpdateTask(A, title)  (A's stored parent B is ignored, memory holds A with ParentID "")
  S->>S: checkTree/checkSeries judge only what the step changes
  S->>St: Apply(Mutation{Upsert A (ParentID "")})
  Note over St: recorder: before row has parent B, after has none → position + title changed, TickAbove(stampOf(group)) per group
  St-->>S: Stamps{A/position, A/title}
  S->>S: commit → drop A from effective.parents → normalize() (parents non-empty) → announce
```

Data model.
```mermaid
erDiagram
  sync_stamps ||--o| sync_held : "same key when held"
  sync_stamps {
    TEXT entity PK
    TEXT entity_id PK
    TEXT grp PK
    INTEGER wall
    INTEGER counter
    TEXT replica
  }
  sync_held {
    TEXT entity PK
    TEXT entity_id PK
    TEXT grp PK
    TEXT value
    INTEGER version
  }
  tasks {
    TEXT id PK
    TEXT parent_id "no FK after 0008"
  }
  task_links {
    TEXT from_id "no FK after 0008"
    TEXT to_id "no FK after 0008"
  }
  reminders {
    TEXT task_id PK "no FK after 0008"
  }
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `domain/groups.go` decoders | domain | new | `DecodeAliveV1`, `ApplyTaskGroupV1`, `DecodeLinkV1`, `ApplySeriesGroupV1`, `DecodeReminderV1`, `DecodePresentV1`. Strict: unknown fields are rejected, and re-encoding with the frozen V1 encoders must give the same bytes. The anonymous encoder structs are lifted into named unexported types (same tags and order; the goldens are untouched). |
| `domain/validate.go` | domain | new (extract) | `CheckTask(Task) error` (stored-form rules: canonical title 1..`MaxTitleLen`, notes, status note, phase, priority, reopen phase ≠ Done, `ValidRank`, day ≤ `LastDay`), `ValidRank` exported. `core.validTitle`, `validStatusNote` and the notes check call its pieces. `sqlite.scanTask` keeps range checks only (phase, priority, reopen phase via `domain.Phase.Valid`), so a legacy row never refuses startup (ARCH-10). |
| `domain/normalize.go` | domain | new | `IgnoredParents`, `AbsentLinks`: the greedy oldest-first rules (pure). |
| `domain/sync.go` HLC | domain | changed | `Receive(remote, now) HLC` (caps the clock at now+`MaxSkew`, returns no stamp). `TickAbove(now, floor) (HLC, Stamp)`. |
| `core/remote.go` | core | new | `RemoteBatch`, `RemoteResult`, `EntityRef`, `SyncClient`, `Service.ApplyRemote`, `checkWrite`. |
| `core/effective.go` | core | new | the `effective` cache, `Service.normalize`, and the stamp bookkeeping from `Apply`/`Merge`/`LoadStamps`. |
| `core/planner.go` `apply` | core | changed | split into `commit` (memory update) and `announce` (event + publish); both shared with `ApplyRemote`. It flushes overrides into structural steps, normalizes when needed, and `New` loads stamps and normalizes once. |
| `core/tree.go`, `series.go`, `links.go` checks | core | changed | Never blame the step: a violation fails only if the step created it. `generate` ends with one pass that writes a revived link that would close a cycle as absent (AC-26). |
| `core/core.go` `Store` port | core | changed | `Apply` returns `Stamps`; adds `LoadStamps` and `Merge`. Adds the `GroupKey`, `Stamps` and `Merged` types. |
| `sqlite/merge.go` | store | new | `Store.Merge`, `stampOf`, `putStamp` (extracted from `record`), held-row helpers, per-entity merge upserts, `Store.Registers`. |
| `sqlite/sync.go` recorder | store | changed | `record` uses `stampOf` + `TickAbove`. `Apply` returns the stamps it recorded. `write` uses the store clock for `deleted_at`. |
| `sqlite/migrations/0008_sync_merge.sql` | store | new | Rebuilds `tasks`, `task_links` and `reminders` without `REFERENCES` (indexes and the no-self trigger recreated), and creates `sync_held`. |
| `harness` | test | changed | `Stack.Planner()` (kept across `Restart`); `NewReplica`/`Replica` promoted from occurrence-ids; `Exchange(t, from, to)`, `Registers(t, stack)`. |
| `test/acceptance/apply-remote/` | test | new | AC tests + `convergence_test.go` (AC-27). |
| Store implementers and `Apply` callers | test | changed | memStore (`planner_test.go`, fake increasing stamps, `Merge` → `errors.ErrUnsupported`), failingStore (`reminders_test.go`), `insertLog` (`series_test.go:794`), nopStore (`connectapi/bench_test.go`), faultStore (`test/e2e/server/server.go:352`, overrides `Apply`), and `Apply` callers in `sqlite/*_test.go` incl. `bench_test.go` and `test/acceptance/occurrence-ids/upgrade_test.go` (ARCH-9). |
| docs | docs | changed | ADR 0033 (new), amendments to 0009/0018/0019/0022/0029/0032, `docs/architecture.md`. |

## Interfaces & contracts

```go
// ---- internal/domain/sync.go (changed) ----

// Receive returns the clock after observing remote: past remote's (Wall, Counter), but never
// past (now+MaxSkew, 0). The remote stamp is stored as received; only the clock is capped.
func (c HLC) Receive(remote Stamp, now time.Time) HLC

// TickAbove returns the clock after issuing a local stamp for a group whose stored stamp is
// floor (the zero Stamp when none), and that stamp. The stamp is Tick's when that is greater
// than floor, else (floor.Wall, floor.Counter+1, this replica), carrying into Wall when the
// counter is spent. The clock adopts the stamp only up to (now+MaxSkew, 0), like Receive.
func (c HLC) TickAbove(now time.Time, floor Stamp) (HLC, Stamp)

// ---- internal/domain/groups.go (new decoders, schema version 1) ----

// DecodeAliveV1 decodes a task alive value.
func DecodeAliveV1(v []byte) (alive bool, created time.Time, err error)
// ApplyTaskGroupV1 returns t with group g (any task group but alive) set from v.
func ApplyTaskGroupV1(t Task, g Group, v []byte) (Task, error)
// DecodeLinkV1 decodes the link value of pair id ("<Lo>/<Hi>"); the prerequisite must be one end.
func DecodeLinkV1(id string, v []byte) (l Link, present bool, err error)
// ApplySeriesGroupV1 returns sr with group g (rule or open) set from v.
func ApplySeriesGroupV1(sr Series, g Group, v []byte) (Series, error)
// DecodePresentV1 decodes a present value (the series present group).
func DecodePresentV1(v []byte) (bool, error)
// DecodeReminderV1 decodes the reminder value of task id.
func DecodeReminderV1(id ID, v []byte) (r Reminder, present bool, err error)
// KnownGroup reports whether g is a group of entity e in schema version 1.
func KnownGroup(e Entity, g Group) bool
// MaxGroupValue is the largest group value accepted from another replica, in bytes.
const MaxGroupValue = 512 << 10
// Every decoder fails (error wrapping ErrInvalidGroup) on unknown fields, a non-canonical
// encoding (re-encoding must give v back), or a value CheckTask / Rule.Valid / ValidRank reject.
var ErrInvalidGroup = errors.New("invalid group value")

// ---- internal/domain/validate.go (extracted) ----
func CheckTask(t Task) error // stored-form rules, see Components
func ValidRank(r string) bool

// ---- internal/domain/normalize.go (new) ----

// IgnoredParents returns the tasks whose stored parent the effective state ignores (ADR 0029,
// 0033). tasks are the live tasks with their stored ParentID. Tasks are taken in increasing
// (position stamp, ID) order; a task keeps its parent only if, given the parents kept so far,
// the parent is in tasks, is on the task's day, is top-level, and the task has no kept subtask.
func IgnoredParents(tasks map[ID]Task, position func(ID) Stamp) map[ID]bool
// AbsentLinks returns the pairs of live Blocks links the effective state treats as absent.
// live are the Blocks links whose two tasks are live. They are taken in increasing (link stamp,
// Pair) order; a link that would close a cycle (Reaches) with those kept so far is absent.
func AbsentLinks(live []Link, link func(Pair) Stamp) map[Pair]bool

// ---- internal/core/core.go (Store port, changed) ----

// GroupKey names one register.
type GroupKey struct {
	Entity domain.Entity
	ID     string
	Group  domain.Group
}
// Stamps are the stamps a write recorded, by register.
type Stamps map[GroupKey]domain.Stamp

type Store interface {
	// ... Load, LoadLinks, LoadReminders, LoadSeries, LoadDeleted, Outbox, AckOutbox unchanged ...

	// Apply persists m atomically and returns the stamp it recorded for every field group whose
	// value changed (empty when nothing changed).
	Apply(ctx context.Context, m Mutation) (Stamps, error)
	// LoadStamps returns the stored stamp of group g of every entity of kind e that has one, by
	// entity ID (domain.PairID for links).
	LoadStamps(ctx context.Context, e domain.Entity, g domain.Group) (map[string]domain.Stamp, error)
	// Merge merges other replicas' group writes (ADR 0029, 0033), validated by the caller,
	// last-writer-wins per register, in one transaction: nothing changes on error. It never
	// writes the outbox. It advances the clock past every received stamp (capped, HLC.Receive).
	Merge(ctx context.Context, ws []GroupWrite) (Merged, error)
}

// Merged is what a Merge changed.
type Merged struct {
	// Mutation holds the current stored value of every materialised entity whose rows changed:
	// live tasks in Upsert, deleted tasks in Remove (with DeletedTasks giving their values),
	// links, reminders and series in their Upsert/Remove lists (Remove = present false).
	Mutation     Mutation
	DeletedTasks map[domain.ID]domain.Task
	// Stamps holds the new stamps of every changed register.
	Stamps Stamps
	// Changed lists every entity with a changed register, materialised or held.
	Changed []EntityRef
	// Counts of the batch's writes: won (newer, applied or held), ignored (not newer), held.
	Received, Won, Ignored, Held int
}

// ---- internal/core/remote.go (new) ----

// EntityRef names a synced entity.
type EntityRef struct {
	Entity domain.Entity
	ID     string
}
// RemoteBatch is a batch of other replicas' group writes.
type RemoteBatch struct {
	// Source is the replica the batch came from (a canonical UUID); events carry SyncClient(Source).
	Source string
	// Writes are merged in any order; Seq is ignored.
	Writes []GroupWrite
}
// RemoteResult reports what ApplyRemote changed, for per-device undo invalidation (feature 4).
type RemoteResult struct {
	Changed                         []EntityRef
	Received, Won, Ignored, Held int
}

// SyncClient is the origin of changes merged from replica.
func SyncClient(replica string) ClientID { return ClientID("sync:" + replica) }

// ApplyRemote merges a batch of other replicas' group writes (ADR 0029, 0033). It validates every
// write first and fails with an error wrapping ErrInvalid (nothing changed) when any is malformed.
// It records no undo step, runs no command logic and never writes the outbox. When the effective
// state changed, it bumps the revision once and publishes one ChangeEvent with SyncClient(Source).
func (s *Service) ApplyRemote(ctx context.Context, b RemoteBatch) (RemoteResult, error)

// ---- internal/store/sqlite (beside the port) ----

// Registers returns every stored register (Seq 0), enumerated from sync_stamps: its value (the
// held row when one exists, else the value read from the entity's row), version and stamp,
// sorted by (entity, ID, group). Groups with no stamp (defaults) are not registers. Tests
// compare replicas with it.
func (s *Store) Registers(ctx context.Context) ([]core.GroupWrite, error)
// LastStamp returns the clock's latest stamp (tests assert the clock is unchanged or capped).
func (s *Store) LastStamp() domain.Stamp

// ---- test/acceptance/harness ----
func (s *Stack) Planner() *core.Service
type Replica struct { *Stack; Clock *SettableClock }
func NewReplica(t *testing.T, start time.Time) *Replica
// Exchange applies from's whole outbox to to (one batch, Source = from's replica ID) and returns the result.
func Exchange(t *testing.T, from, to *Replica) core.RemoteResult
func Registers(t *testing.T, s *Stack) []core.GroupWrite
```

### Rules the contracts carry
- **Validation (`checkWrite`, core):**
  - Source and every `Stamp.Replica` are non-empty canonical UUIDs. Every `ID` is a canonical
    UUID, or `<Lo>/<Hi>` of two different canonical UUIDs (Lo < Hi) for a link. `Version ≥ 1`.
    The value is a JSON object of at most `MaxGroupValue` bytes.
  - Known group at version 1: the domain decoder must accept it. Decoders run on a zero entity
    **carrying the write's ID** (a task with `ID = w.ID`), and `CheckTask` also rejects
    `ParentID == ID` (ARCH-3), as well as an empty or invalid day or rank and an over-long title.
  - Unknown entity or group, or version > 1: only the generic checks above.
- **Merge, per write** (in batch order):
  - `cur := stampOf(key)`. If one is stored and `w.Stamp ≤ cur`, the write is ignored, but the
    clock still receives the stamp.
  - Otherwise `putStamp`, then:
    - a known group at v1 whose entity is materialised: write the field(s) onto the row, and
      delete any held row for the key;
    - a known group at v1 whose entity is not materialised yet: hold it;
    - an unknown group or version > 1: hold it. The row keeps its last v1 value, and the held row
      takes precedence in `Registers`.
  - A winning `alive` value writes `created_at` too, as well as `deleted_at` (set or cleared). The
    core takes both into memory and `s.deleted`, so two replicas that created the same derived
    occurrence end with one `created_at` (ARCH-4).
  - **Materialisation:** after all writes, every entity whose required groups are held at v1 is
    materialised, and **every** held v1 row of that entity is applied and deleted (ARCH-7); only
    unknown or v>1 rows stay held. Required groups: task = alive + position + title (others take
    a new task's defaults); series = present + rule; link and reminder = their single group.
  - **Replica-local metadata:** `updated_at` and `deleted_at` are not synced groups (ARCH-5).
    `updated_at` is the local time of the last local or merged change to the row. The API shows
    it, so the comparisons in AC-5, AC-25 and AC-27 compare registers and effective state, and
    `ListTasks` without `updated_at` (spec revision).
  - `Merged.Stamps` holds the stamp of every changed register, **plus** the `position` stamp of
    every task and the `link` stamp of every link in `Merged.Mutation`, even when that register
    didn't change in this batch, so the core always has the stamps that order normalization
    (ARCH-2).
  - `Merged` counts what the batch did (`Received`, `Won`, `Ignored`, `Held`), and
    `RemoteResult` passes these counts on (ARCH-8).
- **Local writes:** `record` reads `stampOf(key)` and stamps with `TickAbove(now, cur)`. A local
  write of a group drops any held row for that key, so a v2 value loses to the newer local v1 write.
- **Effective state:** `normalize` runs after `commit` when:
  - the write is remote;
  - `effective.parents` or `effective.absent` is non-empty; or
  - the step brought back a task.

  It rebuilds the stored view (memory plus the overrides), calls the two domain rules, puts the
  effective tasks back into `s.tasks` (re-indexing `subtasks`) and the effective links into
  `linkGraph`. It returns, for each ID whose effective parent or link set changed, its **old effective task and
  relations** (snapshotted before it overwrites them), so `announce` compares and widens correctly
  for tasks outside the batch (ARCH-18).
  `New` loads the `position` and `link` stamps (`LoadStamps`) and normalizes once.
- **Flush overrides when a local write would lose (ARCH-1, ARCH-15, ARCH-16).** An override can
  block a local write from taking effect. For example, stored A→B is kept and B→A is ignored;
  nesting A under C un-ignores B→A, which then out-ranks A's new parent. So in `apply`, after
  `tree` and the checks, for every structural step (a command, undo or redo that changes a task's
  parent, day or liveness, or any link) while overrides exist:
  1. Run the greedy rules over the stored view plus the step, treating the step's writes as the
     newest (true unless a far-future stamp from another replica out-ranks them).
  2. If every parent and link the step itself writes is kept, add nothing. `normalize` then
     re-evaluates after commit, so an ignored parent can still take effect again when what blocked
     it changes, as the spec says (e.g. un-nesting B lets A's stored parent B come back).
  3. Otherwise, append **every current override** as its effective value to the `Mutation` sent to
     `Store.Apply`, **never to the step or history**:
     - an ignored parent: the in-memory task with `ParentID` cleared;
     - an absent link: its pair with `present = false`.

     An entity that the step itself writes is left out of the flush, because the step's value wins.
     After this, stored = the validated effective state plus the step, so the greedy rules keep
     everything.

  The real stamps are known only after `Store.Apply`. If, after commit, `normalize` finds one of
  the step's own writes not kept (only possible with a far-future stamp), `apply` runs step 3 as a
  follow-up `Store.Apply`, still under `s.mu` and before `announce`. A failure there is logged
  through the error return like any store failure: the command is committed, and its write stays
  overridden until the next structural command.
  Undo never sees flush entries, so it can't revert tasks the user didn't touch. These are the
  only writes a merge ever causes, and only to keep the user's own command effective. Spec revision
  listed under Risks. AC-27 asserts that after every local command, its own parent and link writes
  are effective.
  Non-structural steps (title, notes, status) write only the task they touch, which already holds
  the effective parent (AC-24).
- **Generation revive (AC-26, ARCH-17).** At the **end of `generate`**, after the copied links and
  the series move, one pass:
  - for each revived task (`st.revive`), in pair order, take its stored links that aren't in
    `st.linksAfter`;
  - add each to a working graph (the effective graph plus the step's links) if it doesn't close a
    Blocks cycle; otherwise the step gets a `present = false` entry for that pair.

  The step is then valid on its own, `checkCycles` needs no exemption, and the copied links stay
  effective. This entry is part of the user's intent (the completion) and is undoable like the rest
  of the generation.
- **`checkCycles`:** unchanged in logic, run on the effective graph. Undo/redo of a delete still
  fails on a cycle, as today (ADR 0018; AC-29). The cycle can only come from a concurrent change
  while the task was deleted. The user can then undo nothing older on this device, and feature 4
  drops such steps anyway. This is recorded in ADR 0033 (ARCH-13).
- **Never blame the step (ARCH-6).** The "before" state is the current **in-memory effective
  state**, not `st.before`, because undo/redo steps' before maps may be stale. Each merge-breakable
  rule is checked per instance:
  - Done parent with open subtask, keyed by (parent, child): only the done-parent branch of
    `checkChild` is exempt. A step fails only if, after the step, a pair is in violation that isn't
    in violation in memory now. Moving a done parent to another day (subtasks carried) passes.
    Nesting an open task under a different done parent fails.
  - Series member is a subtask, keyed by task.
  - Series open pointer not live, a subtask, or in another series, keyed by series.

  The structural rules (live parent, same day, one level, no parent or Blocks cycles) can't be
  broken in the effective state, so they keep their current checks. AC-23 gains the two cases
  above.
- **Publishing (ARCH-14):** `ApplyRemote` publishes only when the event it builds has any upserted
  or removed task or series. Each candidate is compared by its effective value with the state
  before the merge, so a winning write that sets the same value publishes nothing.
- **Order:** reads keep `(day, rank, ID)`. Rank ties already sort by ID, so AC-22 holds. ADR
  0029's "(day, parent, rank, ID), as reads already are" is wrong about today's reads. Adding the
  parent would change the snapshot order and the page cursor for nothing, so the ADR text is
  corrected and the spec's Order line is revised to match (see Risks).
- **Logging (ARCH-8):** the core and store have no logger, and adding one for a caller that
  doesn't exist yet isn't worth it. `RemoteResult` carries the counts. The sync worker (feature 5)
  logs one debug line per batch and a warn on a rejected batch, and the rejection error names the
  key and the rule, never the value (spec revision).

## API design
None. There are no proto or RPC changes (spec non-goal).

## Data model & migrations
Migration **0008_sync_merge.sql** (next free number; nothing in flight claims 0008):
- Copies with **explicit column lists** (`INSERT INTO x_new (cols) SELECT cols FROM x`), keeping every CHECK and DEFAULT added by 0003, 0005, 0006 and 0007 (ARCH-10).
- Rebuilds `tasks`, `task_links` and `reminders` with the same columns, `CHECK`s and `STRICT`, but
  without `REFERENCES`. This follows the "side tables have no foreign keys" convention, extended
  to `tasks.parent_id`, because merged rows may point at tasks this replica doesn't have yet. It
  recreates `tasks_live_day`, `task_links_pair` and the `task_links_no_self` trigger. Order: create
  `*_new` → copy → drop `reminders`, `task_links`, then `tasks` → rename. `foreign_keys` stays on
  (no FKs remain to enforce).
- `CREATE TABLE sync_held (entity TEXT NOT NULL, entity_id TEXT NOT NULL, grp TEXT NOT NULL,
  value TEXT NOT NULL, version INTEGER NOT NULL CHECK (version >= 1), PRIMARY KEY (entity,
  entity_id, grp)) STRICT, WITHOUT ROWID;`. Its stamp is the `sync_stamps` row with the same key.
- No Go seed. Existing data needs nothing: no held rows, and stamps already exist.
- A store test proves 0008 preserves every row and column of a populated database at version 7
  (`openAtVersion`), and that the rebuilt indexes and trigger exist.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Stamp compare | Reuse | `domain.Stamp.Compare` | exact |
| Clock receive/cap | Extend | `domain.HLC.Receive` (contract changes), new `TickAbove` | spec's per-group floor; `Receive` had no production caller |
| Group decode | Extend | `domain/groups.go`: named V1 structs + decoders | inverse of the frozen encoders, in the same file so they can't drift |
| Value validation | **Extract** | `domain.CheckTask`, `ValidRank` | rules are spread over `core.validTitle`/`validStatusNote`/notes check and `sqlite.scanTask`; the merge would be a third copy. Those callers are migrated in this feature. |
| Link kind map | Extract | `domain` `linkKindV1` + inverse; `sqlite.linkKinds` uses it | near-duplicate |
| Cycle test | Reuse | `domain.Reaches` | exact |
| Tree predicate | Reuse (logic) | `checkChild` rules restated in `domain.IgnoredParents` over stored values | `checkChild` works on core state; the domain rule is pure and shared by memory and tests |
| Memory update + publish | **Extract** | `Service.commit`, `Service.announce` from `apply` | the remote path would otherwise copy `apply`'s block |
| Stamp upsert | Extract | `sqlite.putStamp` from `recorder.record` | shared by record and merge |
| Group readers | Reuse | `taskGroups`/`linkGroups`/`seriesGroups`/`reminderGroups` | `Registers` and merge's current values |
| Row writes | Extend | `taskArgs`, `linkKindColumn` reused by merge upserts | merge needs explicit present/deleted values, which `write`'s Mutation semantics can't express (an absent-link tombstone row, a deleted task first seen deleted) |
| Clock save | Reuse | `recorder.saveClock` | — |
| Origin constant | Extend | `core.SyncClient` beside `ReminderClient` | precedent |
| Two-replica helpers | **Extract** | `harness.Replica`/`NewReplica` from `occurrence-ids/helpers_test.go` (that folder migrates to it), plus `Exchange`, `Registers` | the third feature with replicas |
| Outbox helpers | Reuse | `harness.Outbox`, `AckAll`, `GroupValue` | exact |
| Seeded randomness | New | `math/rand/v2` PCG in `convergence_test.go`, no new module | no property-test lib in go.mod; rapid's shrinking isn't worth a dependency at this size |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| domain imports nothing from dayplan | decoders, validator, normalize and HLC use stdlib only |
| core declares its ports; never imports store | `Merge`, `LoadStamps`, `Stamps` are on `core.Store`; the sqlite store implements them |
| store never imports adapters/api | merge.go imports core and domain only |
| single write path (ADR 0009) | local writes still go only through `apply`; remote writes go through `ApplyRemote`, which shares `commit`/`announce` and the same `mu`. ADR 0033 amends 0009 to name the second entry |
| multi-task invariants run in `apply` | normalization runs inside the locked write path after every relevant commit |
| side tables have no FKs | 0008 removes the last FKs |
| ID uniqueness: `s.deleted` kept through put/remove | `commit` goes through `put`/`remove`; a task first seen deleted enters `s.deleted` with its `created_at` |
| reads never touch disk | effective state is in memory; `Registers` is a test-facing store read |
| testutil leaf, depguard | harness uses testutil as today; no new adapter |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| 1, 2, 3, 4 | ApplyRemote, Merge | acceptance (+ store unit for stamp compare) |
| 5 | Merge, normalize | acceptance; AC-27 generalises it |
| 6, 7 | Merge materialisation, `sync_held`, commit | acceptance + store unit (required groups per entity) |
| 8, 9 | Merge, commit (`s.deleted`, series index) | acceptance |
| 10 | commit → kickReminders | core unit (settable clock, `WatchReminders`) + acceptance |
| 11 | Merge never writes outbox | acceptance |
| 12, 13 | HLC.Receive/TickAbove, recorder floor | domain unit + acceptance |
| 14 | announce, SyncClient | acceptance (`WatchChanges`) |
| 15 | ApplyRemote (no tree/generate/history) | acceptance |
| 16 | checkWrite, decoders | domain unit (table) + acceptance |
| 17 | `sync_held`, Registers | acceptance + store unit (restart) |
| 18–22 | domain normalize, core normalize | domain unit (table) + acceptance |
| 23 | never-blame checks | core unit (memStore can seed violations) + acceptance |
| 24 | memory holds effective → recorder | acceptance |
| 25 | `New` loads stamps + normalize | acceptance (Restart) |
| 26 | `generate`'s final pass writes cycle-closing revived links as absent | core unit + acceptance |
| 27 | everything | `test/acceptance/apply-remote/convergence_test.go` |
| 28 | Merged.Changed → RemoteResult | acceptance |
| 29 | — | existing suites (`make test`, `make test-e2e`) |

Tests that change on purpose: `domain/sync_test.go` `TestHLCReceive*` (new contract), and
`occurrence-ids/helpers_test.go` (moves to `harness.NewReplica`). Every `Store.Apply` call site and
fake changes signature: memStore, failingStore, nopStore, and the sqlite tests that call `Apply`.

## Security considerations
- Remote values are untrusted: strict decoding (no unknown fields, canonical bytes), domain
  validation, ID and replica format, and a size cap are all checked before the store is touched.
  The batch is all-or-nothing.
- Held values are opaque text. They are never decoded unless they become known v1 groups, and
  they are size-capped.
- No logging of values: the debug line per batch has counts and the source replica, and a rejected
  batch logs at warn with the reason (key and rule, no value).
- Dropping FKs removes a defence-in-depth check. Integrity is kept by the core (live checks,
  normalization), and early writes need it gone.

## Alternatives considered
### Keep FKs and hold every write whose references don't resolve — rejected
Rows would then differ from registers (a task with an unresolved parent stored top-level). The
recorder compares rows, so AC-24's explicit write of the effective value would be lost, and
`sync_held` would have to be re-scanned on every insert.
### Disable `PRAGMA foreign_keys` instead of rebuilding tables — rejected
It's simpler, but leaves a schema that claims constraints nobody enforces.
### A full register table (every group's value stored as JSON beside the rows) — rejected
It duplicates all state, and the recorder and loads would need to keep two representations in step.
### Effective state as a read-time overlay (`view(t)` at every read) — rejected
More than 40 call sites read `ParentID`, the subtasks index or `linkGraph`, and missing one is a
silent bug. Keeping effective values in memory makes reads, checks and AC-24 correct by
construction.
### Normalize after every write — rejected
A full pass costs O(n log n) on every command (perf budget, tenet 9). It only matters when
overrides exist, the write is remote, or a task comes back.
### pgregory.net/rapid for AC-27 — rejected
It adds a dependency for shrinking. A printed seed plus the generated history is enough at this
scale.

## Risks & open points
- **Spec revisions (need your approval at the gate):**
  - AC-5, AC-25 and AC-27 compare registers, effective state, and `ListTasks` **without
    `updated_at`**. `updated_at` and `deleted_at` are replica-local metadata (ARCH-5).
  - Observability: the per-batch debug and warn log lines move to the sync worker (feature 5).
    `RemoteResult` carries the counts, and errors name the key and the rule, never the value.
  - AC-23 adds two cases: moving a done parent with an open subtask to another day passes, and
    nesting an open task under a different done parent fails.
  - Flush: when a structural local command would otherwise lose to an override, the replica writes
    the current overrides as ordinary local writes (store only, not undoable). This narrows the
    non-goal "no automatic repair writes": a merge never writes by itself, but a user command may
    write overrides out to stay effective.
  - AC-27 adds two cases: after every local command, its own parent and link writes are
    effective; and concurrent completion of the same occurrence converges on one `created_at`.
  - The spec's Order line `(day, effective parent, rank, ID)` becomes `(day, rank, ID)`. AC-22's
    outcome is the same.
  - A task materialises once **alive, position and title** have arrived, not alive alone. A row
    can't exist without a day and title, and a creating replica always writes them together.
  - ADR 0029's order wording is corrected in ADR 0033.
- **Migration 0008 rebuilds `tasks`.** It is the largest schema change yet. It is covered by the
  version-7 round-trip test and runs in the migration transaction.
- **Recompute cost.** Normalization is skipped on the common path. `BenchmarkApplyRemote` and the
  existing `BenchmarkApply*` guard it, and a full normalize of 1,000 tasks is budgeted at under 2 ms.
- **AC-27 runtime with `-race`.** It's tuned to under 10 s on the CI runner. The default number of
  histories is picked at build time from a measurement.
- **Undo after a remote change** can overwrite it until feature 4 (spec non-goal).
- **Mixed versions (ARCH-12, ARCH-19):** registers always converge, but effective state can
  differ while a v>1 value wins any known group (each replica shows its own last readable v1
  value). AC-27's generator emits only v1 writes. More specifically, if a replica has only ever seen a v>1 value for a required group
  (e.g. `title`), it never materialises that task, while a peer that saw v1 first shows it. Their
  registers are identical but their effective states differ until a v1 write arrives. This is
  accepted and documented in ADR 0033: mixed-version pairs are transient, and app updates bring
  them in line.
- **Unknown fields in a known group at v1** are rejected as malformed. A newer app must bump the
  version for any shape change, as ADR 0032 says.

## Proposed ADRs
**0033 — Remote merge and effective state** (committed in `docs/adr/` in the build's first slice,
per project convention):
- the `Store.Merge`, `LoadStamps` and `Apply → Stamps` port changes;
- `sync_held`;
- materialisation rules;
- the clock cap and per-group floor;
- effective state held in memory, with greedy oldest-first rules;
- never-blame checks;
- flushing overrides only when a structural local write would otherwise lose (mutation only, never undo history);
- `updated_at`/`deleted_at` as replica-local metadata;
- the mixed-version materialisation limit;
- dropping FKs.

It amends 0009 (the second entry through `ApplyRemote`), 0018 (cycle checks run on effective
links; `generate` writes a cycle-closing revived link as absent; undo of a delete still fails on a cycle), 0019 (effective parents; never blame), 0022 (series checks never
blame), 0029 (clock clamp wording; order wording) and 0032 (`Receive`/floor; `Apply` returns stamps).
