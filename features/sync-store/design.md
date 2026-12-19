# Design: Sync-capable store (replica clock, group stamps, outbox, tombstones)
Spec: ./spec.md · Exemplar feature: reminders `5d6fa8e` (migration + `core.Store` port additions + doubles + harness + acceptance folder)

## Overview
All sync bookkeeping lives **in the SQLite store**, behind the existing `core.Store` port. The core's
write path (`Service.apply` → `Store.Apply(Mutation)`) is unchanged: the mutation still carries
"after" values only. Inside `Apply`'s transaction the store works out the mutation's **net** effect
per entity, reads each affected entity's current row, encodes old and new values **per field group**
as canonical JSON, and for every group whose bytes differ: takes a stamp from the replica's
hybrid logical clock, upserts the group's stamp and replaces the group's pending outbox entry.
The clock's state is written in the same transaction and adopted in memory only after commit.
Links, reminders and series get a `present` column; removals flip it instead of deleting, and the
`Load*` reads skip tombstones. The HLC, the sync vocabulary (stamps, entities, groups) and the
**group value codec** are pure domain code: the values travel between replicas, so they are a domain
contract the core (feature 3) can use, not a store internal. Migration 0007 adds the tables, and a Go seed step in the same migration transaction
creates the replica and stamps and queues every existing group. The port gains `Outbox` and `AckOutbox`.

## Diagrams

Placement: the store absorbs the feature; core gains two port methods and one type; domain gains the sync vocabulary and the HLC.
```mermaid
flowchart LR
  subgraph main["Composition (main.go, harness, e2e server)"]
    M["sqlite.Open(ctx, path, WithClock(clock))"]:::changed
  end
  subgraph core["internal/core"]
    SVC["Service.apply"]:::existing
    PORT["Store port + Outbox/AckOutbox, GroupWrite"]:::changed
  end
  subgraph store["internal/store/sqlite"]
    APPLY["Store.Apply (net diff, tombstones)"]:::changed
    SYNC["sync.go: stamp + outbox writes, Outbox/AckOutbox"]:::new
    MIG["migrate + 0007_sync.sql + seed0007"]:::changed
  end
  subgraph domain["internal/domain"]
    HLC["sync.go: Stamp, HLC, Entity, Group"]:::new
    GROUPS["groups.go: …GroupsV1 encoders (JSON v1)"]:::new
  end
  DB[("SQLite file")]:::existing
  M --> APPLY
  SVC --> PORT
  APPLY -. implements .-> PORT
  APPLY --> SYNC
  SYNC --> GROUPS
  SYNC --> HLC
  MIG --> SYNC
  APPLY --> DB
  SYNC --> DB
  classDef new fill:#2563eb,color:#fff,stroke:#1e40af
  classDef changed fill:#fff,stroke:#2563eb,stroke-dasharray:4 3
  classDef existing fill:#e5e7eb,stroke:#9ca3af
```
Legend: solid blue = new, dashed = changed, grey = existing.

Interfaces and implementations.
```mermaid
classDiagram
  class Store {
    <<interface>>
    +Load(ctx) []Task
    +LoadLinks(ctx) []Link
    +LoadReminders(ctx) []Reminder
    +LoadSeries(ctx) []Series
    +Apply(ctx, Mutation) error
    +Outbox(ctx, limit int) []GroupWrite
    +AckOutbox(ctx, upTo uint64) error
  }
  class GroupWrite {
    +Seq uint64
    +Entity domain.Entity
    +ID string
    +Group domain.Group
    +Value []byte
    +Version int
    +Stamp domain.Stamp
  }
  class HLC {
    +Last() Stamp
    +Tick(now time.Time) (HLC, Stamp)
    +Receive(remote Stamp, now time.Time) (HLC, Stamp)
  }
  class Stamp {
    +Wall int64
    +Counter uint32
    +Replica string
    +Compare(o Stamp) int
  }
  class sqliteStore["sqlite.Store"]
  class memStore["memStore (core test)"]
  class nopStore["nopStore (connectapi bench)"]
  class faultStore["faultStore (e2e, embeds sqlite.Store)"]
  sqliteStore ..|> Store
  memStore ..|> Store
  nopStore ..|> Store
  faultStore ..|> Store
  sqliteStore --> HLC
  Store --> GroupWrite
  GroupWrite --> Stamp
  HLC --> Stamp
```

