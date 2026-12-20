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

# 36. Hub mode and sync control: a local sync API, the hub host, pairing links, mDNS through dns_sd

**Status:** accepted (2026-12-19); implements [0030](0030-sync-transport-and-pairing.md)'s hub
mode, pairing UX and discovery; amends [0027](0027-theme-choice.md) (where cgo may live),
[0034](0034-sync-worker.md) (worker ID, last seen, the shared server) and
[0035](0035-sync-client.md) (pairing extracted, discovery, the CLI on a hub); amended by
[0038](0038-android-composition-and-build.md): `SyncControlService` is also served in-process to
the Android app, whose ports refuse the hub

**Context.** ADR 0030 makes the Mac the first hub: the app embeds the sync worker, is its own
replica, advertises itself over mDNS, and pairs other devices by showing a QR code. ADR 0034 built
the worker as a package with a plain Go API for hosts, and ADR 0035 the client with storage ports
and an interim CLI. The app's UI now has to turn sync on (as the hub, or by joining another
worker), pair devices, list and revoke them, edit the hub and show a quiet status. That needs a
way for the UI to reach sync, a place to host the worker in the app, a format for what the QR code
carries, and access to the system's mDNS responder.

**Decision.**
- **`dayplan.v1.SyncControlService` is a local API** for the app's own UI, served in-process
  beside `PlannerService` under the shared `/dayplan.v1.` prefix and never on the network (the
  hub's listener serves `dayplan.sync.v1.SyncService` only). It lives in `dayplan.v1`, not
  `dayplan.<svc>.v1`: the "second service" rule is for network-served services; a local UI API
  shares the planner's TypeScript generation and OpenAPI file. Commands carry no `client_id`
  (nothing is undoable) and return the new status, and a latest-value `WatchSyncStatus` stream
  (ADR 0016) feeds the panel. Revoked, off and not-serving are `FAILED_PRECONDITION`: the webview is
  never unauthenticated. Timestamps end in `_at`, like the planner's.
- **`internal/adapter/syncctl` owns the sync role** (off, hub, joined) and every command. It
  composes the sync client and the hub host, so it is the one adapter allowed to import another
  adapter (`syncclient`) and a host (`synchub`); its depguard block denies every other adapter,
  the worker, the store, `sqlitedb`, the driver and Wails. Storage is its `Settings` port
  (ADR 0035's rule), satisfied by `*sqlite.Store`; the network, the Mac's names, mDNS browsing and
  hub opening are ports too, adapted by `main`.
- **`internal/synchub` hosts the worker** like `cmd/dayplan-sync`: the worker on `<data>/hub`,
  served by `Worker.NewServer` (now shared by both hosts) on a port it can move, advertised while
  it listens. It exports only plain types (`Device`, `ErrNotFound`) so its callers never see the
  worker's. The hub's own replica pairs with it at `https://127.0.0.1:<port>`.
- **The pairing link** (`internal/synclink`, a stdlib-only leaf shared by the app,
  `cmd/dayplan-sync` and the Android core): `dayplan://pair?v=1&f=<fingerprint>&c=<code>&k=<key>&a=<address>…`
  or `dayplan://setup?…` without a key; fingerprint and key in base64url, at most 4096 bytes and 16
  addresses. A hub's addresses are its IPv4 LAN addresses, `<host>.local`, the manual ones (a host
without a port given the hub's, so no reader falls back to its own default), then
  Tailscale's (100.64.0.0/10), computed when the link is shown. A setup link (printed by
  `dayplan-sync`) makes the joining device the worker's first and has it create the sync key.
- **The sync key** is created by the first device (a hub, or a device joining with a setup link),
  carried in pairing links and the QR code, and stored with the pairing in the planner database
  (made `0600`), never in the worker. Values stay plaintext until end-to-end encryption.
- **mDNS goes through the system responder**, `dns_sd` (libSystem) and SystemConfiguration for
  the Mac's names, in `internal/adapter/mdns`. **This amends ADR 0027:** cgo may live in a
  darwin-only OS adapter (`//go:build darwin && cgo`, with a stub for other platforms covered by
  the purego vet), not only in package main. The hub advertises `_dayplan-sync._tcp` with TXT
  `v`, `id` (the worker's ID) and `fp` (its fingerprint); nothing secret.
- **The worker gets an ID and last seen** (its migration 0002): a random UUID for the
  advertisement, and each device's last authenticated call, written at most once a minute.
- **Clients find a moved worker** (amends ADR 0035): the URL that last answered (persisted) first,
  then the workers mDNS finds with the pinned fingerprint (within 3 s), then the pairing's URLs. A
  discovered address is still pinned, so a worker with another certificate gets no request.
- **The planner database** (migration 0010) adds the key, the pairing time and the last URL to
  `sync_pairing`, and a one-row `sync_hub` (port, manual addresses, stopped). `dayplan sync pair`
  and `unpair` refuse on a hub ("reset sync in the app first").

**Alternatives.**
- *Wails events for sync:* sync status and devices are app data, not shell facts (ADR 0024), and
  events bypass the API's validation and the e2e server.
- *A pure-Go mDNS library:* a second responder on UDP 5353 beside mDNSResponder, raw multicast
  under macOS's local network privacy, and a new dependency; Android browses with `NsdManager`
  anyway.
- *Orchestration in package main, or inside `syncclient`:* main can't be tested without Wails;
  `syncclient` is the client Android reuses.
- *The QR code rendered in Go:* image bytes over the API for a presentation concern.

**Consequences.**
- macOS asks for local network access the first time the Mac becomes the hub or opens Join; a
  denial leaves the hub reachable by address and shows that discovery is off.
- A Mac paired through the CLI before this has no sync key; its pairing links carry none until it
  resets and joins again.
- mDNS is exercised against the real responder only on macOS (`go test` there); Linux CI uses the
  in-memory bus.
