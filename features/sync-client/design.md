# Design: Sync client wiring replicas to the worker, with a desktop-to-desktop e2e
Spec: ./spec.md · Exemplar feature: reminders' `internal/adapter/notify` (`5d6fa8e`: narrow local ports satisfied by
core, a `Run`-style loop with backoff, wired in `main.go` on `ApplicationStarted`/`OnShutdown`) and `cmd/dayplan-sync`
(`run(ctx, args, …)` subcommands with a `FlagSet` each, tested in process).

## Overview
A new adapter, **`internal/adapter/syncclient`**, connects one replica to one worker. It reaches the replica through two
narrow local interfaces that `main.go` satisfies with existing values: `Replica` (`*core.Service`: `ApplyRemote`,
`Subscribe`) and `Store` (`*sqlite.Store`: the existing `Outbox`/`AckOutbox` plus five new sync-state methods). Through
the generated `SyncService` client it reaches the worker over HTTPS pinned to the fingerprint. The pairing, cursor and
persisted status live in one row of a new store table (migration 0009). Pairing re-enqueues every register into the
outbox in the same transaction, so "push the full state" is just "drain the outbox". The client runs one loop:
- it polls the pairing row every 2 s (cross-process pickup);
- it is kicked by local change events (push within the 2 s budget);
- it keeps a `Watch` stream open;
- it backs off exponentially with jitter on failures.

Pulled records are decoded in one codec file, the seam where feature 17 will seal and open values. Each record is checked
with the newly exported `core.CheckRemoteWrite`, so an invalid one is skipped alone. The valid ones are grouped by replica
and passed to `ApplyRemote`.

The `dayplan sync pair|status|unpair` commands live in the adapter (`RunCommand`), so tests run them in process.
`main.go` only dispatches `os.Args[1] == "sync"` to it before anything Wails-related starts. The worker changes only its
limits: values may be up to 520 KiB, and Pull pages stop at 4 MiB of values. The pinned HTTP client and the bearer
interceptor move from the test harness into the adapter (Extract). apply-remote's random-history generator moves into the
harness (Extract), so AC-26 drives it over the real network.

## Diagrams

Placement: what this feature adds or changes, among the layers (arrows follow the allowed dependency direction).
```mermaid
flowchart LR
  classDef new fill:#2b6cb0,color:#fff,stroke:#2b6cb0
  classDef changed fill:#fff,stroke:#2b6cb0,stroke-dasharray:4 3,color:#1a365d
  classDef existing fill:#e2e8f0,stroke:#a0aec0,color:#2d3748
  subgraph composition["package main"]
    main["main.go: dispatch `sync`, start/stop Client"]:::changed
  end
  subgraph adapter["internal/adapter"]
    sc["syncclient: Client, RunCommand, codec, PinnedHTTPClient, Bearer"]:::new
  end
  subgraph core["internal/core"]
    svc["Service.ApplyRemote / Subscribe"]:::existing
    chk["CheckRemoteWrite (exported), SyncState / Pairing / SyncProgress"]:::changed
  end
  subgraph store["internal/store/sqlite"]
    st["Store: SyncState, Pair, Unpair, SaveProgress, PendingWrites"]:::changed
    mig["migration 0009_sync_client.sql"]:::new
  end
  subgraph sqlitedb["internal/sqlitedb"]
    priv["MakePrivate(path)"]:::new
  end
  subgraph relay["internal/syncworker"]
    wk["Worker: MaxValueBytes 520 KiB, MaxPullBytes 4 MiB"]:::changed
  end
  api["api/gen/dayplan/sync/v1 (value max_len)"]:::changed
  main --> sc
  main --> svc
  main --> st
  sc --> chk
  sc --> api
  sc -. "HTTPS, pinned fingerprint" .-> wk
  st --> chk
  st --> priv
  st --> mig
  wk --> api
```
Legend: solid blue = new, dashed = changed, grey = existing.

Interfaces and implementations.
```mermaid
classDiagram
  class Replica {
    <<interface>>
    +ApplyRemote(ctx, core.RemoteBatch) (core.RemoteResult, error)
    +Subscribe(ctx) <-chan core.ChangeEvent
  }
  class Store {
    <<interface>>
    +Outbox(ctx, limit int) ([]core.GroupWrite, error)
    +AckOutbox(ctx, upTo uint64) error
    +PendingWrites(ctx) (int, error)
    +SyncState(ctx) (core.SyncState, error)
    +SaveProgress(ctx, deviceID string, p core.SyncProgress) error
  }
  class Pairings {
    <<interface>>
    +PendingWrites(ctx) (int, error)
    +SyncState(ctx) (core.SyncState, error)
    +Pair(ctx, core.Pairing) error
    +Unpair(ctx) error
  }
  class Client {
    +New(r Replica, s Store, opts ...Option) *Client
    +Start()
    +Stop()
    +SyncOnce(ctx) error
    +Status() Status
  }
  class Service["core.Service"]
  class SQLiteStore["sqlite.Store"]
  Service ..|> Replica
  SQLiteStore ..|> Store
  SQLiteStore ..|> Pairings
  RunCommand --> Pairings
  class RunCommand["RunCommand(ctx, args, Env) int"]
  Client --> Replica
  Client --> Store
  Client --> SyncServiceClient : syncv1connect
  class SyncServiceClient["syncv1connect.SyncServiceClient"]
```

