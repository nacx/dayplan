# Handoff: sync-store

**Mode:** lean. **Target branch:** `mobile` (PR targets `mobile`, not `main`).

## Source
Feature 1 of the mobile/sync roadmap. Implements the store half of ADR 0029 (accepted):
make the SQLite store sync-capable.

- Replica ID (random, per install) and hybrid logical clock (wall ms, counter, replica), persisted in the DB.
  Stamps >24h ahead of the local wall clock are clamped.
- Per-field-group stamps on tasks, links, series and reminders, using the groups in ADR 0029's table:
  Task: alive · position (day, parent, rank, postpone count) · status (phase, completed at, completed with parent,
  reopen phase, status note) · title · notes · priority · collapsed · series.
  Link (per unordered pair): link (present, kind, direction). Series: present · rule (rule, anchor) · open.
  Reminder (per task): reminder (present, instant).
- Outbox: every group change written in the same transaction as the mutation (entity, ID, group, value, stamp, replica).
- Tombstones: unlink writes link present=false; stopping a series writes present=false; consuming a reminder
  writes reminder present=false (ADR 0031) instead of deleting rows. Reads must ignore tombstoned rows, so
  behaviour through the API is unchanged.
- `core.Store` port gains the outbox operations needed now (read/ack the outbox) — remote merge comes later.

## Out of scope (later features)
- ApplyRemote, effective-state normalization, property tests (feature 3).
- Deterministic occurrence IDs (feature 2). Per-device undo (feature 4).
- SyncService, worker, transport, encryption (features 5+).

## Constraints
- All existing tests must keep passing; API behaviour unchanged (no proto changes expected).
- Migration must upgrade an existing user database in place (existing rows get an initial stamp from this replica
  and, arguably, outbox entries so a first sync publishes them — decide in spec/design).
- Related ADRs: 0002 (store), 0009 (graph write-through), 0013 (undo), 0018 (links), 0022 (series), 0024/0031 (reminders), 0029, 0030.

First step: Run the spec phase.
