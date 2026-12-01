# 2. Local SQLite behind core.Store

**Status:** accepted (2026-12-01)

**Context.** Data stays on the machine (tenet 12), but sync between devices may come later.

**Decision.** Persist in one SQLite file (`<user config dir>/dayplan/dayplan.db`, overridable with
`DAYPLAN_DB`) using the pure-Go `modernc.org/sqlite` driver, WAL mode, `STRICT` tables and
embedded numbered SQL migrations tracked with `PRAGMA user_version`. The core depends only on
the `core.Store` interface (load everything once, apply mutations atomically).

**Consequences.** No server, no cgo for storage. A sync-capable store can replace SQLite without
touching the core. Deletes are soft so they can be undone.
