## Summary

With the Android app, every device becomes a replica that merges others' changes per field group by last-writer-wins (ADR 0029). Until now the SQLite store kept only current values: no replica identity, no clock, no record of what changed, and links, series and reminders were hard-deleted. This makes the store record all of that, with no change to the API, so the sync features can build on it.

**How:**
- `Store.Apply` reads every entity a mutation touches before and after writing it, in the same transaction, and for each field group whose value changed stores a hybrid-logical-clock stamp and replaces the group's pending outbox entry; the core's write path is unchanged and `core.Store` gains `Outbox`/`AckOutbox`.
- The clock (`domain.HLC`, with the 24 h clamp) and the frozen schema-1 group value codec (`domain.…GroupsV1`, canonical JSON) are domain code, since the values travel between replicas.
- Unlink, stopping a series and consuming/clearing a reminder leave `present = 0` tombstones that loads skip.
- Migration 0007 adds the tables and runs a frozen Go seed step in its transaction: it creates the replica and queues every existing group, so the first sync publishes the whole state. ADR 0032 records the decisions.

## Review

2 review rounds; 3 findings raised, 3 fixed, 0 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | opus 5.5 | 1, 2 | every AC traced through Apply, the recorder, the seed and the migration; ADR and docs against the shipped mechanism; test strength | 3 / 0 / 0 |
| Security | opus 5.5 | 1, 2 | SQL construction and binding, replica ID randomness, outbox exposure, remote-stamp handling in the HLC | 1 / 0 / 0 (same as a combined finding) |
| UX | sonnet 5.5 | 1 | user-visible surface of the migration (none) | 0 / 0 / 0 |

### Approver verdict: **DONE** (round 2, opus 5.5)

> The three round-1 items are resolved in the code: a spent HLC counter carries into the wall instead of wrapping, ADR 0032 describes the before/after reads, and a store test fails a write after recording and finds nothing left behind. Neither pass found anything new.

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/replica_test.go#L27) | the replica ID is stable across restarts and differs between databases |
| [AC-2](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L34) | creating a task queues all 8 of its groups with distinct stamps |
| [AC-3](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L58) | editing the title queues only the title group |
| [AC-4](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L74) | saving identical values queues nothing |
| [AC-5](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L97) | undo and redo queue only what they change |
| [AC-6](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L117) | deleting a parent queues alive=false for it and its subtasks, undo alive=true |
| [AC-7](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L151) | moving a task queues position only for tasks whose position changed |
| [AC-8](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L189) | completing a task queues only its status group |
| [AC-9](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/links_test.go#L41) | unlinking leaves a present=false tombstone and stays unlinked after restart |
| [AC-10](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/links_test.go#L70) | relinking a tombstoned pair the other way round revives it |
| [AC-11](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/links_test.go#L98) | a link is one entity per unordered pair |
| [AC-12](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/series_test.go#L41) | stopping a series is a tombstone, undo revives it, restart keeps it stopped |
| [AC-13](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/series_test.go#L76) | completing an occurrence queues the successor, old status and the series' open |
| [AC-14](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/reminders_test.go#L26) | setting, clearing ([consuming](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/reminders_test.go#L50)) a reminder are register writes; a consumed one isn't redelivered |
| [AC-15](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/outbox_test.go#L31) | three edits leave one pending entry with the last value |
| [AC-16](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/outbox_test.go#L59) | acknowledging what was read keeps a later write |
| [AC-17](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/outbox_test.go#L108) | the outbox reads in sequence order with a limit, until acknowledged |
| [AC-18](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/tasks_test.go#L214) | rejected and failed writes queue nothing (store level: [here](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/internal/store/sqlite/sync_test.go#L344)) |
| [AC-19](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/test/acceptance/sync-store/replica_test.go#L56) | stamps keep increasing across restarts with the clock set back |
| [AC-20](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/internal/store/sqlite/sync_test.go#L98) | upgrading an existing database keeps its data and queues every group |
| [AC-21](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/internal/store/sqlite/sync_test.go#L177) | a failed upgrade leaves the previous schema and data, and is retried |
| AC-22 | the existing acceptance and e2e suites pass unchanged; `buf breaking` reports no proto change |
| [AC-23](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/internal/domain/sync_test.go#L118) | receiving a remote stamp moves the clock past it |
| [AC-24](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/internal/domain/sync_test.go#L169) | a remote stamp more than 24 h ahead is clamped to the local clock |
| [AC-25](https://github.com/nacx/dayplan/blob/585774af61d68529045d5419fffabc9cb3964472/internal/store/sqlite/bench_test.go#L53) | Apply stays well under a millisecond (an edit ≈150 µs, an 11-task cascade ≈860 µs) |

AC-22 is the existing suites, not a new test. A copy of a real user database upgraded with identical data.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
