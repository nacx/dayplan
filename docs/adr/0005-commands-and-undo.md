# 5. Commands with undo

**Status:** accepted (2026-12-01), to be implemented with the first editing feature

**Context.** Tenet 5: no confirmations, everything undoable, across views.

**Decision.** Every mutation is a core command with `Do` and `Undo`, applied atomically through
`Store.Apply` and published as one `ChangeEvent`. A bounded undo/redo stack per `ClientID`
lives in the core (in memory). Deletes are soft.

**Consequences.** Undo works the same for every consumer and every view. Undo history is lost on
restart (acceptable for now; it can be persisted later).
