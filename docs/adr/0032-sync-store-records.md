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
# 32. Sync records in the store: stamps, outbox, tombstones and group values

**Status:** accepted (2026-12-19); refines [0029](0029-sync-model.md) (and amends its group table:
the task `alive` value carries `created_at`), builds on [0002](0002-local-sqlite-store.md); amended by [0033](0033-remote-merge-and-effective-state.md): `Store.Merge`, `sync_held`,
the clock cap and per-group floor, and `Apply` returns its stamps

**Context.** ADR 0029 makes each install a replica that keeps a stamp per field group, writes every
group change to an outbox in the same transaction as the mutation, and keeps tombstones instead of
deleting links, series and reminders. It leaves open where that bookkeeping lives, how group values
are encoded for other replicas, and how an existing database joins. The core writes through one
port, `Store.Apply(Mutation)`, whose mutation carries whole entities after the change, not what
changed. Group values leave the device (ADR 0030) and outlive the app version that wrote them.

**Decision.**
- **The store records group writes.** Inside `Apply`'s transaction, the SQLite store reads every
  entity the mutation touches before and after writing it, and compares old and new values per
  group, so the mutation's net effect counts. Only groups whose value changed get a new stamp and an outbox entry; a new
  entity records all its groups. The core and its write path are unchanged, and the port gains
  `Outbox(limit)` and `AckOutbox(upTo)`.
- **The clock is a domain value.** `domain.HLC` returns its next state instead of mutating, so the
  store adopts it only after the transaction commits. Its state (replica ID, last stamp) lives in
  `sync_replica`; stamps live in `sync_stamps`, keyed by (entity, ID, group). A local write reads
  its group's stored stamp and is stamped above it (`HLC.TickAbove`), and `Apply` returns the
  stamps it recorded (amended by [0033](0033-remote-merge-and-effective-state.md)).
- **Group values are a domain contract.** Each group's value is a canonical JSON object written by
  frozen, versioned domain functions (`domain.TaskGroupsV1` and siblings, schema version 1), so
  comparing bytes compares values and the core can read them later. A new schema adds new functions
  and a version; it never edits the old ones. Link entities are identified by their unordered pair,
  `"<Lo>/<Hi>"`, with the prerequisite inside the value. The task `alive` value carries the
  immutable `created_at`, which a replica needs to materialise a task and which never causes a write.
- **The outbox keeps the newest pending write per group.** A newer write replaces the pending one
  and takes a fresh, never-reused sequence number, so acknowledging what was read never removes a
  write made after it. The outbox stays bounded by the size of the state while no device is paired.
- **Tombstones are a `present` flag** on links, reminders and series. Loads skip them, so the API
  behaves as before.
- **A migration may run a Go step** in its transaction, after its SQL. Migration 0007 uses it to
  create the replica and queue every existing group, so the first sync publishes the whole state.
  Such a step is frozen like the SQL: it reads with its own column lists for its schema version and
  encodes with versioned functions.

**Alternatives.**
- *The core computes changed groups* (the mutation carries before-states): splits the sync rules
  between core and store, and the store still needs the diff for the migration and remote merges.
- *Stamp columns on every table:* dozens of columns, a different shape per entity.
- *Seeding in SQL:* a second encoder that must match the Go one byte for byte.
- *Protobuf values:* the store can't import the API; a sync proto belongs with the transport, and
  the schema version lets a later version switch.
- *An append-only outbox:* grows without bound while no device is paired; history isn't used by the merge.

**Consequences.**
- Every write reads each touched row twice more (before and after), and each changed group adds a
  stamp upsert and an outbox replace; a store benchmark watches the cost (an edit about 2× and an
  11-task cascade about 3× the previous Apply, both well under a millisecond).
- After the upgrade the outbox holds one entry per group of every entity, soft-deleted tasks included.
- Tombstones are never collected yet (ADR 0029).
