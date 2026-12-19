# Handoff: sync-service

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 5 of the mobile/sync roadmap. Implements the relay half of ADR 0030 (accepted): the `SyncService` API and
the sync worker that stores and serves change records. Replicas (core + store) are NOT wired to it yet — that's
feature 6 (sync client, desktop-to-desktop e2e).

- **The worker is a relay, not a planner.** Stores change records and hands them out; never merges, validates or
  interprets values; never imports `internal/core`. One Go package, two hosts: hub mode (embedded in the Mac app,
  wired in feature 7) and standalone `cmd/dayplan-sync` (lands here, minimal: listen address, data dir, TLS).
- **API** `api/dayplan/sync/v1`, a Connect service separate from `PlannerService`:
  - `Push(records)` → acks the highest stored seq. Idempotent: a record already stored (same entity, ID, group,
    stamp, replica) is skipped.
  - `Pull(after_seq, limit)` → records in arrival order + next cursor.
  - `Watch(after_seq)` → server stream saying new records are waiting.
  - `CreatePairingCode` / `Pair` → one-time pairing code (10 min, single use) → device token (256 random bits,
    stored only as a hash). Every other call requires a valid device token. Revoking = deleting a token.
  - First-device registration: hub mode locally (API for feature 7); standalone prints a one-time setup code on
    first start.
- **Storage:** SQLite; records numbered by arrival (`seq`); **compaction** keeps only the newest record per
  (entity, ID, group) so `Pull(0)` bootstraps a new device with current state, not history.
- **Records:** routing metadata in clear (entity, ID, group, stamp, replica, schema version, key ID) and an opaque
  `value` bytes field. Encryption itself is feature 17, but the record format must already carry key ID and
  treat value as opaque ciphertext-or-plaintext bytes so nothing changes on the worker later. Unknown groups are
  stored like any other (newer apps' data survives).
- **TLS** with the worker's own self-signed certificate (generated and persisted on first start); expose its
  fingerprint (pairing QR in feature 7 pins it).

## Context
- Read ADR 0030 and ADR 0032 (sync store records) and `internal/domain/sync.go` / `groups.go`: the outbox record
  shape the client will push (feature 6) is defined there; the API's record message should map 1:1 to it.
- API conventions: ADR 0004, buf lint/breaking, protovalidate. Breaking check runs against the PR base (`mobile`).
- Stamp ordering for compaction: use the HLC stamp order defined in internal/domain (newest wins, replica ID breaks
  ties) — the worker may import `internal/domain` value types but not `internal/core`. Spec/design should confirm
  that depguard boundary.
- Security matters here (auth tokens, pairing codes, TLS): the review should include the security specialist.

## Out of scope
Sync client and replica wiring (6), Mac hub embedding, mDNS, QR UI (7), reminders hold (8), encryption (17),
cloud deployment / Litestream (18), key rotation, token revocation UI.

First step: Run the spec phase.
