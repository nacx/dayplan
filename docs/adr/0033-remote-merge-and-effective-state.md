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
# 33. Remote merge and effective state

**Status:** accepted (2026-12-19); refines [0029](0029-sync-model.md) (and corrects its clock
clamp and read order wording); amends [0009](0009-in-memory-graph-write-through.md),
[0018](0018-task-links.md), [0019](0019-subtasks.md), [0022](0022-recurring-series.md) and
[0032](0032-sync-store-records.md); amended by [0035](0035-sync-client.md): the value cap
`domain.MaxGroupValue` is the worst case a valid task encodes to

**Context.** ADR 0029 decides that other replicas' group writes enter through `ApplyRemote`, merge
last-writer-wins per group, and that invariants broken by a merge are normalized on read into an
effective state. ADR 0032 records local writes as stamped groups. This ADR decides how the store
and the core do the merge and keep the effective state, and corrects two statements of ADR 0029:
- Clamping a received stamp to the receiver's own clock makes replicas diverge: two receivers clamp
  the same write to different stamps.
- Reads order tasks by (day, rank, ID), not (day, parent, rank, ID).

**Decision.**
- **The store merges.** `core.Store` gains `Merge(writes)`, which, in one transaction under the
  store's lock, compares each write's stamp with the stored stamp of its (entity, ID, group) and
  keeps strictly newer ones. It writes the winning value onto the entity's row and never writes the
  outbox. It returns the entities whose rows changed, with their current values and the stamps the
  core needs. `Apply` also returns the stamps it recorded, and `LoadStamps` loads them at startup.
- **What can't be shown is held.** A new `sync_held` table keeps winning values the app can't put on
  a row:
  - groups of an entity that isn't complete yet. A task needs `alive`, `position` and `title`; a
    series needs `present` and `rule`. Once they are all there, every held group of the entity is
    applied to its new row;
  - unknown entities or groups, and values of a schema version above 1. These are kept and merged
    by stamp, never interpreted, and the row keeps the last value of that group it could read.

  The register's stamp is always in `sync_stamps`.
- **No foreign keys.** Merged rows can point at tasks this replica doesn't have yet (a subtask's
  parent, a link's other end, a reminder's task), so `tasks`, `task_links` and `reminders` lose their
  `REFERENCES` (migration 0008). The core keeps integrity.
- **Clock.**
  - Received stamps are stored exactly as received, so every replica decides each merge the same
    way. One validity rule holds for received and issued stamps (`domain.ValidStamp`: wall time
    from 1 ms to the end of `domain.LastDay`): a received stamp outside it makes its batch
    malformed, and a local write whose stamp above the stored one would fall outside it (another
    device wrote that register at the very limit) is refused with a failed precondition, so a
    replica never issues a stamp its peers would reject and registers never split.
  - The clock advances past received stamps, but never beyond the local wall clock + 24 h.
  - A local write to a group is stamped above that group's stored stamp (`HLC.TickAbove`), so a
    local edit always wins over the value it replaces, even when a device with a wrong clock wrote
    it.
- **The graph holds the effective state** (amends 0009). The core's in-memory tasks and links are
  the effective values, so every read and check sees them. A small cache keeps the stored values
  they override and the stamps that order the rules.
  - **Parents:** tasks are taken oldest `position` stamp first. A task keeps its stored parent only
    if, given the parents kept so far, the parent is live, isn't the task itself, is on the same
    day and is top-level, and the task has no kept subtask (amends 0019).
  - **Blocks links:** links between live tasks are taken oldest stamp first. One that would close a
    cycle with those kept so far is absent (amends 0018).
  - Ties are broken by ID. Reads keep ordering by (day, rank, ID).

  The rules are pure domain functions, rerun after a merge, when overrides exist, or when a task
  comes back.
- **Local commands write effective values.** A command writes whole tasks from memory, so a task
  whose parent is ignored gets its parent cleared in the store. If a structural command (parent,
  day, liveness, link) would have its own write overridden by a stored override, it also writes the
  current overrides out as their effective values, in the store only and never in undo history.
  A merge itself never writes.
- **Never blame the step** (amends 0019, 0022). A merge can leave a done parent with an open subtask
  or break a series rule. Such a rule fails a command only for an instance it creates, judged
  against the current in-memory state: the (parent, subtask) pair, the task, or the series.
- **Revived links** (amends 0018). When generation brings a deleted occurrence back, it writes any
  of its links that would close a Blocks cycle as absent, so completing an occurrence never fails.
  Undoing a delete still fails on a cycle, as before.
- **Replica-local metadata.** `updated_at` and `deleted_at` are not synced. `updated_at` is when
  this replica last changed the row.
- **Events and results.** A batch that changes what the API shows bumps the revision once and
  publishes one change with origin `sync:<source replica>`. `ApplyRemote` returns the entities whose
  registers changed (for per-device undo) and counts of the batch's writes. Its caller logs them.

**Alternatives.**
- *Keep the foreign keys and hold every unresolved write:* rows would differ from registers, so a
  local write couldn't store the effective value.
- *A full register table beside the rows:* two copies of all state to keep in step.
- *An overlay applied at every read:* more than 40 call sites read parents and links, and one
  missed is a silent bug.
- *Clamp received stamps:* replicas diverge (see Context).
- *Repair invariants with writes on merge:* replicas with different partial states would write
  competing repairs (ADR 0029).

**Consequences.**
- Registers always converge. While a newer app's value (schema version > 1) wins a known group,
  replicas show their own last readable value, so their effective states can differ until a
  version-1 write arrives. A task whose required group has only ever arrived at a newer version
  isn't shown.
- An ignored parent or absent link can take effect again when what blocked it changes, unless a
  local write replaced it.
- Concurrent edits stay silent last-writer-wins, as ADR 0029 says.
