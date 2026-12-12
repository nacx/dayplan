## Reviewer: architecture
## Scope checked
I reviewed the diff 2a69f65...HEAD in /Users/nacx/src/git-worktrees/dayplan-blocker-reason, layer by layer:
- Domain: `internal/domain/task.go`.
- Core: `core.go`, `planner.go`, `links.go`, plus the `tree.go`/`series.go` call sites of `Reopen`/`Start`/`Occurrence`.
- Store: `store.go` and migration 0006.
- Adapter: `convert.go`, `server.go`, `validate_test.go`.
- Proto: `planner.proto`.
- UI: `phase.ts`, `status.ts`, `subtasks.ts`, `actions.ts`, `stores/tasks.svelte.ts`, TaskList, CalendarGrid, DayCell.
- Docs: ADR 0025, the amendments to ADRs 0018/0019/0022, `docs/architecture.md`.

I checked all of it against design.md, implementation-notes.md, settled.md, the brain's architecture/abstractions/conventions files and ADR 0010. The only tools I ran were read-only git diff/show and grep. I didn't re-run the suite: checks.md records `make lint` (depguard) and `make test` as green.

Summary: no dependency rule is broken. The domain gained no imports. Core imports nothing new outside domain. The adapter talks only to `core.Planner`. The store didn't touch adapters or `api`. The UI reaches the backend only through the generated client via TaskStore.

Placement matches the design:
- The lifetime rules are pure domain transitions, so `tree` and undo inherit them.
- `Service.complete` is the one completion path, keeping ADR 0022's "one completion rule". `SetPhase(Done)` calls it, and the already-done note-only branch skips `generate`.
- The `relations` term comes before the early return. `sameRelations` widening still holds because only the task itself changes.
- `StopTask` moved off `Reopen`.
- `Occurrence` still builds a fresh literal, so the note isn't copied.
- The TS mirrors live in `lib/phase.ts`, and both `#expected` and `subtasks.cascade` use them, which closes the twin-mechanism learning.

The deviations are all recorded in implementation-notes and settled.md, and they are architecturally sound:
- The CEL `\u` escapes.
- `onstatus(anchor, note?)`.
- The connectapi validation table test, which plan slice 0 allowed.

## Findings
### ARCH-1 [minor] The doc comments on the `core.Planner` port still describe the old reopen/status rules
- Where: /Users/nacx/src/git-worktrees/dayplan-blocker-reason/internal/core/core.go:55-72
- Rule: Interface orientation (boundaries are crossed through documented contracts). The design's §API "Rewritten docs" list was applied to the proto but not to the Go port the proto is mapped onto.
- Evidence: the four `Planner` doc comments no longer match the behaviour:
  - `UncompleteTask` says only "marks a done task as not done". It doesn't say that it restores `ReopenPhase` and keeps the note.
  - `StartTask` says "reopening it if it was done". It doesn't say that this is an explicit status that clears the note and restores nothing.
  - `StopTask` doesn't mention that it clears the note.
  - `SetPhase` still says "Setting the phase it already has is a no-op". But `planner.go:443` applies a step when the phase is the same and the note differs. Its errors also leave out the invalid note.

  The proto docs (`planner.proto:113-165`) were rewritten correctly. A future in-process `Planner` consumer (like `notify`, which uses a subset interface) reading the port would get the wrong contract.
- Fix: bring those four comments in line with the proto wording:
  - `UncompleteTask`: restores the recorded phase (To do when none) and keeps the note.
  - `StartTask`/`StopTask`: explicit status, note cleared.
  - `SetPhase`: optional `Note`; a no-op only when the phase and note are both unchanged; `ErrInvalid` also covers the note.

## Learnings candidates
- The brain is stale after this feature. The learn phase should update these entries in /Users/nacx/src/dayplan/.factory/:
  - `architecture.md` "One completion rule" says "`SetPhase` to Done delegates to it". It now shares `Service.complete` with `CompleteTask` (ADR 0025).
  - `abstractions.md:41` (`Task.WithPhase`: "any other clears CompletedAt and CompletedWithParent") should add that it clears `StatusNote` and resets `ReopenPhase`. `Reopen` now restores `ReopenPhase`.
  - `abstractions.md:70` (`STATUSES`: "the six phases") and `abstractions.md:127` (`StatusMenu`: "six menuitemradio, 1–6") are now seven, with a note line.
  - `abstractions.md:84` should say that `Task.blocked` (server) now includes the Blocked phase, while `TaskStore.blocked(id)` stays link-only. Parity is `blocked(id) || isBlockedStatus(phase)`.
  - Add `lib/phase.ts` `completed/reopened/withPhase/withStatusNote` as the TS mirrors of the domain transitions ("change both together").
- ADR 0010 vs protovalidate constraint tests: `internal/adapter/connectapi/validate_test.go` is a permanent handler-level test in the adapter package. It tests proto constraints (CEL/max_len against the pinned runtime), not mapping. The plan allowed it, but conventions.md:101 says "never adapter unit tests". The brain should either record that proto-constraint tests against the real validator are a permitted exception, or say they belong in acceptance.
- A recipe-level rule: when a change alters a transition's semantics, update the doc comments on the Go `Planner` port alongside the proto docs. Designs list only the proto rewrites.