Interaction: a local edit on A reaches B (AC-8/AC-15), with the failure path.
```mermaid
sequenceDiagram
  participant UI as A: Planner command
  participant CA as A: Client loop
  participant SA as A: sqlite.Store
  participant W as Worker
  participant CB as B: Client loop
  participant SB as B: core.Service / sqlite.Store
  UI->>CA: ChangeEvent (origin ≠ "sync:") → kick
  CA->>CA: debounce 300 ms
  CA->>SA: Outbox(1000) → chunks ≤ 1000 records, ≤ 3.5 MiB
  alt worker reachable
    CA->>W: Push(records)
    W-->>CA: head_seq
    CA->>SA: AckOutbox(max seq of chunk)
    W-->>CB: Watch: head_seq > cursor
    CB->>W: Pull(after_seq=cursor, page_size=500)
    W-->>CB: records, next_seq, more
    CB->>CB: open (key_id 0) + core.CheckRemoteWrite each → skip invalid
    CB->>SB: ApplyRemote(RemoteBatch{Source: replica}) per replica, first-seen order
    SB-->>CB: RemoteResult (ChangeEvent "sync:<replica>" to the UI)
    CB->>SB: SaveProgress(deviceID, {Cursor: next_seq, Skipped, LastSuccess})
  else Offline class (see Error handling)
    W--xCA: error
    CA->>SA: SaveProgress(… LastError, first of the streak only)
    CA->>CA: backoff 1 s → 5 min with jitter, local edits keep queueing
  else UNAUTHENTICATED
    W--xCA: unauthenticated
    CA->>SA: SaveProgress(… Unauthorized: true)
    CA->>CA: idle until SyncState shows another device ID
  end
```

Interaction: `dayplan sync pair` while the app runs (AC-1, AC-2, AC-21).
```mermaid
sequenceDiagram
  participant CLI as dayplan sync pair (RunCommand)
  participant DB as sqlite.Store (2nd connection)
  participant W as Worker
  participant App as running app: Client loop
  CLI->>W: TLS handshake (VerifyConnection: SHA-256(DER) == fingerprint)
  alt fingerprint mismatch
    W--xCLI: handshake aborted (ErrFingerprint) — nothing sent
    CLI-->>CLI: exit 1 "certificate fingerprint mismatch"
  else match
    CLI->>CLI: protovalidate PairRequest (field path picks the message)
    CLI->>W: Pair(code, device_name) — no Bearer header
    W-->>CLI: device_id, device_token
    CLI->>DB: Pair(core.Pairing) — chmod 0600, then one tx: row, cursor 0, requeue every register
    CLI-->>CLI: exit 0 "paired as <device_id> with <url>"
    App->>DB: SyncState() (poll, ≤ 2 s)
    App->>App: device ID changed → new session: push all, pull from 0, open Watch
  end
```

Client lifecycle (`Status.State`).
```mermaid
stateDiagram-v2
  [*] --> Unpaired
  Unpaired --> Syncing: pairing row appears (poll)
  Syncing --> Offline: transport error / 5xx
  Offline --> Syncing: retry succeeds (backoff reset)
  Syncing --> Unauthorized: UNAUTHENTICATED
  Offline --> Unauthorized: UNAUTHENTICATED
  Unauthorized --> Syncing: pairing row with a new device ID
  Syncing --> Unpaired: row removed (unpair)
  Offline --> Unpaired: row removed
  Unauthorized --> Unpaired: row removed
```

