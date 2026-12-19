# Handoff: occurrence-ids

**Mode:** lean. **Target branch:** `mobile` (PR targets `mobile`, not `main`).

## Source
Feature 2 of the mobile/sync roadmap. Implements ADR 0029's "Generated IDs are deterministic" (amends ADR 0022):

- The successor of recurring occurrence `X` (created when `X` is completed/advanced) gets the ID UUIDv5(`X`).
- Its copied subtasks get UUIDv5(successor, template subtask).
- Goal: two replicas that complete the same occurrence while offline create the *same* task, so their group writes
  merge (sync-store, PR #66, already records stamps/outbox) instead of leaving two open occurrences.
- All other IDs stay client-chosen UUIDs (ADR 0014).

## Context
- Builds on sync-store (merged as acc27ee, ADR 0032 "sync store records"). Read its spec/design in
  `.factory/features/sync-store/` and ADR 0032 for how generation is currently recorded in the outbox.
- Pick the UUIDv5 namespace deliberately (a fixed dayplan namespace UUID) and document it; it can never change.
- Consider what happens when the deterministic ID already exists locally (e.g. the occurrence was completed,
  reopened, completed again; or undo/redo of a completion): generation must be idempotent and not collide or
  resurrect a deleted successor unexpectedly. Spec should pin these cases down.
- Existing databases: successors already generated keep their random IDs (no rewrite).

## Out of scope
ApplyRemote / effective-state normalization (feature 3), per-device undo (feature 4), sync transport.

## Constraints
- API behaviour unchanged except the IDs of generated occurrences; no proto changes expected.
- All existing tests keep passing; ADR 0022 text updated if its description of generation changes.

First step: Run the spec phase.
