## Reviewer: combined
## Scope checked
- Read the context pack, spec.md (the AC table was written before design.md), settled.md, implementation-notes.md, checks.md, the relevant parts of design.md and the full diff `e775f16..673f283`.
- Core: `internal/core/undo.go` (`step.refs`, `history.drop`, `histories.drop`) and `internal/core/remote.go` (where `ApplyRemote` drops). I traced `Undo`/`Redo`/`apply`/`keepView`/`keepOpen` in `planner.go` and `series.go`, and checked `history.push`/`merges`, which decide whether a new step coalesces into the newest one.
- Store: `internal/store/sqlite/merge.go` `result`, to confirm that `Changed` uses the same ID formats as `refs` (`domain.PairID` for links, the task ID for reminders).
- UI: `ui/src/lib/stores/tasks.svelte.ts`. I checked `#consume`, `#dropSynced` and the whole `UndoMirror` (`record`/`back`/`#saved`, `undo`/`redo` with their `failed`/`unchanged` paths, `dropSynced`), plus `confirm` and `stateIn`.
- Tests: the new unit tests in `undo_test.go`, every acceptance test in `test/acceptance/device-undo`, and the AC-12 vitest block plus the series test.
- Searched the codebase for other uses of the `sync:` prefix. The only Go source is `core.SyncClient`; the UI constant says to change both together. Checked whether `docs/architecture.md` describes the drop (it does not).
- I ran nothing; checks.md is the evidence for the test runs.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | pass | `remote.go:107` `s.history.drop(merged.Changed)`; `TestAC1_RemoteTaskChangeDropsTheUndoStep` (undo of U, then a no-op checked by marker, T keeps DONE and the rename) |
| AC-2 | pass | `history.drop` filters `h.redo` too; `TestAC2_RemoteChangeDropsRedoSteps` |
| AC-3 | pass | `TestAC3_UnrelatedStepsAreUntouched`; the unit case "no match keeps everything and the seal" |
| AC-4 | pass (amended scenario, user-approved per settled.md) | fixed-point loop in `history.drop`; `TestAC4_…`; unit case "shared entities to a fixed point, across both stacks" |
| AC-5 | pass | `TestAC5_LosingRemoteWriteDropsNothing` covers an older stamp and a duplicate, and asserts `Changed` is empty |
| AC-6 | pass | `TestAC6_SameValueWinningWriteDropsTheStep` |
| AC-7 | pass (amended scenario) | `TestAC7_…` asserts no task ref in `Changed` and that A is unblocked, then that undo reverts the rename |
| AC-8 | pass | `refs()` keeps the entity kind; `TestAC8_EntityKindsMatchByKind` (4 subtests); `TestHistoryDropMatchesByKind` |
| AC-9 | pass | `histories.drop` gives each client its own copy of the set; `TestAC9_…`; `TestHistoriesDrop` also checks `used` and `clock` are unchanged |
| AC-10 | pass | `drop` seals the history, and the dropped top step is gone, so the next push can't merge; `TestAC10_…` |
| AC-11 | pass | `TestAC11_RemoteWritesNeverBecomeSteps` |
| AC-12 | pass | `#dropSynced` in `#consume` plus `UndoMirror.dropSynced`; vitest block "TaskStore undo after another device's changes (AC-12)" covers the direct drop, a non-sync origin, the shared rule, the in-flight saved redo and an old revision; a series variant is at tasks.test.ts:3084 |
| AC-13 | pass | `make test` and `make lint` are green. No existing test assertion changed (the −2 lines in tasks.test.ts are a refactor of `startedStore` use). The e2e failures are 3 `@perf` specs only (see below) |

No blocking or major findings. The core drop is correct:
- It runs under `s.mu` after a successful merge.
- A losing or malformed batch never reaches it.
- `Changed` and `refs` use the same ID formats.
- Each client gets its own set, so the shared-entity rule stays per client.
- `history.drop` seals the history, so coalescing stops.
- Undo writes only the step's own registers (`keepView` and `keepOpen` narrow them, the flush writes effective values), so `refs` covers everything an undo could revert.

