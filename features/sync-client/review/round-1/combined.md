## Reviewer: combined
## Scope checked
I covered the full feature range 66ebdd19..483fb8f in round 1 and did the spec pass before opening design.md.
- **Read in full:** `internal/adapter/syncclient/{client,session,loop,push,pull,codec,backoff,transport,command}.go`, `internal/store/sqlite/syncstate.go`, migration 0009, `internal/core/{remote,syncstate}.go`, the diffs to domain, syncworker, sqlitedb, `main.go`/`synccmd.go`, `.golangci.yml` and `go.mod`, ADR 0035, and the `docs/architecture.md` diff.
- **Sampled:** the acceptance tests for AC-6, AC-14, AC-15 and AC-17, the `dbHolds` helper, and the harness delegation in `test/acceptance/harness/sync.go`.
- **Searched the codebase for duplication:** pinning/`VerifyConnection`, backoff, device-name validation, and the `describe`/`partial` helpers.
- **Checked the git history** of the acceptance tests: the only later change is 2460717, the settled value-cap amendment, and nothing was weakened.
- **Ran:** `go test -race -count=1 ./internal/adapter/syncclient/ ./internal/store/sqlite/ ./internal/syncworker/` (all pass). `checks.md` is all green: check, lint, test, e2e, breaking and the real-app check.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `command.go` runPair prints "paired as %s with %s" and never the token; runStatus prints worker, device and fingerprint |
| AC-2 | met (https URLs only; see SPEC-1) | `transport.go:54-62` VerifyConnection → ErrFingerprint; `command.go` pair() aborts at once |
| AC-3 | met | PERMISSION_DENIED → ErrCodeRefused (`command.go` pair); store untouched (Pair is called only after success) |
| AC-4 | met | failover only when `!written`; ErrUnreachable message |
| AC-5 | met | stdin ReadString when `--code` is empty; failover before the request is written (httptrace WroteHeaders) |
| AC-6 | met (rows logically; see minor PRAC-5) | `syncstate.go` Unpair DELETE; outbox kept |
| AC-7 | met | runStatus reads the persisted progress; exits 0 when unpaired |
| AC-8 | met | loop debounce → pass; ApplyRemote publishes a `sync:` origin |
| AC-9 | met | `Store.Pair` re-enqueues every register in the same tx |
| AC-10 | met | backoff retry; `record(nil)` clears LastError and sets LastSuccess |
| AC-11 | met | ApplyRemote merge; acceptance test |
| AC-12 | met | cursor persisted per page (`pull.go`); no Watch-head reset (f266aab) |
| AC-13 | met | Watch end → retry pass → startWatch |
| AC-14 | met | `chunk(nil)` sends no Push; `sync:` events are ignored for the debounce |
| AC-15 | met | 300 ms debounce |
| AC-16 | met | `chunk` stays within 1000 records and 3.5 MiB; outbox read in pages of 1000 |
| AC-17 | met (as amended, settled) | `domain.MaxGroupValue` = worst case; `MaxValueBytes` = that + 8 KiB; proto max_len 608204 |
| AC-18 | met | `pull.go` apply: open + CheckRemoteWrite per record, logged without the value, counted, cursor advanced |
| AC-19 | met | one shared backoff; Watch reopened only after a successful pass |
| AC-20 | met | classUnauthorized → persisted, parked, ctx cancelled |
| AC-21 | met | 2 s poll in reconcile; unpair → `end()` |
| AC-22 | met | Stop cancels and waits ≤ 1 s; re-push and re-apply are idempotent |
| AC-23 | met | SyncOnce → pass → record |
| AC-24 | met | `sqlitedb.MakePrivate` runs before the Pair tx; nothing logs the token or code |
| AC-25 | met | acceptance test against the built binary |
| AC-26 | met | harness.History over the real transport |

### SPEC-1 [blocking] An `http://` worker URL skips the pin: the pairing code and the device token go out in cleartext
- **Where:** `internal/adapter/syncclient/command.go` (`urlList.Set`, about line 150: it only trims), `internal/store/sqlite/syncstate.go` (`validPairing`: only checks the URL is non-empty), and `internal/adapter/syncclient/transport.go:46-73` (`PinnedHTTPClient`).
- **Rule:** spec Behavior → pair says "Nothing is sent before the fingerprint matches". Spec Security says "the pin applies to every stored URL … codes and tokens never reach an impostor". Design Security considerations say the same.
- **Evidence:** Go's `http.Transport` uses `TLSClientConfig` only for `https` URLs. For an `http://` base URL it dials plain TCP, so `VerifyConnection` never runs. Connect unary and server-streaming calls work over cleartext HTTP/1.1. Failure scenario:
  1. The user runs `dayplan sync pair --url http://home:7443 --fingerprint <fp> --code <code>` (a typo, or a pasted URL).
  2. The PairRequest is written in plaintext before any check.
  3. An on-path or spoofing host can answer, take the code and pair as the user. Even against the real TLS-only worker, the code has already crossed the network in cleartext. The CLI then reports "the code may have been used".
  4. If the impostor answers, the `http://` URL is stored, and every later Push, Pull and Watch sends `Authorization: Bearer <token>` in cleartext.
