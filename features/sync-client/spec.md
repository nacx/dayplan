# Sync client wiring replicas to the worker, with a desktop-to-desktop e2e
Source: mobile roadmap feature 6 · ADRs 0029, 0030, 0032, 0033, 0034 · Size: large · Format: full

## Problem
Each dayplan replica now records its group writes in an outbox (sync-store), can merge other devices' writes
(`ApplyRemote`, apply-remote), and a sync worker can relay records between devices (sync-service). Nothing
connects a replica to the worker yet, so two devices never exchange anything. Until a real client moves records
both ways over the network, the sync design is unproven end to end, and the Mac hub (7) and Android (9+) have
nothing to build on.

## Goals
- A **sync client** that connects one replica to one worker: it pushes the local outbox, pulls other devices'
  records into the replica, and keeps itself current while the app runs.
- **Pairing as a client**: given a worker URL, its certificate fingerprint and a setup or pairing code, the
  desktop registers with the worker and remembers the pairing (device token, worker URLs, pinned fingerprint,
  cursor) in its own database, so syncing survives restarts.
- A minimal way to **turn sync on and off** on a desktop: `dayplan sync pair | status | unpair` subcommands of the
  app binary. The running app picks changes up within seconds.
- **Status**: paired or not, last successful sync, last error, pending writes, skipped records, through a Go API
  (usable from gomobile later) and `dayplan sync status`.
- Proof that **two desktops converge** through a worker, across offline periods, restarts and concurrent edits,
  over real pinned HTTPS.

## Non-goals
- Any UI: the "last synced" display, the quiet notice after a day of failures, the pairing screen, QR codes
  (feature 7).
- Hub mode (the worker embedded in the Mac app), mDNS/Bonjour discovery, Tailscale names (feature 7).
- Creating pairing codes from the desktop CLI to add another device (feature 7's pairing UX; the worker's
  `CreatePairingCode` is used only by tests here).
- Phone triggers: foreground, WorkManager, the gomobile bridge itself (Android, 9+). The client API is kept
  usable from gomobile, nothing more.
- End-to-end encryption: values travel as plaintext with key ID 0 (feature 17). The client keeps one place where
  sealing and opening a value will go.
- Device revocation from the desktop, key rotation, recovery codes.
- Reminders across devices (feature 8).

## Users & scenarios
- **One person, two Macs** (e.g. work and home), running a standalone `dayplan-sync` on a home server.
  1. On first start, the worker prints its setup code and fingerprint. On Mac A the person runs
     `dayplan sync pair --url https://home:7443 --fingerprint <fp> --code <setup code>`.
  2. To add Mac B, a pairing code is created on the worker (until feature 7 adds the UX, with test tooling or a
     later CLI), and B runs the same command with it.
  3. Both Macs already had tasks: after pairing, each sees the union of both.
  4. The person edits on A, and B shows the change within seconds while both run. They edit on a laptop on a
     plane, and it catches up when it is back online.
- **Developers of features 7–9** use the client's Go API: one sync pass (`SyncOnce`), continuous syncing
  (`Start`/`Stop`) and `Status`.

## Behavior

### Commands (`dayplan sync …`, the app binary, against the app's database: `DAYPLAN_DB` or the default path)
- `dayplan sync pair --url <url> [--url <url>…] --fingerprint <hex> [--code <code>] [--name <device name>]`
  - Connects to the first URL that answers, verifies the worker's certificate against the fingerprint (the hex
    SHA-256 of the DER certificate, case-insensitive), and calls `Pair`. Nothing is sent before the fingerprint
    matches.
  - When `--code` is omitted, the code is read from standard input, so it needn't sit in shell history.
  - `--name` defaults to the machine's host name.
  - On success it stores the pairing, prints the device ID and the worker URL that answered, and exits 0. It never
    prints the token.
  - Pairing again (to the same or another worker) replaces the stored pairing and resets the cursor. The replica's
    whole current state is pushed again on the next sync.
  - On any failure, nothing is stored and an existing pairing is kept. Each failure gets its own message and a
    non-zero exit: an unreachable worker, a fingerprint mismatch, a refused code, an invalid name or code.
- `dayplan sync status` prints:
  - paired or not; when paired, the worker URLs, device ID and pinned fingerprint;
  - the state: syncing, offline (retrying) or not authorized;
  - the last successful sync time and the last error (time and message);
  - pending local writes, the cursor, and skipped records.

  It exits 0 whether or not the desktop is paired, and works while the app is running or not.
- `dayplan sync unpair` forgets the token, URLs, fingerprint and cursor. Local data and the outbox stay. It exits
  0, also when the desktop was not paired.
- With no `sync` subcommand, `dayplan` starts the app as today.

