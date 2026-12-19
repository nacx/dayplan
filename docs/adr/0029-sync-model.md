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

# 29. Sync model: per-field last-writer-wins replicas, normalized on read

**Status:** accepted (2026-12-18); refined by [0032](0032-sync-store-records.md) (group
values, store records; the task `alive` value carries `created_at`); amends [0002](0002-local-sqlite-store.md),
[0009](0009-in-memory-graph-write-through.md), [0013](0013-undo-steps.md),
[0018](0018-task-links.md) and [0022](0022-recurring-series.md); refined by [0033](0033-remote-merge-and-effective-state.md) (the merge, the
effective state, the clock cap and per-group floor)

**Context.** With the Android app (ADR 0028), one person uses dayplan on several devices. Every
device is a full replica that works offline for as long as it likes, so two devices can change the
same data concurrently. Their states must converge, without asking the user to resolve conflicts
and without a server deciding (the server only relays, see below). Today the core holds one
in-memory graph per process (ADR 0009) and enforces its invariants on every write: one level of
subtasks, no cycle of blocks links (ADR 0018), one open occurrence per series (ADR 0022). Undo
steps hold whole task values (ADR 0013). Unlinked links and stopped series are hard-deleted, and
tasks are soft-deleted. Concurrent edits are expected to be rare: one person, mostly one device at
a time.

**Decision.**
- **Replicas and clocks.** Each install has a random **replica ID**, stored in the database. Every
  local write is stamped with a **hybrid logical clock** (wall-clock ms, a counter, the replica ID),
  kept in the database. Receiving a change advances the local clock past it, so stamps stay causal
  even when device clocks disagree. The clock never moves more than 24 h ahead of the local wall
  clock, so a phone with a wrong clock can't drag every replica's stamps years ahead; received
  stamps are stored as received, and a local write is always stamped above the stamp of the group
  it replaces (refined by [0033](0033-remote-merge-and-effective-state.md): clamping the stored
  stamp itself would make replicas diverge).
- **State is a set of last-writer-wins registers.** Each synced entity is split into **field
  groups**. Fields that only make sense together form one group, so a merge never combines half of
  one edit with half of another:

  | Entity | Groups |
  |---|---|
  | Task | `alive` (soft delete) · `position` (day, parent, rank, postpone count) · `status` (phase, completed at, completed with parent, reopen phase, status note) · `title` · `notes` · `priority` · `collapsed` · `series` |
  | Link (per unordered pair) | `link` (present, kind, direction) |
  | Series | `present` · `rule` (rule, anchor) · `open` (open occurrence) |
  | Reminder (per task) | `reminder` (present, instant) |

  Each group keeps the stamp of its last write. A merge keeps, per group, the value with the
  highest stamp. Ties can't happen, because stamps include the replica ID. The merge is
  commutative, associative and idempotent, so replicas converge whatever order changes arrive in,
  and however often they arrive. This is a state-based CRDT, built into the model; no CRDT library.
- **Nothing is hard-deleted.** Unlink writes `present = false`, and stopping a series writes
  `present = false` (amends ADR 0018 and 0022). A delete only writes `alive`, so a concurrent edit
  never brings a deleted task back, and undoing a delete is a newer `alive = true`. Tombstones are
  kept for now; at personal scale they are small. Collecting them once every replica has seen them
  is left for later.
- **Changes travel as group writes.** The store writes each group change to an **outbox** in the
  same transaction as the mutation (entity, ID, group, value, stamp, replica). Sync pushes the
  outbox and pulls other replicas' writes. Transport, pairing, the relay and encryption are a
  separate ADR.
- **Remote changes enter through `ApplyRemote`** (amends ADR 0009). It merges into the store and
  the in-memory graph, bumps the local revision and publishes the change on `WatchChanges` with
  `origin_client_id = "sync:<replica>"`. It records no undo step and runs no command logic: no
  cascades and no generation. Cascades already happened as ordinary group writes on the replica
  that ran the command.