- **Fix:**
  - Accept only absolute `https://` URLs with a host. In the command, parse with `net/url`; anything else is a usage error naming the flag.
  - Have `validPairing` refuse non-https URLs with `core.ErrInvalid`.
  - Defense in depth: make `PinnedHTTPClient`'s transport refuse any request whose scheme isn't `https` before dialing.
  - Tests: pair with an `http://` URL exits non-zero, a listener receives no bytes, and nothing is stored. `Store.Pair` refuses an `http://` URL.

### SPEC-2 [major] Two log lines the spec requires are missing: recovery after a failure streak, and "sync stopped" on app quit
- **Where:** `internal/adapter/syncclient/client.go:231-232` (`record`: the success branch logs nothing) and `internal/adapter/syncclient/loop.go:56-73` (Stop and loop exit log nothing). The only "stopped" line is "sync stopped: unpaired" (`loop.go:133`).
- **Rule:** spec Observability lists "sync started and stopped" and "the first error of each failure streak, and recovery".
- **Evidence:** a grep of the package's logger calls shows the first-failure Warn (`client.go:246`) but no recovery line, and no stop line except the unpaired case.
- **Fix:**
  - In `record`, when `err == nil` and the incoming `prog` was in a streak, log Info "sync recovered" with the worker URL.
  - Log Info "sync stopped" when the loop exits because of Stop (ctx done) while a pairing was active.

### CONS-1 [major] The CLI's state derivation duplicates `stateOf`, with a different boundary
- **Where:** `internal/adapter/syncclient/command.go` `persistedState` (uses `LastErrorAt.After(LastSuccess)`) and `internal/adapter/syncclient/client.go:297-305` `stateOf` / `inStreak` (uses `!LastErrorAt.Before(LastSuccess)`).
- **Rule:** checklist §2: a near-copy in the same package that the design didn't extract. Spec refinement: the CLI status derives its state from the persisted fields, i.e. the same state the Go `Status()` reports.
- **Evidence:** two functions derive the same state from the same struct. They disagree when the two timestamps are equal: the CLI says "syncing" and `Status()` says offline. They will drift further when feature 7 shows `Status()` next to the CLI.
- **Fix:** have `persistedState` switch on `stateOf(p)` and only map each State to its string.

### PRAC-1 [minor] `progress()` turns a failed SyncState read into zero progress, which is then saved over the real row
- **Where:** `internal/adapter/syncclient/loop.go` (`progress`, `runPass`, and the Watch-unauthorized branch that calls `record(ctx, cur.s, c.progress(ctx), ev.err)`).
- **Evidence:** if `SyncState` fails transiently (a busy database while the CLI writes), the pass starts from `SyncProgress{}`. It pulls from 0 and `SaveProgress` resets the cursor, the skipped count and LastSuccess. The data stays correct (re-applying is idempotent), but the skipped count and last-sync time are lost and everything is pulled again.
- **Fix:** return the error from `progress` and skip the pass (or the record) on a read failure.

### PRAC-2 [minor] A worker head below the cursor is detected only from Push responses
- **Where:** `internal/adapter/syncclient/client.go:190-193` and `218-224`.
- **Evidence:** `checkHead` runs only when a push happened (`out.head != 0`), so a desktop with an empty outbox never notices a worker restored from a backup. Once other devices' pushes take the head past its cursor, the records in between are never pulled. ADR 0035 states the reset without this qualifier; implementation-notes record it as a minor deviation.
- **Fix:** record the limitation in ADR 0035 (the learning says a build deviation updates the ADR), or detect the reset on a reliable head as well.

### PRAC-3 [minor] A pass that dropped a refused record leaves LastSuccess unchanged, so status shows "offline (retrying)"
- **Where:** `internal/adapter/syncclient/client.go:199-209`.
- **Evidence:** the pass otherwise succeeded, but LastSuccess is not updated, so state reads offline. Also, if the pull fails after records were refused, `prog.Skipped` is never incremented: they were acked and dropped but not counted.
- **Fix:** set LastSuccess on that path, and count refused records before the pull.

### PRAC-4 [minor] A Pull answering `more=true` with a `next_seq` that doesn't advance loops forever
- **Where:** `internal/adapter/syncclient/pull.go` (the loop's exit condition).
- **Evidence:** a compromised worker, which the spec treats as untrusted input, can pin the client in a tight request loop.
- **Fix:** stop (as an offline-class error) when `next_seq <= after_seq` while `more` is set.

### PRAC-5 [minor, for the security specialist] Unpair deletes the token row, but its bytes may remain in free pages or the WAL
- **Where:** `internal/store/sqlite/syncstate.go` (Unpair).
- **Evidence:** AC-6's `dbHolds` checks table contents, not the file's bytes. Without `secure_delete` (or a checkpoint plus vacuum), the token's bytes can stay in the file.
- **Fix:** noted for the security specialist; the spec's logical reading may be sufficient.

### TEST
No separate finding. SPEC-1's fix needs its own tests, listed there. AC coverage is complete, and the acceptance tests were not weakened.

### ARCH
No blocking or major finding. The ports match design and ADR 0035, the depguard block is correct, and ADR 0003 is amended. The ADR qualifier is in PRAC-2.

## Learnings candidates
- A certificate-pinning HTTP client is safe only if every entry point refuses non-`https` URLs: the flag parser, the stored config's validator and the transport itself. `http.Transport` silently ignores `TLSClientConfig` for `http://` URLs, so the pin never runs and secrets go out in cleartext. Applies to design and review; stacks: go.
- Spec Observability lists the log lines to write. Check each one against the logger calls in review: "recovery" and "stopped" lines are easy to miss because no AC exercises them.