### Syncing (the app, while running and paired)
- **On start, and within ~5 s of a pairing appearing**, the client syncs: it pushes, then pulls until the worker
  has nothing more, then opens `Watch`.
- **Push**:
  - It sends the outbox in requests within the worker's limits (≤ 1000 records, ≤ 4 MiB each) and acks each
    request's writes once the worker confirms them.
  - A write changed again after it was read stays in the outbox and goes in a later push.
  - After a local write, a push happens within 2 s while online. Writes in a burst are batched.
  - The first sync after pairing pushes every register of the replica, not only the pending outbox.
- **Pull**:
  - It pulls pages after its cursor until `more` is false, and applies each page to the replica, grouped by source
    replica (`ApplyRemote`).
  - The cursor is saved after each applied page.
  - Records this replica pushed itself come back and change nothing.
  - Applied changes reach the planner's change stream with the `sync:` origin, so the open UI updates in place.
- **Watch**: while it is open, a head above the cursor triggers a pull. When the stream ends for any reason other
  than an auth failure, the client opens it again with backoff.
- **Failures**:
  - Network errors, timeouts and server errors are normal. The client retries with exponential backoff from about
    1 s up to 5 min, with jitter, and resets it after a success.
  - Local edits keep working throughout.
  - The last error is recorded once per failure streak, not once per retry.
- **Not authorized** (`UNAUTHENTICATED`, e.g. the device was revoked): the client stops talking to the worker,
  with no retry loop. Status says the device is not authorized. Local data, the outbox and the pairing stay, and
  pairing again resumes syncing.
- **Invalid records**:
  - A pulled record the replica rejects is skipped on its own, and the rest of its page is still applied. This
    covers an invalid write, a non-UUID replica, and a key ID other than 0 until feature 17.
  - It is logged with its entity, ID, group and replica, never its value. The status's skipped count goes up, and
    the cursor moves past it.
- **Unpair while running**: within ~5 s, the client closes `Watch` and stops all requests.
- **Stop** (app quit): the client stops within 1 s. Anything in flight is retried on the next start, and nothing
  is lost or applied twice.

### Client API (Go, gomobile-friendly: plain types, no channels in signatures)
- `SyncOnce(ctx) error`: one full pass (push everything pending, pull until done). It returns the failure, if any.
- `Start()` / `Stop()`: continuous syncing as above. `Stop` returns within 1 s.
- `Status() Status`: paired, state, last success time, last error (time and message), pending count, cursor,
  skipped count.

### Worker change (sync-service)
- The largest record value grows from 64 KiB to **520 KiB** (`domain.MaxGroupValue`, 512 KiB, plus headroom for
  the encryption that feature 17 adds), so every valid local write can sync. Request limits are unchanged: a single
  record of the new maximum fits in one push.

### Refinements accepted at the design gate
- A Pull page also ends early, with `more` set, before its values exceed 4 MiB. It always holds at least one record.
- `SyncOnce` returns an error (`ErrRunning`) while continuous syncing is running.
- `dayplan sync status` derives the state from the persisted fields.
- A push the worker refuses as invalid isolates the refused record. The rest keeps syncing, and the last error names the
  register (never the value).
- A worker head below the stored cursor (a worker restored from an older backup) resets the cursor to 0.
- Pair moves to the next URL only when the request was never sent. It sends no stored token, and it validates the code
  and name before dialing.
- The default device name is the host name, trimmed, with control characters removed, at most 64 characters.

## Acceptance criteria

Unless stated otherwise, "two desktops" means two replicas with their own database files and real sync clients,
connected through one worker over pinned HTTPS. "Converged" means that both replicas' stored registers are
identical, and that their effective state is equal through the planner API (tasks per day, links, reminders,
series).

**Pairing and commands**
- **AC-1** Pair with a setup code
  Given a fresh worker showing a setup code and fingerprint, and an unpaired desktop,
  When `dayplan sync pair --url <worker> --fingerprint <fp> --code <setup code>` runs,
  Then it exits 0 and prints a device ID and the worker URL, never the token; and `dayplan sync status` reports
  paired, with that URL, device ID and fingerprint.
- **AC-2** Fingerprint mismatch sends nothing
  Given a running worker and a valid pairing code,
  When pair runs with a different fingerprint,
  Then it exits non-zero with a message naming the fingerprint mismatch, status stays unpaired, and the same code
  then pairs successfully with the right fingerprint (it was never sent).
- **AC-3** Refused code
  Given a running worker,
  When pair runs with an unknown, used or expired code,
  Then it exits non-zero with a message saying the code was refused, and nothing is stored (an existing pairing
  is kept).
- **AC-4** Unreachable worker
  Given no worker listening at any of the given URLs,
  When pair runs,
  Then it exits non-zero with a message saying the worker couldn't be reached, and nothing is stored.
