# Review summary: sync-client

Mode: **lean** (combined reviewer + risk-triggered specialists), 2 rounds of at most 5.

## Round 1 (483fb8f) — FIX
Reviewers: combined, security, api, ux.

| Severity | Found | Fixed | Deferred | Rejected |
|---|---|---|---|---|
| blocking | 1 (SPEC-1 = SEC-1: http:// URL bypassed the pin) | 1 | 0 | 0 |
| major | 2 (SPEC-2 missing log lines, CONS-1 duplicate state derivation) | 2 | 0 | 0 |
| minor | 13 | 1 (PRAC-1, folded in) | 12 | 0 |

Fix: 3313bbc.

## Round 2 (3313bbc) — DONE
Reviewers: combined, ux, security (added: FX-1 fixed a blocking security finding).

| Severity | Found | Fixed | Deferred | Rejected |
|---|---|---|---|---|
| blocking | 0 | – | – | – |
| major | 0 | – | – | – |
| minor | 4 (PRAC-1 re-pair stop line, ARCH-1 ADR https clause, UX-1 URL error echoes user info, UX-2 double usage print) | 0 | 4 | 0 |

## Deferred (all minor)
- Round 2: re-pair logs no "sync stopped" for the old worker; ADR 0035 lacks an "https only" clause; a rejected `--url` echoes user info (redact with `url.Redacted()`); pair usage errors print twice / `--url` help doesn't say https.
- Round 1: head-below-cursor detected only from Push heads (ADR doesn't qualify it); a pass that dropped a refused record keeps LastSuccess unchanged; a Pull with `more` and a non-advancing `next_seq` loops (compromised worker only); unpaired token bytes may linger in free pages/WAL (`secure_delete`); unrelated indirect go.mod lines (tidy catch-up); `PullResponse.more` doc wording; worker-before-client deployment order to state in feature 7; CLI polish (unknown subcommand line, "syncing" while the app is closed, next-step hint / stdin prompt).

## Final checks (3313bbc)
`make check` 0, `make lint` 0, `make test` 0 (all 26 sync-client ACs), `make test-e2e` 401 passed at 483fb8f (no UI/main.go change since), `make breaking` 0; real-app launch check passed.
