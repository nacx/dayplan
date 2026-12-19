# Plan: Sync client wiring replicas to the worker, with a desktop-to-desktop e2e
Branch: sync-client · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-sync-client

Green = `make check`, `make lint`, `make test` (project.md → Toolchain). A fresh worktree runs `make ui-build` once
first, because `main.go` embeds `ui/dist`. e2e (Playwright) is untouched by this feature: no UI. Slices 5b and 6 still
run `make test-e2e` once, since `main.go` changes. Acceptance tests live in `test/acceptance/sync-client/`, one test
per AC with a `// AC-n:` comment, and a README that lists all 26 ACs. Contract stubs name unused parameters `_`, and
unexported stubs with no caller carry `//nolint:unused // contract stub`, removed when wired.

## Slice 0 — Contracts
- ACs: none
- Goal: every type, port and signature from design.md → Interfaces & contracts, compiling with no behaviour, so the
  test writer can compile against them.
- Files:
  - create `internal/core/syncstate.go`: `Pairing`, `SyncProgress`, `SyncState` with doc comments.
  - modify `internal/core/remote.go`: rename `checkWrite` → exported `CheckRemoteWrite` (doc: the same predicate as
    `ApplyRemote`; errors wrap `ErrInvalid`, never contain the value). Update the callers and core tests. No behaviour
    change.
  - create `internal/adapter/syncclient/{doc.go,client.go,command.go,codec.go,transport.go,backoff.go}`:
    - the ports `Replica`, `Store` and `Pairings`; `State`/`Status`; the `Option`s (incl. `WithWatchdog`);
    - `New`/`Start`/`Stop`/`SyncOnce`/`Status`, with `SyncOnce` returning `errors.ErrUnsupported`;
    - the error variables; `Env`; `RunCommand` (returns 1 with "not implemented");
    - `var _ Replica = (*core.Service)(nil)`.
  - modify `internal/store/sqlite`: method stubs on `*Store`: `SyncState`, `Pair`, `Unpair`, `SaveProgress`,
    `PendingWrites`. Compile-time assertions that `*sqlite.Store` satisfies `syncclient.Store` and `Pairings` go in a
    `_test.go` in `test/acceptance/harness` (the store may not import adapters).
  - create `internal/sqlitedb`: `MakePrivate(path) error` stub.
  - modify `.golangci.yml`: a `syncclient` depguard block. Copy notify's: allow stdlib, `internal/core`,
    `internal/domain`, `api/gen/dayplan/sync/v1/...`, `connectrpc.com/connect`, protovalidate, `golang.org/x/net/http2`
    if used. Deny `internal/store`, `internal/sqlitedb`, the driver, `internal/syncworker`, other `internal/adapter`
    packages, Wails and `api/gen/dayplan/v1`. Update the adapters block's description per ADR 0035.
- Done when: `make check`, `make lint`, `make test` pass.

## Slice E1 — Extract the pinned client and bearer interceptor
- ACs: none
- Goal: production `syncclient.PinnedHTTPClient(fp)` and `syncclient.Bearer(token)`, moved from
  `test/acceptance/harness/sync.go:117-160`. `harness.PinnedHTTPClient`/`Bearer`/`SyncClient` delegate to them (keep
  the harness names, since sync-service tests use them).
- Additions over the harness version:
  - the fingerprint comparison is case-insensitive;
  - the mismatch error wraps `ErrFingerprint`;
  - timeouts: dial 10 s, TLS 10 s, response headers 30 s;
  - HTTP/2 pings (`ReadIdleTimeout` 30 s, `PingTimeout` 15 s, through `golang.org/x/net/http2.ConfigureTransports`
    or the stdlib `HTTP2` config, whichever the pinned Go supports);
  - `Bearer("")` adds no header.
- Unit tests (`transport_test.go`, an `httptest.NewTLSServer`):
  - pin match (upper- and lowercase);
  - a mismatch returns `ErrFingerprint` and the handler is never called;
  - Bearer sets the header on unary and streaming calls, and sets none for "".
- Existing call sites migrated: `harness/sync.go`. `sync-service` acceptance tests stay green.
- Done when: green; no behaviour change for existing tests.
- Depends on: 0

