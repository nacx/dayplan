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

# 30. Sync transport: an encrypted relay, pairing by QR code, the Mac as the first hub

**Status:** accepted (2026-12-19); builds on [0029](0029-sync-model.md), extends
[0004](0004-protobuf-connect-api.md); hub mode, pairing and discovery implemented by
[0036](0036-hub-mode-and-sync-control.md); amended by [0040](0040-android-sync-triggers-and-discovery.md):
Android 17 gates every local network connection behind a runtime permission, asked when pairing
starts, and the phone's triggers run from a Kotlin driver and WorkManager

**Context.** ADR 0029 makes every device a replica that pushes its group writes and pulls everyone
else's. Something must carry those writes between devices that are rarely online at the same time.
The user wants the data to stay on machines they own (tenet 12): first on the Mac itself, later
perhaps on an always-on home machine, and only possibly in the cloud. The phone must find the Mac
on the home network with no setup, reach it from elsewhere when possible, and sync without draining
the battery. Only the user's own devices may read or write the data, whoever runs the relay.

**Decision.**
- **A relay, not a planner.** The **sync worker** stores change records and hands them out. It
  never merges, validates or interprets them, and never imports `internal/core`. Every merge happens
  on the replicas (ADR 0029). The worker is one Go package with two hosts:
  - **hub mode:** embedded in the Mac app;
  - **standalone:** `cmd/dayplan-sync`, for a home server or the cloud.

  Both hosts run the same code, protocol and storage (SQLite; standalone may add Litestream
  backups).
- **SyncService, its own API.** `api/dayplan/sync/v1` holds a Connect service, separate from
  `PlannerService`:
  - `Push(records)`: acks the highest stored sequence. Idempotent: a record already stored (same
    entity, ID, group, stamp and replica) is skipped.
  - `Pull(after_seq, limit)`: records in arrival order, with the next cursor.
  - `Watch(after_seq)`: a server stream that says when new records are waiting.
  - `CreatePairingCode` and `Pair`: see below.

  The worker numbers records in arrival order (`seq`), and each device keeps its own cursor. The
  worker **compacts** by keeping only the newest record per (entity, ID, group), so a new device
  bootstraps with `Pull(0)` and receives current state, not history.
- **Records are end-to-end encrypted.** A record's routing metadata travels in clear: entity, ID,
  group, stamp, replica. The worker needs it to deduplicate and compact. The value is sealed with
  XChaCha20-Poly1305 under a 256-bit **sync key**, with the metadata as associated data, so a record
  can't be altered or moved to another entity. The key never reaches the worker. The worker learns
  how many entities exist and when they change, never their content. The format carries a key ID,
  so the key can be rotated later.
- **Devices pair by QR code, from a device already paired.**
  - The first device creates the sync key and registers with the worker. Hub mode does this
    locally; standalone uses a one-time setup code the worker prints on first start.
  - To add a device, an existing one asks the worker for a one-time **pairing code** (10 minutes,
    single use) and shows a QR code with: the worker's addresses, its certificate fingerprint, the
    pairing code and the sync key.
  - The new device calls `Pair` with the code and receives a **device token**: 256 random bits,
    stored only as a hash on the worker.
  - Every later call carries the device token. Revoking a device deletes its token. Key rotation
    after a lost device is left for later.
- **TLS with a pinned certificate.** The worker serves HTTPS with its own self-signed certificate.
  Devices pin its fingerprint from the QR code, so the network path never needs to be trusted. A
  cloud worker may use a CA certificate instead; pinning still applies.
- **Finding the worker** (in hub mode, the Mac), in this order:
  1. the last address that worked;
  2. **mDNS/Bonjour**: the worker advertises `_dayplan-sync._tcp` with its ID and fingerprint in the
     TXT record, and Android finds it with `NsdManager`;
  3. addresses the user entered;
  4. a **Tailscale** name, if any.

  Each address is just a URL tried in turn, and the pinned certificate and the token apply to all
  of them. A standalone worker is reached by its URL.
- **When devices sync:**

  | Device | Syncs |
  |---|---|
  | Mac (hub) | continuously, as the hub's own replica |
  | Other desktops | with `Watch` while running |
  | Phone | when the app comes to the foreground; a couple of seconds after local writes while online; and every ~15 minutes through WorkManager (constrained to a network, preferring unmetered) |

  The phone opens `Watch` only while the app is in the foreground. There are no push
  notifications, and no Google services dependency.
- **Failures are quiet.** Sync retries with backoff. The UI shows when the device last synced,
  where status already lives. It raises a quiet notice only when sync has failed for more than a
  day. Working offline is the normal case, not an error.
- **Versioning.** `SyncService` is versioned like the planner API. Each record carries the schema
  version of its value. A replica keeps records with groups it doesn't know and leaves them alone,
  so an older app never destroys a newer app's data.

**Alternatives.**
- *Device-to-device sync with no worker:* the phone and Mac are rarely awake and reachable at the
  same time, and changes would only meet when they are.
- *Tailscale as the only transport:* rejected by the user; it stays the last resort.
- *A cloud database service (Firebase, Supabase):* data leaves the user's machines, and a service's
  SDK sits in the core path.
- *TLS alone, without end-to-end encryption:* a standalone or cloud worker could read everything.

**Consequences.**
- In hub mode, the phone syncs only while the Mac is awake and running dayplan (the app already
  keeps running when its window is closed, ADR 0016). An always-on home machine running
  `cmd/dayplan-sync` removes that limit without changing anything else.
- macOS needs `NSLocalNetworkUsageDescription` and `NSBonjourServices` in the Info.plist, and asks
  once for local-network access. The worker listens on a fixed port, configurable.
- Losing the only device that holds the sync key, with no other paired device, loses the ability to
  read the worker's copy. The Mac keeps its own full replica, so this only matters if the Mac is
  lost too. Exporting the key as a recovery code is left for later.
- A new device's first sync is the size of the compacted state, not of the history.
