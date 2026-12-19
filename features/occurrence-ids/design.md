# Design: Deterministic IDs for generated recurring occurrences
Spec: ./spec.md · Exemplar feature: recurring-series generation (`Service.generate`, `internal/core/series.go:207`, ADR 0022), and sync-store's frozen domain contracts (`internal/domain/groups.go`, ADR 0032)

## Overview
Generation keeps its single home, `Service.generate`, and its three triggers (Complete, SetPhase Done,
Delete). Only the choice of IDs changes:
- **A new pure domain contract computes the IDs.** `domain.OccurrenceID(series, occurrence)` and
  `domain.SubtaskOccurrenceID(successor, template)` are RFC 9562 version-5 UUIDs under a fixed dayplan
  namespace. They use stdlib `crypto/sha1`, because the domain is stdlib-only. Values that travel between
  replicas are domain contracts (architecture.md).
- **`generate` decides how each derived ID is used.** The core keeps every live task in memory, so it
  knows when a derived ID is live, and then falls back to `s.newID()`. To bring back a soft-deleted task
  under its derived ID, the core needs two more things:
  - **Which IDs are soft-deleted, and their original `created_at`.** It loads both once at startup
    (ADR 0009: the store is read once, then written through) into a small `deleted` index, kept current
    by `apply`.
  - **A way to write a brought-back row.** `apply` writes new rows of a recorded step with
    `Mutation.Insert`, which rejects soft-deleted IDs. The step gains a `revive` set, whose rows `apply`
    writes as `Upsert`. Undo and redo already upsert or remove whole rows, so they are unchanged.
- **The store and the API are unchanged** apart from one new read-at-startup port method. There is no
  proto change and no migration.

## Diagrams

Placement: what the feature adds or changes, by layer. Legend: solid green = new, dashed orange = changed, grey = existing.
```mermaid
flowchart LR
  subgraph adapter["Adapter (connectapi)"]
    H["CompleteTask / SetPhase / DeleteTask handlers"]
  end
  subgraph core["Core (internal/core)"]
    NEW["New (startup)"]
    SVC["Service.complete / DeleteTask"]
    GEN["Service.generate"]
    PICK["Service.occurrenceID"]
    IDX["Service.deleted index"]
    APPLY["Service.apply"]
    STEP["step.revive"]
    PORT["core.Store port: LoadDeleted (new), Apply"]
  end
  subgraph domain["Domain (internal/domain)"]
    OID["OccurrenceID / SubtaskOccurrenceID"]
    OCC["Task.Occurrence"]
  end
  subgraph store["Store (internal/store/sqlite)"]
    SQL["sqlite.Store: LoadDeleted (new), Apply (unchanged)"]
  end
  H --> SVC --> GEN
  GEN --> PICK
  PICK --> OID
  PICK --> IDX
  GEN --> OCC
  GEN --> STEP
  SVC --> APPLY --> PORT
  APPLY --> IDX
  NEW --> PORT
  NEW --> IDX
  SQL -. implements .-> PORT
  classDef new fill:#d6f5d6,stroke:#2e7d32,stroke-width:2px
  classDef changed fill:#fff3e0,stroke:#ef6c00,stroke-dasharray:4 3
  classDef existing fill:#eeeeee,stroke:#9e9e9e
  class OID,PICK,IDX,STEP new
  class GEN,APPLY,NEW,PORT,SQL changed
  class H,SVC,OCC existing
```

Interfaces and implementations: the port method added to `core.Store`, its implementations, and the domain contract.
```mermaid
classDiagram
  class Store {
    <<interface>>
    +Load(ctx) []domain.Task
    +LoadDeleted(ctx) map~domain.ID~time.Time
    +Apply(ctx, Mutation) error
  }
  class sqliteStore["sqlite.Store"]
  class memStore["memStore (core tests)"]
  class nopStore["nopStore (connectapi bench)"]
  sqliteStore ..|> Store
  memStore ..|> Store
  nopStore ..|> Store
  class Service {
    -deleted map~domain.ID~time.Time
    -generate(st, t, now) (step, error)
    -occurrenceID(derived ID) (ID, bool, time.Time)
  }
  class step {
    +revive map~domain.ID~bool
  }
  class domainIDs["domain (occurrence IDs)"] {
    -occurrenceNamespace [16]byte
    +OccurrenceID(series, occurrence ID) ID
    +SubtaskOccurrenceID(successor, template ID) ID
  }
  Service --> Store : New() loads, apply writes
  Service --> domainIDs : generate
  Service --> step
```

