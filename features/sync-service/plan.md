# Plan: SyncService API and the relay worker
Branch: sync-service · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-sync-service

Green for every slice means all of these pass:
- `make lint`;
- `make test` (unit with `-race`, including `./cmd/...` from slice 0, plus acceptance);
- `make check`, committed first.

A fresh worktree runs `make ui-build` once first. Acceptance tests for later slices compile and are
listed as expected failing until their slice.

Numbers claimed:
- ADR `docs/adr/0034-sync-worker.md`, checked free on every branch, worktree and in-flight design.
- The worker's migration `0001_init.sql`, in its own sequence.
- The sync proto's field numbers, a new file.

## Slice 0 — Contracts
- ACs: AC-31
- Goal: everything the test writer compiles against, with no behaviour.
- Files:
  - create `api/dayplan/sync/v1/sync.proto`, exactly as in design.md → API design, written already
    `buf format`-clean;
  - modify `api/buf.gen.yaml`:
    - `types: [dayplan.v1]` on the es and the existing OpenAPI entries;
    - a second connect-openapi entry, `types: [dayplan.sync.v1]`,
      `path=dayplan.sync.v1.openapi.yaml`;
    - update the header comment;
  - `make gen`: new `api/gen/dayplan/sync/v1/*.pb.go`, `syncv1connect/` and
    `gen/openapi/dayplan.sync.v1.openapi.yaml`, with the planner outputs and `ui/src/gen` unchanged;
  - create `internal/syncworker/`, every contract from design.md → Interfaces & contracts:
    - `doc.go`: package doc citing ADR 0030 and 0034;
    - `worker.go`: `Worker`, `Open` (creates the dir `0700`; returns a Worker whose methods are stubs),
      `Close`, options, `Clock`, `systemClock`, the constants and the sentinels;
    - `records.go` (`Record`, `Page`, stubs), `devices.go` (`Device`, stubs), `tls.go` (stubs),
      `heads.go` (empty type);
    - `handler.go`: `server` implementing `syncv1connect.SyncServiceHandler` with every method
      returning `CodeUnimplemented`, and `Handler()` mounting it with the validate interceptor (no
      `requireToken` yet);
  - create `cmd/dayplan-sync/main.go`:
    - `main` → `run(ctx, args, env, stdout, stderr)`;
    - flag parsing for serve and the subcommands, and `dataDir`;
    - each subcommand returns "not implemented";
  - modify `.golangci.yml`:
    - the `syncworker` rule (files `**/internal/syncworker/**` and `**/cmd/dayplan-sync/**`;
      denies `internal/core`, `internal/store`, `internal/adapter`, `api/gen/dayplan/v1`, Wails and
      `modernc.org/sqlite`);
    - `core` and `adapters` also deny `internal/syncworker`;
    - the `sqlitedb` rule comes in E1;
  - modify `Makefile`: `test-unit` runs `go test -race ./internal/... ./cmd/... .`; new `build-sync`
    target (`go build $(PROD_FLAGS) -o $(BIN)/dayplan-sync ./cmd/dayplan-sync`);
  - create `test/acceptance/harness/sync.go`, compiling against the contracts:
    - `SyncStack` and `NewSyncStack(t, clock, opts...)`: `syncworker.Open` on `t.TempDir()`, then
      `httptest.NewUnstartedServer(handler)`, `EnableHTTP2`, `srv.TLS = w.TLSConfig()`, `StartTLS`;
    - `Restart`, `Worker()`, `URL()`;
    - `Client(token)`: a `syncv1connect` client with a Bearer header interceptor;
    - `PinnedHTTPClient(fingerprint)`;
  - create `cmd/dayplan-sync/main_test.go` (`dataDir`: flag, `XDG_DATA_HOME`, `HOME` fallback);
  - create `internal/syncworker/limits_test.go` (`MaxStampWall` equals the proto bound
    `253402300799999`).
- Unit tests: the `dataDir` table and the stamp-bound equality.
- Acceptance tests to turn green: AC-31 (`go list -deps` has no `internal/core` or `internal/store`).
- Done when: green; `make breaking BREAKING_BASE=origin/mobile` is clean.
- Depends on: —

