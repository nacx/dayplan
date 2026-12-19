## Reviewer: combined
## Scope checked
I reviewed the full feature range 8c3d9c4..ebeaf11. I read `spec.md` first and wrote the AC table from the code alone, then read `design.md`, `settled.md` and `implementation-notes.md`.

Code read:
- `internal/syncworker/*`: worker, handler, records, devices, heads, tls, migration
- `internal/sqlitedb`, the store refactor diff, `cmd/dayplan-sync/main.go`, `sync.proto`
- `.golangci.yml`, `Makefile`, ADR 0034, the ADR 0011 status line, `docs/architecture.md`
- The acceptance tests for AC-9, 28 and 30, and `TestRequireToken`

Commands run:
- `go test -race -count=1 ./internal/syncworker/... ./internal/sqlitedb/... ./cmd/dayplan-sync/...` passed.
- `go vet` on the changed packages is clean.
- `git log` on `test/acceptance/sync-service` and `harness/sync.go`: no commits after ec1bef4, so the acceptance tests were not weakened.
- Searched the codebase for duplicate helpers (atomic file writes, XDG resolution).
- Checked connect-go v1.21.1 `wrapIfMaxBytesError`: an `http.MaxBytesError` becomes `RESOURCE_EXHAUSTED`.

`checks.md` is all green.

## Findings
| AC | verdict | evidence |
|---|---|---|
| 1 | met | `handler.go:118-145`, `records.go` storeRecord/scanRecord (nil value stored as empty BLOB, key_id as int64) |
| 2 | met | `records.go` storeRecord: `Compare(cur) <= 0` skips; publishes only when stored > 0 |
| 3 | met | DELETE then INSERT with AUTOINCREMENT gives a fresh seq (`0001_init.sql`) |
| 4 | met | same compare (`domain.Stamp.Compare`: wall, counter, replica) |
| 5 | met | compaction on push plus the UNIQUE register, so `Pull(0)` returns one row per register |
| 6 | met | `Pull`: 0 becomes 500, values above 1000 are clamped, `limit+1` sets `more` |
| 7 | met | `Page{Next: afterSeq}`, plus the guard for values above MaxInt64 |
| 8 | met | a replaced record gets a seq above the cursor |
| 9 | met | `Worker.mu`, IMMEDIATE transactions, one connection; the CLI never writes records |
| 10 | met | no entity or group whitelist |
| 11 | met | protovalidate plus `validRecord`; validation runs before the transaction |
| 12 | met | proto min/max_items, `proto.Size` above 4 MiB is INVALID_ARGUMENT, `WithReadMaxBytes(8 MiB)` |
| 13 | met | records are applied in order in one transaction |
| 14 | met | `Watch` registers, then reads the head and sends it; heads at or below `last` are skipped |
| 15 | met | ticker sends `Heartbeat: true` with the current head |
| 16 | met | `requireToken` runs before the body is read; `wellFormedToken` plus a hash lookup |
| 17 | met | `CreatePairingCode` (expiry = now + 10 min), `Pair` → `insertDevice` |
| 18 | met | one `ErrPairingRefused` for unknown, expired, used and evicted codes |
| 19 | met | `rowid`-ordered eviction keeps the newest 4, then inserts |
| 20 | met | `validDeviceName` runs before the code lookup, so the code is kept |
| 21 | met | `hashSecret` (SHA-256) for tokens and normalised codes |
| 22 | met | `Revoke`; `Watch` re-authenticates at each tick; CLI `revoke` |
| 23 | met | `RegisterDevice` |
| 24 | met | `serve` → `SetupCode` (`ErrRegistered` suppresses it); `normalizeCode`; `setup-code` exits 1 |
| 25 | met | `hasDevices` is false after the last revoke, so the next start issues a code |
| 26 | met | `ServeTLS` with the persisted cert; fingerprint = sha256(DER) |
| 27 | met | everything persists in `sync.db`; AUTOINCREMENT `sqlite_sequence` |
| 28 | met | default `:7443`, `dataDir`, MkdirAll 0700, `sqlitedb.Open` 0600, `writePrivate` 0600, start log line |
| 29 | met | `devices` prints tab-separated rows; `revoke` maps unknown IDs to `ErrNotFound`, exit 1 |
| 30 | met | slog lines for paired/registered/revoked (CLI revoke prints "revoked <id>"); no token, code or value attributes |
| 31 | met | the depguard `syncworker` rule; AC-31 test uses `go list -deps` |

Scope: no non-goals are implemented and there is no scope creep. The deviations in the implementation notes do not change user-visible behaviour beyond what `settled.md` records.

### TEST-1 [major] The 4 KiB cap on unauthenticated Pair bodies has no test
- **Where:** `internal/syncworker/handler.go:78-81` (`http.MaxBytesReader(rw, r.Body, maxPairBytes)`).
- **Rule:**
  - spec → Authentication and pairing: "A Pair request over 4 KiB is refused (`RESOURCE_EXHAUSTED`)" (amended at design, `settled.md`).
  - design → Security considerations: the cap is the only bound on what an unauthenticated caller can make the worker read.
  - `checklist-reviewer.md` §3.1–3.2.
