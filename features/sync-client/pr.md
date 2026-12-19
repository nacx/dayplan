## Summary

Replicas record their writes in an outbox, can merge other devices' writes, and a sync worker can relay records, but nothing connected a replica to the worker, so two devices never exchanged anything. This adds the sync client and a minimal way to turn it on, and proves the whole loop end to end with two desktops converging through a real worker before the Mac hub and Android build on it.

**How:**
- `internal/adapter/syncclient`:
  - It pushes the outbox in chunks and acks what the worker stored.
  - It pulls after a persisted cursor and checks each record (`core.CheckRemoteWrite`), skipping invalid ones and applying the rest per replica with `ApplyRemote`.
  - One loop drives it: a 2 s pairing poll, a push 300 ms after local changes, `Watch` with a watchdog, and one backoff (1 s → 5 min, jitter).
  - Calls use an https-only HTTP client pinned to the worker's certificate fingerprint.
  - It reaches storage through its own ports that `*sqlite.Store` satisfies. These are wired by `main`, and ADR 0035 amends ADR 0003 to allow them.
- `dayplan sync pair | status | unpair` subcommands:
  - They are the interim enablement until the pairing UX.
  - Migration 0009 keeps the pairing, cursor and status in the replica's database.
  - Pairing makes the file `0600` and re-enqueues every register, so the first sync pushes the whole replica.
- Worker limits:
  - A value may be as large as a valid task can encode to (`domain.MaxGroupValue`, now the tight worst case, + 8 KiB).
  - A Pull page ends before 4 MiB of values.