Data model.
```mermaid
erDiagram
  sync_pairing {
    INTEGER id PK "always 1"
    TEXT device_id
    TEXT token
    TEXT fingerprint "lowercase hex"
    TEXT urls "JSON array, in order"
    INTEGER cursor "worker seq applied up to"
    INTEGER last_success_ms
    TEXT last_error
    INTEGER last_error_ms
    INTEGER skipped
    INTEGER unauthorized "0/1"
  }
  sync_outbox {
    INTEGER seq PK
    TEXT entity
    TEXT entity_id
    TEXT grp
  }
  sync_pairing ||..o{ sync_outbox : "Pair() requeues every register"
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `internal/adapter/syncclient/client.go` | adapter | new | `Client`: loop (poll, kick, Watch, backoff), `SyncOnce`, `Status`, `Start`/`Stop` |
| `…/syncclient/push.go`, `pull.go` | adapter | new | Chunked push + ack; paged pull, decode, check, group by replica, apply, save cursor |
| `…/syncclient/codec.go` | adapter | new | `GroupWrite` ↔ `syncv1.Record`, `domain.Stamp` ↔ `syncv1.Stamp`; the plaintext seal/open seam (key ID 0) |
| `…/syncclient/transport.go` | adapter | new (Extract) | `PinnedHTTPClient(fp)`, `ErrFingerprint`, `Bearer(token)` (no header for ""), URL order (last answered first), failover rules, per-call deadlines, error classification |
| `…/syncclient/backoff.go` | adapter | new | Exponential backoff with jitter (`next`, `reset`) |
| `…/syncclient/command.go` | adapter | new | `RunCommand(ctx, args, Env) int`: `pair`, `status`, `unpair` |
| `…/syncclient/doc.go` | adapter | new | Package doc, links ADR 0035 |
| `internal/core/syncstate.go` | core | new | Plain seam types `Pairing`, `SyncProgress`, `SyncState` (the store returns them, the adapter reads them) |
| `internal/core/remote.go` | core | changed | Export `CheckRemoteWrite` (renamed `checkWrite`); `ApplyRemote` unchanged in behaviour |
| `internal/store/sqlite/syncstate.go` | store | new | `SyncState`, `Pair` (`MakePrivate` first, then row + requeue in one tx), `Unpair`, `SaveProgress`, `PendingWrites`; `Store` keeps its `path` (set in `Open`) |
| `internal/store/sqlite/migrations/0009_sync_client.sql` | store | new | `sync_pairing` table |
| `internal/sqlitedb/sqlitedb.go` | sqlite access | changed | `MakePrivate(path)`: chmod 0600 the DB and its `-wal`/`-shm` when present |
| `internal/syncworker/worker.go`, `records.go` | relay | changed | `MaxValueBytes = 520 << 10`; `MaxPullBytes = 4 << 20`: a page stops before its values exceed it (always ≥ 1 record) |
| `api/dayplan/sync/v1/sync.proto` | contract | changed | `Record.value` `max_len` 532480 and doc; `PullResponse` doc mentions the byte budget; `make gen` |
| `main.go` | composition | changed | `if len(os.Args) > 1 && os.Args[1] == "sync"` → `runSync` (opens store, `syncclient.RunCommand`); app: `syncclient.New(planner, store, WithLogger)`, `Start` on `ApplicationStarted`, `Stop` in `OnShutdown` |
| `.golangci.yml` | lint | changed | depguard block `syncclient` (stdlib, core, domain, sync API, connect; denies store, sqlitedb, driver, syncworker, other adapters, Wails, planner API) |
| `test/acceptance/harness/sync.go` | test | changed | `PinnedHTTPClient`/`Bearer` delegate to syncclient; `SyncStack` gains a `Proxy` front (`Cut`/`Restore`/`Attempts`) and per-procedure call counts; fixed address across `Restart` |
| `test/acceptance/harness/desktop.go` | test | new | `Desktop`: a `Replica` + a real `syncclient.Client` on its store; `Pair(t, stack, code)` via `RunCommand` on a second store connection, `Start`/`Stop`/`Restart`, `Status`, `Path` |
| `test/acceptance/harness/history.go` | test | new (Extract) | apply-remote's random edit driver (`History`, `Step`, `Converged`, `PropConfig`) without the exchange |
| `test/acceptance/apply-remote/convergence_test.go` | test | changed | Uses `harness.History`; keeps its own `partial`/`quiesce` exchange |
| `test/acceptance/sync-client/` | test | new | README + one test per AC; AC-25 builds `cmd/dayplan-sync` in `TestMain` |
| `test/acceptance/sync-service/records_test.go`, `README.md`, `internal/syncworker/records_test.go` | test | changed | Limits fixtures recomputed for 520 KiB; byte-budget page case |
| `docs/architecture.md`, `docs/adr/0035-sync-client.md`, `0034` status line | docs | changed/new | Adapter row and dependency rule; ADR |

## Interfaces & contracts

```go
// internal/core/syncstate.go — plain seam types for the sync client's persisted state (ADR 0035).

// Pairing is this replica's registration with one sync worker.
type Pairing struct {
	DeviceID    string   // the worker's device UUID
	Token       string   // bearer token; secret
	Fingerprint string   // lowercase hex SHA-256 of the worker's DER certificate
	URLs        []string // tried in order; at least one
}

// SyncProgress is what the client records after each pass; it belongs to one pairing.
type SyncProgress struct {
	Cursor       int64     // worker seq applied up to (Pull's after_seq)
	LastSuccess  time.Time // zero: never
	LastError    string    // "" when the last pass succeeded
	LastErrorAt  time.Time
	Skipped      int64 // invalid records skipped since pairing
	Unauthorized bool
}

// SyncState is the stored pairing and its progress; Paired is false when there is none.
type SyncState struct {
	Paired   bool
	Pairing  Pairing
	Progress SyncProgress
}