The mirror's in-flight paths are also safe:
- A failed `undo`/`redo` re-pushes its step only if `drop(...)` finds it.
- `back` restores the saved redo stack that `dropSynced` already pruned in place.
- `#version++` stops a stale `unseal` from bringing back the old seal.

### PRAC-1 [minor] When the UI mirror drops more than the core, the next Cmd+Z predicts the wrong step, not just no step
- **Where:** `ui/src/lib/stores/tasks.svelte.ts` `#dropSynced` / `UndoMirror.dropSynced`.
- **Rule:** the spec's Goal that Cmd+Z never flashes a wrong prediction; settled.md allows the mirror to drop more than the core.
- **Evidence:**
  - A sync event lists every task whose visible state changed. That includes the task of a remote reminder change (the core keeps that task's steps by kind), both ends of a remote link change, and dependents unblocked by a remote completion.
  - The mirror then drops step S on T while the core keeps it.
  - On Cmd+Z the mirror pops an older step X on W and reverts W optimistically, while the core undoes S on T.
  - `confirm` only fills W's prediction with the core's answer, so W visibly reverts and then snaps back.
  - The stacks stay misaligned until a new local step clears redo.
- **Fix:** none this feature. Settled.md accepted that the mirror may drop more than the core, but the consequence it assumed was "no prediction", not "a wrong prediction". Candidate for a follow-up: the event could carry the dropped refs, or the mirror could resync after a mismatched undo answer. Recommend defer.

### ARCH-1 [minor] `docs/architecture.md` doesn't state the remote drop rule
- **Where:** `docs/architecture.md` lines 87–93 (the Undo bullet) and the `ApplyRemote` paragraph around lines 130–142.
- **Rule:** docs follow mechanism changes (brain learning: "A build deviation … updates the ADR"; architecture.md is the system map).
- **Evidence:** ADR 0013 and ADR 0029 are amended. architecture.md still describes per-client undo with no mention that `ApplyRemote` drops steps, or that the UI mirror drops on `sync:` events.
- **Fix:** add one sentence to the Undo bullet pointing to ADR 0013's amendment.

### TEST-1 [minor] No test for a sync event that arrives while the snapshot loads
- **Where:** `tasks.svelte.ts` `#consume` calls `#dropSynced` before buffering. implementation-notes slice 0 gives this buffered case as the reason for moving the drop out of `#applyEvent`.
- **Evidence:** the AC-12 tests cover an event older than the store's revision, but none pushes a sync event while `#buffered` is non-null (a gated page load). Moving the call back into `#applyEvent` would pass every AC-12 test except possibly the old-revision one.
- **Fix:** optional. Add one vitest that gates page 1, pushes a sync event, then resolves the page and asserts the step is gone. Recommend defer.

### Checks note
- `make test-e2e` exited 2, with 3 `@perf` failures.
- The build judged them load flakes and recorded that in settled.md, with evidence: the base UI fails 2 of the 3 the same way, and CI runs with `--grep-invert @perf`.
- The diff doesn't touch rendering or reorder code paths. Only the store's event consumer changed, and only for `sync:` origins, which the e2e suite never produces.
- I consider this verified as not a regression.

### Passing notes for the api specialist (not reviewed in depth)
- The only API change is a comment on `origin_client_id` in the proto, with the regenerated `.pb.go`, `_pb.ts` and OpenAPI. It documents `sync:<replica>` as a value clients may now see.
- No wire change.

## Learnings candidates
- An optimistic mirror that is allowed to "drop more than the authority" doesn't just predict nothing: it predicts the next older step, so the visible effect is a wrong-step flash and misaligned stacks until redo clears. When a spec permits a client mirror to diverge in either direction, the spec or design should name what the user sees on the next action, not only "the core's answer wins".

(No verdict yet: the api specialist is running this round. I'll give the verdict once continued with its report.)