## Slice E1 — Extract internal/sqlitedb
- ACs: none (no behaviour change, apart from the two intended ones below)
- Goal: one SQLite open and migrate implementation, before the worker becomes its second user.
- Files:
  - create `internal/sqlitedb/sqlitedb.go`:
    - `Open`: pre-creates the file `0600`; DSN pragmas plus `_txlock=immediate`;
      `SetMaxOpenConns(1)`;
    - `Step`, `Migrate`, `MigrateTo`, `InTx`;
    - `doc.go` / package doc, license headers;
  - create `internal/sqlitedb/sqlitedb_test.go`:
    - migrations apply in order and skip versions ≤ `user_version`;
    - a step runs inside its migration's transaction, and a failure rolls back both;
    - `MigrateTo` stops at `upTo`;
    - a new file and its `-wal`/`-shm` are `0600`;
    - **concurrency**: a second `*sql.DB` on the same file commits in a loop while the first runs
      read-then-write transactions; no errors (fails without `_txlock=immediate`);
  - modify `internal/store/sqlite/store.go`:
    - `Open` uses `sqlitedb.Open`;
    - `migrate` becomes `sqlitedb.Migrate(ctx, db, fs.Sub(migrations, "migrations"), s.steps())`,
      with `seeds` as `sqlitedb.Step` closures over `s.clock`;
    - `inTx` uses `sqlitedb.InTx`;
    - `isConflict` stays;
  - modify `internal/store/sqlite/store_test.go`: `openAtVersion` (`:454-490`) calls
    `sqlitedb.MigrateTo` instead of its own loop;
  - modify `.golangci.yml`:
    - new `sqlitedb` rule (files `**/internal/sqlitedb/**`, denies `github.com/nacx/dayplan`);
    - `core`, `adapters`, `notify` and `syncworker` deny `internal/sqlitedb` (`syncworker` is
      allowed `sqlitedb`: it denies only the driver and store);
    - the driver deny descriptions (`:63`, `:83`) say "only internal/sqlitedb and
      internal/store/sqlite import the driver".
- Existing call sites migrated: `sqlite.Open`, `Store.migrate`, `Store.inTx`, the test
  `openAtVersion`.
- Done when: green with every existing store, core and acceptance test unchanged and passing.
  `make bench` store Apply numbers are within noise of the base.
- Depends on: 0

## Slice 1 — Worker storage, TLS and device auth
- ACs: AC-16, AC-23
- Goal: a real `Open`, the certificate, local registration, and the token wrapper.
- Files:
  - create `internal/syncworker/migrations/0001_init.sql` (design.md → Data model);
  - modify `worker.go`: `Open` creates or opens `sync.db` through `sqlitedb`, migrates, and loads or
    generates the certificate; `Close`;
  - modify `tls.go`:
    - generate an ECDSA P-256 self-signed certificate (`CN=dayplan-sync`, SANs `localhost` and
      `127.0.0.1`, 10-year validity, random serial), written `0600`;
    - load it on later starts;
    - `Fingerprint` (lowercase hex SHA-256 of the DER bytes) and `TLSConfig` (TLS 1.2+, h2 and
      http/1.1);
  - modify `devices.go`:
    - token generation (32 bytes base64url) and `sha256`;
    - `RegisterDevice`, with the name rule: 1–64 code points, not blank after trimming, no
      `unicode.IsControl`;
    - `authenticate`, `Devices`, `Revoke` (no Watch re-check yet);
  - modify `handler.go`:
    - `requireToken`, the `http.Handler` wrapper: Bearer parsing, `authenticate`, and an
      UNAUTHENTICATED answer in the Connect error format for unary calls and streams;
    - the Pair path passes with a 4 KiB `http.MaxBytesReader`;
    - `toConnectError`;
    - `connect.WithReadMaxBytes(MaxReadBytes)`.
- Reuse: `sqlitedb`, `uuid.NewString`, `connectrpc.com/validate`.
- Unit tests:
  - the name rule table;
  - certificate generate, load and fingerprint stability, and file modes;
  - `requireToken` answers for a missing, malformed, unknown and revoked token (wrapper only).
- Acceptance tests to turn green:
  - AC-16 (every RPC, including the invalid body with no token);
  - AC-23 (the token is authorized: a valid-token Pull returns no error once slice 2 lands, so
    AC-23 asserts "not UNAUTHENTICATED" and, until then, accepts UNIMPLEMENTED).

  If the test writer's AC-23 requires a working Pull, it turns green in slice 2. Record which.