// CheckRemoteWrite reports whether w may be applied by ApplyRemote: the same predicate
// ApplyRemote runs on every write of a batch. Errors wrap ErrInvalid, name the rule and the
// register, and never contain the value.
func CheckRemoteWrite(w GroupWrite) error
```

```go
// internal/store/sqlite (methods on *Store, not on core.Store: no fake changes; like Registers).
func (s *Store) SyncState(ctx context.Context) (core.SyncState, error)
// Pair first makes the database file private (sqlitedb.MakePrivate on the path Open now keeps in
// Store.path; a failure returns the error and stores nothing), then stores p (replacing any
// pairing), resets progress (cursor 0) and re-enqueues every stamped register (held values
// included, stamps unchanged) into sync_outbox with fresh seqs, in one transaction.
// Invalid p → ErrInvalid.
func (s *Store) Pair(ctx context.Context, p core.Pairing) error
// Unpair deletes the pairing row; a no-op when unpaired. Outbox and data stay.
func (s *Store) Unpair(ctx context.Context) error
// SaveProgress writes p only while the stored pairing has deviceID (UPDATE … WHERE device_id = ?),
// so a running app never resurrects or overwrites a pairing the CLI replaced or removed.
func (s *Store) SaveProgress(ctx context.Context, deviceID string, p core.SyncProgress) error
// PendingWrites counts sync_outbox rows.
func (s *Store) PendingWrites(ctx context.Context) (int, error)

// internal/sqlitedb
// MakePrivate sets mode 0600 on path and on path+"-wal" / path+"-shm" when they exist.
func MakePrivate(path string) error
```

```go
// internal/adapter/syncclient

// Replica is the core-facing port; *core.Service satisfies it.
type Replica interface {
	ApplyRemote(ctx context.Context, b core.RemoteBatch) (core.RemoteResult, error)
	Subscribe(ctx context.Context) <-chan core.ChangeEvent
}

// Store is the client loop's storage port; *sqlite.Store satisfies it, main wires it, the
// adapter never imports the store (ADR 0035 amends "adapters talk to core.Planner only").
type Store interface {
	Outbox(ctx context.Context, limit int) ([]core.GroupWrite, error)
	AckOutbox(ctx context.Context, upTo uint64) error
	PendingWrites(ctx context.Context) (int, error)
	SyncState(ctx context.Context) (core.SyncState, error)
	SaveProgress(ctx context.Context, deviceID string, p core.SyncProgress) error
}

// Pairings is the commands' storage port; *sqlite.Store satisfies it.
type Pairings interface {
	PendingWrites(ctx context.Context) (int, error)
	SyncState(ctx context.Context) (core.SyncState, error)
	Pair(ctx context.Context, p core.Pairing) error
	Unpair(ctx context.Context) error
}

type State int // gomobile-friendly: plain ints and strings

const (
	StateUnpaired State = iota
	StateSyncing
	StateOffline
	StateUnauthorized
)

// Status is a copy; Unix milliseconds keep it gomobile-friendly (0 = never).
type Status struct {
	State         State
	DeviceID      string
	URL           string // the URL that last answered, else the first stored
	LastSuccessMs int64
	LastError     string
	LastErrorMs   int64
	Pending       int
	Cursor        int64
	Skipped       int64
}

type Option func(*config)

func WithLogger(l *slog.Logger) Option
func WithClock(c core.Clock) Option             // status times
func WithPoll(d time.Duration) Option           // pairing poll, default 2 s
func WithDebounce(d time.Duration) Option       // push after a kick, default 300 ms
func WithBackoff(min, max time.Duration) Option // default 1 s .. 5 min, ±20 % jitter
func WithPageSize(n int32) Option               // Pull page_size, default 500
func WithWatchdog(d time.Duration) Option       // Watch silence limit, default 75 s

func New(r Replica, s Store, opts ...Option) *Client
func (c *Client) Start()                        // idempotent; runs the loop in a goroutine
func (c *Client) Stop()                         // cancels, waits ≤ 1 s for the loop to return
func (c *Client) SyncOnce(ctx context.Context) error // push all pending, pull until !more; not while Start()ed (ErrRunning)
func (c *Client) Status() Status

var (
	ErrNotPaired     = errors.New("syncclient: not paired")
	ErrUnauthorized  = errors.New("syncclient: device not authorized")
	ErrRunning       = errors.New("syncclient: continuous sync is running")
	ErrFingerprint   = errors.New("syncclient: certificate fingerprint mismatch")
	ErrCodeRefused   = errors.New("syncclient: pairing code refused")
	ErrUnreachable   = errors.New("syncclient: worker unreachable")
)

// PinnedHTTPClient returns an HTTP/2 client that accepts only a server whose leaf certificate's
// DER SHA-256 equals fingerprint (case-insensitive hex); a mismatch fails the handshake with an
// error wrapping ErrFingerprint, before any request is written. Timeouts: dial 10 s, TLS 10 s,
// response headers 30 s (Watch is a stream and is not bounded).
func PinnedHTTPClient(fingerprint string) *http.Client
// Bearer adds "Authorization: Bearer <token>" to unary and streaming calls.
func Bearer(token string) connect.Interceptor

// Env is what the commands need from the process; main and tests fill it.
type Env struct {
	Open     func(ctx context.Context) (Pairings, func() error, error) // opens the app database
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	Hostname func() (string, error)
	Now      func() time.Time
}

