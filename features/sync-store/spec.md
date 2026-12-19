# Sync-capable store (replica clock, group stamps, outbox, tombstones)
Source: ADR 0029 (`docs/adr/0029-sync-model.md`), ADR 0031 (reminder consumption), mobile roadmap feature 1 · Size: large · Format: full

## Problem
ADR 0029 makes every install a replica that merges others' changes per field group by last-writer-wins.
Today the SQLite store keeps only current values: no replica identity, no clock, no record of when
each group last changed or of what must be sent to other devices. Links, series and reminders are
hard-deleted, so their removal can't be propagated. Nothing can sync until the store records this.

## Goals
- Each install has a stable random **replica ID** and a persisted **hybrid logical clock** (HLC).
- Every entity group listed in ADR 0029 carries the **stamp** of its last write.
- Every group change is recorded in an **outbox** in the same transaction as the change, ready for a
  later sync feature to push, and the `core.Store` port can read and acknowledge it.
- Removals of links, series and reminders become **tombstones** (`present = false`) instead of deletes.
- Existing user databases upgrade in place, and their whole current state is queued for the first sync.
- Behaviour through the API is unchanged.

## Non-goals
- Applying remote changes (`ApplyRemote`), effective-state normalization, merge property tests (feature 3).
- Deterministic occurrence IDs (feature 2); per-device undo (feature 4).
- SyncService, worker, transport, pairing, encryption (features 5+). The outbox is local plaintext in the same DB.
- Tombstone collection / purging.
- Any proto, API, UI or user-visible change.
- Detecting a database file copied to another machine (two installs sharing a replica ID).

## Users & scenarios
- **The person, upgrading the Mac app:** launches the new build on their existing database; everything
  looks and behaves as before. Behind the scenes their data is stamped and queued for a first sync.
- **A later sync feature (developer):** reads pending outbox entries in order, pushes them, and
  acknowledges what the worker stored, without missing a change made in between.
- **Feature 3 (developer):** uses the clock's receive operation when merging remote stamps.

## Behavior

