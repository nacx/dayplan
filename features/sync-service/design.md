# Design: SyncService API and the relay worker
Spec: ./spec.md · Exemplars:
- Connect handler: `internal/adapter/connectapi/server.go` (`NewHandler`, `toConnectError`).
- Latest-value stream: `WatchPendingCount` / `notifyPending` (`internal/core/pending.go:47-103`).
- SQLite with embedded migrations: `internal/store/sqlite/store.go:62-138`.
- Small binary: `test/e2e/server/main.go` (`run() error`, stdlib `flag`, `signal.NotifyContext`).

## Overview
This feature adds a new contract package, `api/dayplan/sync/v1` (`SyncService`), and a new
top-level package, `internal/syncworker`. That package is the whole relay, one package with two hosts
as ADR 0030 says:
- record storage, compaction and seq numbering on its own SQLite file;
- devices, pairing and setup codes, and tokens stored as hashes;
- the head-seq notifier behind `Watch`;
- the self-signed TLS certificate;
- the Connect handler, with an auth interceptor.

Its Go API uses plain types (`Record`, `Device`, `Page`), which a hub (feature 7) calls directly.
Proto types stay inside its handler file.

The worker never imports `internal/core` or `internal/store`. Its only dayplan import is
`internal/domain`, for `Stamp` order and `ValidStamp`. A new depguard rule enforces this.

The worker is the second package to open a SQLite database with migrations, so the open and migrate
code in `internal/store/sqlite` is **extracted** into a new leaf package, `internal/sqlitedb`, which
both use. Only `internal/sqlitedb` and `internal/store/sqlite` import the driver.

`cmd/dayplan-sync` is the first binary under `cmd/`. Its `run(ctx, args, env, stdout, stderr)` serves
the worker and implements the `devices`, `revoke`, `setup-code` and `fingerprint` subcommands.

## Diagrams

Placement. Legend: solid accent = new, dashed accent = changed, grey = existing; arrows are imports.
```mermaid
flowchart LR
  classDef new fill:#e6f0ff,stroke:#2563eb,stroke-width:2px
  classDef changed fill:#fff,stroke:#2563eb,stroke-dasharray:5 3
  classDef existing fill:#f3f4f6,stroke:#9ca3af,color:#374151
  subgraph contract["api/ (contract module)"]
    syncproto["dayplan/sync/v1/sync.proto<br/>gen: syncv1, syncv1connect"]:::new
    plannerproto["dayplan/v1 (PlannerService)"]:::existing
  end
  subgraph internal["internal/"]
    domain["domain (Stamp, ValidStamp)"]:::existing
    worker["syncworker<br/>Worker, Handler, TLS"]:::new
    sqlitedb["sqlitedb<br/>Open, Migrate, InTx"]:::new
    store["store/sqlite"]:::changed
    core["core"]:::existing
  end
  subgraph hosts["hosts"]
    cmd["cmd/dayplan-sync"]:::new
    app["main.go (hub, feature 7)"]:::existing
  end
  driver[("modernc.org/sqlite")]:::existing
  cmd --> worker
  app -.->|feature 7| worker
  worker --> syncproto
  worker --> domain
  worker --> sqlitedb
  store --> sqlitedb
  store --> core
  store --> driver
  sqlitedb --> driver
  core --> domain
```

The worker's Go API, its storage, and the clock seam it shares structurally with `testutil`.
```mermaid
classDiagram
  class Worker {
    +Open(ctx, dir, opts) (*Worker, error)
    +Close() error
    +Handler() (string, http.Handler)
    +TLSConfig() *tls.Config
    +Fingerprint() string
    +Push(ctx, []Record) (uint64, error)
    +Pull(ctx, afterSeq uint64, limit int) (Page, error)
    +CreatePairingCode(ctx) (string, time.Time, error)
    +Pair(ctx, code, name string) (Device, string, error)
    +RegisterDevice(ctx, name string) (Device, string, error)
    +SetupCode(ctx) (string, error)
    +Devices(ctx) ([]Device, error)
    +Revoke(ctx, id string) error
  }
  class Clock {
    <<interface>>
    +Now() time.Time
  }
  class heads {
    -watchers map~chan uint64~struct
    +watch(ctx) chan uint64
    +publish(head uint64)
  }
  class server {
    <<syncv1connect.SyncServiceHandler>>
    Push / Pull / Watch / CreatePairingCode / Pair
  }
  class requireToken {
    <<http.Handler wrapper>>
    Bearer check before the body is read
  }
  requireToken --> server
  class sqlitedb {
    +Open(ctx, path) (*sql.DB, error)
    +Migrate(ctx, db, fsys, steps) error
    +MigrateTo(ctx, db, fsys, steps, upTo) error
    +InTx(ctx, db, fn) error
  }
  class systemClock
  class testutil_Settable
  systemClock ..|> Clock
  testutil_Settable ..|> Clock
  Worker --> Clock
  Worker --> heads
  Worker --> sqlitedb
  server --> Worker
```

Push, Pull and Watch on the happy path, with the stale-write and auth failure branches.
```mermaid
sequenceDiagram
  participant D as Device (syncv1connect client)
  participant I as requireToken (http wrapper)
  participant S as server (handler.go)
  participant W as Worker
  participant DB as sync.db
  participant H as heads
  D->>I: Push(records), Authorization: Bearer token
  I->>W: authenticate(token), before reading the body
  W->>DB: SELECT id FROM devices WHERE token_hash = sha256(token)
  alt unknown or revoked
    I-->>D: UNAUTHENTICATED
  else valid
    I->>S: Push (then the validate interceptor runs)
    S->>S: proto.Size(req) ≤ MaxPushBytes, else INVALID_ARGUMENT
    S->>W: Push(ctx, []Record)
    W->>W: validate every record (ErrInvalid)
    W->>DB: BEGIN, per record: compare stamp with the stored register
    alt newer or absent
      W->>DB: DELETE old row, INSERT (AUTOINCREMENT seq)
    else equal or older
      W->>W: skip
    end
    W->>DB: COMMIT
    W->>H: publish(head) if it grew
    S-->>D: PushResponse{head_seq}
  end
  par another device watching
    H-->>S: head (buffer-1, latest value)
    S-->>D: WatchResponse{head_seq}
  end
  D->>S: Pull(after_seq, page_size)
  S->>W: Pull
  W->>DB: SELECT … WHERE seq > ? ORDER BY seq LIMIT n+1
  S-->>D: PullResponse{records, next_seq, more}
```