Apply: happy path (AC-3, a title edit) and failure path (AC-18).
```mermaid
sequenceDiagram
  participant C as core.Service.apply
  participant S as sqlite.Store.Apply
  participant DB as SQLite tx
  C->>S: Apply(ctx, Mutation{Upsert:[task]})
  S->>DB: BEGIN
  S->>S: net(m) → per-entity final state
  S->>DB: SELECT task row (+deleted_at)
  S->>S: domain.TaskGroupsV1(old) vs (new) → changed = [title]
  S->>DB: upsert tasks row
  S->>S: hlc.Tick(clock.Now()) → stamp
  S->>DB: INSERT … sync_stamps ON CONFLICT DO UPDATE
  S->>DB: INSERT OR REPLACE sync_outbox (new seq)
  S->>DB: UPDATE sync_replica SET wall, counter
  alt every statement succeeds
    S->>DB: COMMIT
    S->>S: s.hlc = next clock state
    S-->>C: nil
  else a statement fails (e.g. Insert conflict → ErrConflict)
    S->>DB: ROLLBACK (no row, stamp or outbox change)
    S-->>C: error (s.hlc unchanged)
  end
```

Outbox read and acknowledge (AC-16): a write between read and ack survives.
```mermaid
sequenceDiagram
  participant Y as sync feature (later) / test
  participant S as sqlite.Store
  Y->>S: Outbox(ctx, 100)
  S-->>Y: entries seq 1..N
  Note over S: a title edit replaces (task,X,title): old seq k ≤ N deleted, new seq N+1
  Y->>S: AckOutbox(ctx, N)
  S->>S: DELETE FROM sync_outbox WHERE seq <= N
  Note over S: seq N+1 still pending
```

Data model added by migration 0007.
```mermaid
erDiagram
  sync_replica {
    INTEGER id PK "always 1"
    TEXT replica
    INTEGER wall
    INTEGER counter
  }
  sync_stamps {
    TEXT entity PK
    TEXT entity_id PK
    TEXT grp PK
    INTEGER wall
    INTEGER counter
    TEXT replica
  }
  sync_outbox {
    INTEGER seq PK "AUTOINCREMENT"
    TEXT entity "UNIQUE(entity, entity_id, grp)"
    TEXT entity_id
    TEXT grp
    TEXT value "JSON"
    INTEGER version
    INTEGER wall
    INTEGER counter
    TEXT replica
  }
  task_links { INTEGER present "new, 0/1" }
  reminders { INTEGER present "new, 0/1" }
  series { INTEGER present "new, 0/1" }
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `internal/domain/sync.go` | domain | new | `Stamp` (ordering), `HLC` (value type: `Tick`, `Receive`, clamp `MaxSkew = 24h`), `Entity` and `Group` constants, `PairID(Pair) string` |
| `internal/domain/groups.go` | domain | new | The frozen JSON v1 value of every group: `TaskGroupsV1(t, alive)`, `LinkGroupsV1(l, present)`, `SeriesGroupsV1(sr, present)`, `ReminderGroupsV1(r, present)` → `map[Group][]byte`; the schema table is its doc. A later schema adds `…V2` and never edits V1 |
| `internal/core/core.go` | core | changed | `Store` gains `Outbox`/`AckOutbox`; new `GroupWrite`. Doc updates: the `Store` type doc ("read once at startup" → plus the outbox, read and acked at runtime; `Apply` assumes one serialised writer, `Service.mu`), the `Load*` docs (skip tombstones), and `LinkRemove`/`ReminderRemove`/`SeriesRemove` ("deletes" → "tombstones"); the store records group writes |
| `internal/store/sqlite/store.go` | store | changed | `Open(ctx, path, opts ...Option)`, `WithClock`; `Apply` computes the net mutation, reads old rows, writes rows (tombstones, in-place link relink), calls the sync recorder; `Load*` filter `present = 1`; `migrate` runs a Go seed after a migration's SQL in the same tx |
| `internal/store/sqlite/sync.go` | store | new | `recorder` (per-tx: clock state, `record(entity, id, group, value)` → stamp + outbox), `Outbox`, `AckOutbox`, loading `sync_replica` at Open; `Store.mu` guards `hlc` |
| `internal/store/sqlite/seed0007.go` | store | new | `seed0007`: migration 0007's frozen Go step (own column lists at schema 7, `domain.…GroupsV1`) |
| `migrations/0007_sync.sql` | store | new | `sync_replica`, `sync_stamps`, `sync_outbox`; `present` on `task_links`, `reminders`, `series` |
| `memStore` (`internal/core/planner_test.go`), `nopStore` (`connectapi/bench_test.go`) | tests | changed | no-op `Outbox`/`AckOutbox` |
| `main.go`, `test/e2e/server/server.go`, `test/acceptance/harness/harness.go` | composition | changed | pass the clock: `sqlite.Open(ctx, path, sqlite.WithClock(clock))`; harness `Stack.Store() *sqlite.Store` |
| `test/acceptance/harness/helpers.go` | test | changed | `Outbox(t, store) []core.GroupWrite`, `AckAll(t, store)`, `GroupValue(t, w) map[string]any` |
| `test/acceptance/sync-store/` | test | new | README + one test per API-observable AC |
| `docs/adr/0032-sync-store-records.md`, `docs/architecture.md`, ADR 0029 status line | docs | new/changed | see Proposed ADRs |

## Interfaces & contracts

```go
// internal/domain/sync.go