## Slice E2 — Extract the random-history driver into the harness
- ACs: none
- Goal: `harness.History` from `test/acceptance/apply-remote/convergence_test.go`, without the exchange. It covers:
  - `PropConfig` (`DAYPLAN_PROP_N`/`DAYPLAN_PROP_SEED`);
  - `NewHistory(t, rng, replicas)` with clock skew;
  - `Step()` (one random command via `core.Planner`, as `command`/`add`/`completeSame` do);
  - the `state`/`snapshot`/`valid`/`lines` checks;
  - `Converged(t, replicas...)` (registers plus effective state);
  - the `rejected`/`pick`/`slot`/`newID` helpers.

  apply-remote keeps `partial`/`merge`/`quiesce`, plus its own `today`/`describe` if they're used only there.
  Otherwise those move too: grep other feature folders for copies (learning "design extractions list every helper").
- Existing call sites migrated: `apply-remote/convergence_test.go`, `TestAC27_ConvergenceAndValidity`. Its outcome
  for a fixed seed is unchanged: run with `DAYPLAN_PROP_SEED=<s>` before and after, and compare the log.
- Done when: green, no behaviour change.
- Depends on: 0

## Slice E3 — Harness for real-client tests
- ACs: none
- Goal: test infrastructure the acceptance tests need. No production change.
- `harness.SyncStack` (`sync.go`):
  - a `Proxy` in front of the worker (a TCP forwarder on a fixed loopback address):
    - `URL()` points at it;
    - `Cut()` closes live connections, then accepts and immediately closes new ones, counting `Attempts()`;
    - `Restore()` reopens it.
  - `Calls(procedure string) int`: a handler wrapper counting requests per procedure (`Push`, `Pull`, `Watch`, `Pair`).
  - `Restart` keeps the proxy's address.
  - `DirectURL()` for tests that must bypass the proxy.
- `harness.Stack.Path()`: the SQLite file.
- `harness.Desktop` (`desktop.go`), a `Replica` plus a real `syncclient.Client` on its store:
  - `NewDesktop(t, start, opts ...syncclient.Option)`;
  - `Pair(t, stack, code, args...)`, which runs `syncclient.RunCommand` on a **second** `sqlite.Open` of `Path()` and
    returns the exit code, stdout and stderr;
  - `Start`/`Stop`/`Restart` (restarts store, core and client);
  - `Client()`, `Status()`, `Planner()`;
  - fast defaults for tests: `WithPoll(50ms)`, `WithDebounce(20ms)`, `WithBackoff(20ms, 500ms)`;
  - a log buffer (`LogBuffer`).
- `harness.RunSync(t, path, stdin, args...) (code int, stdout, stderr string)` for command-only tests.
- Unit-free: exercised by a smoke test `harness/desktop_test.go` (the Proxy cut and restore, Calls counting). Until
  slice 1 lands the Desktop is stubbed, so only the Proxy part runs.
- Done when: green.
- Depends on: 0, E1

**The acceptance test writer runs after E3**, against slices 0 and E1–E3. Every sync-client acceptance test compiles
and fails.

