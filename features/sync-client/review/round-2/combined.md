## Reviewer: combined
## Scope checked
- Read the round-2 context pack, `diff.patch` (483fb8f..3313bbc), `checks.md`, the round-1 verdict, spec Observability (lines 312-313), and ADR 0035/0030 on URLs and pinning.
- Read the surrounding code: `loop.go` (loop, runPass, progress), `client.go` (record, inStreak, stateOf, Status), `session.go` (url/call locking) and `fakes_test.go` (serve over TLS).
- Ran `go test -race -count=1 ./internal/adapter/syncclient/ ./internal/core/ ./internal/store/sqlite/`. All three packages pass.
- Grepped every place a worker URL is accepted or stored: the `CheckWorkerURL` call sites, `Store.Pair`, `newSession`, and `PairResponse` (it carries no URLs).
- Security and UX are owned by the specialists this round. I only checked the FX-1 mechanics.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1..AC-26 | met (carried over from round 1, no regression) | This round only touches URL validation, logging, the progress-read error path and the `persistedState` mapping. `make test` passes all 26 sync-client acceptance ACs at 3313bbc. The sync-service AC-26 TLS test was adapted to reach the wrapped `*http.Transport` through `Unwrap`. |

Earlier fix items:
- **FX-1: resolved.**
  - `core.CheckWorkerURL` requires an https scheme (url.Parse lowercases it) and a host. It refuses user info, a query (including a bare `?` via ForceQuery), a fragment and an opaque URL. Errors wrap ErrInvalid.
  - Three points enforce it:
    - `urlList.Set`: a flag parse error, so exit 2 and stderr names `-url`.
    - `validPairing`: `Store.Pair` refuses with ErrInvalid.
    - `httpsOnly.RoundTrip`: it wraps the pinned transport, so redirects go through it too, since `http.Client` sends every hop through Transport. It closes the body and refuses before dialing.
  - Each point has a test:
    - `TestPairRefusesNonHTTPSURLs` uses a local listener and asserts zero accepts and nothing stored.
    - `TestPairRejectsInvalid` has an "http URL" case, with the bad URL second in the list.
    - `TestPinnedHTTPClientRefusesHTTP` checks for errNotHTTPS and zero server hits.
  - No other path takes in a URL.
- **FX-2: resolved.**
  - `record` logs Info "sync recovered" with the worker when the progress before the pass was in a streak. A pass that drops a refused write skips `record`, so it doesn't log a false recovery.
  - The loop's deferred exit logs Info "sync stopped" with the worker when `cur != nil`. The unpair path clears `cur` first, so it isn't logged twice.
  - `session.url()` takes the session mutex, so there is no race with the Watch goroutine.
  - `TestLoopLogsRecoveryAndStop` matches the exact `msg="sync stopped"` (not the ": unpaired" variant) and checks that no token appears.
- **FX-3: resolved.** `persistedState` now only maps `stateOf(p)`, so the state is worked out in one place. The status-output tests still pass.
- **Deferred PRAC-1 was also fixed.**
  - `progress()` now returns its error, and `runPass` skips the pass and schedules a backoff retry instead of saving zero progress.
  - The Watch-unauthorized branch skips `record` on a read failure but still parks. The next reconcile unparks from the stored progress, and the next pass records the 401 itself, so nothing is lost.

### PRAC-1 [minor] Changing the pairing ID swaps sessions without a "sync stopped" line for the old worker
- Where: `internal/adapter/syncclient/loop.go`, reconcile, `case cur == nil || cur.deviceID != ...`, which calls `end()` and then logs "sync started".
- Rule: spec Observability, "sync started and stopped".
- Evidence: re-pairing while the app runs logs only "sync started" for the new pairing. The swap is implied, and the spec is met for the Stop and unpair exits that FX-2 named.
- Fix: optional. Log "sync stopped" (old worker) before `end()` in that case.

### ARCH-1 [minor] ADR 0035 doesn't state that worker URLs must be https
- Where: `docs/adr/0035-sync-client.md:64` ("pin the certificate fingerprint on every URL").
- Rule: an ADR states the mechanism the code enforces.
- Evidence: https-only is now enforced at three points. The code comment on `CheckWorkerURL` cites ADR 0035, but the ADR has no such sentence.
- Fix: add one clause, for example "worker URLs are https only (flag, store and transport refuse others)". This is housekeeping, not a deviation from the ADR.

No blocking or major findings. CONS: `CheckWorkerURL` is the single shared validator and sits in core next to `Pairing`. It replaces the two old empty-string checks, and no other copy exists. TEST: each guard has its own test.

## Learnings candidates
- A certificate-pinning client wraps its `http.Transport` in a scheme-checking RoundTripper rather than relying on validating the URL alone. Redirects pass through the wrapper, so the check covers every hop. Tests that need the inner transport reach it through an `Unwrap()` method. (Stacks: go. Applies to: build, review. From FX-1.)
