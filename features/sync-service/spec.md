# SyncService API and the relay worker
Source: [ADR 0030](docs/adr/0030-sync-transport-and-pairing.md), mobile roadmap feature 5 · Size: large · Format: full

## Problem
ADR 0029 makes every device a replica that pushes its group writes and pulls everyone else's, and
ADR 0032 gives each replica an outbox of those writes. Nothing yet carries them between devices,
which are rarely online at the same time. ADR 0030 decides that a **sync worker** relays them: it
stores change records and hands them out, and only the user's paired devices may use it. That worker
and its API don't exist.

## Goals
- A new Connect API, `SyncService` in `api/dayplan/sync/v1`, separate from `PlannerService`, with
  `Push`, `Pull`, `Watch`, `CreatePairingCode` and `Pair`.
- A **relay** worker package: SQLite storage of records numbered by arrival (`seq`), compacted to the
  newest record per register, so `Pull(0)` returns current state, not history. It never merges,
  validates or interprets record values, and never imports `internal/core` or `internal/store`
  (enforced by lint).
- Device authentication: one-time pairing codes and device tokens, stored only as hashes. Every call
  except `Pair` needs a valid device token.
- TLS with the worker's own self-signed certificate, persisted, with a fingerprint devices can pin.
- Two hosts of the same package: a Go API for **hub mode** (embedding is wired in feature 7) and a
  minimal standalone binary, `cmd/dayplan-sync`.
- A record format that already carries a key ID and treats the value as opaque bytes, so end-to-end
  encryption (feature 17) changes nothing on the worker.

## Non-goals
- The sync client and wiring replicas (core + store) to the worker: feature 6.
- Embedding the hub in the Mac app, mDNS/Bonjour, the pairing QR code and any UI: feature 7.
- Reminders across devices: feature 8. Encryption of values and key rotation: feature 17.
- Cloud deployment, Litestream backups, CA-issued certificates: feature 18.
- A revocation RPC or UI, metrics or health endpoints, certificate rotation.
- Checking that a pushed record's replica belongs to the pushing device (all paired devices are the
  same user's and equally trusted).

## Users & scenarios
- **A device (replica)**, through the generated client: pairs once, then pushes its outbox, pulls from
  its cursor, and watches for new records while running.
- **The Mac app (hub mode)**, through the worker's Go API: hosts the worker, registers itself as the
  first device without a code, and lists or revokes devices.
- **A person running a home server**: starts `dayplan-sync`, reads the setup code and fingerprint from
  its output, and lists or revokes devices from the command line.

Scenarios: the first device registers; a second device pairs with a code from the first and
bootstraps with `Pull(0)`; devices push concurrently while others pull and watch; a lost device is
revoked; the worker restarts and nothing is lost.

## Behavior

### Records
A record has routing metadata in clear and an opaque value:

| field | meaning | rules |
|---|---|---|
| entity | entity kind (`task`, `link`, …) | 1–256 bytes; unknown kinds are accepted |
| entity_id | entity ID (`domain.PairID` for links) | 1–256 bytes |
| group | field group | 1–256 bytes; unknown groups are accepted |
| stamp | wall (ms), counter, replica | `domain.ValidStamp` (wall in 1..`MaxStampWall`); replica 1–256 bytes |
| schema_version | the value's schema version | ≥ 1 |
| key_id | uint32; 0 = the value is plaintext | stored and returned unchanged, never interpreted |
| value | opaque bytes | ≤ 64 KiB; may hold any bytes |
| seq | assigned by the worker on store (Pull only) | — |

The fields map 1:1 to `core.GroupWrite` (Entity, ID, Group, Value, Version, Stamp), plus key ID.
A **register** is (entity, entity_id, group).

### Push
- Takes 1–1000 records, ≤ 4 MiB per request. Any invalid record or limit breach rejects the whole
  request with `INVALID_ARGUMENT`, and nothing is stored. A request over 8 MiB is refused by the
  transport with `RESOURCE_EXHAUSTED` (amended at design).
- Records are applied in request order, all in one transaction. For each record:
  - no stored record for its register, or the stored stamp is **older** (`domain.Stamp` order: wall,
    counter, replica) → it replaces the stored one and gets a fresh `seq`, above every seq ever
    assigned;
  - the stored stamp is **equal or newer** → acknowledged and skipped (a duplicate or a stale write);
    nothing changes and no seq is used.
- Returns `head_seq`: the highest seq stored on the worker after the push.
- `seq` is never reused, across compaction and restarts.

### Pull
- `Pull(after_seq, page_size)` returns the stored records with `seq > after_seq`, in increasing seq
  order, at most `page_size` of them. `page_size` 0 means 500; above 1000 is clamped to 1000.
