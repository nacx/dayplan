## Summary

Devices are replicas that push their writes and pull everyone else's, but nothing carried those writes between them yet. This adds the relay: a `SyncService` API and a worker that stores change records and hands them out, never reading or merging them, with device pairing and token authentication over a pinned self-signed TLS certificate. Wiring replicas to it comes next (sync client), then embedding it in the Mac app.

**How:**
- `api/dayplan/sync/v1`: `Push`, `Pull` (seq cursor), `Watch` (head-seq stream with heartbeat), `CreatePairingCode`, `Pair`; its own `/sync/v1` REST prefix and OpenAPI file; no TS client.
- `internal/syncworker`: records compacted on push to the newest per register (a replacement takes a fresh, never-reused seq); 256-bit device tokens and 128-bit pairing/setup codes stored only as SHA-256; the token is checked before the request body is read, and Pair (the only unauthenticated call) has its own 4 KiB-limited handler. A depguard rule keeps it from importing the planner core or store.
- `internal/sqlitedb` extracted from the planner store (open, migrations, transactions) and shared by both; transactions now begin IMMEDIATE so the CLI can write while the worker serves, and new database files are 0600.
- `cmd/dayplan-sync`: the standalone worker with `devices`, `revoke`, `setup-code` and `fingerprint` subcommands. ADR 0034 records the decisions (and amends ADR 0011).

## Review

2 review rounds; 16 findings raised, 4 fixed, 12 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | opus 5.5 | 1, 2 | Every AC traced through the worker, handler, CLI and tests; layering, the sqlitedb extraction, shutdown and cert writes | 1 / 8 / 0 |
| Security | opus 5.5 | 1, 2 | Auth before decode, token and code handling, TLS, file modes, request size limits on the unauthenticated Pair path | 1 / 0 / 0 |
| API | opus 5.5 | 1, 2 | The sync proto against the API conventions, error docs vs real codes, buf lint/format/breaking, OpenAPI | 1 / 1 / 0 |
| UX | sonnet 5.5 | 1, 2 | The `dayplan-sync` CLI: help, exit codes, error messages, output | 1 / 3 / 0 |

### Verdict: **DONE** (round 2, opus 5.5)

> Both round-1 fixes are resolved and verified against the code and connect-go: Pair is capped at 4 KiB on the wire and once decoded, with plain and gzip tests and the error documented, and `--help` lists every command and exits 0. All checks are green, all 31 ACs are met, and no reviewer reported a blocking or major finding.

<details><summary>Deferred items (12)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Shutdown waits 5 s while a Watch stream is open | Only delays exit; fix with a cancelled base context when the Mac app embeds the worker |
| minor | Cert temp file not fsynced; first-start cert generation can race a subcommand | First start only, milliseconds wide |
| minor | An empty or over-64-character code gets INVALID_ARGUMENT, not PERMISSION_DENIED | Format validation only; reveals nothing about codes |
| minor | Pairing codes created by a revoked device stay valid up to 10 minutes | Revocation is defined as deleting the token; bind codes to their creator later |
| minor | No worker-level test of CLI writes from another process during Push/Pair | The sqlitedb two-handle test guards the mechanism and fails without IMMEDIATE |
| minor | The sync OpenAPI declares no bearer security scheme | No precedent (the planner has no auth); the proto docs state it |
| minor | CLI errors and empty results give no next step | Polish |
| minor | No "pin this fingerprint" hint beside the setup code | The Mac app's pairing UI will carry it |
| minor | The Pair wire cap has no test failing with only it removed | Connect's own limit covers plain bodies; kept as defense in depth for gzip |
| minor | A comment says the Pair cap bounds "decode" where connect still streams an over-limit gzip body | Memory is bounded; reword when next touched |
| minor | ADR 0034 describes the Pair cap as body-only | Not wrong, only incomplete |
| minor | The unknown-command error doesn't point to `--help` | Polish |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L37) | Pushed records come back from Pull byte-exact, in order, each with a seq |
| [AC-2](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L81) | Pushing the same record again is skipped: no new seq, original kept |
| [AC-3](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L110) | A newer write replaces its register's record with a higher seq |
| [AC-4](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L149) | An older write is acknowledged but not stored |
| [AC-5](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L174) | A new device pulling from 0 gets exactly the newest record per register |
| [AC-6](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L224) | Pull pages by cursor with a 500 default and a 1000 clamp, every record once |
| [AC-7](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L282) | Pulling past the head returns nothing and keeps the cursor |
| [AC-8](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L300) | A replaced record reaches devices whose cursor is past the old one |
| [AC-9](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L316) | Concurrent pushes never hide a record from a pulling cursor |
| [AC-10](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L379) | Unknown entities and groups are stored and relayed like any other |
| [AC-11](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L393) | One invalid record rejects the whole push and stores nothing |
| [AC-12](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L447) | Push limits: no records, 1001 records or >4 MiB fail INVALID_ARGUMENT; >8 MiB RESOURCE_EXHAUSTED |
| [AC-13](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/records_test.go#L504) | Two writes to one register in one push keep only the newer |
| [AC-14](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/watch_test.go#L42) | Watch opens with the current head and reports new heads, never records |
| [AC-15](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/watch_test.go#L81) | An idle Watch sends heartbeats with the current head |
| [AC-16](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L34) | Calls without a valid token fail UNAUTHENTICATED, even with an invalid body |
| [AC-17](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L61) | A pairing code from a paired device registers a new device with a working token |
| [AC-18](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L99) | Reused, expired or unknown codes fail PERMISSION_DENIED with one message |
| [AC-19](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L124) | A sixth outstanding code invalidates the oldest |
| [AC-20](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L145) | Bad device names fail INVALID_ARGUMENT and keep the code |
| [AC-21](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L177) | Tokens and codes never appear in the data directory's files, in any encoding |
| [AC-22](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L214) | A revoked device's calls and open Watch fail UNAUTHENTICATED (Go API and CLI) |
| [AC-23](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/auth_test.go#L289) | Hub mode registers a device locally, no code, with a working token |
| [AC-24](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/cli_test.go#L44) | A fresh standalone worker prints a setup code that pairs once, typed any way |
| [AC-25](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/cli_test.go#L106) | After the last device is revoked, a restart prints a new setup code |
| [AC-26](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/cli_test.go#L124) | HTTPS only, with a persistent self-signed cert whose printed fingerprint pins |
| [AC-27](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/restart_test.go#L25) | Records, seqs, devices, tokens and codes survive a restart |
| [AC-28](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/cli_test.go#L213) | Defaults: :7443 and the XDG data dir, created 0700 with 0600 files |
| [AC-29](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/cli_test.go#L269) | `devices` lists paired devices while serving; revoking an unknown ID fails |
| [AC-30](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/cli_test.go#L312) | Logs record start-up, pairing and revocation but no token, code or value |
| [AC-31](https://github.com/nacx/dayplan/blob/c942bd638f70e80cb981d4b22bb992f46b032a63/test/acceptance/sync-service/relay_test.go#L24) | The worker and the binary don't depend on the planner core or store |

Also verified manually: a smoke run of `bin/dayplan-sync` (pair with the printed setup code over curl, push, list, revoke while serving) and a launch of the built app on a fresh database (migrated, files 0600). E2E: 401 passed.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
