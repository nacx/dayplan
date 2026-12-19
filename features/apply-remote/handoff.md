# Handoff: apply-remote

**Mode:** full (agreed in the roadmap: ADR 0029 calls this the riskiest change). **Target branch:** `mobile`.

## Source
Feature 3 of the mobile/sync roadmap. Implements the merge half of ADR 0029 (accepted):

- **`ApplyRemote`** (amends ADR 0009): takes other replicas' group writes (entity, ID, group, value, stamp, replica)
  and merges them per group, last-writer-wins by HLC stamp. Merges into the store and the in-memory graph, advances
  the local HLC past received stamps (with the 24 h clamp), bumps the local revision and publishes on `WatchChanges`
  with `origin_client_id = "sync:<replica>"`. No undo step, no command logic: no cascades, no generation.
  Remote writes must NOT be re-added to the local outbox. Merge must be commutative, associative, idempotent.
- **Effective state, normalized on read**: a pure function of the stored registers, cached in memory, never written:
  - subtask cycles / second level: the parent that would close a cycle or nest deeper is ignored (losing at the
    newest `position` stamp); the task shows top-level on its day;
  - blocks-link cycles: the link with the newest stamp in the cycle is treated as absent;
  - rank ties: order by (day, parent, rank, ID);
  - done parent with open subtasks: shown as is; its next command repairs it.
  Every read, the API and the invariant checks (ADR 0018/0019) see the effective state. A later local command on
  an affected task writes the effective value explicitly as an ordinary write. Repairs are never sync writes.
- **Property tests**: random concurrent edits on 2–3 replicas (in-process cores, each with its own store),
  exchanged in random orders/duplicates, must leave every replica's registers identical and every effective
  state valid. Use Go's testing/quick or rapid-style generators; keep them deterministic by seed and fast in CI.

## Context
- Builds on sync-store (#66, ADR 0032 "sync store records": group values are domain contracts in
  internal/domain/groups.go, HLC in internal/domain/sync.go, outbox in internal/store/sqlite/sync.go) and
  occurrence-ids (#67: derived successor IDs; seed is series ID + occurrence ID; derived ID colliding with a live
  task falls back to random). Read their spec/design/settled in `.factory/features/sync-store/` and
  `.factory/features/occurrence-ids/` and ADR 0032.
- Unknown groups / newer schema versions from a newer app: keep and leave alone (ADR 0030 versioning) — decide
  how much of that lands here vs the transport feature.
- Reminders: a remote `present=false` for a reminder must stop local delivery (ADR 0031) — at least the store/graph
  side lands here; delivery hold logic is feature 8.
- How ApplyRemote is exposed: core method + Store port operation; no public API/proto yet (SyncService is feature 5),
  unless the design argues for an internal test hook.

## Out of scope
Per-device undo invalidation (feature 4 — but note ApplyRemote must make it possible), SyncService/worker/transport
(5+), encryption, tombstone collection.

## Constraints
- Local behaviour unchanged for a single replica: all existing tests keep passing.
- Update ADRs 0009/0032 (and 0029 if wording drifts) in the same slices that change the mechanism.

First step: Run the spec phase.