- It also returns `next_seq` (the seq of the last record returned, or `after_seq` when none) and
  `more` (true when records with a seq above `next_seq` exist).
- `after_seq` beyond the head returns no records and `next_seq = after_seq`.
- A record replaced by a newer one is no longer returned, so `Pull(0)` returns exactly one record per
  register: the newest stored.
- A client that pulls repeatedly from its `next_seq` while others push concurrently never misses a
  record that is still stored (no seq gaps become visible later).

### Watch
- `Watch()` is a server stream with no cursor (amended at design). On open it always sends the
  current `head_seq` at once; the client pulls when it is above its cursor. Then it sends the new `head_seq` whenever records are stored; a burst may
  be coalesced into one message. Messages carry no records.
- It sends a heartbeat (a message flagged as such, with the current head) every 30 s.
- When the stream's device token is revoked, the stream ends with `UNAUTHENTICATED` within 30 s.

### Authentication and pairing
- Every call except `Pair` carries a device token as `Authorization: Bearer <token>`. A missing,
  malformed, unknown or revoked token → `UNAUTHENTICATED`, with no data returned.
- `CreatePairingCode()` (token required) returns a code and its expiry: 128 random bits in base32,
  valid for 10 minutes, single use. At most 5 codes are outstanding: creating a sixth invalidates the
  oldest.
- `Pair(code, device_name)` (no token) with a valid code returns a **device ID** and a **device
  token** (256 random bits), and consumes the code. `device_name` is 1–64 characters, not blank after
  trimming, with no control characters. Codes are case-insensitive and ignore spaces and hyphens
  (amended at design). A Pair request over 4 KiB is refused (`RESOURCE_EXHAUSTED`). An unknown,
  expired, already used or invalidated code → `PERMISSION_DENIED` with one message for all cases.
- Tokens and codes are stored only as hashes: neither appears in the worker's files.
- **Revoking** a device deletes its token; later calls with it fail with `UNAUTHENTICATED`.
- **First device**:
  - hub mode: the Go API registers a device locally (name in, device ID and token out), with no code;
  - standalone: while no device is registered, every start prints a fresh one-time **setup code** (in hyphen-separated groups of four)
    and invalidates the previous one. It is used with `Pair`, never expires, and is single use. Once
    any device is registered no setup code is printed or accepted. If every device is later revoked,
    the worker is unregistered again and the next start prints a new setup code.

### TLS
- The worker serves only HTTPS (HTTP/2 and HTTP/1.1). On first start it generates a self-signed
  ECDSA P-256 certificate valid for 10 years and persists it with its key; later starts reuse it.
- Its **fingerprint** is the hex SHA-256 of the DER certificate. A client that pins it connects; the
  same fingerprint survives restarts.

### Hub mode (Go API)
The worker package exposes, for the Mac app (wired in feature 7): opening a worker on a data
directory, its HTTP handler (path + handler, like `connectapi.NewHandler`) and TLS configuration,
its fingerprint, registering a device locally, and listing (ID, name, paired time) and revoking
devices. Hub and standalone run the same code, protocol and storage.

### Standalone `dayplan-sync`
- `dayplan-sync [--listen :7443] [--data <dir>]` serves the worker. `--data` defaults to
  `$XDG_DATA_HOME/dayplan-sync` (`~/.local/share/dayplan-sync`). The directory is created `0700`,
  files `0600`. On start it logs the listen address, the data directory and the fingerprint, plus
  the setup code while no device is registered.
- Subcommands on the same data directory (they work while the server runs):
  - `dayplan-sync devices`: lists ID, name and pairing time;
  - `dayplan-sync revoke <id>`: revokes a device (unknown ID → error, non-zero exit);
  - `dayplan-sync setup-code`: issues a fresh setup code while no device is registered (error
    otherwise);
  - `dayplan-sync fingerprint`: prints the fingerprint.
- Records, seqs, devices and the certificate survive a restart.

## Acceptance criteria
- **AC-1** Push stores and Pull returns records byte-exact
  Given a paired device, When it pushes records with arbitrary value bytes (including non-JSON),
  key IDs 0 and non-zero, and schema versions, Then `Pull(0)` returns them with every field unchanged,
  each with a seq, in push order, and Push returned the highest seq as `head_seq`.
- **AC-2** Duplicate push is skipped
  Given a stored record, When the same record (same register, stamp and replica) is pushed again,
  even with a different value or key ID, Then Push succeeds, no new seq is assigned, `head_seq` is
  unchanged, and Pull still returns the original record.
- **AC-3** A newer write replaces the register's record
  Given a stored record for a register, When a record with a newer stamp for that register is pushed,
  Then it gets a seq above every earlier one, and `Pull(0)` returns only the newer record for that
  register.