- **Evidence:**
  - No unit or acceptance test sends a Pair body over 4 KiB. Searching the test files for `maxPairBytes`, `4 KiB` and `ResourceExhausted` finds only the 8 MiB Push case (`records_test.go:482`).
  - `TestRequireToken`'s "pair needs none" case sends `{}`.
  - Deleting line 79 leaves the whole suite green. Without it, a Pair body up to `MaxReadBytes` (8 MiB) is read and decoded before the protovalidate refusal, 2048 times the designed bound for an unauthenticated caller.
- **Fix:** Add a test, an acceptance test or a `requireToken` unit test through the real `Handler()`, that posts a Pair request just over 4 KiB with no token and asserts `RESOURCE_EXHAUSTED`. Add one at or just under the limit that reaches the handler and gets a normal Pair answer.

### PRAC-1 [minor] Shutdown waits the full 5 s while any Watch stream is open
- **Where:** `cmd/dayplan-sync/main.go` serve: `srv.Shutdown(shutdownCtx)` with a 5 s timeout, and `DeadlineExceeded` swallowed.
- **Evidence:**
  - `http.Server.Shutdown` does not cancel the contexts of running handlers. For h2 it sends GOAWAY and waits for open streams to finish.
  - `Watch` (`handler.go:195-220`) exits only on `ctx.Done()` or a send error.
  - So SIGTERM with any connected device always takes 5 s. `w.Close()` then closes the database under still-running Watch handlers, just before the process exits.
  - No data loss. It matters more in hub mode (feature 7).
- **Fix:** Give the server a `BaseContext` derived from a context that is cancelled in `RegisterOnShutdown` (or before `Shutdown`), so Watch handlers return promptly.

### PRAC-2 [minor] Certificate writes are not fsynced, and first-start generation can race a subcommand
- **Where:** `internal/syncworker/tls.go` `writePrivate` and `loadOrCreateCert`.
- **Evidence:**
  - The temp file is renamed without `tmp.Sync()`, yet the comment claims a crash "never leaves a partial file". After a crash on first start, an empty `key.pem` makes later starts fail with "load certificate" rather than regenerate.
  - Separately, `dayplan-sync fingerprint` run while `serve` is in its first-start `writeCert` (key written, cert not yet) sees the cert missing and generates a second pair over the first. Both windows are milliseconds on first start only.
- **Fix:** Call `tmp.Sync()` before `Close`/`Rename`. Optionally make subcommands open without generating a certificate: fail if it is missing.

### API-adjacent [minor] An empty code or one over 64 characters gets INVALID_ARGUMENT, not PERMISSION_DENIED
- **Where:** `sync.proto` `PairRequest.code` (`min_len: 1`, `max_len: 64`), enforced by the validate interceptor before `Pair`.
- **Evidence:** The spec says an unknown code fails `PERMISSION_DENIED` with one message. A malformed one fails `INVALID_ARGUMENT` instead. It reveals nothing secret, only the format. Mentioned for the api specialist.
- **Fix:** Either accept this as format validation (record it in `settled.md`) or drop the code length rules and let the hash lookup refuse.

### SEC-adjacent [minor] Pairing codes outlive the device that created them
- **Where:** `devices.go` `Revoke` and `Pair` (`kindPair` does not check its creator).
- **Evidence:**
  - Codes are not tied to a device. Codes created by a lost device stay valid for up to 10 minutes after it is revoked.
  - This holds even when every device is revoked ("back to unregistered"): such a code can still register a device, after which no setup code is printed.
  - The spec defines revocation as deleting the token only, so this is not an AC breach. Mentioned for the security specialist.
- **Fix (if wanted):** Store the creator's device ID with each pairing code and delete its codes in `Revoke`.

### TEST-2 [minor] The design's worker-level test of CLI writes from another process is missing
- **Where:** design → AC map, "concurrency" row. It planned a worker test doing CLI-style revoke and setup-code from a second handle during Push and Pair.
- **Evidence:** Only `sqlitedb`'s `TestConcurrentWritersFromTwoHandles` exists. The implementation notes call it the guard, and it does fail without `_txlock=immediate`. Low risk.
- **Fix:** None required. Optionally add one test with two `Worker`s on one directory.

ARCH: no findings.
- Dependency rules are enforced by depguard, including the new `sqlitedb` and `syncworker` rules.
- Placement matches the design.
- ADR 0034 and `docs/architecture.md` match the code, including the IMMEDIATE transactions, the 0600 planner database and the frozen routing fields.

CONS: no findings.
- The copied `heads` fan-out, `toConnectError` and the `Clock` twin are justified in the design's reuse analysis (the worker cannot import core).
- The atomic file write and the XDG resolution have no existing counterpart in the codebase.
- The store now uses the extracted `sqlitedb`, so no second copy of the migration runner remains.

## Learnings candidates
- A limit or cap that guards an unauthenticated path (body caps, size limits before auth) gets its own test that would fail with the cap removed. The surrounding auth tests use tiny bodies and never reach it.
- Brain: `conventions.md`/`architecture.md` in `.factory` still say generated API code is imported only by connectapi and main (the design already flagged this for the learn phase). The sync worker now imports the sync API.
