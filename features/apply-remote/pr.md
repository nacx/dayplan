## Summary

Every replica records its changes as stamped field-group writes, but nothing could take another replica's writes in. Two devices editing offline must converge without conflict prompts, and merged state can break invariants each device enforced locally (subtask cycles, a second nesting level, blocks-link cycles). This adds the merge half of the sync model: `ApplyRemote`, plus an effective state normalized on read.

**How:**
- `Service.ApplyRemote` validates the whole batch: canonical IDs, stamp bounds, size caps and strict schema-1 decoders, with the domain's own task rules extracted into `domain.CheckTask`. It then calls the new `Store.Merge`, which keeps the strictly newer stamp per (entity, ID, group) and writes it onto the row, never the outbox. Writes it can't put on a row yet go into a new `sync_held` table: unknown entities or groups, newer schema versions, and groups of an entity that isn't complete yet. Migration 0008 drops the foreign keys of `tasks`, `task_links` and `reminders`, since merged rows can point at tasks a replica doesn't have yet. A batch that changes nothing visible publishes nothing; otherwise it publishes one change event with origin `sync:<replica>`.
- **Clock:** received stamps are stored as received; clamping them diverged replicas. The local clock is capped at now + 24 h, and a local write is always stamped above its group's stored stamp (`HLC.TickAbove`). Received and issued stamps share one validity rule. A local write that would need an invalid stamp is refused with `FAILED_PRECONDITION`.
- **Effective state:** the in-memory graph holds the effective values. Stored parents and Blocks links that would break a tree or cycle invariant are overridden, taken oldest stamp first (`domain.IgnoredParents`, `domain.AbsentLinks`), and `core/effective.go` keeps the overridden stored values. Checks never fail a command for a violation a merge left behind. A structural command that an override would out-rank writes the overrides out, in the store only, never in its undo step. When generation brings an occurrence back, its links that would close a cycle are unlinked.
- `Service.apply` is split into `commit`/`announce`, shared with the merge path. ADR 0033 is new; ADRs 0009, 0018, 0019, 0022, 0029 and 0032 are amended. No API change.

## Review

3 review rounds; 10 findings raised, 3 fixed, 7 deferred, 0 rejected (findings raised by two reviewers are counted once).

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2, 3 | Every AC traced through merge, materialisation, normalization, never-blame checks, the override write-out and generation revive; store implementations and ADR amendments | 2 / 5 / 0 |
| Security | Opus 5.5 | 1, 2, 3 | The remote-input boundary: batch validation, strict decoders, stamp bounds and clock arithmetic, `sync_held` and the merge SQL | 2 / 3 / 0 |
| UX | Sonnet 5.5 | 1, 2, 3 | User-facing surface: only the new error texts (no API, UI or CLI change) | 0 / 0 / 0 |

### Approver verdict: **DONE** (round 3, Opus 5.5)

> Received and issued stamps now pass the same check, and the store refuses, atomically, a local write whose stamp would fail it, so no replica can store or send a stamp its peers reject. All 29 ACs are met (AC-27 in a reduced form). Check, lint, unit, acceptance and e2e (401) are green.

<details><summary>Deferred items (7)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | A register stamped at the year-9999 limit can make an unrelated structural command fail, through the override write-out | Needs a buggy or hostile paired device at the exact boundary plus a coinciding override |
| minor | The refusal message says "past year 9999" and "another device" | Wording only, for a corrupt-peer edge case |
| minor | The convergence property test runs 12 histories in `make test` | `-race` is about 20× slower; 1,000 histories pass without it |
| minor | The follow-up override write-out swallows its store error | Needs a far-future override and a store failure at once; memory stays consistent |
| minor | The merge rollback test doesn't fail the transaction's last statement | Rows written before the failure are already proven rolled back |
| minor | Batch size is unbounded | Belongs with the sync transport |
| minor | Decoder errors quote structural field content | No logger until the sync worker; no titles or notes leak |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L34) | A newer remote write replaces a field; the others stay |
| [AC-2](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L51) | An older or duplicate write changes nothing and publishes nothing |
| [AC-3](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L99) | Concurrent edits to different fields both survive on both replicas |
| [AC-4](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L119) | Concurrent edits to the same field converge on the newer one |
| [AC-5](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/materialise_test.go#L32) | Any batching, order or duplication gives identical registers and reads |
| [AC-6](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/materialise_test.go#L87) | A task created elsewhere appears with all its fields and creation time |
| [AC-7](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/materialise_test.go#L110) | Writes that arrive before their task are held, then shown once it is complete |
| [AC-8](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/materialise_test.go#L158) | Remote delete hides the task; older edits don't revive it; undelete brings it back |
| [AC-9](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/materialise_test.go#L185) | Remote unlink and series stop take effect |
| [AC-10](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/materialise_test.go#L226) | A reminder consumed elsewhere is never delivered; a remote reminder is |
| [AC-11](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L142) | Merged writes never enter the local outbox |
| [AC-12](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/clock_test.go#L28) | Local writes after a merge are stamped after it, also after a restart |
| [AC-13](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/clock_test.go#L60) | A far-future stamp is kept as is, the clock stays capped, and a local rename still wins |
| [AC-14](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L162) | One revision and one event per batch, with origin `sync:<replica>` |
| [AC-15](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/materialise_test.go#L263) | No cascades, no generation and no undo for remote writes |
| [AC-16](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L194) | A batch with any malformed write is rejected whole and changes nothing |
| [AC-17](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L251) | Unknown entities, groups and newer schemas are kept and merged, never shown |
| [AC-18](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/normalize_test.go#L54) | A subtask cycle shows the same, newer nesting ignored, on every replica |
| [AC-19](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/normalize_test.go#L101) | A second nesting level is normalized the same everywhere |
| [AC-20](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/normalize_test.go#L135) | A subtask of a deleted or moved parent shows top-level on its day |
| [AC-21](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/normalize_test.go#L213) | A blocks-link cycle drops its newest link everywhere |
| [AC-22](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/normalize_test.go#L290) | Rank ties sort by ID on every replica |
| [AC-23](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/commands_test.go#L58) | Merged violations never block unrelated commands |
| [AC-24](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/commands_test.go#L142) | A local edit stores the effective value (the ignored parent is cleared) |
| [AC-25](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/normalize_test.go#L305) | The effective state survives restarts and is never written |
| [AC-26](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/commands_test.go#L183) | Completing an occurrence never fails on a revived link cycle |
| [AC-27](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/convergence_test.go#L75) | Random concurrent histories on 2–3 replicas converge to identical, valid states |
| [AC-28](https://github.com/nacx/dayplan/blob/a92e2d08d5c37eee27f1517cba237f4fad6e0b0a/test/acceptance/apply-remote/merge_test.go#L286) | `ApplyRemote` reports exactly the entities whose registers changed |

AC-29 (single-replica behaviour unchanged) is covered by the existing unit, acceptance and e2e suites.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