Pairing a second device, and the code failure path.
```mermaid
sequenceDiagram
  participant A as Paired device
  participant N as New device
  participant S as server
  participant W as Worker
  participant DB as sync.db
  A->>S: CreatePairingCode (token)
  S->>W: CreatePairingCode
  W->>DB: delete expired codes, keep newest 4 pair codes, INSERT hash(code), expires = now+10m
  S-->>A: code, expires_at
  N->>S: Pair(code, device_name) (no token)
  S->>W: Pair
  W->>W: validate name (ErrInvalid, code kept)
  W->>DB: BEGIN, SELECT code by hash
  alt pair code valid, or setup code while no device
    W->>DB: DELETE code, INSERT device (id, name, sha256(token), paired_at), COMMIT
    S-->>N: device_id, device_token
  else unknown, expired, used, evicted, or setup code after registration
    W->>DB: ROLLBACK
    S-->>N: PERMISSION_DENIED "pairing code is not valid"
  end
```

Worker data model (one SQLite file, `sync.db`, schema version 1; cert and key are files beside it).
```mermaid
erDiagram
  records {
    INTEGER seq PK "AUTOINCREMENT, never reused"
    TEXT entity
    TEXT entity_id
    TEXT grp
    INTEGER wall
    INTEGER counter
    TEXT replica
    INTEGER schema_version
    INTEGER key_id
    BLOB value
  }
  devices {
    TEXT id PK "UUID"
    TEXT name
    BLOB token_hash UK "sha256"
    INTEGER paired_at "unix ms"
  }
  codes {
    BLOB hash PK "sha256"
    TEXT kind "pair | setup"
    INTEGER created_at "unix ms"
    INTEGER expires_at "unix ms, NULL for setup"
  }
```

Watch stream lifecycle.
```mermaid
stateDiagram-v2
  [*] --> Open: Watch(), token valid
  Open --> Live: send opening WatchResponse{head_seq}
  Live --> Live: head grew → send head_seq (coalesced)
  Live --> Live: heartbeat tick, token still valid → send {head_seq, heartbeat: true}
  Live --> Revoked: heartbeat tick, token no longer valid
  Revoked --> [*]: end UNAUTHENTICATED
  Live --> [*]: client cancels / worker closes
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `api/dayplan/sync/v1/sync.proto` | Contract | new | `SyncService`, messages, protovalidate rules, HTTP bindings for OpenAPI |
| `api/buf.gen.yaml` | Contract | changed | scope TS and the planner OpenAPI to `dayplan.v1`; a second OpenAPI entry writes `dayplan.sync.v1.openapi.yaml` |
| `internal/sqlitedb` | infrastructure leaf | **new (extract)** | `Open` (pragmas, `_txlock=immediate`, `MaxOpenConns(1)`, file created `0600`), `Migrate`/`MigrateTo` (embedded `NNNN_*.sql` against `user_version`, optional Go step per version, optional upper bound), `InTx` |
| `internal/store/sqlite` | Store | changed | uses `sqlitedb.Open/Migrate/InTx`; `seeds` become `sqlitedb.Step` closures over the clock; `openAtVersion` (`store_test.go:454-490`) calls `sqlitedb.MigrateTo` instead of its own loop. Intended changes: a new planner database file is created `0600`, and write transactions begin IMMEDIATE (one writer anyway, so no visible effect) |
| `internal/syncworker/worker.go` | syncworker | new | `Worker`, `Open`, options (`WithClock`, `WithLogger`, `WithHeartbeat`), `Clock`, sentinels, `Close` |
| `internal/syncworker/records.go` | syncworker | new | `Record`, `Page`, limits, `validRecord`, `Push`, `Pull`, `Head` |
| `internal/syncworker/devices.go` | syncworker | new | `Device`, tokens and codes (generate, hash), `CreatePairingCode`, `Pair`, `RegisterDevice`, `SetupCode`, `Registered`, `Authenticate`, `Devices`, `Revoke` |
| `internal/syncworker/heads.go` | syncworker | new | latest-value head-seq fan-out (copy of the `notifyPending` pattern) |
| `internal/syncworker/tls.go` | syncworker | new | generate/load `cert.pem` + `key.pem` (ECDSA P-256, 10 y), `Fingerprint`, `TLSConfig` |
| `internal/syncworker/handler.go` | syncworker | new | `server` (generated handler impl), `requireToken` (HTTP wrapper: Bearer check before the body is read; Pair body capped at 4 KiB), proto ↔ `Record` mapping, `toConnectError` |
| `internal/syncworker/migrations/0001_init.sql` | syncworker | new | schema version 1 |
| `cmd/dayplan-sync/main.go` | host (composition) | new | flags, XDG default, subcommands, serving over TLS, slog to stderr, setup code to stdout |
| `.golangci.yml` | tooling | changed | new `syncworker` rule with `files: ["**/internal/syncworker/**", "**/cmd/dayplan-sync/**"]` denying `internal/core`, `internal/store`, `internal/adapter`, `api/gen/dayplan/v1` (planner API), Wails and `modernc.org/sqlite`; new `sqlitedb` rule (denies all of `github.com/nacx/dayplan`); `core` and `adapters` also deny `internal/sqlitedb` and `internal/syncworker`; the two "only internal/store/sqlite imports the driver" descriptions (`:63`, `:83`) become "only internal/sqlitedb and internal/store/sqlite" |
| `Makefile` | tooling | changed | `test-unit` adds `./cmd/...`; new `build-sync` target |
| `test/acceptance/harness/sync.go` | test support | new | `SyncStack` (worker on `t.TempDir()` over httptest TLS with the worker's cert), pinned client, `Restart`, `SyncClient(token)`, `Bearer` |
| `test/acceptance/sync-service/` | tests | new | README, `doc.go`, one test per AC; `TestMain` builds `cmd/dayplan-sync` once into a temp dir for the CLI ACs (run as a subprocess) |
| `docs/adr/0034-sync-worker.md`, `docs/architecture.md`, ADR 0011 status line | docs | new/changed | see Proposed ADRs |

## Interfaces & contracts

```go
// Package syncworker is the sync relay (docs/adr/0030-sync-transport-and-pairing.md,
// docs/adr/0034-sync-worker.md): it stores change records and hands them out, and never merges,
// validates or interprets their values.
package syncworker

