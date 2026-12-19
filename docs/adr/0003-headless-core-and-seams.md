# 3. Headless core with explicit seams

**Status:** accepted (2026-12-01); amended by [0035](0035-sync-client.md): an adapter may declare a storage port that the store satisfies, wired by `main`

**Context.** The desktop UI is the only consumer today, but a phone or web UI, or a CLI, may come
later and must not require rewriting the application (tenets 13–14). Abstraction for its own
sake is unwanted.

**Decision.** Hexagonal layering: `domain` (pure domain) ← `core` (application, defines the
`Planner` API and the `Store`/`Clock` seams it needs) ← adapters and stores ← `main` (composition).
Interfaces exist only at transport, storage, clock and change-notification seams. Each layer uses
its own plain types. Import rules are enforced by `depguard` in CI.

**Consequences.** New consumers are new adapters. Mapping code exists at each boundary (accepted
cost). Core commands carry a `ClientID` so undo and change echoes stay correct with several
consumers.