## Slice 1 — Store sync state
- ACs: none on its own (AC-24's file-mode part lands with slice 2)
- Goal: migration `0009_sync_client.sql` (the `sync_pairing` table from the design), and the five store methods.
- Files:
  - `internal/store/sqlite/syncstate.go`;
  - `store.go`: keep `path` in `Store` (set by `Open`);
  - `merge.go`: refactor `Registers` into `registers(tx)`, shared with the requeue;
  - `internal/sqlitedb/sqlitedb.go`: `MakePrivate` (chmods the main file and `-wal`/`-shm` when present).
- Behaviour:
  - `Pair` runs `MakePrivate` first (an error stores nothing), then one transaction: upsert the row with progress
    reset, then `INSERT OR REPLACE` every register into `sync_outbox` (stamps unchanged, held values included).
  - `SaveProgress` does `UPDATE … WHERE device_id = ?`.
  - `Unpair` deletes the row.
  - `PendingWrites` is `SELECT count(*)`.
  - An invalid `Pairing` (no URLs, empty token or device ID, a fingerprint that isn't 64 hex digits) → `ErrInvalid`.
- Unit tests (`syncstate_test.go`, table-driven, reusing `openSync(t)`/`outbox`):
  - round-trip;
  - re-pair replaces the pairing and resets the cursor;
  - the requeue enqueues every register, including foreign-stamped and held ones, with seqs above the existing ones;
  - acking an older seq leaves the requeued rows;
  - `SaveProgress` with a stale device ID is a no-op;
  - `Unpair` keeps the outbox and data;
  - `MakePrivate` on a 0644 file plus `-wal`/`-shm`;
  - a migration over a v8 DB (`openAtVersion`).
- Done when: green.
- Depends on: 0

## Slice 2 — `dayplan sync` commands
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-24
- Goal: `RunCommand` `pair`/`status`/`unpair` as the design specifies.
- Details:
  - a FlagSet per command; a repeatable `--url`; the code read from stdin when `--code` is absent;
  - `--name` defaults to the cleaned host name;
  - `PairRequest` is validated with protovalidate first;
  - Pair has no Bearer header, a 30 s deadline, and fails over only on pre-write errors;
  - errors map to `ErrFingerprint`/`ErrCodeRefused`/`ErrUnreachable`, with the stable stderr lines;
  - the status keys come from the design, and the state is derived from the persisted fields;
  - `main.go`: `if len(os.Args) > 1 && os.Args[1] == "sync"`, then `runSync(os.Args[2:])`, which opens the store
    (`databasePath()`, `sqlite.Open` with the clock) and calls `RunCommand` with `os.Stdin`/`Stdout`/`Stderr`,
    `os.Hostname` and `time.Now`, before the log file and Wails.
- Reuse: E1 transport, slice 1 store, the `cmd/dayplan-sync` `run` pattern.
- Unit tests:
  - `command_test.go`: flag parsing, the usage exit code 2, `-h` → 0, the host-name cleaning table, a fake
    `Pairings` for status formatting (never / RFC 3339 / derived state);
  - a root `main_test.go` case: `runSync` with `DAYPLAN_DB` set to a temp file, `status` → `paired: no`.
- Acceptance tests to turn green: AC-1 to AC-7, and AC-24 (the 0600 mode after pairing a 0644 DB; no token or code in
  any command output or the log buffer).
- Done when: green.
- Depends on: 1, E1, E3

## Slice 3a — Push
- ACs: none on its own
- Goal: `SyncOnce`'s push half:
  - `codec.go` `seal`;
  - read `Outbox(1000)` and chunk it to ≤ 1000 records and ≤ 3.5 MiB (`proto.Size`);
  - push, then ack each chunk's max seq;
  - Push gets a 60 s deadline and fails over across URLs, trying the last answered first;
  - the error classifier (`classify`) with its full table.
- Unit tests:
  - chunker table: counts, bytes, one record near the cap;
  - classifier table: every row of the design's table;
  - push against an `httptest` fake `SyncService`: acks only confirmed chunks, a failure mid-way leaves the rest.
- Done when: green.
- Depends on: 0, 1, E1

## Slice 3b — Pull and apply
- ACs: AC-9, AC-11, AC-16, AC-18, AC-23
- Goal: `SyncOnce`'s pull half:
  - `codec.go` `open`: key ID ≠ 0 → skipped;
  - pull pages after the cursor (page size 500, `connect.WithReadMaxBytes(16 MiB)`, 60 s deadline);
  - per record, `open` plus `core.CheckRemoteWrite`; skip and log invalid records (register and replica, never the
    value);
  - group by `Stamp.Replica` in first-seen order, then `ApplyRemote` per group;
  - after each page, `SaveProgress` (cursor, skipped, last success);
  - a head below the cursor resets the cursor to 0;
  - `SyncOnce` returns `ErrNotPaired` or `ErrUnauthorized`, the classified error, or `ErrRunning` while `Start`ed;
  - `Status()` is read from the store plus memory.
- Unit tests:
  - grouping order;
  - a skip mix (malformed value, non-UUID replica, key ID 1) against a fake worker;
  - the cursor is saved per page, and not saved on an `ApplyRemote` store error;
  - the head-below-cursor reset.
- Acceptance tests to turn green:
  - AC-9, AC-11, AC-16 (64 KiB values suffice to pass 4 MiB), AC-18 and AC-23;
  - all of these drive `SyncOnce` on `Desktop`s, so they need no loop.
- Done when: green.
- Depends on: 3a

## Slice 4 — Worker limits for large values
- ACs: AC-17
- Goal:
  - `syncworker.MaxValueBytes = 520 << 10`;
  - `MaxPullBytes = 4 << 20`: `records.go` stops a page before its values exceed it (always ≥ 1 record) and sets
    `more`;
  - `sync.proto`: `value` `max_len` 532480 and the docs of Pull, `page_size` and `PullResponse`; then `make gen`;
  - a test that `MaxValueBytes` matches the proto bound (next to `TestStampBoundMatchesProto`).
- Tests that change on purpose:
  - `internal/syncworker/records_test.go:43,57`;
  - `test/acceptance/sync-service/records_test.go:63,416,438`, plus the request-size fixtures at `:477,:481,:490`,
    whose record counts are recomputed for 520 KiB;
  - `test/acceptance/sync-service/README.md:34,44`.

  Grep `64 << 10`, `65536` and `64 KiB` across `internal/` and `test/` for any more.
- New worker unit test: a page of large values stops at 4 MiB with `more`, and a single record over 4 MiB still comes
  alone.
- Acceptance tests to turn green: AC-17, both the sync-client case (512 KiB notes) and the worker bound (520 KiB
  accepted, one byte more → `INVALID_ARGUMENT`).
- Done when: green, and `make breaking` clean.
- Depends on: 3b

## Slice 5a — Continuous sync
- ACs: AC-8, AC-12, AC-14, AC-15, AC-21, AC-22
- Goal:
  - `Start`/`Stop`: `Stop` returns within 1 s and cancels in-flight calls; `Canceled` is not an error;
  - the loop:
    - poll `SyncState` every 2 s; a pairing appearing, changing (new device ID) or going away starts, restarts or
      stops the session;
    - `Subscribe` kick for events whose origin lacks the `core.SyncClient` prefix, with a 300 ms debounce, and
      resubscribe on close at the next tick;
    - the poll also pushes when `PendingWrites > 0`;
    - `Watch`: pull when head > cursor, and pull on each (re)open;
  - `Status.State` is Syncing or Unpaired.
- Unit tests (`client_test.go`):
  - a fake Replica/Store and a fake worker;
  - a kick → push within the debounce;
  - a `sync:` event → no push;
  - a pairing removed → no more requests;
  - the `Stop` bound while a fake call blocks;
  - `testing/synctest` where timing matters.
- Acceptance tests to turn green: AC-8, AC-12, AC-14, AC-15, AC-21 and AC-22.
- Done when: green.
- Depends on: 4

## Slice 5b — Failures: backoff, watchdog, revocation, refused records
- ACs: AC-10, AC-13, AC-19, AC-20
- Goal:
  - `backoff.go`: 1 s doubling to 5 min, ±20 % jitter, reset on success;
  - the Offline state, with the last error recorded once per streak;
  - the Watch watchdog (75 s, `WithWatchdog`) and reopen with backoff;
  - UNAUTHENTICATED → Unauthorized persisted, no requests until a new device ID;
  - Push `INVALID_ARGUMENT` → bisect to the refused record, keep it, push the rest, distinct `LastError`;
  - URL failover order for Push, Pull and Watch.
- Unit tests:
  - the backoff sequence and jitter bounds;
  - watchdog fires on silence (synctest);
  - the bisect isolates one bad record among 1000;
  - unauthorized stops the requests.
- Acceptance tests to turn green:
  - AC-10 and AC-13 (`Proxy.Cut`/`Restore`, `SyncStack.Restart`);
  - AC-19, at **default** backoff timings on a Desktop built with them (about 30 s): at most 8 `Proxy.Attempts`,
    non-decreasing gaps within jitter;
  - AC-20 (`Worker.Revoke`, a short `WithHeartbeat`, a re-pair with a new code).
- Done when: green.
- Depends on: 5a

## Slice 6 — App wiring and end-to-end
- ACs: AC-25, AC-26
- Goal:
  - `main.go`: `syncclient.New(planner, store, WithLogger(logger), WithClock(clock))`;
  - `Start()` on `ApplicationStarted`, `Stop()` in `OnShutdown`, before the store closes.
- Acceptance tests to turn green:
  - AC-25: `TestMain` builds `cmd/dayplan-sync`, copied from `sync-service/helpers_test.go:59-87`. Start the binary on
    a temp dir and parse the setup code and fingerprint. Desktop A pairs, then a pairing code is made with A's token
    (`harness.SyncCreatePairingCode`). B pairs, both edit, and they converge.
  - AC-26: `harness.History` across 2–3 Desktops with random `Proxy.Cut`/`Restore` and `Desktop.Restart`, then
    quiesce and `Converged`. The budget is at least 6 histories in about 30 s under `-race`. If it overshoots, lower N
    and record the measured figure in the README and `settled.md` (learning: test budgets name `-race`).
- Real-app check (memory: verify the real app launch):
  - `make build` + `make install` to a scratch bundle copy, or `make run` with `DAYPLAN_DB` pointing at a scratch DB;
  - start a local `cmd/dayplan-sync`, run `dayplan sync pair` against it, add a task in the app, and see it on the
    worker (`Pull` via a second scratch desktop, or `dayplan sync status` pending 0);
  - the app quits cleanly;
  - log lines carry no token.

  If the user's installed Dayplan is frontmost, the UI part is a human step.
- Done when: green, plus `make test-e2e` once (main.go changed), plus the real-app check recorded.
- Depends on: 5b, E2

## Slice 7 — Docs and ADR
- ACs: none
- Goal:
  - `docs/adr/0035-sync-client.md` (the HTML license header copied from 0034): the decisions in design.md → Proposed
    ADRs, including the amendment of ADR 0003's rule on adapter storage ports.
  - Status lines of 0034 ("amended by 0035: value 520 KiB, Pull pages ≤ 4 MiB of values") and 0003 ("amended by 0035:
    adapter storage ports wired by main").
  - `docs/architecture.md`: the syncclient row in the dependency table, the new Seams row ("Sync client → replica
    storage | `syncclient.Store`/`Pairings` | `*sqlite.Store`"), sync-API importers (syncworker, syncclient, tests),
    and the `dayplan sync` commands under configuration.
  - `test/acceptance/sync-client/README.md`: every "Tested in" correct.
  - Re-check the ADR number against `origin/mobile` after `git fetch` (learning: sync before the docs slice).
- Done when: green (`make check` clean tree).
- Depends on: 6

## Expected-failing tracker
| AC | Turned green in slice |
|----|----------------------|
| AC-1 | 2 |
| AC-2 | 2 |
| AC-3 | 2 |
| AC-4 | 2 |
| AC-5 | 2 |
| AC-6 | 2 |
| AC-7 | 2 |
| AC-8 | 5a |
| AC-9 | 3b |
| AC-10 | 5b (passed from 5a) |
| AC-11 | 3b |
| AC-12 | 5a |
| AC-13 | 5b (passed from 5a) |
| AC-14 | 5a |
| AC-15 | 5a |
| AC-16 | 3b |
| AC-17 | 4 |
| AC-18 | 3b |
| AC-19 | 5b |
| AC-20 | 5b (passed from 5a) |
| AC-21 | 5a |
| AC-22 | 5a |
| AC-23 | 3b |
| AC-24 | 2 |
| AC-25 | 6 |
| AC-26 | 6 |

Notes for the test writer:
- AC-12, AC-21 and AC-22 use `Desktop.Start` (the loop). AC-9, AC-11, AC-16, AC-18 and AC-23 call `SyncOnce`
  explicitly.
- AC-24's log check uses `Desktop`'s log buffer and the command outputs.
- AC-19 builds its Desktop with default backoff options.
- AC-20 uses a worker with a short heartbeat (`syncworker.WithHeartbeat`).

All 26 green after f266aab (AC-12 stale-head fix, AC-19 single backoff) and 2460717 (derived value caps, AC-17 amended).
