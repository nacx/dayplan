# Review summary: sync-service

Mode: **lean** (combined reviewer + risk-triggered specialists), 2 rounds of at most 5.

## Round 1 — FIX (HEAD ebeaf11)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 0 | 1 (TEST-1) | 5 (PRAC-1, PRAC-2, API-adjacent, SEC-adjacent, TEST-2) |
| security | 0 | 0 | 1 (SEC-1) |
| api | 0 | 0 | 2 (API-1, API-2) |
| ux | 0 | 1 (UX-1) | 2 (UX-2, UX-3) |

Fixed in c942bd6: **FX-1** (TEST-1 + SEC-1 + API-1: Pair capped at 4 KiB on the wire and decoded, own handler, documented, plain+gzip tests) and **FX-2** (UX-1: `--help` lists commands, exits 0). Deferred: 8 minors. Rejected: none.

## Round 2 — DONE (HEAD c942bd6)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 0 | 0 | 3 (TEST-1, SEC-adjacent, ARCH-1) |
| security (added: the fix touched the unauthenticated Pair path) | 0 | 0 | 0 |
| api | 0 | 0 | 0 |
| ux | 0 | 0 | 1 (UX-1) |

## Deferred
| ID | Title |
|---|---|
| r1 PRAC-1 | Shutdown waits 5 s while a Watch is open (cancel handler contexts on shutdown; matters for hub mode, feature 7) |
| r1 PRAC-2 | Cert temp file not fsynced; first-start cert generation can race a subcommand |
| r1 API-adjacent | Empty / >64-char code → INVALID_ARGUMENT rather than PERMISSION_DENIED (format only) |
| r1 SEC-adjacent | Pairing codes created by a revoked device stay valid ≤ 10 min (bind codes to creator later) |
| r1 TEST-2 | No worker-level two-process test (sqlitedb test guards the mechanism) |
| r1 API-2 | Sync OpenAPI declares no bearer securityScheme |
| r1 UX-2 | CLI errors/empty results give no next step |
| r1 UX-3 | No "pin this fingerprint" hint beside the setup code (feature 7 UI) |
| r2 TEST-1 | Wire cap (MaxBytesReader) has no test failing with only it removed (connect's limit covers plain bodies) |
| r2 SEC-adjacent | Comment says "decode" where connect still streams an over-limit gzip body; reword to "buffer" |
| r2 ARCH-1 | ADR 0034 / design describe the Pair cap as body-only |
| r2 UX-1 | Unknown-command error doesn't point to --help |

## Final checks
make lint, make test (unit -race incl. ./cmd/..., acceptance: 31/31), make check, make breaking (vs origin/mobile), make build-sync, make build, make test-e2e (401 passed, @perf excluded) — all green; real app and binary smoke-run.
