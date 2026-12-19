# 9. In-memory task graph, written through

**Status:** accepted (2026-12-01); amended by [0029](0029-sync-model.md): the core also keeps
the creation time of every deleted task; amended by [0033](0033-remote-merge-and-effective-state.md): remote writes enter through
`ApplyRemote`, a second entry beside `apply`, and the graph holds the effective state

**Context.** Tenet 9: never make the user wait. A personal planner holds thousands of tasks, not
millions.

**Decision.** At startup the core loads every live task into memory. Reads never touch disk.
Commands are serialised (single writer), persisted through `Store.Apply`, then applied in
memory and published. Benchmarks with 10k tasks guard the budget (`make bench`).

*(Amended by ADR 0029: the core also loads, through `Store.LoadDeleted`, the ID and creation time
of every soft-deleted task, and keeps that index current as tasks are deleted and brought back,
so generation can bring a deleted occurrence back under its derived ID. The store still enforces
that a new task's ID was never used, through `Mutation.Insert`; any later write path, such as
applying remote changes, must keep the index current.)*

*(Amended by ADR 0033: other replicas' writes are a second entry, `ApplyRemote`. It takes the
same lock, merges through `Store.Merge` instead of `Store.Apply`, and then applies the merged rows
in memory (keeping the deleted index current) and publishes, like a command. It runs no command
logic and records no undo step.)*

**Consequences.** Simple and fast; startup cost grows with data size (to be measured as data
grows). Only one process may own the database at a time.
