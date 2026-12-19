# Handoff: device-undo

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 4 of the mobile/sync roadmap. Implements ADR 0029's "Undo stays per device" (amends ADR 0013):

- Undo/redo history stays local to each replica (never synced).
- When `ApplyRemote` changes an entity, every undo **and** redo step on this replica that touches that entity is
  dropped. Undoing a step whose tasks another device changed since would silently overwrite that device's edit
  with whole old values.
- Consequence accepted in ADR 0029: undo history is lost for entities another device changed.

## Context
- Builds on apply-remote (#68, e775f16). Its settled decision: "ApplyRemote reports exactly which entities it
  changed (RemoteResult.Changed) so feature 4 can drop steps." Read `.factory/features/apply-remote/` (spec,
  design, settled) and ADR 0032.
- Decide in spec: what counts as "touches" (tasks, links, series, reminders inside a step; a step touching
  several entities where only one changed remotely → drop the whole step); whether a remote write that loses the
  merge (no effective change) drops anything (it shouldn't); whether dropping steps notifies the UI (undo/redo
  availability on WatchChanges / snapshot, if exposed today) so the Undo button/shortcut state stays correct.
- Undo steps already re-apply effective values via the sync-capable store; check how an undo after a remote
  change that did NOT touch the step's entities still behaves.

## Out of scope
SyncService/transport (feature 5+), any UI changes beyond what existing undo availability signals already cover.

## Constraints
- Single-replica behaviour unchanged; all existing tests keep passing. Update ADR 0013 in the same slice.

First step: Run the spec phase.
