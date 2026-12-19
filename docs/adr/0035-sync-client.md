<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 35. The sync client: an adapter with storage ports, pairing in the replica, interim CLI enablement

**Status:** accepted (2026-12-19); implements [0030](0030-sync-transport-and-pairing.md)'s
device side, amends [0003](0003-headless-core-and-seams.md),
[0033](0033-remote-merge-and-effective-state.md) and [0034](0034-sync-worker.md); amended by
[0036](0036-hub-mode-and-sync-control.md): `syncclient.Pair` extracted, mDNS discovery and the
persisted last URL, the CLI refuses on a hub; amended by [0037](0037-late-reminder-hold.md): the
client is the core's `Syncer` (numbered passes, an `attempt` input that ends a backoff wait)

**Context.** Replicas record their writes in an outbox (ADR 0032) and merge other devices' writes
with `ApplyRemote` (ADR 0033), and a worker relays records between devices (ADR 0034). Something
has to connect a replica to the worker: push its outbox, pull other devices' records after a
persisted position, keep up while the app runs, and survive being offline. It needs the
replica's storage (the outbox, a place for its pairing and cursor), which ADR 0003's rule
"adapters talk to `core.Planner` only" doesn't allow, and the desktop needs a way to turn sync on
before the pairing UX (feature 7) exists.

**Decision.**
- **`internal/adapter/syncclient`** is the sync client. It reaches the core through a narrow
  `Replica` port (`ApplyRemote`, `Subscribe`: `*core.Service`) and the replica's storage through
  its own ports, `Store` for its loop (outbox, acks, pending count, sync state, progress) and
  `Pairings` for the commands (sync state, pair, unpair), both satisfied by `*sqlite.Store` and
  wired by `main`. **This amends ADR 0003:** an adapter may declare a storage port that the store
  satisfies, wired by `main`; it still never imports the store (depguard). `core.Store` keeps
  `Outbox`/`AckOutbox` (ADR 0029 put them there, for the store to implement); their reader is this
  adapter, not the core. Its depguard block denies the store, `sqlitedb`, the driver, the worker,
  other adapters, Wails and the planner API.
- **The pairing lives in the replica's database**, one `sync_pairing` row (migration 0009): the
  device ID and token, the pinned fingerprint, the worker URLs, the cursor and the persisted status
  (last success, last error, skipped records, unauthorized). A config file beside the database
  could drift from it (a restored database with a stale cursor would skip records forever).
  `Store.Pair` first makes the database file `0600` (with its `-wal`/`-shm`), then stores the
  pairing and **re-enqueues every register** into the outbox in one transaction, so the first sync
  after pairing pushes the whole replica by draining the outbox as usual; pairing a second desktop
  merges both datasets. `SaveProgress` writes only for the stored device ID, so a running app
  never overwrites a pairing the CLI replaced.
- **Pulled records are checked one by one** with `core.CheckRemoteWrite`, the predicate
  `ApplyRemote` runs on every write of a batch, and a record with a key ID other than 0 can't be
  opened yet; such records are skipped, logged by register and replica (never the value) and
  counted, and the cursor moves past them, so a bad record from one device never blocks sync. The
  rest go to `ApplyRemote` grouped by the replica that wrote them. `ApplyRemote` stays strict.
- **Triggers on the desktop** (ADR 0030's table): the client polls the pairing every 2 s (a
  `dayplan sync` command runs in another process), pushes 300 ms after a local change event (not
  one merged from another replica), keeps `Watch` open and pulls when its head moves, and reopens a
  stream silent for 75 s (2.5 heartbeats); HTTP/2 pings catch dead connections. Failures back off
  from 1 s, doubling, to 5 min with ±20 % jitter; the error is recorded once per streak. A rejected
  token parks the client until the device pairs again. A worker head below the cursor (restored
  from an older copy) resets the cursor to 0. Push chunks stay within 1000 records and 3.5 MiB;
  a chunk the worker refuses as invalid is bisected and the refused records dropped and reported
  (the outbox acks by sequence only; a register syncs again on its next write or a re-pair).
- **Calls to the worker** pin the certificate fingerprint on every URL, try the URL that last
  answered first, and give Push and Pull 60 s. `Pair` carries no token, and moves to the next URL
  only when the request was never written, since a code is single use.
- **`dayplan sync pair | status | unpair`** on the app binary are the interim way to turn sync on
  (until feature 7's pairing UX): `main` dispatches `os.Args[1] == "sync"` to `RunCommand` before
  anything else starts. `pair` validates the request with the API's own rules, can read the code
  from standard input, and defaults the device name to the host name.
- **`codec.go` is the encryption seam:** it seals and opens every record; today values are
  plaintext with key ID 0 (end-to-end encryption is feature 17).
- **Every valid write fits (amends ADR 0033 and 0034):** `domain.MaxGroupValue`, the largest
  group value a replica writes and accepts, is the worst case a valid task encodes to (100,000
  characters of notes, each escaped to 6 bytes by the frozen V1 encoder: 600,012 bytes; it was
  512 KiB, which notes heavy in `<`, `>` or `&` exceeded). A worker record value may be that plus
  8 KiB of headroom for sealing (608,204 bytes), and a Pull page ends, with `more` set, before
  its values exceed 4 MiB, always holding at least one record.

**Alternatives.**
- *Pass-through core methods* (`Service.Outbox`, a sync-state port on core) so the adapter takes
  only the core: core methods and a port the core never uses.
- *Widening `core.Store` with the sync state:* every fake changes for methods the core never calls.
- *`ApplyRemote` skipping invalid writes itself:* changes a settled strict contract.
- *Streaming `Registers` on the first sync instead of re-enqueueing:* a second resumable position
  beside the outbox.
- *The commands in package main:* testing them would build the Wails app.

**Consequences.**
- The sync client is the second production importer of the generated sync API, beside the worker.
- A desktop that never pairs makes no network calls; its outbox keeps one row per register at most.
- Status (last sync, last error) is available to the UI through the client's `Status` when
  feature 7 shows it; until then `dayplan sync status` reads it from the database.
- Values are readable by the worker until feature 17, which must re-pull the records it skipped
  as unreadable (it resets the cursor).