- **AC-4** An older write is acknowledged but not stored
  Given a stored record for a register, When a record with an older stamp (lower wall, or same wall
  and lower counter, or same wall and counter and lower replica) is pushed, Then Push succeeds,
  `head_seq` is unchanged and Pull returns only the stored newer record.
- **AC-5** Compaction bootstraps current state
  Given several registers each written several times by different replicas in any order, When a new
  device pulls from 0 until `more` is false, Then it receives exactly one record per register, the
  one with the newest stamp.
- **AC-6** Cursor pagination
  Given 1200 stored records, When a device pulls from 0 with page_size 5000 (1000 records, `more` true), and pulls from 0 with page_size 0, then with page_size 5000, from the returned
  `next_seq`, Then the first page has 500 records with `more` true, the next pages respect the 1000
  clamp, every record appears exactly once in seq order, and the last page has `more` false.
- **AC-7** Pull past the head
  Given a head seq H, When a device pulls with `after_seq` ≥ H, Then it gets no records, `next_seq`
  equals `after_seq` and `more` is false.
- **AC-8** A replaced record moves past existing cursors
  Given a device whose cursor is past a register's record, When that register gets a newer record,
  Then the device's next Pull from its cursor returns the newer record.
- **AC-9** Concurrent pushes never hide records from a cursor
  Given several devices pushing distinct registers concurrently, When another device pulls
  repeatedly from its `next_seq` until the pushes finish and then once more, Then it has received
  every record stored at the end.
- **AC-10** Unknown entities and groups are relayed
  Given records with entity and group names no current app knows, When pushed, Then they are stored,
  compacted and pulled like any other.
- **AC-11** Invalid records reject the whole push
  Given a Push with one invalid record among valid ones (empty entity, ID, group or replica; a field
  over 256 bytes; wall 0 or above `MaxStampWall`; schema version 0; a value over 64 KiB), When pushed,
  Then the call fails with `INVALID_ARGUMENT` and none of the records are stored.
- **AC-12** Push size limits
  Given a Push with 0 records, or 1001 records, or a request over 4 MiB (and under 8 MiB), When pushed, Then it fails
  with `INVALID_ARGUMENT` and nothing is stored; a Push of exactly 1000 records succeeds.
- **AC-13** Records in one Push compact among themselves
  Given one Push holding two records for the same register, When pushed (in either order), Then only
  the one with the newer stamp is stored.
- **AC-14** Watch signals waiting records
  Given stored records up to seq H, When a device opens `Watch`, Then it receives H at once; When another device then pushes new
  records, Then it receives the new
  head seq; and no message carries records.
- **AC-15** Watch heartbeats
  Given an open Watch with no new records, When 30 s pass, Then the stream delivers a heartbeat
  carrying the current head seq.
- **AC-16** Calls require a valid token
  Given no token, a malformed token, an unknown token or a revoked token, When a device calls Push,
  Pull, Watch or CreatePairingCode, Then the call fails with `UNAUTHENTICATED` and nothing is
  returned or stored, even when the request body is also invalid.
- **AC-17** Pairing a new device
  Given a paired device, When it creates a pairing code and a new device calls `Pair` with it and a
  name, Then the new device gets a device ID and a token that authorizes Pull, and the code's expiry
  is 10 minutes after its creation.
- **AC-18** Pairing codes are single use and expire
  Given a pairing code, When `Pair` is called with it a second time, or after 10 minutes, or with an
  unknown code, Then the call fails with `PERMISSION_DENIED` and the same message in every case.
- **AC-19** At most 5 outstanding codes
  Given 5 unused pairing codes, When a sixth is created, Then the oldest fails `Pair` with
  `PERMISSION_DENIED` and the other five still pair.
- **AC-20** Pair validates the device name
  Given a valid code, When `Pair` is called with an empty name, a blank name, a name with a control
  character or a name over 64 characters, Then it
  fails with `INVALID_ARGUMENT` and the code is not consumed.
- **AC-21** Secrets are stored only as hashes
  Given a paired device and an outstanding pairing code, When the worker's data directory files are
  read, Then neither the token nor the code appears in them (raw or base32/base64-encoded).
- **AC-22** Revocation
  Given two paired devices, When one is revoked (Go API or `dayplan-sync revoke`), Then its token
  fails every call with `UNAUTHENTICATED`, an open Watch of that device ends with `UNAUTHENTICATED`
  within 30 s, and the other device keeps working; listing devices no longer shows it.
- **AC-23** Hub-mode local registration
  Given a new worker opened through the Go API, When the host registers a device locally, Then it
  gets a device ID and a token that authorizes every call, and no pairing code was used.
- **AC-24** Standalone setup code
  Given a fresh data directory, When `dayplan-sync` starts, Then it prints a setup code that pairs a
  first device through `Pair` (also typed lowercase or without its hyphens); a code printed by an earlier start (or replaced by `setup-code`) fails
  with `PERMISSION_DENIED`; and once a device is registered, a restart prints no setup code and
  `setup-code` exits non-zero.