// Limits (spec: Records, Push, Pull).
const (
    MaxPushRecords   = 1000
    MaxPushBytes     = 4 << 20  // the Push request's encoded size
    MaxReadBytes     = 8 << 20  // transport cap: larger requests fail RESOURCE_EXHAUSTED
    MaxValueBytes    = 64 << 10
    MaxNameBytes     = 256      // entity, ID, group, replica
    MaxDeviceNameLen = 64       // code points
    DefaultPullLimit = 500
    MaxPullLimit     = 1000
    MaxPairingCodes  = 5
    PairingCodeTTL   = 10 * time.Minute
    DefaultHeartbeat = 30 * time.Second
)

var (
    ErrInvalid         = errors.New("invalid")          // INVALID_ARGUMENT
    ErrUnauthenticated = errors.New("unauthenticated")  // UNAUTHENTICATED
    ErrPairingRefused  = errors.New("pairing code is not valid") // PERMISSION_DENIED, one message
    ErrNotFound        = errors.New("not found")        // Revoke of an unknown device
    ErrRegistered      = errors.New("a device is already registered") // SetupCode
)

// Clock is the worker's time source. The default is the unexported systemClock (time.Now);
// testutil.Settable satisfies it in tests. The worker never imports core.
type Clock interface{ Now() time.Time }

type Option func(*options)
func WithClock(c Clock) Option
func WithLogger(l *slog.Logger) Option          // default: discard
func WithHeartbeat(d time.Duration) Option      // default DefaultHeartbeat; tests use ms

// Open opens (creating it 0700 when missing) the worker's data directory dir: sync.db (0600),
// cert.pem and key.pem (0600, generated when missing).
func Open(ctx context.Context, dir string, opts ...Option) (*Worker, error)
func (w *Worker) Close() error

// Handler returns the SyncService handler and its mount path. The Connect handler (with the
// validate interceptor and connect.WithReadMaxBytes(MaxReadBytes)) is wrapped by requireToken,
// which checks the Bearer token from the request header before the body is read and answers
// UNAUTHENTICATED in the Connect error format; Pair is the only procedure it lets through
// without a token, with its body capped at 4 KiB (http.MaxBytesReader).
func (w *Worker) Handler() (string, http.Handler)
// TLSConfig serves the worker's certificate (TLS 1.2+, h2 and http/1.1).
func (w *Worker) TLSConfig() *tls.Config
// Fingerprint is the lowercase hex SHA-256 of the certificate's DER bytes.
func (w *Worker) Fingerprint() string

// Record is one register write as relayed; fields map 1:1 to core.GroupWrite plus KeyID.
type Record struct {
    Seq     uint64        // assigned on store; ignored by Push
    Entity  domain.Entity
    ID      string
    Group   domain.Group
    Stamp   domain.Stamp
    Version int           // schema version, ≥ 1
    KeyID   uint32        // 0 = plaintext value
    Value   []byte        // opaque
}
type Page struct {
    Records []Record
    Next    uint64 // seq of the last record, or the requested afterSeq when none
    More    bool
}

// Push stores records in one transaction (all or nothing): each replaces its register's record
// only when its stamp is newer (domain.Stamp.Compare), taking a fresh seq; others are skipped.
// It returns the head seq after the push. Errors: ErrInvalid.
func (w *Worker) Push(ctx context.Context, rs []Record) (uint64, error)
// Pull returns records with seq > afterSeq in seq order; limit 0 → DefaultPullLimit, clamped
// to MaxPullLimit, negative → ErrInvalid.
func (w *Worker) Pull(ctx context.Context, afterSeq uint64, limit int) (Page, error)
func (w *Worker) head(ctx context.Context) (uint64, error) // Watch only

type Device struct {
    ID       string    // UUID
    Name     string
    PairedAt time.Time
}
// CreatePairingCode returns a fresh code (128 random bits, base32 without padding, 26
// characters) and its expiry; it deletes expired codes and the oldest beyond MaxPairingCodes.
func (w *Worker) CreatePairingCode(ctx context.Context) (string, time.Time, error)
// Pair consumes a pairing code, or the setup code while no device is registered, and registers
// a device. The code is normalised first (uppercased; spaces and hyphens removed), so a setup
// code typed in groups still pairs. The name must be 1-64 code points, not blank after
// trimming, with no control characters (unicode.IsControl). Errors: ErrInvalid (name; the code
// is kept), ErrPairingRefused.
func (w *Worker) Pair(ctx context.Context, code, name string) (Device, string, error)
// RegisterDevice registers a device with no code (hub mode); same name rule as Pair.
func (w *Worker) RegisterDevice(ctx context.Context, name string) (Device, string, error)
// SetupCode replaces the setup code while no device is registered. Errors: ErrRegistered
// (the binary's start uses it as "registered: print nothing").
func (w *Worker) SetupCode(ctx context.Context) (string, error)
// authenticate returns the device ID of a token (requireToken and the Watch heartbeat).
// Errors: ErrUnauthenticated.
func (w *Worker) authenticate(ctx context.Context, token string) (string, error)
func (w *Worker) Devices(ctx context.Context) ([]Device, error) // by PairedAt, then ID
func (w *Worker) Revoke(ctx context.Context, id string) error   // ErrNotFound
```

Tokens are 32 random bytes, encoded base64url without padding (43 characters). Codes are printed
by the binary in groups of four separated by hyphens; `Pair` normalises before hashing. Both tokens and codes
are stored as `sha256(token or code string)`. Neither needs a salt: both are high-entropy random
values. Lookups are by hash equality in SQL, so no timing comparison of secrets happens in Go.

```go
package sqlitedb // internal/sqlitedb: stdlib and the driver only