Interaction 1: completing the open occurrence X brings back the soft-deleted successor S (AC-1, AC-7). The live-clash fallback is the `alt` branch (AC-9, AC-10).
```mermaid
sequenceDiagram
  participant A as connectapi
  participant S as Service
  participant D as domain
  participant St as sqlite.Store
  A->>S: CompleteTask(X)
  S->>S: complete(X) → generate(st, X, now)
  S->>D: OccurrenceID(R, X)
  D-->>S: S-id
  alt S-id is a live task (s.tasks)
    S->>S: newID() (random fallback)
  else S-id in s.deleted
    S->>S: st.revive[S-id] = true, CreatedAt = deleted[S-id]
  else unused
    S->>S: use S-id (new row)
  end
  S->>D: Task.Occurrence(id, "", day, rank, now)
  loop each live subtask c of X
    S->>D: SubtaskOccurrenceID(next.ID, c.ID)
    S->>S: same live / deleted / unused choice
  end
  S->>S: apply(record): before nil and not revive → Insert, revive → Upsert
  S->>St: Apply(Mutation{Insert, Upsert, SeriesUpsert})
  St-->>S: ok (stamps and outbox recorded as today)
  S->>S: put rows, delete revived IDs from s.deleted
  S-->>A: upserted [X, next, subtask copies], series
```

Interaction 2: undo and redo of a generating step keep today's behaviour, now with deterministic IDs (AC-8).
```mermaid
sequenceDiagram
  participant S as Service
  participant St as sqlite.Store
  S->>S: Undo: inverse step (next: after → nil)
  S->>St: Apply(Mutation{Remove: [next, copies], SeriesUpsert open=X})
  S->>S: s.deleted[next] = next.CreatedAt (and copies)
  S->>S: Redo: replay step (record=false → Upsert)
  S->>St: Apply(Mutation{Upsert: [next, copies], SeriesUpsert open=next})
  S->>S: delete next and copies from s.deleted
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `occurrenceNamespace` (unexported), `domain.OccurrenceID`, `SubtaskOccurrenceID` (`internal/domain/occurrence.go`) | domain | new | The frozen derivation: UUIDv5 under the dayplan namespace, stdlib only |
| `core.Store.LoadDeleted` | core (port) | new method | Creation time of every soft-deleted task, read once at startup |
| `sqlite.Store.LoadDeleted` | store | new | `SELECT id, created_at FROM tasks WHERE deleted_at IS NOT NULL` |
| `Service.deleted` | core | new field | In-memory index: soft-deleted task ID → its `created_at`; loaded in `New`, kept current in `apply` |
| `Service.occurrenceID` | core (`series.go`) | new helper | Picks the derived ID, the revive, or the random fallback |
| `Service.generate` | core (`series.go`) | changed | Uses `occurrenceID` for the successor and each subtask copy; sets `CreatedAt` of revived rows |
| `step.revive` | core (`undo.go`) | new field | IDs of new rows in a recorded step that bring a soft-deleted task back |
| `Service.apply` | core (`planner.go`) | changed | Record path writes `revive` rows as Upsert; maintains `s.deleted` |
| `memStore` (`planner_test.go`) | core tests | changed | Keeps soft-deleted rows, implements `LoadDeleted` |
| `nopStore` (`internal/adapter/connectapi/bench_test.go:44`) | adapter tests | changed | Implements `LoadDeleted` (empty map) |
| ADR 0029, ADR 0022 | docs | amended | The namespace, seed layout, revive rule and fallback; frozen |

## Interfaces & contracts
```go
// internal/domain/occurrence.go

// occurrenceNamespace is the name-space UUID of dayplan's derived occurrence IDs
// (1a98b967-57f6-4df1-b6b2-bd93aab4e351). Unexported so nothing can reassign it, and pinned by
// golden tests: every replica, on every version, must derive the same IDs
// (docs/adr/0029-sync-model.md).
var occurrenceNamespace = [16]byte{0x1a, 0x98, 0xb9, 0x67, 0x57, 0xf6, 0x4d, 0xf1,
	0xb6, 0xb2, 0xbd, 0x93, 0xaa, 0xb4, 0xe3, 0x51}

// OccurrenceID returns the ID of the occurrence generated from occurrence in series: the
// RFC 9562 version-5 UUID, in canonical lower-case form, of the name
// "occurrence/" + series + "/" + occurrence under occurrenceNamespace. Frozen.
func OccurrenceID(series, occurrence ID) ID