// Stamp orders writes across replicas (ADR 0029): wall-clock ms, then a counter, then the replica ID.
type Stamp struct {
	Wall    int64  // Unix ms
	Counter uint32
	Replica string
}

// Compare returns -1, 0 or +1 by (Wall, Counter, Replica).
func (s Stamp) Compare(o Stamp) int

// MaxSkew is how far ahead of the local wall clock a received stamp may be before it is clamped.
const MaxSkew = 24 * time.Hour

// HLC is a hybrid logical clock. It is a value: Tick and Receive return the next state, so a
// caller adopts it only once the writes it stamped are committed.
type HLC struct{ last Stamp }

// NewHLC returns the clock of replica, resuming after last (the zero Stamp for a new replica;
// last.Replica is ignored).
func NewHLC(replica string, last Stamp) HLC
// Last returns the latest stamp issued or received.
func (c HLC) Last() Stamp
// Tick returns the clock after issuing a local stamp, and that stamp: greater than Last, with
// Wall = max(now, Last.Wall) and the counter reset when Wall moves forward.
func (c HLC) Tick(now time.Time) (HLC, Stamp)
// Receive returns the clock after observing remote, and remote as the caller must store it:
// clamped to Wall = now (counter and replica kept) when remote.Wall > now+MaxSkew. The clock's
// next Tick is greater than the returned stamp.
func (c HLC) Receive(remote Stamp, now time.Time) (HLC, Stamp)

// Entity is a synced entity type.
type Entity string
const (
	EntityTask     Entity = "task"
	EntityLink     Entity = "link"
	EntitySeries   Entity = "series"
	EntityReminder Entity = "reminder"
)

// Group is a field group of an entity (ADR 0029's table).
type Group string
const (
	GroupAlive Group = "alive"; GroupPosition Group = "position"; GroupStatus Group = "status"
	GroupTitle Group = "title"; GroupNotes Group = "notes"; GroupPriority Group = "priority"
	GroupCollapsed Group = "collapsed"; GroupSeries Group = "series" // task
	GroupLink Group = "link"                                         // link
	GroupPresent Group = "present"; GroupRule Group = "rule"; GroupOpen Group = "open" // series
	GroupReminder Group = "reminder"                                 // reminder
)