- Done when: green.
- Depends on: 0, E1

## Slice 2 — Push, Pull and compaction
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-10, AC-11, AC-12, AC-13
- Goal: the relay itself.
- Files:
  - modify `records.go`:
    - `validRecord` (`domain.ValidStamp`, byte limits, version ≥ 1, value ≤ 64 KiB);
    - `Push`: all records validated first, then one IMMEDIATE transaction under `Worker.mu`. Per
      record, the stored stamp is compared with `domain.Stamp.Compare`: a newer record replaces the
      stored one (DELETE, then INSERT with AUTOINCREMENT); an equal or older one is skipped. The
      new head is returned;
    - `Pull`: `seq > ?` ordered, fetching limit+1 to compute `more`; the clamp; `Next`;
    - `head`;
    - range checks before narrowing (`counter`, `key_id`, `schema_version`) when reading back;
  - modify `handler.go`:
    - `Push`: a `proto.Size` check against `MaxPushBytes` → INVALID_ARGUMENT, then records from
      proto, then `w.Push`;
    - `Pull`: `page_size` → limit, then records to proto;
    - proto ↔ `Record` mappers (`recordFromProto`, `recordToProto`).
- Reuse: `domain.Stamp.Compare`, `domain.ValidStamp`, `domain.Entity`/`Group`.
- Unit tests:
  - the `validRecord` table (each limit at and over its bound, wall 0 and `MaxStampWall`+1, an empty
    replica);
  - the compaction table (newer by wall, counter, replica; equal; older);
  - seq is never reused after a replace and a reopen.
- Acceptance tests to turn green: AC-1 to AC-13. AC-9 runs `-race` with several pushers and a
  pulling cursor, and keeps its size to what `-race` fits in a few seconds.
- Done when: green.
- Depends on: 1

## Slice 3 — Watch, heartbeat and revocation
- ACs: AC-14, AC-15
- Goal: head notifications and the heartbeat that ends a revoked stream.
- Files:
  - modify `heads.go`: buffer-1 latest-value watchers (drain then send), registration under a
    mutex, and unregistration on ctx done. This copies the `notifyPending` pattern
    (`internal/core/pending.go:47-103`);
  - modify `records.go`: `Push` publishes the new head after the commit when it grew;
  - modify `handler.go`, the `Watch` loop:
    - an opening message with the current head;
    - on a head from the channel, send it;
    - on a heartbeat ticker (`WithHeartbeat`), re-run `authenticate` for the stream's token. On
      failure, end with UNAUTHENTICATED; otherwise send `{head, heartbeat: true}`;
    - return on ctx done;
  - worker logging: an `Open` debug line, `Revoke` at Info (`"device revoked" id=…`), and request
    errors at Error under `error`. Never tokens, codes or values.
- Unit tests: `heads` coalesces a burst into the latest value, never blocks a slow watcher, and
  unregisters on cancel.
- Acceptance tests to turn green:
  - AC-14 and AC-15, using `WithHeartbeat(20ms)`; "no records in messages" is asserted on every
    message, and negatives use markers;
  - AC-22's Go API part: revoke ends the Watch with UNAUTHENTICATED and the other device keeps
    working. AC-22 stays expected failing until slice 5 because of the CLI part.
- Done when: green.
- Depends on: 2

## Slice 4 — Pairing and setup codes
- ACs: AC-17, AC-18, AC-19, AC-20, AC-21, AC-27
- Goal: adding devices.
- Files:
  - modify `devices.go`:
    - code generation (16 random bytes, base32 without padding);
    - normalisation (uppercase; spaces and hyphens removed);
    - `CreatePairingCode`: delete expired codes, keep the newest `MaxPairingCodes-1` pair codes,
      insert;
    - `Pair`: validate the name first (the code is kept), then, in one transaction, look up the
      hash. Accept a valid unexpired pair code, or a setup code while `devices` is empty, delete
      it and insert the device. Anything else → `ErrPairingRefused`;
    - `SetupCode`: `ErrRegistered` when devices exist, otherwise replace the setup code;
    - pairing log line (`"device paired" id=… name=…`);
  - modify `handler.go`: `CreatePairingCode` (expiry as `timestamppb`) and `Pair`.