// RunCommand runs `pair`, `status` or `unpair` (args after "sync") and returns the exit code:
// 0 success (or -h), 1 failure, 2 usage error.
func RunCommand(ctx context.Context, args []string, env Env) int
```

`codec.go` (unexported; the encryption seam):
```go
func seal(w core.GroupWrite) *syncv1.Record          // key_id 0, value = w.Value
func open(r *syncv1.Record) (core.GroupWrite, error) // key_id ≠ 0 → errEncrypted (skipped)
```

Command output (stable lines, asserted by tests):
- pair: `paired as <device-id> with <url>`.
- Errors on stderr: `dayplan sync pair: certificate fingerprint mismatch`, `…: pairing code refused`,
  `…: worker unreachable: <cause>`, `…: invalid device name: …`, `…: invalid code`.
- status: `key: value` lines. The keys are `paired`, `state`, `worker`, `device`, `fingerprint`, `last sync`,
  `last error`, `pending`, `cursor` and `skipped` (times are RFC 3339 local, `never` when zero).
- Status reads the database, not the process. Its `state` is derived from what is persisted: `not authorized` if
  Unauthorized; `offline (retrying)` when `last error` is newer than `last sync`; else `syncing`. When unpaired it
  prints `paired: no`.

## Error handling, deadlines and failover
Every SyncService error goes through one classifier (`transport.go`, `classify(err) class`, unit-tested by table):

| Error | Class | Client behaviour |
|-------|-------|------------------|
| `UNAUTHENTICATED` | Unauthorized | Persist `Unauthorized`, stop requests, wait for a pairing with a new device ID (AC-20) |
| `UNAVAILABLE`, `DEADLINE_EXCEEDED`, `INTERNAL`, `UNKNOWN`, `RESOURCE_EXHAUSTED`, `UNIMPLEMENTED`, transport/dial/TLS errors other than `ErrFingerprint` | Offline | Backoff, record the first error of the streak (AC-10, AC-19) |
| `ErrFingerprint` (the worker's certificate changed) | Offline, distinct message | Backoff. `LastError` = "certificate fingerprint mismatch". The pin is never updated by itself |
| `INVALID_ARGUMENT` on Push (a chunker bug, or a value past the worker cap) | Rejected | Bisect the chunk down to the refused record. Record `LastError` = "worker refused <entity>/<id>/<group>" (never the value). Keep that record in the outbox, push the rest past it, and retry it with backoff. State stays `offline (retrying)` with that message, so status shows a non-transient fault |
| `INVALID_ARGUMENT` on Pull | Offline | Cannot happen with our page sizes. Treated as Offline |
| `CANCELED` / `context.Canceled` from `Stop` or a pairing change | — | Not an error: nothing saved, the loop exits or restarts |

- **Deadlines:** Push and Pull get a 60 s context each, and Pair 30 s. `Watch` has no deadline, but it has a
  **watchdog**: no message within 2.5 × the 30 s heartbeat (75 s, `WithWatchdog` for tests) cancels the stream, which
  reopens with backoff. Every (re)open is followed by a pull: the opening message carries the head. The HTTP/2
  transport sends pings (`ReadIdleTimeout` 30 s, `PingTimeout` 15 s), so half-open connections fail fast after
  sleep/wake.
- **Head below the cursor** (a worker restored from an older backup; seqs are otherwise never reused): log it, reset
  the cursor to 0 and pull everything. This is idempotent, because `ApplyRemote` merges by stamp.
- **URL order:** the URL that last answered is tried first (kept in memory; a restart begins with the stored order).
  Other URLs follow in their stored order. This is ADR 0030's "last address that worked". mDNS and Tailscale stay in
  feature 7.
- **Failover:** Push, Pull and Watch move to the next URL on any Offline-class error. **Pair** moves on only for errors
  raised before the request is written (dial, connection refused, a TLS handshake failure other than
  `ErrFingerprint`). `ErrFingerprint` aborts at once. An error after the request may have been sent (a timeout, or a
  reset mid-response) reports `worker unreachable: <cause> (the code may have been used; create a new one)`, since a
  code is single use.
- **Pair carries no credential:** the Pair client is built without `Bearer` (and `Bearer("")` adds no header), so
  re-pairing to another worker never sends the old worker's token.
- **Client-side validation:** `RunCommand` validates the `PairRequest` with protovalidate before dialing. The
  violation's field path (`code` vs `device_name`) picks the message, so no rules are duplicated by hand. The default
  `--name` is the host name, trimmed, with control characters removed, truncated to 64 code points (`localhost`
  when empty).

## API design
No new RPCs. Only `sync.proto` changes:
- `Record.value`: `(buf.validate.field).bytes.max_len = 532480`, with the doc saying "up to 520 KiB". This is a
  relaxation, and `buf breaking` treats it as compatible: a narrower→wider bound is not a wire change.
- `PullResponse` doc, the `Pull` RPC comment and `PullRequest.page_size` ("the most records to return"): "A page may
  end early, with `more` set, before its values exceed 4 MiB. It always holds at least one record. Continue while
  `more` is true."
- `syncworker.MaxValueBytes` and a test that it matches the proto bound (like `TestStampBoundMatchesProto`).

## Data model & migrations
`0009_sync_client.sql` (STRICT, license header, column comments, no FKs):
```sql
CREATE TABLE sync_pairing (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    device_id       TEXT    NOT NULL,
    token           TEXT    NOT NULL,
    fingerprint     TEXT    NOT NULL,
    urls            TEXT    NOT NULL,             -- JSON array of strings, in try order
    cursor          INTEGER NOT NULL DEFAULT 0 CHECK (cursor >= 0),
    last_success_ms INTEGER NOT NULL DEFAULT 0,
    last_error      TEXT    NOT NULL DEFAULT '',
    last_error_ms   INTEGER NOT NULL DEFAULT 0,
    skipped         INTEGER NOT NULL DEFAULT 0,
    unauthorized    INTEGER NOT NULL DEFAULT 0 CHECK (unauthorized IN (0, 1))
) STRICT;
```
- **Number:** 0009. The store has 0001–0008, and no other branch or worktree claims 0009 (checked: local branches,
  `origin/*` and worktrees).
- **Requeue:** `Pair` reuses the register enumeration of `Store.Registers` (`merge.go:511`), refactored into an
  internal `registers(tx)`. It writes each register with `INSERT OR REPLACE INTO sync_outbox`, the recorder's
  statement, so `UNIQUE(entity, entity_id, grp)` keeps one row per register, and each register gets a fresh seq higher
  than anything the running app might be acking.
- **Stamps:** foreign stamps are kept. The worker compacts by stamp, so re-pushing another replica's write is
  idempotent.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|-----------|--------|------------------------|---------------|
| Pinned TLS client | **Extract** | `syncclient.PinnedHTTPClient` (from `harness/sync.go:119-135`); harness delegates | Production would otherwise duplicate test code; adds the typed `ErrFingerprint`, case-insensitive fingerprints and timeouts |
| Bearer interceptor | **Extract** | `syncclient.Bearer` (from `harness/sync.go:137-160`); harness delegates | Same; `sync-service/helpers_test.go` `authHeader` (raw headers) stays |
| Fingerprint computation | Reuse pattern | `sha256.Sum256(der)` + hex, inline (2 lines) | `syncworker` may not be imported by adapters; a shared leaf for 2 lines isn't worth it |
| Record ↔ GroupWrite | New | `syncclient/codec.go` | The worker's `recordFromProto` maps to `syncworker.Record` and can't import core; this is the client's sealing seam |
| Per-write validation | **Extend** | `core.CheckRemoteWrite` (export `checkWrite`) | Skipping invalid records one by one needs the same predicate as `ApplyRemote`; bisecting on `ErrInvalid` is clumsy |
| Full-state push | Extend | `sqlite.Store.Pair` requeues via an internal `registers(tx)` shared with `Registers` | `seed0007` is frozen; requeueing makes the first push the normal outbox drain, acked normally |
| Group by replica | New | `pull.go` | Only test helpers exchange outboxes, and they don't group |
| Backoff with jitter | New | `syncclient/backoff.go` | `notify.stream` (100 ms → 5 s, no jitter, private) has a different policy, and adapters can't import each other |
| Push kick | Reuse | `core.Planner.Subscribe`, filtered on the `core.SyncClient` prefix | The existing change stream. A dropped subscription resubscribes on the next poll tick, and the poll also pushes when `PendingWrites > 0`, so a lost kick costs ≤ 2 s |
| Cross-process pickup | New | the 2 s poll of `SyncState` | No cross-process notification exists |
| 0600 on an existing DB | New | `sqlitedb.MakePrivate` | `sqlitedb.Open` sets 0600 only when creating the file |
| CLI subcommands | Reuse pattern | `RunCommand` mirrors `cmd/dayplan-sync` `run` (a FlagSet each, usage map, `ErrHelp` → 0) | `package main` can't be imported. In the adapter it runs in process in tests |
| Repeatable `--url` | New | `flag.Value` slice in `command.go` | None exists |
| Worker in tests | Extend | `harness.SyncStack` + `Proxy` + call counts | AC-10/13/19/20 need an unreachable worker at a stable address, and attempt or call counts |
| Random histories | **Extract** | `harness.History` (from `apply-remote/convergence_test.go`) | A `_test` package can't be imported; AC-26 reuses it, and apply-remote migrates to it in the same slice |
| CLI binary build in tests | Reuse pattern | `sync-service/helpers_test.go` `TestMain` `go build` | AC-25 builds `cmd/dayplan-sync` the same way (copied, ~20 lines; extract if a third copy appears) |
| Twin in the other language | n/a | — | No UI in this feature |

## Architecture compliance
| Rule | How this design honors it |
|------|---------------------------|
| "Adapters talk to `core.Planner` only" (brain architecture.md:30, `docs/architecture.md` Seams, `.golangci.yml` adapters description) | **Amended, not honored as written — needs explicit gate approval.** `syncclient` talks to core through `Replica` (`*core.Service`) and to the replica's storage through its own ports `Store`/`Pairings`, satisfied by `*sqlite.Store` and wired by `main.go`. It never imports the store: its depguard block denies store, sqlitedb, the driver, syncworker, other adapters, Wails and the planner API. ADR 0035 amends ADR 0003 and the rule to "an adapter may declare a storage port that the store satisfies, wired by main, never imported". A new Seams row is "Sync client → replica storage, `syncclient.Store`/`Pairings`, `*sqlite.Store`". `core.Store.Outbox`/`AckOutbox` stay on core's port (ADR 0029 put them there, for the store to implement). Their reader is this adapter, not core, and ADR 0035 says so |
| Store never imports adapters | Seam types live in core (`core.Pairing`, `SyncProgress`, `SyncState`); the store returns them |
| Core imports nothing outward | Core gains only plain types and an exported predicate; no I/O |
| syncworker never imports core | Unchanged; only constants and the page loop change |
| Values between replicas are domain contracts | The client moves `GroupWrite.Value` bytes untouched (V1 JSON); only key ID 0 |
| Plain types at boundaries | No proto type crosses out of `syncclient`; `Status` is ints and strings |
| Config only from `main.go` | `main.go` reads `DAYPLAN_DB` (existing) and builds `Env`; the adapter reads no environment |
| Every new adapter gets a depguard block | Added |
| Background loops started on `ApplicationStarted`, stopped in `OnShutdown` | `client.Start()` / `client.Stop()` there |
| Sync API imported by syncworker and tests only (documented, not enforced) | Becomes "syncworker, syncclient, tests"; `docs/architecture.md` and the brain updated |
| Migrations additive, STRICT, never edit shipped ones | 0009 new table; `seed0007` untouched |

## AC → component map
| AC | Components | Test level |
|----|-----------|-----------|
| AC-1 | command.go (pair), transport, Store.Pair | acceptance (`RunCommand` against `SyncStack`) |
| AC-2 | transport `ErrFingerprint`, command | acceptance (+ unit: `PinnedHTTPClient`) |
| AC-3 | command (PERMISSION_DENIED → `ErrCodeRefused`), Store untouched | acceptance |
| AC-4 | command (`ErrUnreachable`) | acceptance (a closed port) |
| AC-5 | command (stdin, `--url` list) | acceptance |
| AC-6 | command (unpair), Store.Unpair | acceptance (raw SQL check on `sync_pairing` via a test-only read) |
| AC-7 | command (status), SyncState | acceptance |
| AC-8 | Client loop, push, pull, Watch; core change stream | acceptance (`Desktop` ×2) |
| AC-9 | Store.Pair requeue, push, pull | acceptance |
| AC-10 | backoff, Watch reopen, Status | acceptance (`Proxy.Cut/Restore`) |
| AC-11 | pull grouping, ApplyRemote | acceptance |
| AC-12 | SaveProgress cursor, Restart | acceptance (`Status().Cursor` after restart ≥ saved, worker Pull calls start after it) |
| AC-13 | Watch reconnect | acceptance (`SyncStack.Restart` at the same address) |
| AC-14 | kick filter (`sync:`), PendingWrites | acceptance (Push call count) |
| AC-15 | kick + debounce | acceptance |
| AC-16 | push chunking | acceptance (+ unit: chunker by count and bytes) |
| AC-17 | worker cap, `MaxPullBytes`, proto | acceptance (sync-client + sync-service limits) + unit (worker) |
| AC-18 | codec `open`, `CheckRemoteWrite`, pull skip | acceptance (records pushed raw via `harness.SyncPush`) + unit (`CheckRemoteWrite` table) |
| AC-19 | backoff | acceptance (`Proxy.Attempts`, default timings, 30 s) + unit (backoff sequence, jitter bounds) |
| AC-20 | Unauthorized state, re-pair | acceptance (`Worker.Revoke`, `WithHeartbeat` short) |
| AC-21 | poll of SyncState, second connection | acceptance (`RunCommand` on a second `sqlite.Open` of the same file while the `Desktop` runs) |
| AC-22 | Stop, idempotent re-push / re-apply | acceptance + unit (Stop timing with a blocked fake worker) |
| AC-23 | SyncOnce | acceptance |
| AC-24 | Store.Pair → MakePrivate; redaction | acceptance (file mode, scan outputs and `LogBuffer` for the token/code) + unit (`MakePrivate`) |
| AC-25 | everything + `cmd/dayplan-sync` | acceptance (binary subprocess) |
| AC-26 | `harness.History` + `Desktop`s + `Proxy` | acceptance (property; `DAYPLAN_PROP_N`/`SEED`) |
| `main.go` dispatch | `runSync` | root unit test (`go test .` with `DAYPLAN_DB` temp: `sync status` → `paired: no`) |

## Security considerations
- **Pinning:** `VerifyConnection` checks the SHA-256 of the leaf DER against the stored fingerprint, and
  `InsecureSkipVerify` disables only the CA/host check that pinning replaces. A mismatch fails the handshake, so no
  request byte, code or token is written. The pin applies to every URL.
- **Secrets:**
  - The token is stored only in `sync_pairing`, and the database is chmodded 0600 on pairing (`MakePrivate`, including
    `-wal`/`-shm`).
  - `Pairing.Token` is never logged. `Status` has no token.
  - The commands print the device ID, never the token or the code.
  - The code may come from stdin.
  - The generated `PairResponse.device_token` is already `debug_redact`.
- **Untrusted pulls:**
  - Every record passes `open` (key ID) and `CheckRemoteWrite` (the size cap `domain.MaxGroupValue`, strict V1
    decoders) before `ApplyRemote`.
  - The response body is bounded with `connect.WithReadMaxBytes(16 MiB)`. A page holds at most 4 MiB of values, plus
    the per-record routing fields, which are capped at 256 bytes each by the worker.
  - Skipped records are logged by register and replica only.
- **Request integrity:** each push is ≤ 1000 records and ≤ 3.5 MiB by `proto.Size`, a margin under the worker's 4 MiB.
- **Concurrency between processes:** SQLite WAL plus IMMEDIATE transactions. `SaveProgress` is keyed on device ID, so
  a stale app can't overwrite the CLI's new pairing.

## Alternatives considered
### Pairing and cursor in a sibling config file (0600) — rejected
The pairing can drift from the database it describes. If the database is replaced or restored, a stale cursor skips
records forever. The requeue and the pairing couldn't share one transaction. Spec Rollout already names a migration.

### Widening `core.Store` with the sync-state methods — rejected
It forces `memStore`, `nopStore` and the other fakes to change, for methods core never calls. Methods on
`*sqlite.Store` (like `Registers`) behind the adapter's own port keep core's seam minimal.

### Core wrappers (`Service.Outbox`, `Service.Pair` …) so the adapter takes only core — rejected
Core would gain pass-through methods it doesn't need. The adapter's two-port shape (one for core, one for storage)
matches notify (`Reminders` + `Notifier`).

### `ApplyRemote` skipping invalid writes and reporting them — rejected
It changes a settled contract (apply-remote: an invalid write fails the batch, ErrInvalid). Exporting the predicate
keeps `ApplyRemote` strict, and lets the client decide.

### Streaming `Registers` in chunks on the first sync instead of requeueing — rejected
The first sync would need its own resumable position, beside the outbox. A crash mid-way would have to restart or
track it. Requeueing reuses the outbox's ack semantics.

### CLI in package main, tested by building the app binary — rejected
Building `.` needs `ui/dist` and compiles Wails, which `make test-acceptance` doesn't prepare. `RunCommand` in the
adapter runs in process. `main.go` only dispatches, covered by a root unit test.

### Polling the outbox instead of subscribing to change events — rejected as the only trigger
A 2 s poll alone barely meets AC-15, and does work while idle. The kick gives an immediate push. The poll stays as the
fallback and as the pairing pickup.

## Risks & open points
- **ARCH-1 (blocking at critique, resolved by amendment):** the storage port amends "adapters talk to
  `core.Planner` only". The alternative, routing through core, needs pass-through `Service` methods for
  Outbox/AckOutbox plus a sync-state port on core that core never uses. Recommended: amend (ADR 0035). The gate decides.
- **Spec refinements, to confirm at the gate:**
  - (a) The worker also caps Pull pages at 4 MiB of values. This is needed once values may be 520 KiB: 500 × 520 KiB
    would be 260 MiB.
  - (b) `SyncOnce` returns `ErrRunning` while `Start`ed.
  - (c) The status `state` from the CLI is derived from the persisted fields.
  - (d) A Push refused with `INVALID_ARGUMENT` isolates the refused record and keeps the rest flowing, with a distinct
    `LastError`.
  - (e) A head below the cursor resets the cursor to 0.
  - (f) Pair fails over only before the request is sent.
- **AC-19 at real timings** takes about 30 s of test time. It runs with the default backoff to prove the policy, and the
  unit tests cover the sequence quickly.
- **AC-20 timing** depends on the worker's heartbeat re-check. The harness uses `WithHeartbeat` short and the spec's 35 s
  is the production bound. The test asserts both "not authorized" and "no further requests".
- **AC-26 budget:** each history now involves HTTP round trips. Six histories in about 30 s under `-race` is the
  target, with short poll and debounce options. If it overshoots, the plan lowers N (as apply-remote did) and records
  the figure.
- **Requeue size:** pairing a large replica enqueues every register in one transaction (about 10k rows for 1,000 tasks;
  milliseconds). This is acceptable for the CLI.
- **Plaintext:** the worker can read values until feature 17. This is accepted in the spec.

## Proposed ADRs
- **`docs/adr/0035-sync-client.md`** (written in the build). It amends 0034 (the value and page limits) and **0003**
  (an adapter may declare a storage port that the store satisfies, wired by main; see Architecture compliance), and
  builds on 0030. It decides:
  - the sync client as an adapter with a core port and storage ports;
  - the pairing, cursor and status in the replica's database;
  - pairing that requeues the full state;
  - per-record validation through `core.CheckRemoteWrite` and skipping invalid records;
  - the triggers: change-event kick, 2 s poll, Watch, and backoff from 1 s to 5 min with jitter;
  - `dayplan sync` subcommands as the interim enablement (until feature 7);
  - the codec as the encryption seam.

  Claimed number: 0035. No in-flight branch has it.