// The group value codec (internal/domain/groups.go): schema 1, frozen. Each returns every group of
// the entity, as canonical JSON objects (see the table below).
func TaskGroupsV1(t Task, alive bool) map[Group][]byte
func LinkGroupsV1(l Link, present bool) map[Group][]byte
func SeriesGroupsV1(sr Series, present bool) map[Group][]byte
func ReminderGroupsV1(r Reminder, present bool) map[Group][]byte
// GroupSchemaV1 is the value schema version the V1 encoders write.
const GroupSchemaV1 = 1

// PairID is the entity ID of the link on p: "<Lo>/<Hi>", whatever the link's direction.
func PairID(p Pair) string
```

```go
// internal/core/core.go (additions)

type Store interface {
	// … Load, LoadLinks, LoadReminders, LoadSeries, Apply as today. The Load methods skip
	// tombstones (unlinked links, stopped series, consumed or cleared reminders).

	// Outbox returns up to limit (> 0) pending group writes in increasing Seq order. Reading
	// doesn't remove them.
	Outbox(ctx context.Context, limit int) ([]GroupWrite, error)
	// AckOutbox removes the pending writes with Seq <= upTo. A write that replaced one of them
	// after it was read has a higher Seq and stays.
	AckOutbox(ctx context.Context, upTo uint64) error
}

