# Sync

How dayplan keeps the Mac and the Android phone in step: what moves between them, how they find
each other, and what happens when both change the same thing. This page is the overview; the
details and the reasons behind them are in ADRs
[0029](adr/0029-sync-model.md)–[0036](adr/0036-hub-mode-and-sync-control.md) and
[0040](adr/0040-android-sync-triggers-and-discovery.md).

## The idea in four points

1. **Every device is a full replica.** The Mac and the phone each run the same Go core against
   their own SQLite database, and work offline for as long as they like. There is no server copy
   that a device needs in order to work.
2. **A relay carries changes, it doesn't think.** The **sync worker** stores change records and
   hands them out. It never merges or reads them. Today it runs inside the Mac app (**hub mode**);
   the same code can run on its own as `cmd/dayplan-sync` on an always-on machine.
3. **Changes are small, stamped field groups.** A change isn't "task X now looks like this" but
   "task X's `title` group is now this, stamped at time T by replica R".
4. **Replicas merge on their own, the same way.** Each keeps the value with the newest stamp, per
   group. Whatever order changes arrive in, every replica ends up with the same data.

## Architecture

```mermaid
flowchart LR
  subgraph Mac["Mac app"]
    direction TB
    MUI["Svelte UI"] --> MCore["Go core"]
    MCore --> MDB[("SQLite<br/>data + outbox")]
    MClient["sync client"] <--> MDB
    MClient -- "ApplyRemote" --> MCore
    subgraph Hub["hub (embedded worker)"]
      Worker["SyncService<br/>records + devices"]
      WDB[("worker SQLite")]
      Worker --- WDB
    end
    MClient -- "https://127.0.0.1" --> Worker
  end

  subgraph Phone["Android app"]
    direction TB
    AUI["Compose UI"] --> ACore["Go core (gomobile)"]
    ACore --> ADB[("SQLite<br/>data + outbox")]
    AClient["sync client"] <--> ADB
    AClient -- "ApplyRemote" --> ACore
  end

  AClient -- "HTTPS, pinned cert,<br/>device token" --> Worker
```

- The Mac is both a replica and the hub. Its own sync client talks to the embedded worker over
  loopback, exactly like the phone does over the network, so both sides run the same client code.
- The worker serves only `SyncService` on the network. The app's sync panel uses a separate,
  local-only `SyncControlService` (turn sync on, show a QR code, list or remove devices).
- The worker never imports the core: it can't become a second planner by accident.

## What travels: records

Each synced entity (task, link, series, reminder) is split into **field groups**: fields that only
make sense together, such as a task's `position` (day, parent, rank) or `status` (phase, completed
at, note). A group is the unit of change and of conflict.

Every local edit, in the same transaction as the edit itself, writes the changed groups to an
**outbox**. A record pushed to the worker looks like this:

| Field | Purpose |
|---|---|
| entity, ID, group | which register this is; in clear so the worker can deduplicate and compact |
| stamp | a **hybrid logical clock**: wall time + counter + replica ID, so stamps are causal and never tie |
| value | the group's value as canonical JSON (versioned) |
| key ID | which key sealed the value (0 = plaintext, see [Security](#security)) |

The worker numbers records in arrival order (`seq`) and keeps **only the newest record per
register**. A new device pulling from `seq` 0 therefore gets the current state, not the full
history.

## Protocol

`SyncService` (`api/dayplan/sync/v1`) has five calls:

| Call | Does |
|---|---|
| `Push(records)` | stores records; idempotent, older or duplicate records are acked and skipped |
| `Pull(after_seq)` | returns records after the device's cursor, in arrival order, with the next cursor |
| `Watch(after_seq)` | a server stream that says "new records are waiting" (no data, just the head seq) |
| `CreatePairingCode` | an already paired device asks for a one-time code to add another device |
| `Pair(code)` | a new device trades that code for its own device token |

A change made on the phone reaches the Mac like this:

```mermaid
sequenceDiagram
  autonumber
  participant P as Phone core
  participant PC as Phone sync client
  participant W as Worker (on the Mac)
  participant MC as Mac sync client
  participant M as Mac core

  P->>P: edit task title<br/>write row + outbox entry (one transaction)
  PC->>W: Push([task/X/title @ stamp])
  W->>W: keep if newer than stored, assign seq 42
  W-->>PC: ack (seq 42), outbox entry removed
  W-->>MC: Watch: head is now 42
  MC->>W: Pull(after_seq = 41)
  W-->>MC: [task/X/title @ stamp]
  MC->>M: ApplyRemote(writes)
  M->>M: merge by stamp, update graph,<br/>publish change → UI refreshes
```

Each device keeps its own cursor (the last `seq` it pulled), so devices that sync at different
times never miss a change. Remote changes never enter undo history; they show up in the UI like any
other change.

## Merging and conflicts

The merge rule is **last writer wins, per group**: the record with the highest stamp wins. Because
it is per group, concurrent edits to different parts of a task both survive:

```mermaid
flowchart LR
  A["Mac (offline):<br/>title = 'Call Anna' @ 10:01"] --> R
  B["Phone (offline):<br/>day = Friday @ 10:02<br/>title = 'Call Ana' @ 10:03"] --> R
  R["After sync, on both:<br/>title = 'Call Ana' (newer)<br/>day = Friday (only edit)"]
```

A few rules make this safe:

- **Nothing is hard-deleted.** Deleting writes `alive = false`, so a concurrent edit can't bring a
  deleted task back, and undoing a delete is just a newer `alive = true`.
- **Invariants are fixed on read, never by sync writes.** Two devices can each make a valid change
  that together break a rule (A under B on one, B under A on the other). Every replica derives the
  same **effective state** from the merged data with the same pure rules (the newest conflicting
  parent or blocks link is ignored), so they agree without writing competing repairs.
- **Generated tasks get deterministic IDs.** Completing the same recurring occurrence on two
  offline devices creates the *same* next occurrence, which merges instead of duplicating.
- **Clocks are bounded.** A device with a wrong clock can't push stamps more than 24 h ahead, and a
  local edit is always stamped above the value it replaces.

The trade-off: if two devices edit the *same* group at the same time, the newer one wins silently.
For one person, mostly on one device at a time, that is rare.

## Pairing

The Mac creates the sync key when it becomes the hub. Every other device joins by scanning a QR
code shown by a device that is already paired.

```mermaid
sequenceDiagram
  autonumber
  actor U as User
  participant M as Mac app
  participant W as Worker (hub)
  participant P as Phone

  U->>M: Sync → Add device
  M->>W: CreatePairingCode
  W-->>M: one-time code (10 min, single use)
  M->>U: QR code: dayplan://pair?f=fingerprint&c=code&k=key&a=addresses…
  U->>P: scan QR code
  P->>W: Pair(code, device name) over TLS, pinning the fingerprint
  W-->>P: device token (stored only as a hash on the worker)
  P->>P: save token, key, fingerprint, addresses<br/>queue every local record in the outbox
  P->>W: first Push / Pull merges both datasets
```

The QR code is the trust anchor: it carries the worker's certificate fingerprint, so the phone
never has to trust the network path, and the token it receives authenticates every later call.
Removing a device from the sync panel deletes its token; its open streams end within one heartbeat.

## Finding the Mac

The hub's address changes as the Mac moves between networks, so the phone tries, in order:

```mermaid
flowchart TD
  S([sync pass]) --> L{last address<br/>that worked?}
  L -- answers --> OK([sync])
  L -- no --> D{"mDNS / Bonjour<br/>_dayplan-sync._tcp<br/>with matching fingerprint"}
  D -- found --> OK
  D -- no --> Q{"addresses from the pairing link<br/>(LAN IPs, host.local, manual)"}
  Q -- answers --> OK
  Q -- no --> T{Tailscale address?}
  T -- answers --> OK
  T -- no --> F([offline: retry later, quietly])
```

Every address, however it was found, must present the pinned certificate before the phone sends
its token. A spoofed mDNS answer gets nothing.

## When devices sync

| Device | Syncs |
|---|---|
| Mac (hub) | continuously: pushes 300 ms after a local change, keeps `Watch` open while running |
| Phone, app open | on opening, a moment after each local change, and live through `Watch` |
| Phone, app closed | about every 15 minutes through WorkManager, when a network is available |

There are no push notifications and no Google services. The phone syncs only while the Mac is awake
and running dayplan (the app keeps running with its window closed); a standalone worker on an
always-on machine removes that limit without changing anything else.

Being offline is normal, not an error. Failures retry with backoff, the UI shows when the device
last synced, and it only draws attention after a day of failures or when the device was removed.

**Reminders** are a synced group too: each device notifies on its own, and the first one to show a
reminder marks it consumed, which syncs. A device that comes back late waits for one sync attempt
(up to 10 s) before showing an overdue reminder, so it doesn't repeat one already seen elsewhere.

## Security

| Layer | Protects |
|---|---|
| TLS with a pinned, self-signed certificate | the connection, on any network |
| Device tokens (256 bits, hashed on the worker) | who may read or write; revocable per device |
| Sealed values (XChaCha20-Poly1305, sync key never sent to the worker) | content, even from the worker's host |

Today the worker runs on the user's own Mac, and values are still sent with key ID 0 (plaintext
inside TLS). End-to-end encryption plugs into the client's codec without changing the protocol: the
record format already carries the key ID, and the sync key is already created and shared through
pairing.