// SubtaskOccurrenceID returns the ID of the copy, under the generated occurrence successor, of
// template, a subtask of the occurrence it was generated from: the version-5 UUID of the name
// "subtask/" + successor + "/" + template under occurrenceNamespace. Frozen.
func SubtaskOccurrenceID(successor, template ID) ID
```
The IDs go into the name as the strings stored, without parsing, so legacy or non-canonical IDs still
derive. The `occurrence/` and `subtask/` prefixes keep the two derivations apart.

```go
// internal/core/core.go: Store gains
	// LoadDeleted returns the creation time of every soft-deleted task, by ID, so the core
	// can bring a generated occurrence back under its derived ID (ADR 0029).
	LoadDeleted(ctx context.Context) (map[domain.ID]time.Time, error)

// internal/core/undo.go: step gains
	revive map[domain.ID]bool // new rows (before nil) that bring a soft-deleted task back: apply upserts them

// internal/core/series.go
// occurrenceID returns the ID for a generated task whose derived ID is derived: derived itself
// when no task uses it (revive false); derived again when a soft-deleted task holds it (revive true,
// created is that task's creation time); or a fresh random ID when a live task holds it, which is
// never touched. Must be called with mu held.
func (s *Service) occurrenceID(derived domain.ID) (id domain.ID, revive bool, created time.Time)
```

`generate` (sketch):
```go
id, revive, created := s.occurrenceID(domain.OccurrenceID(ser.ID, t.ID))
next := t.Occurrence(id, "", day, rank, now)
if revive { next.CreatedAt = created; st.revive[id] = true } // st.revive allocated on first use
for _, c := range s.children(t) {
	cid, crev, ccreated := s.occurrenceID(domain.SubtaskOccurrenceID(next.ID, c.ID))
	...same...
}
```
`apply`'s record branch becomes `st.before[t.ID] == nil && !st.revive[t.ID]` → Insert, else Upsert.
After a successful store write, `apply` deletes every inserted or upserted ID from `s.deleted`, and sets
`s.deleted[id] = before.CreatedAt` for every removed ID. `inverse()` doesn't carry `revive`, because undo
and redo never insert. Coalescing never merges generating steps (Complete and Delete steps don't
coalesce today); the plan confirms this.

Copied links (ARCH-4): today `generate` records `linksBefore[pair] = nil` for each copied link, since the
successor ID was always fresh. With a revive, a link may already be stored on that pair (another client
linked to S before S was soft-deleted). `generate` therefore records the stored link (`s.links` keeps
links of deleted tasks) as `linksBefore[pair]` when one exists, so undoing the revive restores it instead
of unlinking it.

## Data model & migrations
None. `LoadDeleted` reads the existing `deleted_at` and `created_at` columns. The store's Upsert already
leaves `created_at` alone on conflict (`internal/store/sqlite/store.go:303-312`), and the core sets the
same original value, so memory, the response and the row agree. Sync records a revive as an `alive`
change from false to true, carrying the original `created_at` (ADR 0032), and as new values for the other
groups.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|-----------|--------|------------------------|---------------|
| Copying the occurrence and subtasks | reuse | `domain.Task.Occurrence` | Unchanged; the ID is a parameter already |
| Random fallback ID | reuse | `Service.newID` | Today's generator, still overridable in tests |
| Liveness check | reuse | `s.tasks` (all live tasks in memory, ADR 0009) | No store read needed |
| Writing a soft-deleted row back alive | reuse | `Mutation.Upsert` (sets `deleted_at = NULL`, keeps `created_at`) | Exactly what redo uses already |
| UUIDv5 | new | `domain/occurrence.go` with `crypto/sha1` | The domain is stdlib-only, and google/uuid isn't allowed there; about 15 lines, pinned by golden values in the domain test, computed once with `uuid.NewSHA1` and cross-checked by a core test that derives through the public functions only |
| Soft-deleted ID index | new | `Service.deleted` + `Store.LoadDeleted` | Nothing in memory knows deleted tasks today; ADR 0009 reads the store only at startup |

No **Extract**: nothing else derives IDs.

## Architecture compliance
| Rule (from architecture.md) | How this design honors it |
|-----------------------------|---------------------------|
| Domain is pure, stdlib only | The derivation uses `crypto/sha1` and `encoding/hex`, no google/uuid |
| Values that travel between replicas are domain contracts, frozen | The derived IDs live in `domain`, frozen with golden tests, like `TaskGroupsV1` |
| Core reaches storage only through its `Store` port; store read once at startup, write-through (ADR 0009) | One new `Load*` method called in `New`; the index is kept current by `apply` |
| Generation only in the intent, never in `apply` or on undo/redo (ADR 0022) | Unchanged: only `generate` derives; undo and redo replay the step |
| One write path (`apply`) | The Insert/Upsert choice stays in `apply`, driven by the step |
| The store records sync state; the core is unaware (ADR 0032) | No sync code changes; a revive is an ordinary upsert to the store |
| No API change without proto review | None |

## AC → component map
| AC | Components | Test level |
|----|------------|-----------|
| AC-1, AC-2, AC-3 | `generate`, `domain.OccurrenceID/SubtaskOccurrenceID` | acceptance (two harness replicas on separate SQLite stores) |
| AC-4 | domain derivation | acceptance + domain unit (version and variant bits) |
| AC-5 | `generate` | acceptance |
| AC-6 | `generate` (series in seed) | acceptance |
| AC-7 | `occurrenceID`, `deleted` index, `step.revive`, `apply` | acceptance (+ core unit for the index across restart) |
| AC-8 | `apply`, undo/redo | acceptance |
| AC-9, AC-10 | `occurrenceID` fallback | acceptance (second replica gets the derived ID through `AddTask.task_id`) |
| AC-11 | `sqlite.Store.LoadDeleted`, `generate` | acceptance (seed a store with a random-ID open occurrence, reopen it) |
| AC-12 | domain golden test, ADR text | domain unit (golden), review |

## Security considerations
None new. The derived IDs aren't secrets: a client that knows the series and occurrence IDs could compute
them, but it can already read the generated task. SHA-1 is used only as the UUIDv5 hash (RFC 9562), not
for security.

## Alternatives considered
### Derive in core with google/uuid — rejected
It is simpler, but it puts a cross-replica contract outside the domain, against the rule ADR 0032
established. Android's Go core shares the domain anyway.
### Look up soft-deleted rows on demand (`Store.Deleted(ctx, id)`) — rejected
It needs no memory, but it adds runtime store reads to the command path, breaking ADR 0009's
read-once/write-through rule, and an error path inside `generate`.
### Make `apply` upsert every new row whose ID is soft-deleted — rejected
It would also let `AddTask` reuse a deleted task's ID silently, which breaks `ALREADY_EXISTS`
(ADR 0014). The explicit `revive` set limits the revive to generation.
### Namespace = successor UUID for subtasks (RFC "nested namespace") — rejected
It requires parsing IDs as UUIDs (legacy IDs may not parse), and the two derivations are no clearer than
with prefixes under one namespace.

## Risks & open points
- **A revived task can bring back stored links and a reminder.** Links where the earlier successor was
  the other end (added by another client's step that wasn't undone), and its stored reminder, become
  active again, because the store keeps them for deleted tasks (ADR 0018/0024). Locally this needs
  another client to have written to S between generation and the undo. Task steps never carry reminders
  (ADR 0024), so clearing them here would break that rule. Accepted; feature 3's normalization owns
  cross-device effects.
- **Memory:** the `deleted` index holds one ID and one time per soft-deleted task, kept forever (about
  60 B each: 10k deleted tasks ≈ 0.6 MB). It is acceptable while tombstones are never collected
  (ADR 0029).
- **A revive can fail the command with a cycle (review r1 PRAC-1, deferred to feature 3).** If
  another client linked S with Blocks links between generation and the undo, reviving S makes those
  links live again, and `checkCycles` may reject the step when they close a cycle with a copied link.
  It is rare with one local writer; feature 3's normalization owns this.
- **Feature 3's `ApplyRemote` must also keep `s.deleted` current.** It is recorded in the ADR 0009
  amendment and in docs/architecture.md.

## Proposed ADRs
None new. Amendments made in the build:
- ADR 0029: the seed is series + occurrence; the namespace, the prefixes, revive and fallback; frozen (AC-12).
- ADR 0022: generated IDs are derived, no longer random.
- ADR 0009: besides live tasks, the core keeps an index of soft-deleted task IDs → `created_at`, loaded
  at startup by `Store.LoadDeleted`. The store still enforces ID uniqueness through `Mutation.Insert`, and
  any later write path (`ApplyRemote`) must keep the index current.
- docs/architecture.md: the runtime-model and ID-uniqueness notes, to match.
