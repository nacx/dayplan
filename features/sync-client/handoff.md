# Handoff: sync-client

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 6 of the mobile/sync roadmap: connect a replica (core + store) to the sync worker, so two desktops converge
through a worker. Proves the whole loop end to end before the Mac hub (7) and Android (9+).

- **Sync client** (Go, an adapter; never inside `internal/core`'s rules): pushes the local outbox to
  `SyncService.Push` and acks/clears what the worker stored; pulls with its own persisted cursor and feeds records
  to `ApplyRemote`; opens `Watch` while running to pull on new heads. Retries with backoff; offline is normal.
- **Pairing as a client**: given worker URL + certificate fingerprint + pairing/setup code, call `Pair`, persist the
  device token, the worker URL(s), the pinned fingerprint and the cursor in the replica's DB (or a sibling config —
  design decides; tokens are secrets, file perms 0600). TLS verification pins the fingerprint (no CA trust).
- **Triggers on desktop** (ADR 0030 table): continuous while running (Watch + push shortly after local writes).
  Phone triggers (foreground, WorkManager) are Android features later — but keep the client API usable from
  gomobile (Sync once / Start / Stop, status), since Android will call it through the bridge.
- **Status**: last successful sync time + last error, exposed so the UI can show "last synced" later (UI itself
  is feature 7 or later; at most a minimal API/status here — spec decides).
- **Desktop-to-desktop e2e**: two replicas (separate DBs) + one standalone worker (`cmd/dayplan-sync` binary or
  in-process worker), edits on both, offline periods, concurrent edits — they converge (registers identical,
  effective state same through the API). Reuse apply-remote's multi-replica property-test harness where it fits.
- **Values**: plaintext for now (key ID 0); encryption is feature 17. Keep the seam where sealing will go.

## Context
- sync-service (#70) settled decisions: Push ≤ 1000 records / ≤ 4 MiB, value ≤ 64 KiB, Pull page_size default 500
  max 1000 with `more`; Watch has no cursor and opens with the current head; compaction on push (older-or-equal
  acked but not stored); key ID uint32 (0 = plaintext); routing fields frozen; tokens checked in an HTTP wrapper;
  ADR 0034 (sync worker). Read `.factory/features/sync-service/` (spec, design, settled) and ADRs 0029, 0030, 0032, 0034.
- apply-remote (#68): `ApplyRemote(RemoteBatch) (RemoteResult, error)`; remote writes never re-enter the outbox.
  device-undo (#69): RemoteResult.Changed drops undo steps.
- sync-store (#66): outbox in the same transaction; read/ack operations on the Store port.
- How the user enables sync on the desktop (flags, config, a Settings UI) — spec decides the minimum; the real
  pairing UX (QR, hub mode) is feature 7.

## Out of scope
Hub mode / embedding the worker in the Mac app, mDNS discovery, QR pairing UI (7); reminders hold (8); Android (9+);
encryption (17).

First step: Run the spec phase.