- **AC-5** Code from standard input, several URLs
  Given a running worker reachable only at the second of two `--url`s,
  When pair runs without `--code` and the code is written to its standard input,
  Then pairing succeeds and the printed URL is the second one.
- **AC-6** Unpair
  Given a paired desktop with tasks and pending writes,
  When `dayplan sync unpair` runs,
  Then it exits 0, status reports unpaired, the tasks and pending writes are still there, and the database no
  longer contains the token.
- **AC-7** Status without the app
  Given a paired desktop whose app is not running,
  When `dayplan sync status` runs,
  Then it prints the last successful sync time, last error, pending count, cursor and skipped count recorded by the
  last run, and exits 0. Unpaired, it prints that and exits 0.

**Convergence**
- **AC-8** Live edits reach the other desktop
  Given two paired desktops running,
  When a task is created, edited, moved, completed, linked and deleted on A,
  Then each change is visible on B through the planner API within 5 s, and B's change stream emits it with a
  `sync:` origin.
- **AC-9** Existing data merges on pairing
  Given desktop A with tasks paired to an empty worker, and desktop B with other tasks not yet paired,
  When B pairs and both sync,
  Then both desktops have converged and show the union of both task sets.
- **AC-10** Offline edits catch up
  Given two paired desktops running,
  When the worker becomes unreachable, both desktops edit (different tasks and the same task), and the worker
  comes back,
  Then without a restart both desktops converge within 10 s of the worker returning, status showed an error while
  it was down, and status shows a newer last successful sync and an empty last-error state afterwards.
- **AC-11** Concurrent edits converge
  Given two paired desktops,
  When both edit the same task's fields, day and status, and the links among three tasks, between syncs,
  Then after both sync they have converged (registers identical, same effective state).