// Open opens path with WAL, synchronous=NORMAL, foreign_keys, busy_timeout=5000,
// _txlock=immediate (every transaction takes the write lock at BEGIN, so a read-then-write
// transaction waits on busy_timeout instead of failing SQLITE_BUSY_SNAPSHOT when another
// process committed in between) and one connection; it creates the file 0600 first when missing
// (SQLite's -wal/-shm inherit its mode).
func Open(ctx context.Context, path string) (*sql.DB, error)
// Step runs inside a migration's transaction after its SQL.
type Step func(ctx context.Context, tx *sql.Tx) error
// Migrate applies every NNNN_*.sql at the root of fsys (callers pass fs.Sub of their embed)
// above PRAGMA user_version, each in its own transaction with its step, then sets user_version.
func Migrate(ctx context.Context, db *sql.DB, fsys fs.FS, steps map[int]Step) error
// MigrateTo is Migrate stopping after version upTo (tests that build an older schema).
func MigrateTo(ctx context.Context, db *sql.DB, fsys fs.FS, steps map[int]Step, upTo int) error
func InTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error
```

`cmd/dayplan-sync`:
```go
// run is main without the process: args excludes the program name; env is os.Getenv.
func run(ctx context.Context, args []string, env func(string) string, stdout, stderr io.Writer) error
// dataDir: --data, else $XDG_DATA_HOME/dayplan-sync, else $HOME/.local/share/dayplan-sync.
func dataDir(flag string, env func(string) string) (string, error)
```

Subcommands:
- `dayplan-sync [--listen :7443] [--data DIR] [--debug]` serves. `--help` prints the flags with
  their defaults (stdlib `flag`).
  - It logs `"sync worker started" addr=… data=… fingerprint=…`, where `addr` is the bound
    listener address (so `--listen 127.0.0.1:0` reports the real port).
  - While unregistered, it calls `SetupCode` and writes `setup code: <code>` to **stdout**. Logs go to
    stderr.
  - It shuts down gracefully on SIGINT/SIGTERM.
- `dayplan-sync devices [--data DIR]` prints a tab-separated `ID NAME PAIRED`, one device per line.
- `dayplan-sync revoke [--data DIR] <id>` revokes a device. An unknown ID is an error with exit 1.
- `dayplan-sync setup-code [--data DIR]` prints a new setup code. It exits 1 with
  `ErrRegistered` once a device is registered.
- `dayplan-sync fingerprint [--data DIR]` prints the fingerprint.

## API design

```proto
// (Apache header)
syntax = "proto3";

package dayplan.sync.v1;

import "buf/validate/validate.proto";
import "google/api/annotations.proto";
import "google/protobuf/timestamp.proto";

// SyncService relays change records between a user's devices. The worker that serves it stores
// records and hands them out; it never reads or merges their values.
//
// Conventions:
// - Every RPC except Pair requires a device token in the `Authorization: Bearer <token>` header;
//   a missing, unknown or revoked token fails with UNAUTHENTICATED.
// - A register is (entity, entity_id, group). The worker keeps only the newest record of each
//   register (by stamp), so pulling from seq 0 returns current state, not history.
// - Seqs increase with every stored record and are never reused; a device keeps its own cursor.
// - A record's routing fields are frozen: anything new about a record travels inside its value,
//   versioned by schema_version, or in a new API version. A worker drops fields it doesn't know.
service SyncService {
  // Push stores records. Each record replaces the stored record of its register only when its
  // stamp is newer; a record whose stamp is equal or older is acknowledged and skipped. The whole
  // request is stored atomically.
  // Pushing the same records again is safe: duplicates are skipped.
  // Errors: UNAUTHENTICATED; INVALID_ARGUMENT for an invalid record, no records, more than 1000
  // records or a request over 4 MiB (nothing is stored); RESOURCE_EXHAUSTED for a request over
  // 8 MiB.
  rpc Push(PushRequest) returns (PushResponse) {
    option idempotency_level = IDEMPOTENT;
    option (google.api.http) = {
      post: "/sync/v1/records:push"
      body: "*"
    };
  }

  // Pull returns the stored records above a cursor in seq order. A record replaced by a newer one
  // is no longer returned.
  // Errors: UNAUTHENTICATED; INVALID_ARGUMENT for a negative page_size.
  rpc Pull(PullRequest) returns (PullResponse) {
    option idempotency_level = NO_SIDE_EFFECTS;
    option (google.api.http) = {get: "/sync/v1/records"};
  }

  // Watch streams the head seq: an opening message with the current head (always, so the
  // client knows the stream is live and pulls if the head is above its cursor), then the new head
  // whenever records are stored (bursts may be coalesced into one message), and a heartbeat
  // every 30 seconds. Messages carry no records: the client pulls from its cursor when the head
  // is above it. The stream ends with UNAUTHENTICATED within 30 seconds of the device being
  // revoked; the client resubscribes after any other end.
  // Errors: UNAUTHENTICATED.
  rpc Watch(WatchRequest) returns (stream WatchResponse);

  // CreatePairingCode creates a one-time code a new device uses with Pair. It is valid for 10
  // minutes; at most 5 codes are outstanding, and creating another invalidates the oldest.
  // Errors: UNAUTHENTICATED.
  rpc CreatePairingCode(CreatePairingCodeRequest) returns (CreatePairingCodeResponse) {
    option (google.api.http) = {
      post: "/sync/v1/pairingCodes"
      body: "*"
    };
  }

  // Pair registers a new device with a pairing code (or a standalone worker's setup code) and
  // returns its device token. It needs no token.
  // Errors: INVALID_ARGUMENT for a malformed code or device name (the code is kept);
  // PERMISSION_DENIED for an unknown, expired, used or invalidated code, with the same message
  // in every case.
  rpc Pair(PairRequest) returns (PairResponse) {
    option (google.api.http) = {
      post: "/sync/v1/devices:pair"
      body: "*"
    };
  }
}

// Stamp orders writes to a register: wall time, then counter, then replica.
message Stamp {
  // Wall time of the write in Unix milliseconds, 1 up to the end of 9999-12-31.
  int64 wall_ms = 1 [(buf.validate.field).int64 = {gte: 1, lte: 253402300799999}];
  // Logical counter for writes in the same millisecond; any value.
  uint32 counter = 2;
  // ID of the replica that wrote the record, 1 to 256 bytes.
  string replica = 3 [(buf.validate.field).string = {min_len: 1, max_bytes: 256}];
}