- Extracted into shared code:
  - the pinned client and bearer interceptor (from the test harness);
  - the random-history property driver (`harness.History`, from apply-remote's convergence test).

## Review

2 review rounds; 18 distinct findings raised, 4 fixed, 14 deferred, 0 rejected (one finding was raised by two reviewers).

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2 | Every AC traced through the client, store and worker changes; ports against ADR 0035; duplication; loop and error handling | 4 / 6 / 0 |
| Security | Opus 5.5 | 1, 2 | Pinned TLS and bearer handling, pairing failover, secrets at rest and in output, untrusted pulled records, go.mod | 1 / 1 / 0 |
| API design | Opus 5.5 | 1 | The `sync.proto` value cap and Pull byte budget, `buf lint`/`breaking`, how the client uses Push/Pull/Watch/Pair | 0 / 2 / 0 |
| UX | Sonnet 5.5 | 1, 2 | The `dayplan sync` commands' flags, messages, exit codes and status output, run against a scratch database | 0 / 5 / 0 |

Round 1 fixed:
- An `http://` worker URL skipped the certificate pin, which would send the pairing code and token in clear. Worker URLs are now https only, enforced at the flag, the store and the transport.
- The missing "sync recovered" and "sync stopped" log lines.
- A duplicated state derivation in the CLI.
- A failed progress read that could be saved as zero progress.

### Approver verdict: **DONE** (round 2, Opus 5.5)

> All three round-1 fix items are resolved in the code, each with its own test. Security confirmed the https-only fix independently. Checks are green, all 26 ACs are met, and every remaining finding is minor polish.

<details><summary>Deferred items (14)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Re-pairing while running logs no "sync stopped" for the old worker | Spec met on Stop and unpair; one line when `loop.go` is next touched |
| minor | ADR 0035 doesn't state worker URLs are https only | ADR housekeeping, next ADR edit |
| minor | A rejected `--url` echoes any embedded password | The user's own input, never stored or dialled; redact when next touched |
| minor | Pair usage errors print twice; `--url` help doesn't say https | Polish for the pairing UX |
| minor | A worker behind the cursor is detected only from Push heads | Rare restore case; Watch heads can be stale |
| minor | A pass that dropped a refused record keeps the last-sync time | Rare worker-side refusal; status text only |
| minor | A Pull with `more` and a non-advancing cursor loops | Only a compromised pinned worker; an empty page already stops it |
| minor | Unpaired token bytes may remain in free pages or the WAL | Met at the row level; `secure_delete` later |
| minor | Unrelated indirect modules in go.mod | `go mod tidy` catch-up from existing Wails packages |
| minor | `PullResponse.more` doc reads as if every page holds a record | Wording, next proto edit |
| minor | A newer client and an older worker disagree on the value cap | No worker is released; state the deployment order (worker first) with the hub |
| minor | Unknown `dayplan sync` subcommand prints no error line | Polish; usage and exit 2 are shown |
| minor | `status` says "syncing" while the app is closed | State derived from stored fields, as specified; hint later |
| minor | No next-step hint after pairing; no prompt when reading the code from stdin | Polish for the pairing UX |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L36) | `dayplan sync pair` with a setup code pairs, prints the device ID and URL, never the token; status shows the pairing |
| [AC-2](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L92) | A fingerprint mismatch fails without sending anything; the code still pairs afterwards |
| [AC-3](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L114) | An unknown, used or expired code is refused and nothing is stored |
| [AC-4](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L194) | An unreachable worker fails pairing and nothing is stored |
| [AC-5](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L219) | The code can come from standard input; the second of two URLs is used when the first is down |
| [AC-6](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L240) | Unpair keeps tasks and pending writes and removes the token |
| [AC-7](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L283) | Status works without the app running, from what the last run recorded |
| [AC-8](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/convergence_test.go#L37) | Live edits on one desktop show on the other within 5 s, with a `sync:` origin |
| [AC-9](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/convergence_test.go#L98) | Two desktops with existing data end up with the union after pairing |
| [AC-10](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/convergence_test.go#L137) | Edits made while the worker is down converge after it returns, without a restart |
| [AC-11](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/convergence_test.go#L182) | Concurrent edits of the same task and links converge |
| [AC-12](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/convergence_test.go#L217) | A restarted desktop continues from its saved cursor and applies nothing twice |
| [AC-13](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/convergence_test.go#L270) | After a worker restart both clients reopen Watch and edits flow again within 5 s |
| [AC-14](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/mechanics_test.go#L34) | Once converged, the outbox is empty and no pushes happen while idle |
| [AC-15](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/mechanics_test.go#L65) | A new task reaches the worker within 2 s |
| [AC-16](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/mechanics_test.go#L83) | A backlog over 1000 writes and 4 MiB is pushed in several requests |
| [AC-17](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/mechanics_test.go#L120) | Notes at the largest encodable size sync; the worker accepts exactly its limit and refuses one byte more |
| [AC-18](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/mechanics_test.go#L149) | Malformed, non-UUID-replica and encrypted records are skipped, counted and logged without values |
| [AC-19](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/lifecycle_test.go#L32) | While the worker is unreachable, retries back off (at most 8 in 30 s, growing gaps) |
| [AC-20](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/lifecycle_test.go#L102) | A revoked device stops making requests; re-pairing delivers its pending edits |
| [AC-21](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/lifecycle_test.go#L161) | A running app starts and stops syncing within 5 s of pair and unpair from another process |
| [AC-22](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/lifecycle_test.go#L197) | Stop returns within 1 s mid-push, with nothing lost or duplicated |
| [AC-23](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/lifecycle_test.go#L231) | `SyncOnce` empties the outbox and applies waiting records, or reports the failure |
| [AC-24](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/commands_test.go#L340) | Pairing makes an old 0644 database 0600; no output or log holds the token or code |
| [AC-25](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/endtoend_test.go#L29) | Two desktops converge through the built `dayplan-sync` binary |
| [AC-26](https://github.com/nacx/dayplan/blob/3313bbc0e6b46fbad23b8d7a966c9b6146f0ccbc/test/acceptance/sync-client/endtoend_test.go#L63) | Random histories on 2–3 desktops with outages and restarts converge over the network |

A by-hand check of the real app also passed (pair via the app binary, sync within 1 s, unpair picked up in 2 s, clean quit, no secrets in logs).

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