- **AC-12** Restarts keep the position
  Given a paired desktop B that has synced,
  When B's app stops, A makes edits, and B starts again,
  Then B receives A's edits, B's cursor after the restart continues from where it was saved (it doesn't pull from
  0), and nothing is applied twice (B's own effective state is unchanged by re-delivered records).
- **AC-13** Worker restart and Watch
  Given two paired desktops running,
  When the worker restarts on the same data,
  Then both clients reopen `Watch` by themselves, and an edit made on A after the restart reaches B within 5 s.

**Push and pull mechanics**
- **AC-14** Outbox drains and stays quiet
  Given two paired desktops that have converged,
  When nobody edits for 10 s,
  Then both report 0 pending writes and neither sends a `Push` in that time (no echo of pulled records).
- **AC-15** Push follows local writes
  Given a paired desktop running with `Watch` open,
  When a task is created,
  Then the worker has stored its records within 2 s.
- **AC-16** Large backlogs are split
  Given a desktop with more than 1000 pending writes, totalling more than 4 MiB,
  When it syncs,
  Then every write reaches the worker over several pushes, none is refused, and the other desktop converges.
- **AC-17** Large values sync *(amended at build: the caps are derived, see settled.md)*
  Given a task whose notes make its value the largest a group can encode to (`domain.MaxGroupValue`, 100,000
  characters each escaped to 6 bytes),
  When the desktops sync,
  Then the other desktop shows the same notes. And the worker accepts a value of exactly its limit
  (`domain.MaxGroupValue` + 8 KiB) and refuses one byte more with `INVALID_ARGUMENT`.
- **AC-18** Invalid records are skipped
  Given a worker holding, between valid records from desktop A, a record with a malformed value, one with a
  non-UUID replica, and one with key ID 1,
  When desktop B pulls,
  Then A's valid records are applied, the three are skipped, B's cursor is past all of them, status counts 3
  skipped records, and the log names them without their values.

**Failures and lifecycle**
- **AC-19** Backoff while offline
  Given a paired desktop whose worker is unreachable,
  When 30 s pass,
  Then the client has tried at most 8 times, the attempts are spaced increasingly (each gap at least the previous
  one, give or take the jitter), and the last error is recorded once.
- **AC-20** Revoked device stops
  Given a paired desktop running,
  When its device is revoked on the worker,
  Then within 35 s status reports not authorized, the client sends no further requests over the next 30 s, local
  edits still succeed and stay pending; and after `dayplan sync pair` with a new code, the pending edits reach the
  other desktop.
- **AC-21** Live pairing pickup
  Given the app running unpaired with local tasks,
  When `dayplan sync pair` runs in another process,
  Then within 5 s the running app starts syncing and the worker has its tasks; and when `dayplan sync unpair` then
  runs, within 5 s the app sends no more requests.
- **AC-22** Stop is prompt and safe
  Given a client in continuous sync with a push in flight,
  When `Stop` is called,
  Then it returns within 1 s, and after `Start` again (or a new client on the same database) the desktops still
  converge with nothing lost or duplicated.
- **AC-23** SyncOnce
  Given a paired desktop with pending writes and records waiting on the worker,
  When `SyncOnce` is called,
  Then when it returns nil, the outbox is empty and every waiting record is applied. With the worker unreachable it
  returns an error and status records it.

**Security**
- **AC-24** Secrets at rest and in output
  Given a desktop database created with mode 0644 (before ADR 0034),
  When the desktop pairs,
  Then the database file is 0600; and no output of `pair`, `status` or `unpair`, and no app log line, contains the
  device token or the code.

**End to end**
- **AC-25** Standalone binary
  Given the built `dayplan-sync` binary started on a temporary data dir,
  When desktop A pairs with the printed setup code, a pairing code is created for B, B pairs with it, and both edit,
  Then they converge.
- **AC-26** Random histories converge over the network
  Given 2–3 desktops with skewed clocks running random edit histories (apply-remote's generator), with random
  offline periods and client restarts, over the real worker,
  When all come back online and sync until quiet,
  Then they have converged. The budget is at least 6 histories in about 30 s with `-race`, with
  `DAYPLAN_PROP_N`/`DAYPLAN_PROP_SEED` knobs to run more or replay one.

## Edge cases & errors
| Case | Where |
|------|-------|
| Wrong fingerprint, refused/expired/used code, unreachable worker at pair | AC-2, AC-3, AC-4 |
| Invalid name or malformed code at pair | AC-3 behaviour (non-zero, nothing stored); message distinct |
| Pairing again while paired (same or other worker) | Behavior → pair; AC-9 covers the full-state push |
| Worker down, network flaps, Watch drops | AC-10, AC-13, AC-19 |
| Revoked token / worker data reset | AC-20 |
| Records > 1000 or > 4 MiB pending | AC-16 |
| A value at the domain maximum | AC-17 |
| Malformed record, non-UUID replica, encrypted record (key ID ≠ 0) | AC-18. Feature 17 must re-pull encrypted records it skipped before (it resets the cursor) |
| Own records pulled back | AC-12, AC-14 |
| A crash between push and ack, or between apply and cursor save | AC-22 (re-push and re-apply are idempotent) |
| Pair or unpair while the app runs | AC-21 |
| CLI and app writing the same database at once | AC-21 (both processes; transactions wait, never fail) |
| Pull returns records of groups this version doesn't know | apply-remote holds them (existing); nothing new |
| Clock skew between desktops | AC-26 |
| Database created before 0600 files | AC-24 |

## Open questions
None.

## Rollout & migration
- A new store migration adds the pairing (URLs, fingerprint, device ID, token), the cursor and the persisted
  status. Existing databases upgrade in place, and stay unpaired until `dayplan sync pair` runs. Design checks the
  migration number against in-flight features.
- A desktop that is never paired behaves exactly as today. It makes no network calls, and its outbox keeps growing
  (by one row per register at most, as today).
- The worker's value limit rises from 64 KiB to 520 KiB. This is a relaxation, compatible with existing clients
  (none are released).
- `docs/architecture.md` gains the sync-client adapter in its dependency table, and ADR 0030/0034 are amended
  where this feature decides the client's storage and triggers.

## Observability & success metrics
- `slog` lines in the app log:
  - pairing changes picked up (paired with a URL, or unpaired);
  - sync started and stopped;
  - the first error of each failure streak, and recovery;
  - not authorized;
  - each skipped record (entity, ID, group, replica).
- At debug level, push and pull counts per pass.
- Never tokens, codes or values.
- Persisted status, readable by `dayplan sync status`, is the success signal. No metrics endpoint.
- Success: AC-25 and AC-26 pass in CI (`make test`), and two real desktops converge in manual use.

## Security & privacy considerations
- **Trust**: the worker is trusted only through the pinned certificate fingerprint (no CA trust, no hostname
  check). The pin applies to every stored URL, and a mismatch aborts before any request is sent, so codes and
  tokens never reach an impostor.
- **Secrets at rest**: the device token lives in the replica's database, which is made 0600 on pairing. The
  database directory is already 0700.
- **Secrets in transit and output**: the token and codes appear in no output or log. The code can be passed on
  standard input instead of a flag.
- **Untrusted input**: pulled records are untrusted (any paired device, or a compromised worker, can send
  anything). They pass `ApplyRemote`'s validation, and invalid ones are skipped (AC-18). Size limits are
  enforced before decoding.
- **Plaintext values**: until feature 17, the worker can read the values. This is accepted for this feature (the
  user's own worker), and noted in status/docs as plaintext.