- **Invariants are normalized on read, not repaired by writes.** After a merge the stored registers
  may break an invariant that each replica enforced locally (A nested under B on one device, B
  under A on the other). The core derives an **effective state**, a pure function of the
  registers. It applies the same rules everywhere, never writes, and is cached in memory:
  - *Subtask cycles and depth:* a parent that would close a cycle or create a second level is
    ignored, losing at the newest `position` stamp, and the task is shown top-level on its day.
  - *Blocks-link cycles:* the link with the newest stamp in the cycle is treated as absent.
  - *Rank ties:* ordered by `(day, parent, rank, ID)`, as reads already are.
  - *A done parent with open subtasks:* shown as is. Its next command repairs it.

  The effective state is what every read, the API and the invariant checks see. A later local
  command on an affected task writes the effective value explicitly, as an ordinary new write.
  Repairs are never sync writes, so replicas can't ping-pong competing repairs.
- **Generated IDs are deterministic** (amends ADR 0022). The successor of occurrence `X` in series
  `R` gets the ID UUIDv5(`R`, `X`), and its copied subtasks get UUIDv5(successor, template subtask).
  Two replicas that complete the same occurrence while offline create the same task, and their
  writes merge instead of leaving two open occurrences. All other IDs stay client-chosen UUIDs
  (ADR 0014), so they never collide. The derivation is frozen, since every replica on every
  version must agree:
  - Both are RFC 9562 version-5 UUIDs, in canonical lower-case form, under the namespace
    `1a98b967-57f6-4df1-b6b2-bd93aab4e351`. The successor's name is `occurrence/<R>/<X>` and a
    copied subtask's `subtask/<successor>/<template>`, with the IDs as stored
    (`domain.OccurrenceID`, `domain.SubtaskOccurrenceID`, pinned by golden tests).
  - The series is part of the seed, so a new series over the same task (stop, then set a rule
    again) starts a new lineage instead of reusing the old successor's ID.
  - When a deleted task holds a derived ID (the generation was undone, then the occurrence was
    completed again), generation brings it back under that ID: copied afresh like any new
    occurrence, keeping its first `created_at` (the immutable `alive` value, ADR 0032). The core
    keeps an index of deleted tasks for this (amends ADR 0009).
  - When a live task holds a derived ID, it is never touched: the generated task gets a random ID,
    and the command succeeds.
- **Undo stays per device** (amends ADR 0013). When `ApplyRemote` changes an entity, every undo and
  redo step on this replica that touches that entity is dropped. Undoing a step whose tasks another
  device has changed since would silently overwrite that device's edit with whole old values.
  *Matching by kind and the shared-entity rule are in [0013](0013-undo-steps.md).*
- **Revisions stay local.** Each replica's revision is its own sequence for `WatchChanges` and
  snapshots (ADR 0004/0014). It is never compared across replicas.
- **The store becomes sync-capable** (amends ADR 0002). A migration adds the replica ID and clock,
  per-group stamps, the outbox, and link and series tombstones. The `core.Store` port gains the
  outbox and remote-merge operations.

**Not decided here.**
- Transport, pairing, the relay or worker, and end-to-end encryption: next ADR.
- Reminder delivery across devices: amends ADR 0024.
- Tombstone collection.

**Alternatives.**
- *A CRDT library (Automerge, Loro, cr-sqlite):* cgo, and a document model that doesn't fit the
  relational store and in-memory graph. It would still need the invariant rules above.
- *Replaying commands on other replicas:* commands are evaluated against state that has diverged,
  so replicas would reach different results.
- *Last-writer-wins per row:* concurrent edits to different fields (title on one device, day on the
  other) would lose one of them.
- *Repairing invariants with sync writes:* replicas with different partial states would write
  competing repairs.
- *Server-authoritative merge:* the phone must work offline.

**Consequences.**
- The core splits stored registers from the effective state, and the invariant checks of ADR 0018
  and 0019 run on the effective state. This is the riskiest change. It needs **property tests**:
  random concurrent edits on two or three replicas, merged in random orders, must leave every
  replica identical and every effective state valid.
- A concurrent edit to the same group on two devices keeps the newer one; the other is lost
  silently. Notes are the likeliest place this hurts. Keeping the losing version as a recoverable
  copy can be added later without changing the model.
- Concurrent postpones count once: the postpone count is in `position` and is not a counter.
- Undo history is lost for entities another device changed, which can surprise someone who edits on
  two devices at the same time.
- A device offline for months merges by stamp, like any other: each of its writes wins only where
  no other replica wrote that group later. Because `alive` is its own group, its edits to a task
  deleted elsewhere don't bring the task back; they become visible only if the delete is undone.
