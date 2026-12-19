<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Sync-capable store: acceptance criteria

Every acceptance criterion of the sync-store feature and where it is tested. The API-observable
ACs are tests in this folder (package `syncstore_test`, each test marked with a `// AC-n: ...`
comment). Commands go through the generated client on the real stack (`harness.NewStack` on a
settable clock, with `core.WithReminderCheck(time.Millisecond)` so reminders come due when the
clock moves; `Stack.Restart` for persistence). Stamps and the outbox are read through the
`core.Store` port of the same SQLite store (`Stack.Store()`, `harness.Outbox`, `harness.AckAll`,
`harness.GroupValue`); expected group values follow the schema-1 table in the design and are
compared with what the API reports. Fixtures are made by a separate `seed` client, so an Undo by
`client` undoes only the command under test. The migration (AC-20, AC-21) is a store integration
test, the clock's receive operation (AC-23, AC-24) a domain unit test, and AC-22 and AC-25 are the
existing suites and benchmarks.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Replica ID is stable and unique | Given a new database, When it is opened, closed and reopened, Then every outbox entry from both sessions carries the same replica ID; And Given two separately created databases, Then their replica IDs differ. | acceptance: `replica_test.go` (`TestAC1_ReplicaIDIsStableAndUnique`) |
| AC-2 | Creating a task records all its groups | Given an empty outbox, When a task is created through the API, Then the outbox holds exactly one entry per task group, each with that task's ID, the values the API reports (`alive` with its creation time), replica ID, schema version 1, and distinct stamps. | acceptance: `tasks_test.go` (`TestAC2_CreatingATaskRecordsAllItsGroups`) |
| AC-3 | An edit records only the changed group | Given a created task and an acknowledged outbox, When only its title is edited, Then the outbox holds exactly one entry: group `title` with the new title and a stamp greater than every earlier stamp. | acceptance: `tasks_test.go` (`TestAC3_AnEditRecordsOnlyTheChangedGroup`) |
| AC-4 | A no-op write records nothing | Given an acknowledged outbox, When a task is saved with values identical to its current ones, Then the outbox stays empty. | acceptance: `tasks_test.go` (`TestAC4_ANoOpWriteRecordsNothing`: same priority, title and notes) |
| AC-5 | Undo and redo record only what they change | Given a task whose title was edited and an acknowledged outbox, When the edit is undone, Then the outbox holds one `title` entry with the old title; When it is redone, the pending `title` entry holds the new title. | acceptance: `tasks_test.go` (`TestAC5_UndoAndRedoRecordOnlyWhatTheyChange`) |
| AC-6 | Cascades record every changed entity | Given a parent with two subtasks and an acknowledged outbox, When the parent is deleted, Then the outbox holds `alive = false` for the parent and each subtask; When the delete is undone, the pending `alive` entries become `alive = true`. | acceptance: `tasks_test.go` (`TestAC6_CascadesRecordEveryChangedEntity`) |
| AC-7 | Moving a task records the position group | Given two tasks on a day and an acknowledged outbox, When one is reordered or moved to another day, Then the outbox holds a `position` entry for each task whose position changed, and nothing else. | acceptance: `tasks_test.go` (`TestAC7_MovingATaskRecordsThePositionGroup`: reorder, then move to tomorrow; the changed tasks are those whose API position changed) |
| AC-8 | Status changes record the status group | Given an open task and an acknowledged outbox, When it is completed, Then the outbox holds a `status` entry with the done phase and completion time, and no other group of that task. | acceptance: `tasks_test.go` (`TestAC8_StatusChangesRecordTheStatusGroup`) |
| AC-9 | Unlink is a tombstone | Given two linked tasks and an acknowledged outbox, When they are unlinked, Then the API no longer reports the link, and the outbox holds one `link` entry for the pair with `present = false`; And after a restart the API still reports no link. | acceptance: `links_test.go` (`TestAC9_UnlinkIsATombstone`) |
| AC-10 | Relinking a tombstoned pair | Given an unlinked pair, When the pair is linked again with the opposite direction, Then the API reports the new link, and the pending `link` entry has `present = true` with the new kind and direction. | acceptance: `links_test.go` (`TestAC10_RelinkingATombstonedPair`: opposite direction and other kind, also after a restart) |
| AC-11 | Link entity is the unordered pair | Given tasks A and B, When A is linked to B and later B to A, Then the outbox never holds two pending `link` entries for {A, B}; the entity ID is identical whichever task is named first. | acceptance: `links_test.go` (`TestAC11_LinkEntityIsTheUnorderedPair`); store unit: `internal/store/sqlite/sync_test.go` (`TestLinkTombstones`: a relink of a tombstoned pair in the reversed orientation updates the one row; slice 4) |
| AC-12 | Stopping a series is a tombstone | Given a recurring task and an acknowledged outbox, When its series is stopped, Then the API reports the task as non-recurring and the outbox holds series `present = false`; When the stop is undone, the API reports the series again and the pending entry has `present = true`; And after a restart the stopped series stays stopped. | acceptance: `series_test.go` (`TestAC12_StoppingASeriesIsATombstone`) |
| AC-13 | Series groups | Given a new recurring task, Then the outbox holds the series' `present`, `rule` and `open` entries and the task's `series` entry; When the occurrence is completed and its successor generated, Then the outbox holds the successor's groups, the old occurrence's `status`, and the series' `open` pointing at the successor. | acceptance: `series_test.go` (`TestAC13_SeriesGroups`) |
| AC-14 | Reminder set, clear and consume are register writes | Given a task, When a reminder is set, Then the outbox holds a `reminder` entry with `present = true` and the instant; When it is cleared, the pending entry has `present = false`; And Given a reminder that comes due while watched, When it is delivered, Then the pending entry has `present = false`, the API reports no reminder, and after a restart it is not delivered again. | acceptance: `reminders_test.go` (`TestAC14_SetAndClearAreRegisterWrites`, `TestAC14_ConsumingAReminderIsATombstone`: "not delivered again" is a later marker being the next delivery) |
| AC-15 | Outbox keeps the newest write per group | Given an acknowledged outbox, When a task's title is edited three times, Then the outbox holds one `title` entry, with the last title and the highest sequence. | acceptance: `outbox_test.go` (`TestAC15_OutboxKeepsTheNewestWritePerGroup`) |
| AC-16 | Acknowledging does not lose later writes | Given pending entries read up to sequence N, When the same group is written again and the outbox is acknowledged up to N, Then the newer entry is still pending; And entries ≤ N that were not replaced are gone. | acceptance: `outbox_test.go` (`TestAC16_AcknowledgingDoesNotLoseLaterWrites`, incl. the edge cases: acking an acked sequence is a no-op, acking beyond the highest removes everything) |
| AC-17 | Reading the outbox | Given more pending entries than the limit, When the outbox is read with a limit, Then it returns that many entries in increasing sequence order, and reading again returns the same entries until they are acknowledged. | acceptance: `outbox_test.go` (`TestAC17_ReadingTheOutbox`, incl. a limit ≤ 0 → `core.ErrInvalid`) |
| AC-18 | Failed writes leave no trace | Given an acknowledged outbox, When a write is rejected or the store transaction fails, Then the outbox stays empty and the task's data is unchanged. | acceptance: `tasks_test.go` (`TestAC18_FailedWritesLeaveNoTrace`: a cycle, an over-long title, an unknown task); store unit: `internal/store/sqlite/sync_test.go` (`TestApplyFailureRecordsNothing`: a failing transaction, an `Insert` conflict: no outbox entry and the clock unchanged; slice 3) |
| AC-19 | Stamps increase across restarts and clock steps back | Given a database whose last stamp has wall time T, When it is reopened with the wall clock set before T and a task is edited, Then the new stamp is greater than every earlier stamp. | acceptance: `replica_test.go` (`TestAC19_StampsIncreaseAcrossRestartsAndClockStepsBack`: reopened two hours before T, then a further step back while running) |
| AC-20 | Upgrading an existing database | Given a database at the previous schema with live and soft-deleted tasks, links, a series and a reminder, When the new app opens it, Then the API reports exactly the same data; the outbox holds one entry per group of every task (soft-deleted as `alive = false`), link, series and reminder, from the new replica ID; And reopening adds no entries and keeps the replica ID. | store integration: `internal/store/sqlite/sync_test.go` (`TestMigrationSeedsOutbox`: `openAtVersion(…, 6)`, then `Open`: same `Load*` results, the seeded outbox, one replica; reopen; slice 2) |
| AC-21 | Upgrade is all or nothing | Given a database at the previous schema, When the upgrade fails partway, Then the database is left at the previous schema with its data intact, and the next open retries the upgrade. | store integration: `internal/store/sqlite/sync_test.go` (`TestMigrationIsAllOrNothing`: `sync_outbox` pre-created at v6 makes 0007 fail: `user_version = 6`, data intact; dropped, the next `Open` succeeds; slice 2) |
| AC-22 | API behaviour is unchanged | Given the existing acceptance and e2e suites, When run against this build, Then they pass unchanged, and the protos have no change. | existing suites: `make test` (`test/acceptance/...`), `make test-e2e`; `make breaking` (no proto change) |
| AC-23 | Clock receive advances past remote stamps | Given a clock at stamp L, When it receives a remote stamp R > L within 24 h of the local wall clock, Then the next local stamp is greater than R. | domain unit: `internal/domain/sync_test.go` (HLC table tests; slice 1) |
| AC-24 | Far-future remote stamps are clamped | Given a local wall clock W, When the clock receives a remote stamp more than 24 h after W, Then receive returns a stamp with wall time W, and the next local stamp has a wall time no greater than W plus the elapsed local time. | domain unit: `internal/domain/sync_test.go` (clamp > 24 h, exactly 24 h not clamped; slice 1) |
| AC-25 | Write performance stays in budget | Given the existing benchmarks, When run against this build, Then every budget still passes. | `make bench` (existing budgets) and `internal/store/sqlite/bench_test.go` (`BenchmarkApplyEdit` < 1 ms/op, `BenchmarkApplyCascade`; slice 5) |
