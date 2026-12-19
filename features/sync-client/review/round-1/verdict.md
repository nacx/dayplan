# Round 1 verdict: FIX
One blocking problem and two majors are left: an `http://` worker URL skips the certificate pin, two spec-required log lines are missing, and the CLI works out the sync state with its own copy of the client's logic. All three hold up against the code, and none of them shows the spec or design is wrong. The checks are green and all 26 ACs are met. The specialists raised nothing else above minor.

## Fix brief
### FX-1 (from SPEC-1, SEC-1) Accept and store only `https://` worker URLs, so the pin always applies
- **Where:**
  - `internal/adapter/syncclient/command.go`: `urlList.Set` and the checks in `runPair`
  - `internal/store/sqlite/syncstate.go`: `validPairing`
  - `internal/adapter/syncclient/transport.go`: `PinnedHTTPClient`
- **Problem:** nothing checks the URL scheme. The pin lives in `tls.Config.VerifyConnection`, and Go's `http.Transport` uses that only for `https` URLs. With `--url http://…`:
  - the PairRequest goes out in cleartext before any fingerprint check. Even the real TLS-only worker only fails after the code has crossed the network.
  - an on-path attacker can answer and keep the single-use code.
  - if an impostor answers successfully, the `http://` URL is stored, and every later Push, Pull and Watch sends `Authorization: Bearer <token>` in cleartext.
- **Expected outcome:**
  - **`pair` command:** a `--url` that isn't an absolute `https` URL with a host is a usage error (exit 2) naming the flag. Userinfo, query and fragment are refused too. Nothing is dialed and nothing is stored.
  - **Store:** `Store.Pair` refuses a non-https URL with `core.ErrInvalid`.
  - **Transport:** the pinned client refuses any request, redirects included, whose scheme isn't `https`, before dialing.
  - **Tests:**
    - pair with an `http://` URL exits non-zero, a local listener receives no bytes, and nothing is stored;
    - `Store.Pair` refuses an `http://` URL;
    - the pinned client refuses an `http://` request.

### FX-2 (from SPEC-2) Add the spec's "recovery" and "sync stopped" log lines
- **Where:**
  - `internal/adapter/syncclient/client.go`: `record`, the `err == nil` branch
  - `internal/adapter/syncclient/loop.go`: `Stop` and the loop's exit
- **Problem:** spec Observability requires "sync started and stopped" and "the first error of each failure streak, and recovery".
  - A pass that succeeds after a failure streak logs nothing.
  - Quitting the app logs nothing. The only stop line is "sync stopped: unpaired".
- **Expected outcome:**
  - An Info line (for example "sync recovered", with the worker URL) when a pass succeeds and the progress it started from was in a failure streak.
  - An Info "sync stopped" line when the loop ends because of `Stop` while a pairing was active.
  - Neither line carries a token, code or value.
  - A unit test checks both lines through the logger.

### FX-3 (from CONS-1) Make the CLI's status use `stateOf`
- **Where:**
  - `internal/adapter/syncclient/command.go`: `persistedState`
  - `internal/adapter/syncclient/client.go:297-305`: `stateOf` / `inStreak`
- **Problem:** two functions in the same package work out the state from the same stored progress, with different boundaries (`After` vs `!Before`). If the two timestamps are equal, the CLI says "syncing" while `Status()` says offline.
- **Expected outcome:** `persistedState` only maps `stateOf(p)` to its string ("syncing", "offline (retrying)", "not authorized"). There is one derivation, and the existing status-output tests still pass.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | `progress()` turns a failed SyncState read into zero progress, which is then saved | Data stays correct (re-pull is idempotent); it needs a transient read failure. Worth folding into FX-2's edit if that's cheap, but not required |
| PRAC-2 | minor | Head-below-cursor detected only from Push heads; ADR 0035 doesn't say so | Rare recovery case (a worker restored from a backup), not in the ACs, and every way to detect it is a heuristic. Recorded in implementation-notes; feature 7 or ADR housekeeping can qualify the ADR sentence |
| PRAC-3 | minor | A pass that dropped a refused record leaves LastSuccess unchanged; skipped count lost if the pull then fails | Rare (a worker-side INVALID_ARGUMENT); status text only |
| PRAC-4 | minor | A Pull with `more=true` and a `next_seq` that doesn't advance loops forever | Only a compromised pinned worker can do this; an empty page already stops the loop (API reviewer confirmed) |
| PRAC-5 | minor | Unpair leaves the token's bytes in free pages or the WAL | AC-6 is met as written (checked at the row level); `secure_delete` is a hardening option for later |
| SEC-2 | minor | Unrelated indirect modules in go.mod | `go mod tidy` catch-up from existing Wails packages; pinned and hashed |
| API-1 | minor | `PullResponse.more` doc reads as if every page holds a record | Doc wording; can be reworded the next time the proto is touched |
| API-2 | minor | Newer client and older worker disagree on the value cap | No sync worker has been released (spec Rollout: "none are released"), so the scenario can't happen yet. Note the deployment order in feature 7 |
| UX-1 | minor | An unknown subcommand prints no error line | Polish; usage is still shown with exit 2 |
| UX-2 | minor | `status` says "syncing" while the app is closed | The spec's refinement (state derived from stored fields) settles this; a hint line is polish for feature 7's UX |
| UX-3 | minor | No next-step hint after pairing; no prompt when the code is read from stdin | Polish; interim CLI until feature 7's pairing UX |

## Rejected
| ID | Reason |
|---|---|
| none | |

## Learnings candidates
- A certificate-pinning HTTP client needs the `https` scheme enforced at every point where a URL is accepted or stored: the flag parser, the stored-config validator and the transport (redirects included). `http.Transport` silently ignores `TLSClientConfig` for `http://`, so the pin never runs and secrets go out in cleartext. (Stacks: go, any. Applies to: design, review. From SPEC-1 / SEC-1.)
- Spec Observability lines are requirements no AC exercises. Review checks each one against the logger calls; "recovery" and "stopped" lines are the ones that get missed. (Applies to: build, review.)
- Relaxing a server-side limit is wire-compatible, but a client that relies on the new limit and drops what the server refuses needs a stated deployment order (server first). (Applies to: design. From API-2.)
