# 9. In-memory task graph, written through

**Status:** accepted (2026-12-01)

**Context.** Tenet 9: never make the user wait. A personal planner holds thousands of tasks, not
millions.

**Decision.** At startup the core loads every live task into memory. Reads never touch disk.
Commands are serialised (single writer), persisted through `Store.Apply`, then applied in
memory and published. Benchmarks with 10k tasks guard the budget (`make bench`).

**Consequences.** Simple and fast; startup cost grows with data size (to be measured as data
grows). Only one process may own the database at a time.