// Record is one register write.
message Record {
  // Kind of entity, such as "task" or "link", 1 to 256 bytes; unknown kinds are relayed.
  string entity = 1 [(buf.validate.field).string = {min_len: 1, max_bytes: 256}];
  // ID of the entity within its kind, 1 to 256 bytes.
  string entity_id = 2 [(buf.validate.field).string = {min_len: 1, max_bytes: 256}];
  // Field group of the entity the value holds, 1 to 256 bytes; unknown groups are relayed.
  string group = 3 [(buf.validate.field).string = {min_len: 1, max_bytes: 256}];
  // Stamp of the write.
  Stamp stamp = 4 [(buf.validate.field).required = true];
  // Schema version of the value, 1 or more.
  int32 schema_version = 5 [(buf.validate.field).int32.gte = 1];
  // ID of the key the value is sealed with; 0 means the value is not encrypted.
  uint32 key_id = 6;
  // Value of the group, opaque to the worker: any bytes, up to 64 KiB.
  bytes value = 7 [
    debug_redact = true,
    (buf.validate.field).bytes.max_len = 65536
  ];
  // Seq the worker stored the record under. Set in pulled records; ignored on push.
  uint64 seq = 8;
}

// PushRequest carries records to store.
message PushRequest {
  // Records to store, applied in order.
  repeated Record records = 1 [(buf.validate.field).repeated = {min_items: 1, max_items: 1000}];
}

// PushResponse acknowledges a push.
message PushResponse {
  // Highest seq stored on the worker after the push.
  uint64 head_seq = 1;
}

// PullRequest asks for the records above a cursor.
message PullRequest {
  // Cursor: records with a seq above it are returned. 0 pulls everything.
  uint64 after_seq = 1;
  // Maximum records to return: 0 means 500, larger than 1000 means 1000.
  int32 page_size = 2 [(buf.validate.field).int32.gte = 0];
}

// PullResponse is one page of records.
message PullResponse {
  // Records in increasing seq order.
  repeated Record records = 1;
  // Cursor for the next pull: the seq of the last record, or after_seq when there is none.
  uint64 next_seq = 2;
  // Whether records above next_seq exist.
  bool more = 3;
}

// WatchRequest opens a head-seq stream.
message WatchRequest {}

// WatchResponse reports the head seq.
message WatchResponse {
  // Highest seq stored on the worker.
  uint64 head_seq = 1;
  // Whether this message is a periodic heartbeat rather than news of stored records.
  bool heartbeat = 2;
}

// CreatePairingCodeRequest asks for a new pairing code.
message CreatePairingCodeRequest {}

// CreatePairingCodeResponse holds a new pairing code.
message CreatePairingCodeResponse {
  // One-time pairing code for Pair: 26 base32 characters.
  string code = 1 [debug_redact = true];
  // Time after which the code no longer pairs.
  google.protobuf.Timestamp expires_at = 2;
}

// PairRequest registers a new device.
message PairRequest {
  // Pairing code or setup code: 26 base32 characters, case-insensitive; spaces and hyphens are
  // ignored.
  string code = 1 [
    debug_redact = true,
    (buf.validate.field).string = {
      min_len: 1
      max_len: 64
    }
  ];
  // Name of the device shown when listing devices: 1 to 64 characters, no control characters.
  string device_name = 2 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
    pattern: "^[^\\p{Cc}]+$"
  }];
}

