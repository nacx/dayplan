## Summary

Once devices sync, two devices that complete the same recurring occurrence while offline would each create a different next occurrence, leaving the series with two open ones. Generated occurrences now get deterministic IDs, so both devices create the same task and their writes merge.

**How:**
- `domain.OccurrenceID(series, occurrence)` and `domain.SubtaskOccurrenceID(successor, template)` derive RFC 9562 version-5 UUIDs under a fixed dayplan namespace (stdlib only, pinned by golden tests, frozen forever). `generate` uses them for the next occurrence and its copied subtasks.
- If the generation is undone and the occurrence is completed again, the deleted task comes back under the same ID: copied afresh, keeping its first `created_at`. The core keeps an index of deleted task IDs, loaded once at startup by the new `Store.LoadDeleted`, and the undo step marks those rows so `apply` upserts them. `AddTask` still rejects a deleted ID.
- A live task that already holds a derived ID is never touched: the generated task falls back to a random ID.
- No API or schema change. ADR 0029 (amended), ADR 0022 and ADR 0009 record the derivation and the deleted-task index.

## Review

1 review round; 1 finding raised, 0 fixed, 1 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1 | Every AC traced to code and tests; `apply`, `checkCycles`, `checkTree`, the store's upsert, all `core.Store` implementations | 0 / 1 / 0 |
| Security | Opus 5.5 | 1 | Predictable IDs vs client-chosen IDs, revive limited to generation, SHA-1 used only as the UUIDv5 hash, the new SQL query | 0 / 0 / 0 |
| UX | Sonnet 5.5 | 1 | User-facing surface (none: no API, UI or message changes) | 0 / 0 / 0 |

### Approver verdict: **DONE** (round 1, Opus 5.5)

> No blocking or major findings; security and UX are clean. The one minor edge case is deferred. Lint, unit, acceptance (AC-1–AC-12) and e2e (401) are green.

<details><summary>Deferred items (1)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | A revived occurrence's stored Blocks links can make generation fail with a cycle error | Needs a second client to link the generated occurrence between generation and the undo, then a link graph that closes a cycle. Rare with one local writer; cross-device effects of revived rows belong to the upcoming sync normalization. |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/replicas_test.go#L73) | Completing the same occurrence on two replicas gives the next occurrence and its subtask copies the same IDs |
| [AC-2](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/replicas_test.go#L84) | Setting the status to Done on one replica and completing on the other gives the same IDs |
| [AC-3](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/replicas_test.go#L95) | Deleting (skipping) on one replica and completing on the other gives the same IDs |
| [AC-4](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/replicas_test.go#L106) | Generated IDs are canonical lower-case version-5 UUIDs, distinct from their inputs |
| [AC-5](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/replicas_test.go#L128) | The chain continues: the next occurrence's successor is also the same on both replicas |
| [AC-6](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/lineage_test.go#L30) | A new series over the same task gets a new ID and leaves the old successor unchanged |
| [AC-7](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/lineage_test.go#L59) | Undo, then complete or delete again, revives the same ID with fresh content and the original creation time |
| [AC-8](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/lineage_test.go#L134) | Undo and redo of a generation remove and bring back the same IDs and open occurrence |
| [AC-9](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/fallback_test.go#L27) | A live task holding the derived ID is untouched; the next occurrence gets another ID |
| [AC-10](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/fallback_test.go#L52) | A live task holding a derived subtask ID is untouched; only that copy gets another ID |
| [AC-11](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/upgrade_test.go#L79) | Existing data keeps its IDs; an older random-ID occurrence generates a derived successor |
| [AC-12](https://github.com/nacx/dayplan/blob/e40ef31e7b9cb17b0cb0c71800dae7f555a61954/test/acceptance/occurrence-ids/golden_test.go#L40) | Golden values pin the derivation, and the ADRs state it |

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