- Unit tests:
  - the normalisation table;
  - the outstanding cap (sixth code evicts the oldest);
  - a setup code is refused once a device exists, and is accepted again after the last device is
    revoked.
- Acceptance tests to turn green:
  - AC-17 to AC-20;
  - AC-21: scan every file in the data dir for the raw, base32, base64 and base64url forms of the
    token and the code;
  - AC-27: records, seqs, tokens and an outstanding code survive `SyncStack.Restart`, and the next
    seq is above every replaced one.
- Done when: green.
- Depends on: 1 (2 for AC-27's records)

## Slice 5 — The dayplan-sync binary
- ACs: AC-22, AC-24, AC-25, AC-26, AC-28, AC-29, AC-30
- Goal: the standalone host and its subcommands, tested as a subprocess.
- Files:
  - modify `cmd/dayplan-sync/main.go`:
    - **serve:**
      - open the worker on the data dir and listen on `--listen`;
      - log `"sync worker started" addr=<bound> data=… fingerprint=…` to stderr through slog
        (text handler; `--debug` switches the level to Debug);
      - `SetupCode` → print `setup code: XXXX-XXXX-…` to stdout, or print nothing on
        `ErrRegistered`;
      - an `http.Server` with `TLSConfig`, `ReadHeaderTimeout` 10 s and `IdleTimeout`;
      - `ServeTLS` on the listener; `signal.NotifyContext`; graceful `Shutdown`;
    - **devices:** tab-separated `ID NAME PAIRED` (RFC 3339);
    - **revoke:** `ErrNotFound` → error, exit 1;
    - **setup-code:** prints the code; `ErrRegistered` → exit 1;
    - **fingerprint.**
  - create `test/acceptance/sync-service/cli_test.go` support. `TestMain` builds the binary once
    into a temp dir. Helpers:
    - `startCLI(t, args, env)`: reads the start line for the bound address and returns the setup
      code;
    - `runCLI(t, args...)`: exit code, stdout and stderr.
- Unit tests: `main_test.go` keeps `dataDir` and flag parsing; the subcommand exit codes are
  table-tested through `run` with a temp data dir.
- Acceptance tests to turn green:
  - AC-24 (including a lowercase, hyphen-less entry) and AC-25;
  - AC-26: the printed fingerprint equals `fingerprint`, is the same after a restart, and pins a
    working client; plain HTTP gets no Connect response;
  - AC-28: no `--data` with `HOME`/`XDG_DATA_HOME` pointed at temp dirs, the dir is `0700` and its
    files `0600`, and `--help` shows `:7443`;
  - AC-29;
  - AC-22's CLI revoke against a running server, ending a Watch within the heartbeat;
  - AC-30: the subprocess's stderr, plus the `SyncStack` buffer logger.
- Done when: green, and `make build-sync` produces `bin/dayplan-sync`. A manual smoke run: start
  it, pair through a client, list the devices, revoke one.
- Depends on: 3, 4

## Slice 6 — ADR and architecture docs
- ACs: none (docs)
- Goal: record the decisions.
- Files:
  - create `docs/adr/0034-sync-worker.md`, with the content of design.md → Proposed ADRs, the
    license header and the status `accepted (date)`; implements 0030, amends 0011;
  - modify `docs/adr/0011-*.md`: the status line gets "amended by [0034](…): SyncService uses a
    seq cursor and device tokens";
  - modify `docs/architecture.md`: the layer table adds `internal/syncworker`, `internal/sqlitedb`
    and `cmd/dayplan-sync`, and the driver rule is amended;
  - add `test/acceptance/sync-service/README.md` rows, if they are not already complete.
- Done when: `make check` and `make lint` are green.
- Depends on: 5

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 – AC-13 | 2 |
| AC-14, AC-15 | 3 |
| AC-16 | 1 |
| AC-17 – AC-21 | 4 |
| AC-22 | 5 (Go API part works from 3) |
| AC-23 | 1 (or 2 if its test needs a working Pull) |
| AC-24 – AC-26, AC-28 – AC-30 | 5 |
| AC-27 | 4 |
| AC-31 | 0 |