### Vocabulary
- **Stamp:** `(wall ms, counter, replica ID)`, totally ordered by wall, then counter, then replica ID.
- **Groups** (exactly ADR 0029's table):

  | Entity | Entity ID | Groups (fields) |
  |---|---|---|
  | Task | task ID | `alive` (not deleted) · `position` (day, parent, rank, postpone count) · `status` (phase, completed at, completed with parent, reopen phase, status note) · `title` · `notes` · `priority` · `collapsed` · `series` (series ID) |
  | Link | the unordered task pair | `link` (present, kind, direction: which task of the pair blocks the other) |
  | Series | series ID | `present` · `rule` (rule, anchor) · `open` (open occurrence ID) |
  | Reminder | task ID | `reminder` (present, instant) |

  Task `created at`/`updated at` are not groups of their own; the immutable `created at` is carried in the
  `alive` value (design gate), `updated at` is not synced. A group's value carries every field listed for it.

### Replica and clock
- The replica ID is generated at random the first time a database is opened or migrated, stored in the
  database, and never changes afterwards. Two databases created separately have different IDs.
- Every local write takes a new stamp from the HLC: strictly greater than every stamp this replica has
  issued or received before, across restarts, even if the wall clock moves backwards.
- **Receive** (unit-level, no production caller yet): given a remote stamp, the clock advances so that
  its next local stamp is greater than the remote one. A remote stamp whose wall time is more than 24 h
  ahead of the local wall clock is first clamped to the local wall clock (the stamp the caller should
  store is the clamped one), so it cannot push the local clock into the future.

### Stamping and the outbox
- When a write changes a group's value, that group gets a new stamp and one outbox entry is recorded,
  in the same transaction as the write.
- A group whose value is unchanged by a write keeps its stamp and records nothing, even when the
  entity is saved whole (edits, undo, redo).
- Creating an entity stamps and records **all** its groups.
- One command can change many groups and entities (cascades, completing an occurrence, undo): each
  changed group is recorded. Stamps within one command are distinct.
- An outbox entry holds: a sequence number (increasing in recording order), entity type, entity ID,
  group, the group's full value, the stamp, the replica ID, and a value schema version (`1`).
- The outbox keeps at most **one pending entry per (entity type, entity ID, group)**: a newer write
  replaces the pending one and gets a new, higher sequence number.
- **Port operations:** read pending entries in sequence order (with a limit), and acknowledge up to a
  sequence number, which removes the pending entries with a sequence at or below it. An entry that
  was replaced after being read has a higher sequence, so acknowledging the read batch never removes it.
- A write that fails (rolled back) records no outbox entry and changes no stamp.

### Tombstones
- Unlinking writes the link group with `present = false`; linking the same pair again (any kind or
  direction) writes `present = true` with the new kind and direction.
- Stopping a series writes series `present = false`; undoing the stop writes `present = true`.
- Consuming a due reminder (ADR 0031) and clearing a reminder both write `reminder` `present = false`;
  setting or snoozing writes `present = true` with the instant.
- Deleting a task writes `alive = false` (and the same for every cascaded subtask); undoing writes `alive = true`.
- Tombstoned links, series and reminders are invisible to every read: loading at startup, and so the
  API, behaves as if they were deleted. They survive restarts.

### Migration
- Opening a database from the current schema upgrades it in place, in one step that either completes or
  leaves the database as it was.
- After the upgrade: the database has a replica ID; every existing group of every task (including
  soft-deleted ones, as `alive = false`), link, series and reminder has a stamp from this replica; and the
  outbox holds one entry per such group, so the first sync publishes the whole current state.
- Opening an already upgraded database again changes nothing (same replica ID, no new outbox entries).

## Acceptance criteria
Observed through the API (generated client) and, for stamps and the outbox, through the `core.Store`
port of the same SQLite store the app runs on. Clock-receive ACs are unit-level.

- **AC-1** Replica ID is stable and unique
  Given a new database, When it is opened, closed and reopened, Then every outbox entry from both
  sessions carries the same replica ID; And Given two separately created databases, Then their replica IDs differ.
- **AC-2** Creating a task records all its groups
  Given an empty outbox, When a task is created through the API, Then the outbox holds exactly one entry
  per task group (`alive`, `position`, `status`, `title`, `notes`, `priority`, `collapsed`, `series`), each
  with that task's ID, the values the API reports for the task (`alive` includes its creation time), replica ID, schema version 1, and distinct stamps.
- **AC-3** An edit records only the changed group
  Given a created task and an acknowledged outbox, When only its title is edited, Then the outbox holds
  exactly one entry: group `title` with the new title and a stamp greater than every earlier stamp.
- **AC-4** A no-op write records nothing
  Given an acknowledged outbox, When a task is saved with values identical to its current ones (e.g.
  setting the same priority), Then the outbox stays empty.
- **AC-5** Undo and redo record only what they change
  Given a task whose title was edited and an acknowledged outbox, When the edit is undone, Then the
  outbox holds one `title` entry with the old title; When it is redone, the pending `title` entry holds the new title.
- **AC-6** Cascades record every changed entity
  Given a parent task with two subtasks and an acknowledged outbox, When the parent is deleted, Then the
  outbox holds an `alive = false` entry for the parent and each subtask; When the delete is undone, the
  pending `alive` entries become `alive = true`.
- **AC-7** Moving a task records the position group
  Given two tasks on a day and an acknowledged outbox, When one is reordered or moved to another day,
  Then the outbox holds a `position` entry for each task whose day, parent, rank or postpone count changed, and nothing else.
- **AC-8** Status changes record the status group
  Given an open task and an acknowledged outbox, When it is completed, Then the outbox holds a `status`
  entry with the done phase and completion time, and no other group of that task.
- **AC-9** Unlink is a tombstone
  Given two linked tasks and an acknowledged outbox, When they are unlinked, Then the API no longer
  reports the link, and the outbox holds one `link` entry for the pair with `present = false`; And after
  a restart the API still reports no link.
- **AC-10** Relinking a tombstoned pair
  Given an unlinked pair, When the pair is linked again (with the opposite direction), Then the API
  reports the new link, and the pending `link` entry has `present = true` with the new kind and direction.
- **AC-11** Link entity is the unordered pair
  Given tasks A and B, When A is linked to B and later B to A is written for the same pair, Then the outbox
  never holds two pending `link` entries for {A, B}; the entity ID is identical whichever task is named first.
- **AC-12** Stopping a series is a tombstone
  Given a recurring task and an acknowledged outbox, When its series is stopped, Then the API reports the
  task as non-recurring, and the outbox holds series `present = false`; When the stop is undone, the API
  reports the series again and the pending entry has `present = true`; And after a restart the stopped
  series stays stopped.
- **AC-13** Series groups
  Given a new recurring task, Then the outbox holds the series' `present`, `rule` and `open` entries and the
  task's `series` entry; When the occurrence is completed and its successor generated, Then the outbox holds
  the successor's groups, the old occurrence's `status`, and the series' `open` pointing at the successor.
- **AC-14** Reminder set, clear and consume are register writes
  Given a task, When a reminder is set, Then the outbox holds a `reminder` entry with `present = true` and the
  instant; When it is cleared, the pending entry has `present = false`; And Given a reminder that comes due
  while reminders are watched, When it is delivered, Then the pending entry has `present = false`, the API
  reports no reminder for the task, and after a restart it is not delivered again.
- **AC-15** Outbox keeps the newest write per group
  Given an acknowledged outbox, When a task's title is edited three times, Then the outbox holds one `title`
  entry, with the last title and the highest sequence.
- **AC-16** Acknowledging does not lose later writes
  Given pending entries read up to sequence N, When the same group is written again (getting a sequence
  above N) and the outbox is acknowledged up to N, Then the newer entry is still pending; And entries
  with sequence ≤ N that were not replaced are gone.
- **AC-17** Reading the outbox
  Given more pending entries than the limit, When the outbox is read with a limit, Then it returns that many
  entries in increasing sequence order, and reading again returns the same entries until they are acknowledged.
- **AC-18** Failed writes leave no trace
  Given an acknowledged outbox, When a write is rejected (e.g. a link that would create a cycle) or the store
  transaction fails, Then the outbox stays empty and the task's data is unchanged.
- **AC-19** Stamps increase across restarts and clock steps back
  Given a database whose last stamp has wall time T, When it is reopened with the wall clock set before T and
  a task is edited, Then the new stamp is greater than every earlier stamp.
- **AC-20** Upgrading an existing database
  Given a database at the previous schema with live and soft-deleted tasks, links, a series and a reminder,
  When the new app opens it, Then the API reports exactly the same tasks, links, series and reminders as
  before; the outbox holds one entry per group of every task (soft-deleted ones as `alive = false`), link,
  series and reminder, all from the new replica ID; And reopening adds no entries and keeps the replica ID.
- **AC-21** Upgrade is all or nothing
  Given a database at the previous schema, When the upgrade fails partway, Then the database is left at the
  previous schema with its data intact, and the next open retries the upgrade.
- **AC-22** API behaviour is unchanged
  Given the existing acceptance and e2e suites, When run against this build, Then they pass unchanged, and the
  protos have no change.
- **AC-23** Clock receive advances past remote stamps (unit)
  Given a clock at stamp L, When it receives a remote stamp R > L whose wall time is within 24 h of the local
  wall clock, Then the next local stamp is greater than R.
- **AC-24** Far-future remote stamps are clamped (unit)
  Given a local wall clock W, When the clock receives a remote stamp whose wall time is more than 24 h after W,
  Then receive returns a stamp whose wall time is W (not the remote one), and the next local stamp has a wall
  time no greater than W plus the elapsed local time.
- **AC-25** Write performance stays in budget
  Given the existing benchmarks (`make bench`), When run against this build, Then every budget still passes.

## Edge cases & errors
- Rolled-back mutation (store error, invariant rejection) → AC-18.
- Wall clock steps backwards / reopening → AC-19. Far-future remote stamps → AC-24.
- Same group written repeatedly before ack → AC-15; written between read and ack → AC-16.
- Pair written in either orientation, kind/direction change on relink → AC-10, AC-11.
- Remove and re-add in one mutation (series replaced, link replaced) → ends as one pending entry with the final
  value, covered by AC-10/AC-12 behaviour.
- Reminder of a soft-deleted task stays (undo of delete restores it): unchanged, part of AC-22; migration seeds it (AC-20).
- Cascaded deletes and generation → AC-6, AC-13.
- Partial migration → AC-21. Copied database files sharing a replica ID → non-goal.
- Ack with a sequence beyond the highest pending → removes everything pending, no error. Ack of an
  already-acknowledged sequence → no-op.

## Rollout & migration
- Ships on the `mobile` branch with the next migration number (claim it in the design after checking in-flight branches).
- One in-place migration on first open (AC-20, AC-21); no flag, nothing user-visible. There is no downgrade path:
  an older build refuses a newer schema as it does today.
- The outbox grows to one entry per group of current state and stays there until a sync feature acknowledges it;
  that is expected and bounded by AC-15's coalescing.

## Observability & success metrics
- No new logs, metrics or UI. Success: AC-22 and AC-25 pass, and an upgraded real user database (the author's)
  opens with identical content.

## Security & privacy considerations
- The outbox holds plaintext values in the same local database as the data itself; no new exposure.
  Encryption happens at the transport (ADR 0030).
- The replica ID is random, not derived from hardware or the user, and is not secret.

## Open questions
None.