// GroupWrite is one field group's latest local write, pending in the outbox (ADR 0029, 0032).
type GroupWrite struct {
	Seq     uint64
	Entity  domain.Entity
	ID      string       // task/series ID, task ID for a reminder, domain.PairID for a link
	Group   domain.Group
	Value   []byte       // the group's value as a JSON object, schema Version (ADR 0032)
	Version int          // value schema version: 1
	Stamp   domain.Stamp // Stamp.Replica is the writing replica
}
```
`Outbox` with `limit <= 0` returns an error wrapping `ErrInvalid`. `AckOutbox` past the highest
pending seq removes everything pending; acking an already acked seq is a no-op.

```go
// internal/store/sqlite/store.go
type Option func(*Store)
// WithClock sets the wall clock the replica's HLC reads (default core.SystemClock{}).
func WithClock(c core.Clock) Option
func Open(ctx context.Context, path string, opts ...Option) (*Store, error)
```

**Group values, schema 1** (JSON objects, `encoding/json` of fixed structs, so the bytes are
canonical and comparing bytes is comparing values). Times are Unix ms, days `YYYY-MM-DD`, enums
the domain ints, empty IDs `""`:

| Entity · group | Value |
|---|---|
| task · alive | `{"alive":bool,"created_at":ms}` (`created_at` is immutable, so it never causes a write; amends ADR 0029's table, settled at the design gate) |
| task · position | `{"day":"…","parent":"…","rank":"…","postpone_count":n}` |
| task · status | `{"phase":n,"completed_at":ms\|0,"completed_with_parent":bool,"reopen_phase":n,"status_note":"…"}` |
| task · title / notes | `{"title":"…"}` / `{"notes":"…"}` |
| task · priority / collapsed / series | `{"priority":n}` / `{"collapsed":bool}` / `{"series":"…"}` |
| link · link | `{"present":bool,"kind":"blocks"\|"depends_on","prereq":"<task ID>"}` (direction = which end is the prerequisite) |
| series · present | `{"present":bool}` |
| series · rule | `{"cadence":n,"weekdays":n,"n":n,"day_of_month":n,"anchor":"YYYY-MM-DD"}` |
| series · open | `{"open":"…"}` |
| reminder · reminder | `{"present":bool,"at":ms}` |

**Store rules** (the contract the tests rely on):
- *Net mutation.* `Apply` first folds the mutation into one final state per entity (task: row +
  alive; pair: link or absent; reminder; series) in today's order per kind (tasks: insert, upsert,
  then remove, `store.go:216-246`; links, reminders, series: remove, then upsert), then diffs each
  against its stored row once. Remove-then-upsert of an unchanged value records nothing.
- *Changed groups only.* An entity that didn't exist before records all its groups. One that
  exists records each group whose encoded bytes differ. A tombstone that is removed again, or a
  remove of an absent link/reminder/series, records nothing and writes no row.
- *One writer.* `Apply` assumes one serialised writer (`Service.apply` holds `Service.mu`); `Store.mu`
  still guards `hlc` so a later remote merge or a stray caller can't race it.
- *Stamps.* One `Tick` per recorded group, in a deterministic order (entity type, ID, group),
  so stamps within a mutation are distinct and increasing.
- *Tasks.* `Remove` of a live task → `alive=false` (`deleted_at` set as today). An upsert of a
  soft-deleted row → `alive=true` plus whatever else changed.
- *Links.* A pair keeps one row. Upsert: `UPDATE task_links SET from_id, to_id, kind, present=1`
  on the pair, else `INSERT`. Remove: `present=0`.
- *Reminders and series.* Upsert sets `present=1` and the values; remove sets `present=0` and keeps
  the last values (`remind_at`, rule…), which the tombstone's value carries.

## Data model & migrations
`migrations/0007_sync.sql` (license header, column comments, STRICT):
```sql
CREATE TABLE sync_replica (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    replica TEXT    NOT NULL,           -- random ID of this install (ADR 0029)
    wall    INTEGER NOT NULL,           -- HLC: last stamp's wall ms
    counter INTEGER NOT NULL            -- HLC: last stamp's counter
) STRICT;
CREATE TABLE sync_stamps (
    entity TEXT NOT NULL, entity_id TEXT NOT NULL, grp TEXT NOT NULL,
    wall INTEGER NOT NULL, counter INTEGER NOT NULL, replica TEXT NOT NULL,
    PRIMARY KEY (entity, entity_id, grp)
) STRICT, WITHOUT ROWID;
CREATE TABLE sync_outbox (
    seq INTEGER PRIMARY KEY AUTOINCREMENT,  -- never reused, so an ack can't hit a later write
    entity TEXT NOT NULL, entity_id TEXT NOT NULL, grp TEXT NOT NULL,
    value TEXT NOT NULL, version INTEGER NOT NULL,
    wall INTEGER NOT NULL, counter INTEGER NOT NULL, replica TEXT NOT NULL,
    UNIQUE (entity, entity_id, grp)
) STRICT;
ALTER TABLE task_links ADD COLUMN present INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1));
ALTER TABLE reminders  ADD COLUMN present INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1));
ALTER TABLE series     ADD COLUMN present INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1));
```
The outbox's "newest per group" is `INSERT OR REPLACE` on the unique key: the old row goes and the
new one gets a fresh `seq`.

**Go seed step.** `migrate` gains `var seeds = map[int]func(context.Context, *sql.Tx, core.Clock) error{7: seed0007}`,
run after the version's SQL and before `PRAGMA user_version`, in the same transaction (so AC-21's
all-or-nothing holds). Because it runs right after 0007's SQL, it always sees schema 7 exactly.
`seed0007` is **frozen like the SQL file**: it reads with its own column lists written for schema 7
(never `taskColumns`/`scanTask`/`scanSeries`, which follow later schemas) and encodes with the frozen
`domain.…GroupsV1` functions. It creates the replica ID (`uuid.NewString()`, random v4), reads every
task (soft-deleted too), link, reminder and series, ticks a stamp per group and writes `sync_stamps`,
`sync_outbox` (version 1) and `sync_replica`. `openAtVersion` (`store_test.go:453`) is extended to run
each applied version's seed too, so test databases match what real builds produce. A new
empty database runs the same step and only gets its replica. `Open` then loads `sync_replica` into
`Store.hlc`.

Number claims: **migration 0007**, **ADR 0032** (highest on `mobile`: 0006 and 0031; none claimed by
other features).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Atomic write path | Reuse | `Store.Apply` + `inTx` (`store.go:214,301`) | Stamps and outbox join the existing transaction |
| Wall clock in the store | Reuse | `core.Clock`, `testutil.Settable` | Same seam the core uses; tests move both together |
| Migrations | Extend | `migrate` (`store.go:73`) | A Go seed per version, same tx; SQL-only migrations unchanged |
| Pair normalisation | Reuse | `domain.PairOf` / `Link.Pair` | Link entity ID = `PairID(Pair)` |
| Link kind text | Reuse | `linkKinds` / `linkKindColumn` (`store.go:198`) | The link value uses the column's names |
| Row scanning | Reuse/extend | `scanTask`, `scanSeries` | `Apply`'s old-row reads use them (task scan + `deleted_at`); the frozen seed does not |
| HLC, stamps | New | `domain/sync.go` | Nothing similar exists; pure, so domain |
| Group encoders | New | `domain/groups.go` (`…GroupsV1`) | One frozen encoder for Apply, the seed and feature 3's core; nothing similar exists |
| Replica ID | Reuse | `github.com/google/uuid` (already a dependency) | — |
| Test doubles | Extend | `memStore`, `nopStore`; `faultStore` gets the methods by embedding | Port change |
| Acceptance stack | Extend | `harness.Stack` (`Store()`), `helpers.go` (`Outbox`, `AckAll`, `GroupValue`) | Feature 3 reuses them; not copied into the folder |
| Persistence ACs | Reuse | `harness.NewStack`/`Restart`, `NewSettableClock` | AC-9, 12, 14, 19 |
| Migration tests | Reuse | `openAtVersion`, `openTemp` (`store_test.go:453,33`) | AC-20, AC-21 |
| Reminder delivery | Reuse | `NewClientWith(..., WithReminderCheck)`, reminders acceptance helpers | AC-14 |

No extraction. No TS twin (nothing in the UI changes).

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| `domain` imports nothing from dayplan | `sync.go`, `groups.go` are stdlib only (`time`, `strings`, `cmp`, `encoding/json`) |
| `core` never imports stores/driver | Core gains a type and two port methods; no new imports |
| Stores never import adapters/`api`/Wails | JSON via stdlib; no proto reuse |
| Plain types at every boundary | `GroupWrite` holds domain types and bytes; no SQL types cross |
| Interface only at a plausible seam | No new interface; `HLC` is a concrete value |
| Single write path (`Service.apply`) | Untouched; stamping is inside `Store.Apply` |
| Schema recipe (STRICT, additive, booleans with CHECK, never edit a shipped migration) | 0007 follows it; `present` defaults to 1 so existing rows stay visible |
| `make check`, license headers | New files carry the header |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 | `seed0007`, `sync_replica`, `Open` | acceptance (two stacks, restart) |
| AC-2, 3, 4, 7, 8 | `Apply` diff, `groups.go`, recorder | acceptance |
| AC-5 | same, via core undo/redo | acceptance |
| AC-6 | same, core delete cascade | acceptance |
| AC-9, 10, 11 | link tombstone + in-place relink, `PairID` | acceptance (AC-9 with `Restart`); AC-11's reversed orientation also store unit (`store_test.go`) since the API only creates links one way per call |
| AC-12, 13 | series tombstone, series groups | acceptance (AC-12 with `Restart`) |
| AC-14 | reminder tombstone, `LoadReminders` filter | acceptance (`NewStack` + settable clock + `WithReminderCheck`, `Restart`) |
| AC-15, 16, 17 | outbox `INSERT OR REPLACE`, `Outbox`, `AckOutbox` | acceptance |
| AC-18 | `inTx` rollback, recorder adopts the clock after commit | acceptance for the cycle rejection; store unit for a failing transaction (`Insert` conflict) and "stamp unchanged" |
| AC-19 | `HLC.Tick`, `sync_replica` persistence, `WithClock` | acceptance (`NewStack`, set clock back, `Restart`) |
| AC-20, 21 | `0007_sync.sql`, `seed0007`, `migrate` | store integration (`openAtVersion(…, 6)`; AC-21 pre-creates `sync_outbox` at v6 to make 0007 fail, checks `user_version = 6` and data intact, drops it, reopens) |
| AC-22 | everything | existing acceptance + e2e suites, `make breaking` |
| AC-23, 24 | `domain.HLC` | domain unit (table tests); `groups_test.go` pins the V1 bytes (golden) |
| AC-25 | `Apply` | `make bench` (existing) + new `BenchmarkApply` in `internal/store/sqlite` (see Risks) |

## Security considerations
No new input surface: the outbox is written only from local mutations and read by local code. The
replica ID is random v4, not derived from the machine or user. Values are plaintext in the same
database as the data; encryption is the transport's (ADR 0030). The JSON encoder only encodes
domain values the core already validated; no decoding of untrusted values happens in this feature.

## Alternatives considered
### The core computes changed groups (Mutation carries before-state or a group mask): rejected
It saves one indexed `SELECT` per written row, but splits the sync rules between core and store, makes
every `core.Store` double implement them, and the store still needs its own encoder and diff for the
seed and for remote merges (feature 3). The store is the one place that has both rows and stamps.
### Stamp columns on each table: rejected
~45 columns across four tables, a different shape per entity; feature 3's merge and the outbox want a
uniform (entity, ID, group) key.
### Outbox derived from `sync_stamps` with a pending flag: rejected
Saves the value copy, but `Outbox` would re-encode current rows with a per-entity join, and a tombstoned
row's value would depend on what later writes kept. A stored value is simpler and exactly what was written.
### Seeding in pure SQL (`randomblob`, `json_object`): rejected
Two encoders that must agree byte for byte; a mismatch would make the first real edit of every
migrated group look like a change.
### Protobuf values: rejected for now
The store may not import `api`, and a separate sync proto belongs with SyncService (ADR 0030). The
version field lets a later feature change the encoding.

## Risks & open points
- **`created_at` rides in the `alive` value** (decided at the design gate): a replica receiving a new
  task needs it, and it never changes, so it never causes a write. ADR 0032 states it amends ADR 0029's table.
- **Write cost.** Each written row adds one `SELECT` by primary key, and each changed group a stamp
  upsert and an outbox replace (a title edit: ~3 extra statements; a cascade or completion that
  generates: tens). Existing benchmarks use in-memory stores and can't see it, so the build adds
  `BenchmarkApply{Edit,Cascade}` in `internal/store/sqlite` and reports before/after; the target is
  under 1 ms/op for a single edit on the dev Mac, far inside tenet 9's 16 ms feedback budget.
- **Outbox size after migration** = one entry per group of the whole history (soft-deleted tasks too):
  about 8× the task count. Bounded and expected (spec, Rollout).
- **`deleted_at` still uses `time.Now()`**; it is not synced, so it stays (no behaviour change).
- **Clock state is written every mutation** (one `UPDATE sync_replica`): cheap, and needed for AC-19.
- **Shipped seeds are frozen (critique ARCH-1).** A later migration that needs Go adds its own
  `seedNNNN`; a later value schema adds `…V2` encoders and a version; neither edits `seed0007` or V1.
  Golden tests on the V1 bytes guard it.
- **Tests that read raw rows** (`store_test.go:134,151,355,709` and the migration tests) keep working:
  they insert or count live rows; none asserts that a removed link/series/reminder row is gone.

## Proposed ADRs
**ADR 0032 — Sync records in the store** (builds on 0029, amends 0002 and 0018/0022/0024 storage
notes as 0029 already does; 0029's status line gets "refined by 0032"):
the store owns stamps and the outbox and derives group writes by diffing each mutation's net effect
against stored rows; group values are canonical JSON with a schema version (the table above), encoded
by frozen, versioned domain functions (a domain contract between replicas), the task `alive` value
carries the immutable `created_at` (amends ADR 0029's table), link entity IDs are
`<Lo>/<Hi>`; the outbox keeps the newest pending write per group with never-reused
sequence numbers; migrations may run a Go seed step in their transaction, frozen like the SQL (own column lists,
versioned encoders), and `openAtVersion` runs it; the HLC is a domain value
adopted after commit. Written to `docs/adr/0032-sync-store-records.md` in the build's first slice
(project convention: committed ADRs, not `BRAIN/decisions/`).