// PairResponse holds the new device's credentials.
message PairResponse {
  // ID of the new device (a UUID), used to revoke it.
  string device_id = 1;
  // Device token for the Authorization header; it is returned only once.
  string device_token = 2 [debug_redact = true];
}
```

| RPC | HTTP (OpenAPI only; served over Connect) | Errors | Auth |
|---|---|---|---|
| Push | `POST /sync/v1/records:push` | INVALID_ARGUMENT, RESOURCE_EXHAUSTED (> 8 MiB), UNAUTHENTICATED | token |
| Pull | `GET /sync/v1/records` | INVALID_ARGUMENT (page_size < 0), UNAUTHENTICATED | token |
| Watch | — (stream) | UNAUTHENTICATED | token |
| CreatePairingCode | `POST /sync/v1/pairingCodes` | UNAUTHENTICATED | token |
| Pair | `POST /sync/v1/devices:pair` | INVALID_ARGUMENT, PERMISSION_DENIED | none (body ≤ 4 KiB) |

Notes:
- **Auth before decoding.** `requireToken` wraps the Connect handler as an `http.Handler`, so an
  unauthenticated caller gets UNAUTHENTICATED before any body is read or validated (never
  validation details) and can't make the worker decode 8 MiB. Only the Pair path passes without a
  token, with `http.MaxBytesReader` at 4 KiB.
- **REST prefix.** Each service owns a path prefix: `/v1` is the planner, `/sync/v1` the sync
  service (its own OpenAPI file). Recorded in ADR 0034.
- **Frozen routing fields.** A worker maps records to fixed columns and drops unknown proto
  fields, so new per-record data goes inside `value` (versioned by `schema_version`) or into a new
  API version. Stated in the service doc and ADR 0034.
- **Secrets are `debug_redact`.** `value`, both `code` fields and `device_token`, so `%v` or
  `slog.Any` of a message never prints them.
- **Watch request is empty.** The stream always opens with the current head, as every server
  stream here sends an opening message, so the client's cursor is not needed by the server.
- **Cursor, not page token.** This is a deliberate exception to ADR 0011's opaque `page_token`.
  `after_seq`/`next_seq` is the device's durable sync position (ADR 0030). The device stores it
  across runs and compares it with `Watch`'s `head_seq`, so it must be a number. The size field
  keeps the convention's name and semantics: `page_size`, where 0 means default and larger values
  are clamped. ADR 0034 records the exception.
- **`seq` on `Record`.** One message serves both directions, so a pulled record pushes back
  unchanged. Push ignores `seq`, and its doc says so. No separate pulled-record type is needed.
- **Validation in two layers.** protovalidate checks sizes, the stamp range, the item count and
  the device name pattern (verified with `buf lint` on buf 1.75 by the API critique). The
  worker's `validRecord` repeats every check, so a hub calling `Push` directly is covered. Its
  stamp check is `domain.ValidStamp` plus the replica length. `253402300799999` equals
  `domain.MaxStampWall`, and a unit test pins that equality. There are no CEL rules.
- **Request size.** The handler gets `connect.WithReadMaxBytes(MaxReadBytes)` (8 MiB) as a memory
  guard, and checks `proto.Size(req.Msg) > MaxPushBytes` (4 MiB), which returns INVALID_ARGUMENT.
  Beyond 8 MiB, Connect itself answers RESOURCE_EXHAUSTED before the handler runs. This refines
  the spec (see Risks).
- **Compatibility.** These are new files only, so `buf breaking` against `mobile` stays clean.
- **Codegen** (`api/buf.gen.yaml`, verified by the API critique on buf 1.75: the planner OpenAPI
  stays byte-identical):
  - The `protoc-gen-es` entry and the existing OpenAPI entry get `types: [dayplan.v1]`, so the UI
    gets no sync TS (no device uses TS: Android runs the Go core).
  - A second `protoc-gen-connect-openapi` entry with `types: [dayplan.sync.v1]` writes
    `path=dayplan.sync.v1.openapi.yaml` into `gen/openapi`.
  - Go output for both packages is unchanged in shape: `gen/dayplan/sync/v1` and `syncv1connect`.

## Data model & migrations

`internal/syncworker/migrations/0001_init.sql` (STRICT tables, license header):
```sql
CREATE TABLE records (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  entity TEXT NOT NULL, entity_id TEXT NOT NULL, grp TEXT NOT NULL,
  wall INTEGER NOT NULL, counter INTEGER NOT NULL, replica TEXT NOT NULL,
  schema_version INTEGER NOT NULL, key_id INTEGER NOT NULL, value BLOB NOT NULL,
  UNIQUE (entity, entity_id, grp)
) STRICT;
CREATE TABLE devices (
  id TEXT PRIMARY KEY, name TEXT NOT NULL,
  token_hash BLOB NOT NULL UNIQUE, paired_at INTEGER NOT NULL
) STRICT;
CREATE TABLE codes (
  hash BLOB PRIMARY KEY, kind TEXT NOT NULL CHECK (kind IN ('pair','setup')),
  created_at INTEGER NOT NULL, expires_at INTEGER
) STRICT;
```

Behaviour:
- **Seq never reused.** `AUTOINCREMENT` keeps `sqlite_sequence`, so a register's replacement is a
  `DELETE` followed by an `INSERT`, and it takes a seq above every seq ever assigned, across
  restarts (AC-3, AC-27).
- **No visible seq gaps (AC-9).** `sqlitedb.Open` allows a single connection, and `Push` runs one
  transaction under `Worker.mu`. Seqs therefore commit in order, and a reader never sees seq N+1
  before N.
  - Other processes (CLI subcommands) write only `devices` and `codes`, never `records`.
  - `busy_timeout` covers their brief locks.
- **Duplicates inside one Push.** Records are applied in request order within the one transaction,
  so a later record of the same register competes with the one just written (AC-13).
- **`key_id`** is stored as INTEGER (uint32 → int64, no narrowing). `wall` is int64 and `counter`
  is uint32 → int64. Reads range-check before converting back, per the Go conventions.
- **The planner's database is untouched.** The store's migrations only move to `sqlitedb.Migrate`
  with the same files and versions.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Open SQLite with pragmas, migrate against `user_version`, tx helper | **Extract** | `internal/sqlitedb` (`Open`, `Migrate`, `InTx`) from `internal/store/sqlite/store.go:62-138,404` | The worker would be the second copy. The store migrates onto it in its own slice; `isConflict` stays in the store. |
| Stamp order and validity | Reuse | `domain.Stamp.Compare`, `domain.ValidStamp`, `domain.MaxStampWall` (`internal/domain/sync.go:33,56`) | Domain is stdlib-only, and this is the replicas' own order. |
| Entity/group types | Reuse | `domain.Entity`, `domain.Group` | `Record` maps 1:1 to `core.GroupWrite`. |
| Head-seq fan-out | New (copied pattern) | `syncworker/heads.go`, after `notifyPending` (`internal/core/pending.go:47-103`) | That code is private to core, and the worker can't import core. A shared `broadcast` package waits for a real second user. |
| Error → Connect code | New (copied pattern) | `syncworker.toConnectError`, after `connectapi/server.go:576` | Different sentinels. Sharing would couple the planner adapter to the relay. |
| Validate interceptor | Reuse | `connectrpc.com/validate.NewInterceptor()` | Same as `connectapi.NewHandler`. |
| Clock | New (structural twin) | `syncworker.Clock` | It has the same shape as `core.Clock` and avoids the core import. `testutil.Settable` and `core.SystemClock` satisfy it. |
| Tokens, codes, hashing, TLS cert, fingerprint | New | `syncworker/devices.go`, `tls.go` | Nothing exists (no `crypto/rand`, `sha256`, `x509` in non-test code). |
| Device IDs | Reuse | `github.com/google/uuid` (`uuid.NewString`) | Already a module dependency. |
| Binary skeleton | Reuse pattern | `test/e2e/server/main.go` (`run`, `flag`, `signal.NotifyContext`, `ReadHeaderTimeout`, `Shutdown`) | It is the closest binary. |
| Acceptance stack over TLS | Extend | `test/acceptance/harness`: new `sync.go` (`SyncStack`, `NewSyncStack`, `Restart`, `Client(token)`, `PinnedHTTPClient(fp)`), after `Stack.open` (`harness.go:106-140`) | A generic sync helper belongs in the harness; the feature folder keeps only AC-specific helpers (`record(...)`, `stamp(...)`). `harness.WantCode` is reused for codes. |
| Pinned-certificate HTTP client | New, harness only | `harness.PinnedHTTPClient` | Feature 6 decides whether a production copy moves into a client package. |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Worker is a relay, never imports core (ADR 0030) | The `syncworker` depguard rule denies `internal/core`, `internal/store`, `internal/adapter`, the planner API, Wails and the driver. AC-31 test with `go list -deps`. |
| Plain types at every boundary | The hub calls the `Worker` API with `Record`, `Device` and `Page`. Proto types live only in `handler.go`. |
| Only the store imports the driver | Amended: `internal/sqlitedb` (a stdlib+driver leaf with its own depguard rule) and `internal/store/sqlite`. ADR 0034 records it and `docs/architecture.md:30` is updated; adapters and core also deny `sqlitedb`. |
| Generated API code imported only by connectapi, main, tests | Extended to `internal/syncworker` (sync API only) and `cmd/dayplan-sync` (none: it calls `Handler()`). Recorded in ADR 0034 and `docs/architecture.md`. |
| Configuration read only in main | `cmd/dayplan-sync`'s `run` takes `env`. The worker takes options. |
| Logging: injected `*slog.Logger`, discard by default, lowercase phrases, `error` key | `WithLogger`. Tokens, codes and values are never attributes (AC-30). |
| Intervals are options so tests run fast | `WithHeartbeat`, like `WithDayCheck`. |
| Every server stream sends an opening message | Watch always opens with the current head, which also satisfies AC-14's "at once". |
| Docs on every proto element; ADR numbers kept out of proto comments | Done above. |
| Counts are `int32`, identifiers `uint64` | `page_size`/`schema_version` int32; seqs uint64; `key_id` uint32 (an identifier sized to the record format). |
| Generated code committed; `make check` clean | `make gen` regenerates `api/gen/dayplan/sync/v1`, `syncv1connect` and `gen/openapi/dayplan.sync.v1.openapi.yaml`. |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| 1–4, 7, 8, 10, 13 | handler → `Worker.Push/Pull`, `records` | acceptance |
| 5 | Push/Pull compaction | acceptance (several replicas' stamps, shuffled order) |
| 6 | Pull limits | acceptance; unit test for the clamp |
| 9 | `Worker.mu`, single connection | acceptance, `-race`, concurrent pushers plus a pulling cursor |
| 11, 12 | protovalidate + `validRecord` + `proto.Size` check | acceptance (per case); unit `validRecord` table incl. `MaxStampWall` equality |
| 14, 15 | `heads`, Watch loop | acceptance with `WithHeartbeat(20ms)`; marker-style (next delivery), no sleeps for negatives |
| 16 | `requireToken` (unary + streaming) | acceptance, including an invalid Push body with no token → UNAUTHENTICATED |
| 17–20 | `devices.go`, settable clock for expiry | acceptance (AC-20 adds control-character and blank names; AC-24 pairs a hyphen-grouped lowercase code) |
| 21 | hashes | acceptance: scan every file in the data dir for the raw, base32 and base64 forms of the token and code |
| 22 | `Revoke`, Watch heartbeat re-check | acceptance: Go API revoke, and `dayplan-sync revoke` subprocess against a running worker's data dir |
| 23 | `RegisterDevice` | acceptance |
| 24, 25, 28, 29 | `cmd/dayplan-sync` | acceptance: the binary built in `TestMain`, run as a subprocess with `--listen 127.0.0.1:0` (bound address read from the start log line), temp `--data`, or no `--data` with `HOME`/`XDG_DATA_HOME` pointed at temp dirs (AC-28); `--help` shows the `:7443` default (binding the real port in CI would collide). Unit `main_test.go` covers `dataDir` and flag parsing only |
| 26 | `tls.go` | acceptance (pinned client; restart keeps fingerprint; the subprocess's printed and `fingerprint` values match; plain HTTP gets no Connect response) |
| 27 | storage | acceptance `SyncStack.Restart` |
| 30 | logging | acceptance: a buffer logger on `SyncStack`, and the subprocess's stdout/stderr |
| concurrency | `_txlock=immediate` | `sqlitedb` unit test: a second `*sql.DB` writing in a loop against concurrent read-then-write transactions, no errors; worker test: CLI-style revoke/setup-code from a second process handle during Push and Pair |
| 31 | `.golangci.yml` rule | acceptance test running `go list -deps` on `./internal/syncworker` and `./cmd/dayplan-sync`, asserting no `internal/core` or `internal/store`; the depguard rule is the lint-time guard |

The acceptance README lists every AC; all are tested in `test/acceptance/sync-service` (ADR 0010).

## Security considerations
- **Transport.**
  - TLS only, with a minimum of TLS 1.2. The certificate is ECDSA P-256 and self-signed, with
    `CN=dayplan-sync` and SANs `localhost`/`127.0.0.1`.
  - Clients pin the SHA-256 of the DER certificate, so hostname verification is irrelevant.
  - The key file is `0600`.
- **Authentication.**
  - Every RPC except `Pair` goes through `requireToken`, an `http.Handler` wrapper that runs before
    the body is read, for unary calls and streams alike. It lets through only the exact path
    `syncv1connect.SyncServicePairProcedure`, with a 4 KiB body cap.
  - The token is looked up by `sha256` in SQL.
  - Tokens are never logged, and neither are request headers. Secret proto fields are
    `debug_redact`.
  - Device names reject control characters (both layers), so `dayplan-sync devices` output and
    logs can't be forged by a name.
- **Pairing.**
  - Codes have 128 bits of entropy and tokens 256 bits.
  - Codes are single use: the delete happens in the same transaction as the device insert.
  - Codes expire after 10 minutes, checked with the injected clock, and at most 5 are outstanding.
  - Every refusal returns the same `ErrPairingRefused`. No rate limiting is needed at this entropy.
  - The setup code is accepted only while `devices` is empty, checked inside the transaction.
  - Write transactions begin IMMEDIATE, so a CLI write in another process makes a Push or Pair
    wait (busy_timeout), never fail.
- **Data at rest.**
  - The directory is `0700` and its files `0600` (`sqlitedb.Open` pre-creates the file;
    `tls.go` writes with `0600`).
  - Values are opaque, and the worker never logs or parses them.
- **Resource limits.**
  - Push: 1000 records, a 4 MiB checked size and an 8 MiB read cap.
  - Values are limited to 64 KiB and Pull to 1000 records.
  - The binary's `http.Server` sets `ReadHeaderTimeout` (10 s) and `IdleTimeout`, with no write
    timeout because Watch streams.
- **Revocation.** It takes effect on the next call. An open Watch re-checks at each heartbeat, so a
  revoke issued from another process (the CLI) is seen within 30 s.
- **Trust model.** All paired devices are equal, with no replica binding (settled). A compromised
  device can overwrite registers until it is revoked. Feature 17's AEAD will make forged values
  undecryptable by honest replicas.

## Alternatives considered
### The Connect handler as a separate adapter (`internal/adapter/syncapi`): rejected
It keeps proto types out of the worker. The cost is a second package for one relay that ADR 0030
calls "one Go package". The adapters rule denies the store and the driver, so the handler would
need the worker's exported API anyway, and nothing else would use the split. Proto types stay
confined to `handler.go`, and the hub's Go API stays plain.

### The worker's storage under `internal/store/...`: rejected
It would keep "only the store imports the driver" literally true. But the store rule allows
`internal/core` and the worker must not import it. Stores are also `core.Store` implementations by
convention. Extracting `sqlitedb` and amending the rule is clearer.

### Auth as a Connect interceptor: rejected
Connect decodes a unary body before interceptors run, so an unauthenticated caller could make the
worker read up to 8 MiB, and with the validate interceptor outermost would get validation details
instead of UNAUTHENTICATED. An HTTP wrapper rejects first.

### Storing unknown proto fields (`extra BLOB`) to relay newer clients' fields: rejected
It adds an opaque column and a field to the plain `Record` for a case the frozen-routing rule
avoids: new per-record data belongs in the versioned value.

### Copying the migration runner into the worker: rejected
That would be a second copy of the open, pragma and migrate logic; the brain's reuse rule says
extract.

### Compaction by `INSERT … ON CONFLICT DO UPDATE` keeping the seq: rejected
A device whose cursor is past the old seq would never see the newer record (AC-8). The replacement
must take a fresh seq.

### Opaque `page_token` for Pull: rejected
The cursor is persisted per device and compared with `Watch`'s head seq; see API design notes.

### A `Register` RPC for the first device: rejected (settled)
The setup code goes through `Pair`.

## Risks & open points
- **Spec refinement (AC-12, edge-case table).** A request over 4 MiB fails INVALID_ARGUMENT only up
  to the 8 MiB transport cap. Beyond that, Connect answers RESOURCE_EXHAUSTED before the handler
  runs, because its read limit can't be remapped reliably. AC-12's "over 4 MiB" case is tested
  just above 4 MiB. To be confirmed at the gate, then recorded in `settled.md` and the spec.
- **Spec refinements from the critique**, to confirm at the gate and record in `settled.md` and
  the spec:
  - Watch takes no cursor and always opens with the current head (AC-14, convention: every
    stream opens with a message).
  - Field names follow the API: `entity_id` (spec "id"), `page_size` (spec "limit").
  - AC-16 adds an invalid body with no token → UNAUTHENTICATED.
  - AC-20 adds names with control characters or blank after trimming → INVALID_ARGUMENT.
  - Codes are case-insensitive and ignore spaces and hyphens; the binary prints the setup code in
    hyphen-separated groups (AC-24).
  - Pair bodies over 4 KiB are refused (RESOURCE_EXHAUSTED).
- **buf `types` filters** were verified on buf 1.75 by the API critique; only protoc-gen-es (not
  installed in the critique's scratch copy) is left for slice 0's `make gen`.
- **SQLite file modes.** The design relies on `-wal`/`-shm` taking the main file's `0600` mode. A
  unit test checks every file in the data dir after writes.
- **Feature 6 hand-off.**
  - `core.ApplyRemote` takes one `Source` replica per batch (`internal/core/remote.go:71`), so the
    client groups pulled records by `Stamp.Replica`.
  - `Record.Version` maps to `GroupWrite.Version` and `KeyID` has no `GroupWrite` field yet.
  - The client drops records with `KeyID ≠ 0` until feature 17.
- **Planner database mode.** `sqlitedb.Open` creates new files `0600`, so a new `dayplan.db` is
  `0600` too (it was umask default). Intended: the planner's data is private as well.
- **Watch on a revoked token** ends at the next heartbeat (≤ 30 s), not instantly, even for an
  in-process `Revoke`. This keeps one path.
- **Hub mode** isn't exercised by the app until feature 7. Acceptance tests drive the same `Worker`
  API.

## Proposed ADRs
**`docs/adr/0034-sync-worker.md`: the sync worker's package, storage and device auth.** The number
was checked against `mobile`, every branch and worktree, and in-flight designs: none claims 0034.
It implements ADR 0030, builds on ADR 0002, and amends ADR 0011 (the cursor exception).
- `internal/syncworker` is one package: storage, auth, TLS, the Connect handler, and plain-type
  Go API for hubs. Depguard keeps it from importing core, store, adapters, the planner API and the
  driver.
- `internal/sqlitedb` is a shared leaf for open and migrate. The driver is imported only there and
  in `internal/store/sqlite` (`docs/architecture.md:30` said only the store imported it).
- Compaction on push replaces a register only on a newer stamp, with a fresh seq and
  `AUTOINCREMENT`. Older and equal records are skipped.
- ADR 0011's rules (intent RPCs carrying `client_id`, opaque `page_token`) govern
  `PlannerService`, whose undo histories and UI paging need them. Under `SyncService` the device
  token identifies the caller and `Pull`'s numeric `after_seq` cursor replaces the page token,
  because it is the device's persisted sync position, compared with Watch's head.
- Each service owns its REST prefix (`/v1` planner, `/sync/v1` sync) and OpenAPI file; generated
  TS is limited to the planner.
- A record's routing fields are frozen; new per-record data goes in the versioned value or a new
  API version.
- The token is checked by an HTTP wrapper before the body is read; secret fields are
  `debug_redact`.
- Write transactions begin IMMEDIATE (`_txlock=immediate`) because the CLI writes the same
  database from another process.
- Device auth uses bearer tokens of 256 bits and pairing/setup codes of 128 bits, both stored as
  SHA-256. Code failures are indistinguishable.
- Watch re-checks the token at each heartbeat.
- The TLS certificate is self-signed ECDSA P-256 (10 y) in the data directory; the fingerprint is
  the hex SHA-256 of the DER certificate.

ADR 0011 gets "amended by [0034](…)" on its status line, and `docs/architecture.md`
gets the new packages and the amended driver rule. The brain's "generated API code is imported
only by connectapi, main and tests" (not depguard-enforced today) is noted for the learn phase:
the worker now imports the sync API.