- **AC-25** Back to unregistered
  Given a standalone worker whose only device is revoked, When it restarts, Then it prints a new
  setup code that pairs.
- **AC-26** TLS with a pinned, persistent certificate
  Given a fresh data directory, When the worker starts, Then it serves HTTPS only, a client pinning
  the fingerprint it printed (hex SHA-256 of the DER certificate) completes a call, and after a
  restart the fingerprint is the same; `dayplan-sync fingerprint` prints the same value.
- **AC-27** Everything survives a restart
  Given stored records, paired devices and an outstanding pairing code, When the worker restarts,
  Then Pull returns the same records and seqs, the tokens still work, the code still pairs, and the
  next stored record gets a seq above every earlier one, including seqs of records replaced before
  the restart.
- **AC-28** Standalone CLI defaults and files
  Given no flags, When `dayplan-sync` starts, Then it listens on `:7443`, uses
  `$XDG_DATA_HOME/dayplan-sync` (or `~/.local/share/dayplan-sync`), creates the directory `0700` and
  its files `0600`, and logs the address, data directory and fingerprint.
- **AC-29** `devices` lists paired devices
  Given two paired devices, When `dayplan-sync devices` runs (while the server runs), Then it lists
  both with ID, name and pairing time; `dayplan-sync revoke <unknown id>` exits non-zero.
- **AC-30** Logs never hold secrets
  Given a run that registers, pairs, pushes, pulls and revokes, When its log output is read, Then it
  contains the start-up line (address, data directory, fingerprint) and pairing and revocation
  events, and contains no token, pairing code (other than the printed setup code line), or record
  value.
- **AC-31** The worker is a relay
  Given the repository's lint rules, When the worker package (or `cmd/dayplan-sync`) imports
  `internal/core` or `internal/store`, Then `make lint` fails.

## Edge cases & errors
| case | outcome |
|---|---|
| duplicate record | skipped (AC-2) |
| older record | acknowledged, not stored (AC-4) |
| two records of one register in one Push | newest kept (AC-13) |
| invalid metadata, oversize value/field/request, 0 or >1000 records | `INVALID_ARGUMENT`, nothing stored (AC-11, AC-12) |
| Pull page_size 0 / > 1000 / past head | 500 / clamped to 1000 / empty (AC-6, AC-7) |
| missing/bad/revoked token | `UNAUTHENTICATED` (AC-16, AC-22) |
| bad/expired/used/evicted pairing code | `PERMISSION_DENIED`, one message (AC-18, AC-19) |
| bad device name | `INVALID_ARGUMENT`, code kept (AC-20) |
| revoke unknown device | CLI non-zero exit (AC-29); Go API returns a not-found error |
| `setup-code` while registered | non-zero exit (AC-24) |
| unknown entity/group | stored like any other (AC-10) |
| non-JSON or encrypted value bytes | stored and returned unchanged (AC-1) |
| concurrent pushes vs a pulling cursor | no record missed (AC-9) |
| CLI subcommand while the server runs | works on the same data directory (AC-22, AC-29) |
| data directory not writable / port in use | start fails with a clear error and non-zero exit (no AC: operational) |

## Open questions
None.

## Rollout & migration
- New API package and new binary; nothing existing changes, so no migration. `buf breaking` against
  `mobile` passes (only additions).
- The worker's SQLite schema starts at its own version 1 in its own database file, separate from the
  planner's database.
- Nothing ships to users until feature 6 (client) and 7 (hub embedding).

## Observability & success metrics
- slog lines: start (address, data directory, fingerprint), setup code while unregistered, pairing
  (device ID and name), revocation, request errors; per-Push stored/skipped counts at debug level.
- Never logged: tokens, pairing codes (except the setup code line the operator must read), record
  values.
- No metrics or health endpoint. Success: feature 6's desktop-to-desktop e2e syncs through this
  worker unchanged.

## Security & privacy considerations
- Trust boundary: the network. Only HTTPS; clients pin the certificate fingerprint, so no CA trust
  is needed.
- Every call except `Pair` is authenticated by a 256-bit device token; `Pair` is guarded by 128-bit
  single-use, 10-minute codes (at most 5 outstanding), so guessing is infeasible without throttling.
  Code failures are indistinguishable.
- Tokens and codes are stored only as hashes; files are `0600` in a `0700` directory.
- The worker never interprets values: once feature 17 seals them, it learns only routing metadata
  (entity kinds, IDs, groups, stamps, replicas) and timing.
- Request limits bound memory per call (4 MiB, 1000 records, 64 KiB values).
- All paired devices are equally trusted (no replica binding); a compromised device can write any
  register until revoked.
