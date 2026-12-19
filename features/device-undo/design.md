# Design: Per-device undo that drops steps touched by remote changes
Spec: ./spec.md · Exemplar feature: apply-remote (#68, e775f16), whose `RemoteResult.Changed` this consumes; the undo history code itself (`internal/core/undo.go`, ADR 0013) for style.

## Overview
`ApplyRemote` already merges a batch, holding `s.mu`, and reports `merged.Changed`, the entities whose
stored register changed. This feature adds one call in that critical section,
`s.history.drop(merged.Changed)`, right after `s.commit`. `histories.drop` walks every client history.
In each one it drops every undo and redo step that holds a changed entity. It then keeps dropping steps
that share an entity with a dropped step until it reaches a fixed point, and seals any history it
changed. A step's entities come from a new `step.refs()`, which maps its four before/after maps to
`EntityRef`s by kind: task ID, `domain.PairID`, task ID for a reminder, and series ID. Nothing else in
the core changes, because Undo/Redo already act on whatever is left (or are the usual no-op).

In the UI, `TaskStore` drops matching steps from its `UndoMirror` when a `WatchChanges` event arrives
whose `originClientId` starts with `sync:`. The mirror steps hold only tasks and series, so it uses the
event's `upserted`, `removedIds`, `series` and `removedSeriesIds` with the same fixed-point rule. The
mirror runs this before the revision check in `#applyEvent`, so a sync event that arrives after a newer
answer still drops. There are no proto, API, store or migration changes. ADR 0013 records the rule
(amended by 0029).

## Diagrams

Placement. Legend: solid accent = new, dashed accent = changed, grey = existing.
```mermaid
flowchart LR
  subgraph core["internal/core"]
    AR["Service.ApplyRemote"]:::changed
    HD["histories.drop"]:::new
    SR["step.refs"]:::new
    UR["Service.Undo / Redo"]:::existing
    H["histories / history / step"]:::existing
    M["core.Store.Merge port → Merged.Changed"]:::existing
  end
  subgraph store["internal/store/sqlite"]
    SQ["sqlite Store"]:::existing
  end
  subgraph ui["ui/src/lib/stores"]
    AE["TaskStore.#applyEvent"]:::changed
    UM["UndoMirror.dropSynced"]:::new
  end
  AR --> M
  AR --> HD
  HD --> SR
  HD --> H
  UR --> H
  AE --> UM
  SQ -. implements .-> M
  classDef new fill:#2b6cb0,color:#fff,stroke:#2b6cb0
  classDef changed fill:#fff,color:#2b6cb0,stroke:#2b6cb0,stroke-dasharray:4 3
  classDef existing fill:#eee,color:#555,stroke:#aaa
```

Types and methods introduced (no new interfaces: everything stays inside the core's undo types and the UI store).
```mermaid
classDiagram
  class Service {
    +ApplyRemote(ctx, RemoteBatch) RemoteResult, error
    -history histories
  }
  class histories {
    -byClient map~ClientID~*history
    -drop(changed []EntityRef)
  }
  class history {
    -undo []step
    -redo []step
    -sealed bool
    -drop(changed map~EntityRef~bool) bool
  }
  class step {
    -refs() []EntityRef
  }
  class UndoMirror {
    +dropSynced(tasks: Iterable~string~, series: Iterable~string~) void
  }
  class TaskStore {
    -applyEvent(ev ChangeEvent) void
  }
  Service --> histories : drop(merged.Changed)
  histories --> history : drop per client
  history --> step : refs()
  TaskStore --> UndoMirror : dropSynced on sync origin
```

AC-4 happy path: a remote change drops the touching step and the steps linked to it.
```mermaid
sequenceDiagram
  participant Sync as sync worker / harness.Exchange
  participant S as Service.ApplyRemote
  participant St as Store.Merge
  participant H as histories.drop
  participant C as client (Undo)
  Sync->>S: ApplyRemote(batch: T2 position wins)
  S->>St: Merge(writes)
  St-->>S: Merged{Changed: [task T2]}
  S->>S: commit, normalize
  S->>H: drop([task T2])
  H->>H: step3 holds T2, drop it and add T1
  H->>H: step2 holds T1, drop it (fixed point)
  H->>H: seal (history changed)
  S-->>Sync: RemoteResult
  C->>S: Undo → reverts step4 (U)
  C->>S: Undo → reverts step1 (W)
  C->>S: Undo → no-op (revision unchanged)
```

Failure / nothing-to-drop paths (AC-5, the malformed batch).
```mermaid
sequenceDiagram
  participant Sync
  participant S as Service.ApplyRemote
  participant St as Store.Merge
  participant H as histories.drop
  Sync->>S: ApplyRemote(batch)
  alt malformed write
    S-->>Sync: ErrInvalid (no merge, history untouched)
  else Merge fails
    St-->>S: error
    S-->>Sync: error (history untouched)
  else every write loses
    St-->>S: Merged{Changed: []}
    S->>H: drop([]) → no-op
    S-->>Sync: RemoteResult{Ignored: n}
  end
```

UI mirror on a sync event (AC-12).
```mermaid
sequenceDiagram
  participant W as watchChanges stream
  participant T as TaskStore.#applyEvent
  participant M as UndoMirror
  W->>T: ChangeEvent{originClientId: "sync:R2", upserted:[T]}
  alt origin starts with "sync:"
    T->>M: dropSynced([T], [])
    M->>M: drop steps holding T (+ shared-entity fixed point), seal if changed
  end
  T->>T: revision check, apply upserts/removals
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `step.refs` | `internal/core/undo.go` | new | The `EntityRef`s a step holds: every key of `before`/`after` (task), `linksBefore`/`linksAfter` (link, `domain.PairID`), `remindersBefore`/`remindersAfter` (reminder, task ID) and `seriesBefore`/`seriesAfter` (series), each once |
| `history.drop` | `internal/core/undo.go` | new | Removes the steps of both stacks that hold a ref in the set, extending the set with each dropped step's refs until a fixed point. Keeps the order of the rest, seals when anything was dropped, and reports whether it dropped |
| `histories.drop` | `internal/core/undo.go` | new | Runs `history.drop` on every client history (each with its own copy of the changed set). Does not touch the LRU clock |
| `Service.ApplyRemote` | `internal/core/remote.go` | changed | Calls `s.history.drop(merged.Changed)` after `s.commit` and under `s.mu`, before the early "nothing visible" return, so AC-6 (no event) still drops. Doc comment updated |
| `UndoMirror.dropSynced` | `ui/src/lib/stores/tasks.svelte.ts` | new | The TS twin for task and series IDs over the mirror's `before`/`after`/`seriesBefore`/`seriesAfter` keys. Same fixed point. It also counts the redo copy that an in-flight `record` saved: a pending restore must not bring a dropped step back (ARCH-3). It adds dropped steps to a `#dropped: WeakSet<Step>`, and `record`'s `back` filters the saved `redo` through that set before restoring it. Bumps `#version` and seals when anything was dropped |
| `TaskStore.#applyEvent` | same file | changed | When `ev.originClientId` starts with `SYNC_ORIGIN_PREFIX` (`"sync:"`, a named constant whose comment points at its twin `core.SyncClient`), it calls `#mirror.dropSynced(...)` with the event's task and series IDs before the revision check |
| `ChangeEvent.origin_client_id` doc | `api/dayplan/v1/planner.proto:1137` | changed (comment only) | Documents that changes merged from another replica carry `sync:<replica>` (ADR 0029). Regenerated with `make gen`; `buf breaking` stays clean |
| ADR 0013 | `docs/adr/0013-undo-steps.md` | changed | Status line "amended by [0029]" plus a "Remote changes" paragraph: what is dropped, matching by kind, the shared-entity fixed point and the UI mirror |
| abstractions / conventions brain | `.factory` | learn phase | Add `histories.drop` to the undo row, and register `UndoMirror.dropSynced` ↔ `histories.drop` and `SYNC_ORIGIN_PREFIX` ↔ `SyncClient` as prediction mirrors (conventions → "change both together"). Also note that anything removing mirror steps outside record/undo/redo must invalidate the copies `Recorded` closures saved (learn phase, not mid-feature) |

## Interfaces & contracts
```go
// internal/core/undo.go

// refs returns the entities s holds before or after it, by kind: its tasks, its link pairs
// (domain.PairID), its tasks' reminders and its series, each once, in no particular order.
func (s step) refs() []EntityRef

// drop removes from both stacks every step holding an entity in changed, then every step sharing
// an entity with a removed one, until none is left to remove (the set grows with each removed
// step's refs, so undoing a kept step never silently reverts a dropped one). The rest keep their
// order. It seals the history when it removed anything and reports whether it did.
// See docs/adr/0013-undo-steps.md.
func (h *history) drop(changed map[EntityRef]bool) bool

// drop runs history.drop on every client's history with the entities a remote batch changed.
// It never marks a history as used.
func (hs *histories) drop(changed []EntityRef)
```
```ts
// ui/src/lib/stores/tasks.svelte.ts (class UndoMirror)

/**
 * Drops every undo and redo step holding one of the tasks or series a sync change listed, then
 * every step sharing a task or series with a dropped one, until none is left (core
 * histories.drop). Seals the history when it dropped anything. A redo stack that an in-flight
 * record saved for its `back` never brings a dropped step back.
 */
dropSynced(tasks: Iterable<string>, series: Iterable<string>): void

/** The origin prefix of changes merged from another replica (core SyncClient, ADR 0029). */
const SYNC_ORIGIN_PREFIX = "sync:";
```
`EntityRef` (`internal/core/remote.go:30`) is comparable (`domain.Entity` string + string), so it can
be a map key as it is. The fixed point is computed by repeated passes over the stacks: at most 100
steps per client, and each pass either removes a step or stops, so this is O(steps² × refs) in the
worst case, which is negligible under the lock.

## Data model & migrations
None. History stays in memory, as today.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Which entities a batch changed | Reuse | `RemoteResult.Changed` / `Merged.Changed` (`remote.go:47`, `store/sqlite/merge.go:108`) | Built for this (apply-remote settled decision). It already excludes losing writes and normalization-only moves and includes same-value winners, exactly the spec's rule |
| Entity identity | Reuse | `EntityRef`, `domain.EntityTask/Link/Series/Reminder`, `domain.PairID` | Same keys the merge reports, so matching is equality |
| Entities a step holds | New (`step.refs`) | `undo.go` | `step.touched` (`links.go:148`) is close but different: it returns task IDs (link ends and reminder keys collapsed into tasks) and ignores series, for event widening. Matching by kind needs typed refs, and widening needs task IDs, so neither can serve the other. Kept beside it with a doc comment saying how they differ |
| Removing steps while keeping order | Reuse | `slices.DeleteFunc` | Standard library |
| Sealing | Reuse | `history.seal` | AC-10: the next session edit can't merge into what's left |
| UI step removal | Reuse | module `drop(list, step)` helper in `tasks.svelte.ts` | Already used by `Recorded` callbacks |
| UI ID union | Reuse | `States` / `SeriesStates` map keys | The mirror step's own maps |

## Architecture compliance
| Rule (from architecture.md) | How this design honors it |
|---|---|
| `apply` is the single write path, and remote merges go through `ApplyRemote` only (ADR 0029/0033) | No write is added. The drop mutates only in-memory history, under the same `s.mu` as the merge |
| Undo history is per client and bounded (ADR 0005/0013) | Unchanged structure. Dropping only removes steps. Caps and LRU are untouched (`drop` does not call `get`) |
| A failed undo keeps its step; an empty undo is a no-op | Unchanged code paths. AC-1/AC-2 rely on the existing no-op |
| Headless core, UI only predicts (`UndoMirror` comment: "the core's answer is the authority") | The core decides. The mirror only stops predicting a step that is gone, and may drop more |
| Dependency direction (domain ← core ← adapters/UI) | core uses `domain.PairID`. The UI uses only the generated `ChangeEvent` fields. No new imports across layers |
| No modal, no loading state, no extra clicks (tenets) | No UI surface change |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1, AC-2, AC-3 | `ApplyRemote` → `histories.drop` → `history.drop` | acceptance (`test/acceptance/device-undo`), plus unit table tests for `history.drop` |
| AC-4 | `history.drop` fixed point | acceptance + unit |
| AC-5, AC-6, AC-7 | `Merged.Changed` semantics (reused) + drop | acceptance |
| AC-8 | `step.refs` by kind | acceptance (four cases) + unit for `refs` |
| AC-9 | `histories.drop` over every client | acceptance |
| AC-10 | `seal` on drop + existing session coalescing | acceptance |
| AC-11 | unchanged `ApplyRemote` (no record) | acceptance |
| AC-12 | `UndoMirror.dropSynced`, `#applyEvent` | vitest (`tasks.test.ts`, "TaskStore undo and redo" with a `sync:` origin event from the router transport). It includes the case of a sync event arriving while an op is in flight: the restore after an `unchanged` answer never brings back a dropped redo step |
| AC-13 | all | existing suites (`make test`, `make test-e2e`). `apply-remote` AC-15's second Undo and the AC-27 property test are checked for changed expectations |

Acceptance tests use the apply-remote harness: `harness.NewReplica`, commands through `r.Client()` with
explicit client IDs (`harness.Undo/Redo`), and remote writes through `Stack.Planner().ApplyRemote` with
crafted `GroupWrite`s (a stamp above or ≤ the stored one) or `harness.Exchange`. "Changes nothing" is
checked with an unchanged revision and the store's existing marker pattern, never a timeout.

No e2e test is planned. Nothing visible changes, and the e2e server has no way to inject a remote batch.
Adding one would mean a test-only endpoint, which is out of scope. The UI behaviour is covered by vitest
against the real store class.

## Security considerations
None. No new input or trust boundary. Remote writes were already validated by `ApplyRemote`
(`checkWrite`) before this runs. Dropping is bounded by the history caps.

## Alternatives considered
### Drop only the directly touching steps (ADR 0029 literally): rejected
Steps hold whole values, so a kept neighbour holding the same task would, on undo, silently revert the
dropped step's change to that task as well. The user chose the shared-entity fixed point (settled).
### Truncate the stack at the oldest touching step: rejected
Obviously safe, but it throws away unrelated history, which concurrent-edit rarity doesn't justify (settled).
### Drop lazily at Undo/Redo time (stamp each step, compare to stored register stamps): rejected
It would need per-group stamps in steps and a store read on every Undo, and the mirror couldn't
predict it. Eager dropping under the merge lock is simpler and deterministic.
### Expose undo availability (CanUndo / event field) so the UI follows the core exactly: rejected
It's a new API surface, and the spec puts it out of scope. The mirror plus the core-wins answer are enough.
### Reuse `step.touched` for matching: rejected
It loses the kind (a reminder change would drop task steps, against the settled rule) and ignores series.

## Risks & open points
- **The mirror can't see everything the core dropped.**
  - A same-value winning write (AC-6) publishes no event, so the mirror keeps that step. On Cmd+Z it
    predicts it, the core answers with a no-op, and the mirror's existing `unchanged` path drops it
    and reverts the prediction (a brief flash).
  - The same applies to events missed during a stream reconnect, since the snapshot carries no origin.
  - All of this is rare and self-correcting, and the spec says "as far as the event's lists show".
- **The mirror may drop more than the core.** Link and reminder changes, and normalization moves, list
  their tasks in the event. A Cmd+Z then predicts an older step or nothing, and the core's answer is
  shown. This is accepted in the settled decisions.
- **Existing tests.** apply-remote's AC-15 second Undo now targets a different (still local) step, but
  its assertions don't inspect it. The AC-27 property test exercises the drop path. The build checks
  both and names any expectation change (AC-13).
- **ADR number.** None is claimed. The change amends 0013 in place (0029 already states the decision).
  Highest on mobile: 0033.
- **The `sync:` prefix is a convention, not a reserved client ID.** A local API client whose ID starts
  with `sync:` would make the UI mirror drop more than needed. That is harmless, since the core still
  wins. Reserving the prefix in `validClient` is out of scope (ARCH-4, noted).

## Proposed ADRs
None new. ADR 0013 is amended in the build, in its existing style:
- Its status line gains "amended by [0029](0029-sync-model.md) (undo stays per device); amended
  (2026-12-19) for remote drops by kind and shared entity".
- A short "Remote changes" paragraph records the matching by kind, the shared-entity fixed point and the
  UI mirror.

0029 gets only a one-line italic note at its "Undo stays per device" bullet, pointing to 0013's
paragraph. It gets no status-line entry, because 0029 is the newer ADR (ARCH-5).
